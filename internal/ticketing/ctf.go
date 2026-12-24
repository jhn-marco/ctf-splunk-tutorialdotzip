package ticketing

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ctfHint struct {
	Number int
	Cost   int
	Text   string
}

type ctfQuestion struct {
	Number        string
	Question      string
	BasePoints    int
	BonusPoints   int
	BonusInstruct string
	Answer        string
	Hints         []ctfHint
}

type ctfBank struct {
	order    []string
	byNum    map[string]*ctfQuestion
	maxScore int
}

type ctfProgress struct {
	Number    string `json:"number"`
	HintsUsed int    `json:"hintsUsed"`
	HintSpent int    `json:"hintSpent"`
	SolvedAt  string `json:"solvedAt,omitempty"`
	Bonus     int    `json:"bonus,omitempty"`
	Points    int    `json:"points,omitempty"`
}

type ctfHintView struct {
	Number    int    `json:"number"`
	Cost      int    `json:"cost"`
	Text      string `json:"text,omitempty"`
	Purchased bool   `json:"purchased"`
}

type ctfQuestionView struct {
	Number      string        `json:"number"`
	Question    string        `json:"question"`
	BasePoints  int           `json:"basePoints"`
	BonusPoints int           `json:"bonusPoints"`
	Status      string        `json:"status"`
	Points      int           `json:"points"`
	Bonus       int           `json:"bonus"`
	HintSpent   int           `json:"hintSpent"`
	HintsUsed   int           `json:"hintsUsed"`
	Hints       []ctfHintView `json:"hints"`
	SolvedAt    string        `json:"solvedAt,omitempty"`
}

func readCTFCSV(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	for i := range header {
		header[i] = strings.TrimSpace(header[i])
	}
	rows := []map[string]string{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", len(rows)+2, err)
		}
		m := map[string]string{}
		for i, k := range header {
			if i < len(rec) {
				m[k] = strings.TrimSpace(rec[i])
			} else {
				m[k] = ""
			}
		}
		rows = append(rows, m)
	}
	return rows, nil
}

func loadCTFBank(dir string) (*ctfBank, error) {
	qRows, err := readCTFCSV(filepath.Join(dir, "ctf_questions.csv"))
	if err != nil {
		return nil, err
	}
	aRows, err := readCTFCSV(filepath.Join(dir, "ctf_answers.csv"))
	if err != nil {
		return nil, err
	}
	hRows, err := readCTFCSV(filepath.Join(dir, "ctf_hints.csv"))
	if err != nil {
		return nil, err
	}

	answers := map[string]string{}
	for _, r := range aRows {
		n := r["Number"]
		if n == "" || answers[n] != "" {
			return nil, fmt.Errorf("invalid or duplicate answer number %q", n)
		}
		answers[n] = r["Answer"]
	}

	bank := &ctfBank{byNum: map[string]*ctfQuestion{}}
	for _, r := range qRows {
		n := r["Number"]
		if n == "" || bank.byNum[n] != nil {
			return nil, fmt.Errorf("invalid or duplicate question number %q", n)
		}
		ans, ok := answers[n]
		if !ok || ans == "" {
			return nil, fmt.Errorf("missing answer for question %s", n)
		}
		base, err := strconv.Atoi(r["BasePoints"])
		if err != nil || base < 0 {
			return nil, fmt.Errorf("bad BasePoints for question %s", n)
		}
		bonus, err := strconv.Atoi(r["AdditionalBonusPoints"])
		if err != nil || bonus < 0 {
			return nil, fmt.Errorf("bad AdditionalBonusPoints for question %s", n)
		}
		bank.byNum[n] = &ctfQuestion{
			Number:        n,
			Question:      r["Question"],
			BasePoints:    base,
			BonusPoints:   bonus,
			BonusInstruct: r["AdditionalBonusInstructions"],
			Answer:        ans,
		}
		bank.order = append(bank.order, n)
		bank.maxScore += base + bonus
	}
	if len(answers) != len(bank.byNum) {
		return nil, fmt.Errorf("answer/question count mismatch: %d answers, %d questions", len(answers), len(bank.byNum))
	}
	sort.Slice(bank.order, func(i, j int) bool {
		a, _ := strconv.Atoi(bank.order[i])
		b, _ := strconv.Atoi(bank.order[j])
		return a < b
	})

	for _, r := range hRows {
		n := r["Number"]
		q := bank.byNum[n]
		if q == nil {
			return nil, fmt.Errorf("hints for unknown question %s", n)
		}
		hn, err := strconv.Atoi(r["HintNumber"])
		if err != nil || hn < 1 {
			return nil, fmt.Errorf("bad HintNumber for question %s", n)
		}
		cost, err := strconv.Atoi(r["HintCost"])
		if err != nil || cost < 0 {
			return nil, fmt.Errorf("bad HintCost for question %s", n)
		}
		q.Hints = append(q.Hints, ctfHint{Number: hn, Cost: cost, Text: r["Hint"]})
	}
	for _, n := range bank.order {
		q := bank.byNum[n]
		sort.Slice(q.Hints, func(i, j int) bool { return q.Hints[i].Number < q.Hints[j].Number })
		for i, h := range q.Hints {
			if h.Number != i+1 || h.Text == "" {
				return nil, fmt.Errorf("bad hint sequence for question %s", n)
			}
		}
	}
	return bank, nil
}

