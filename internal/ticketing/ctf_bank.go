package ticketing

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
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
