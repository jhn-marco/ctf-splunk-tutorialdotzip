package ticketing

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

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
		h := q.Hints[p.HintsUsed]
		score := ctfScore(bank)
		available := score["earned"] - score["hintSpent"]
		if available < h.Cost {
			fail(w, 400, fmt.Sprintf("not enough earned points: hint costs %d, %d available", h.Cost, max(0, available)))
			return
		}
		if err := ensureCTFDir(dir); err != nil {
			fail(w, 500, "could not create question folder")
			return
		}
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