func resolveCTFContentDir() (string, error) {
	candidates := []string{}
	if v := strings.TrimSpace(os.Getenv("CTF_CONTENT_DIR")); v != "" {
		if strings.HasPrefix(v, "~") {
			if home, err := os.UserHomeDir(); err == nil {
				v = filepath.Join(home, strings.TrimPrefix(v, "~"))
			}
		}
		candidates = append(candidates, v)
	} else {
		candidates = append(candidates, "botsv3content", "samples/ctf")
		if root := detectCodeRepoRoot(); root != "" {
			candidates = append(candidates, filepath.Join(root, "botsv3content"), filepath.Join(root, "samples", "ctf"))
		}
	}
	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(abs, "ctf_questions.csv")); err == nil {
			return abs, nil
		}
	}
	return "", fmt.Errorf("CTF content CSVs not found (set CTF_CONTENT_DIR to the folder with ctf_questions.csv, ctf_answers.csv, ctf_hints.csv)")
}

func ctfKey(n string) string { return "ctf/q" + n }

func ctfDirOf(bank *ctfBank, n string) (string, string, bool) {
	if bank == nil || bank.byNum[n] == nil {
		return "", "", false
	}
	key := ctfKey(n)
	dir, ok := dirOf(key)
	return dir, key, ok
}

func ctfProgressPath(dir string) string { return filepath.Join(dir, ".ctf") }

func readCTFProgress(dir, n string) ctfProgress {
	p := ctfProgress{Number: n}
	b, err := os.ReadFile(ctfProgressPath(dir))
	if err != nil {
		return p
	}
	var in ctfProgress
	if json.Unmarshal(b, &in) != nil {
		return p
	}
	p.HintsUsed = in.HintsUsed
	p.HintSpent = in.HintSpent
	p.SolvedAt = in.SolvedAt
	p.Bonus = in.Bonus
	p.Points = in.Points
	return p
}

func writeCTFProgress(dir string, p ctfProgress) error {
	b, _ := json.Marshal(p)
	return os.WriteFile(ctfProgressPath(dir), b, 0o644)
}

func ensureCTFDir(dir string) error {
	return os.MkdirAll(filepath.Join(dir, "screenshots"), 0o755)
}

func ctfHintsView(q *ctfQuestion, p ctfProgress, revealText bool) []ctfHintView {
	out := make([]ctfHintView, 0, len(q.Hints))
	for i, h := range q.Hints {
		v := ctfHintView{Number: h.Number, Cost: h.Cost, Purchased: i < p.HintsUsed}
		if revealText && v.Purchased {
			v.Text = h.Text
		}
		out = append(out, v)
	}
	return out
}

func ctfQuestionViewOf(q *ctfQuestion, dir string, revealText bool) ctfQuestionView {
	p := readCTFProgress(dir, q.Number)
	st := readStatus(dir)
	status := st.Status
	if p.SolvedAt != "" {
		status = "solved"
	}
	return ctfQuestionView{
		Number:      q.Number,
		Question:    q.Question,
		BasePoints:  q.BasePoints,
		BonusPoints: q.BonusPoints,
		Status:      status,
		Points:      p.Points,
		Bonus:       p.Bonus,
		HintSpent:   p.HintSpent,
		HintsUsed:   p.HintsUsed,
		Hints:       ctfHintsView(q, p, revealText),
		SolvedAt:    p.SolvedAt,
	}
}

func ctfScore(bank *ctfBank) map[string]int {
	earned, solved, spent := 0, 0, 0
	for _, n := range bank.order {
		dir, _, ok := ctfDirOf(bank, n)
		if !ok {
			continue
		}
		p := readCTFProgress(dir, n)
		earned += p.Points
		spent += p.HintSpent
		if p.SolvedAt != "" {
			solved++
		}
	}
	return map[string]int{
		"earned":    earned,
		"max":       bank.maxScore,
		"solved":    solved,
		"total":     len(bank.order),
		"hintSpent": spent,
	}
}

// ctfReportBonus awards the optional technique bonus when the saved report
// contains an SPL query or a description of the technique used.
func ctfReportBonus(dir string, maxBonus int) int {
	_, p2, ok := loadParts(dir)
	if !ok {
		return 0
	}
	d := parse(p2)
	if strings.TrimSpace(d["spl"]) == "" && strings.TrimSpace(d["expl"]) == "" {
		return 0
	}
	return maxBonus
}

func handleCTF(w http.ResponseWriter, r *http.Request, bank *ctfBank) {
	if bank == nil {
		fail(w, 503, "CTF content not loaded: check CTF_CONTENT_DIR")
		return
	}
	n := strings.TrimSpace(r.URL.Query().Get("n"))
	switch r.URL.Path {
	case "/api/ctf/questions":
		out := make([]ctfQuestionView, 0, len(bank.order))
		for _, num := range bank.order {
			dir, _, ok := ctfDirOf(bank, num)
			if !ok {
				continue
			}
			out = append(out, ctfQuestionViewOf(bank.byNum[num], dir, false))
		}
		js(w, map[string]any{"questions": out, "score": ctfScore(bank)}, 200)
	case "/api/ctf/question":
		if n == "" || bank.byNum[n] == nil {
			fail(w, 404, "question not found")
			return
		}
		dir, key, ok := ctfDirOf(bank, n)
		if !ok {
			fail(w, 404, "question not found")
			return
		}
		q := bank.byNum[n]
		v := ctfQuestionViewOf(q, dir, true)
		_, p1, blocks, _ := loadFull(key)
		js(w, map[string]any{
			"question":    v,
			"bonusPrompt": q.BonusInstruct,
			"part1":       p1,
			"blocks":      blocks,
			"data":        blocksToLegacyMap(blocks),
		}, 200)
	case "/api/ctf/hint":
		if n == "" || bank.byNum[n] == nil {
			fail(w, 404, "question not found")
			return
		}
		dir, _, ok := ctfDirOf(bank, n)
		if !ok {
			fail(w, 404, "question not found")
			return
		}
		q := bank.byNum[n]
		p := readCTFProgress(dir, n)
		if p.SolvedAt != "" {
			fail(w, 409, "question is already solved")
			return
		}
		if p.HintsUsed >= len(q.Hints) {
			fail(w, 400, "no hints remaining for this question")
			return
		}
		if err := ensureCTFDir(dir); err != nil {
			fail(w, 500, "could not create question folder")
			return
		}
		h := q.Hints[p.HintsUsed]
		p.HintsUsed++
		p.HintSpent += h.Cost
		if err := writeCTFProgress(dir, p); err != nil {
			fail(w, 500, "could not save hint state")
			return
		}
		resp := map[string]any{
			"number":    h.Number,
			"hint":      h.Text,
			"cost":      h.Cost,
			"hintsUsed": p.HintsUsed,
			"hintSpent": p.HintSpent,
			"potential": ctfPotential(q, p, dir),
			"hintsLeft": len(q.Hints) - p.HintsUsed,
			"nextCost":  0,
			"question":  ctfQuestionViewOf(q, dir, true),
		}
		if p.HintsUsed < len(q.Hints) {
			resp["nextCost"] = q.Hints[p.HintsUsed].Cost
		}
		if warn := gitCommitTicket(dir, fmt.Sprintf("CTF %s: hint %d", n, h.Number)); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	case "/api/ctf/flag":
		if n == "" || bank.byNum[n] == nil {
			fail(w, 404, "question not found")
			return
		}
		dir, _, ok := ctfDirOf(bank, n)
		if !ok {
			fail(w, 404, "question not found")
			return
		}
		var in struct {
			Flag string `json:"flag"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in) != nil {
			fail(w, 400, "bad json")
			return
		}
		q := bank.byNum[n]
		p := readCTFProgress(dir, n)
		if p.SolvedAt != "" {
			fail(w, 409, "question is already solved")
			return
		}
		if strings.TrimSpace(in.Flag) != q.Answer {
			js(w, map[string]any{"correct": false}, 200)
			return
		}
		if err := ensureCTFDir(dir); err != nil {
			fail(w, 500, "could not create question folder")
			return
		}
		solved := time.Now().Format("2006-01-02")
		bonus := ctfReportBonus(dir, q.BonusPoints)
		points := ctfPotential(q, p, dir)
		p.SolvedAt = solved
		p.Bonus = bonus
		p.Points = points
		if err := writeCTFProgress(dir, p); err != nil {
			fail(w, 500, "could not save progress")
			return
		}
		if err := writeStatus(dir, status{Status: "closed", Submitted: solved}); err != nil {
			fail(w, 500, "could not save status")
			return
		}
		resp := map[string]any{
			"correct":    true,
			"points":     points,
			"basePoints": q.BasePoints,
			"bonus":      bonus,
			"maxBonus":   q.BonusPoints,
			"hintSpent":  p.HintSpent,
			"solvedAt":   solved,
			"score":      ctfScore(bank),
			"question":   ctfQuestionViewOf(q, dir, true),
		}
		if warn := gitCommitTicket(dir, fmt.Sprintf("CTF %s: solved (+%d pts)", n, points)); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	case "/api/ctf/reset":
		if n == "" || bank.byNum[n] == nil {
			fail(w, 404, "question not found")
			return
		}
		dir, _, ok := ctfDirOf(bank, n)
		if !ok {
			fail(w, 404, "question not found")
			return
		}
		if err := os.RemoveAll(dir); err != nil {
			fail(w, 500, "could not reset question folder")
			return
		}
		if err := ensureCTFDir(dir); err != nil {
			fail(w, 500, "could not recreate question folder")
			return
		}
		if err := writeStatus(dir, status{Status: "open"}); err != nil {
			fail(w, 500, "could not reset status")
			return
		}
		q := bank.byNum[n]
		resp := map[string]any{
			"ok":       true,
			"question": ctfQuestionViewOf(q, dir, true),
			"score":    ctfScore(bank),
		}
		if warn := gitCommitTicket(dir, fmt.Sprintf("CTF %s: reset", n)); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	default:
		http.NotFound(w, r)
	}
}

func ctfPotential(q *ctfQuestion, p ctfProgress, dir string) int {
	base := q.BasePoints - p.HintSpent
	if base < 0 {
		base = 0
	}
	return base + ctfReportBonus(dir, q.BonusPoints)
}
