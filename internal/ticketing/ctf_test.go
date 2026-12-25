package ticketing

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoPath(parts ...string) string {
	p := append([]string{"..", ".."}, parts...)
	return filepath.Join(p...)
}

func sampleCTFDir(t *testing.T) string {
	t.Helper()
	return repoPath("samples", "ctf")
}

func testCTFBank(t *testing.T) *ctfBank {
	t.Helper()
	bank, err := loadCTFBank(sampleCTFDir(t))
	if err != nil {
		t.Fatalf("loadCTFBank: %v", err)
	}
	return bank
}

func TestLoadCTFBank(t *testing.T) {
	bank := testCTFBank(t)
	if len(bank.order) != 4 {
		t.Fatalf("questions = %d, want 4", len(bank.order))
	}
	if bank.maxScore != 420 {
		t.Fatalf("maxScore = %d, want 420", bank.maxScore)
	}
	if got := bank.byNum["1"]; got == nil || got.Answer != "demo-siem" || got.BasePoints != 100 || got.BonusPoints != 5 {
		t.Fatalf("unexpected Q1: %+v", got)
	}
	if got := bank.byNum["1"].Hints; len(got) != 3 || got[0].Number != 1 || got[1].Number != 2 || got[2].Number != 3 {
		t.Fatalf("unexpected Q1 hints: %+v", got)
	}
	if bank.byNum["999"] != nil {
		t.Fatal("Q999 should not exist")
	}
}

func TestCTFLifeCycle(t *testing.T) {
	oldDir, oldRepo, oldCTF := ticketsDir, ticketsRepo, ctfContent
	defer func() { ticketsDir, ticketsRepo, ctfContent = oldDir, oldRepo, oldCTF }()
	ticketsDir = t.TempDir()
	ticketsRepo = "" // disable git auto-commit in tests
	ctfContent = testCTFBank(t)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		api(rec, req)
		return rec
	}

	rec := call("GET", "/api/ctf/questions", "")
	if rec.Code != 200 {
		t.Fatalf("questions status %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "ademo,bdemo") {
		t.Fatal("answers leaked in /api/ctf/questions")
	}
	var list struct {
		Questions []ctfQuestionView `json:"questions"`
		Score     map[string]int    `json:"score"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Questions) != 4 || list.Score["max"] != 420 || list.Score["earned"] != 0 {
		t.Fatalf("unexpected list/score: %d %+v", len(list.Questions), list.Score)
	}

	// Hints are free: with no earned points, revealing a hint works.
	rec = call("POST", "/api/ctf/hint?n=200", "")
	if rec.Code != 200 {
		t.Fatalf("free hint status %d: %s", rec.Code, rec.Body.String())
	}
	// Solve Q1 (base 100, no report).
	rec = call("POST", "/api/ctf/flag?n=1", `{"flag":"demo-siem"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"correct":true`) {
		t.Fatalf("solve q1: %d %s", rec.Code, rec.Body.String())
	}

	rec = call("GET", "/api/ctf/question?n=200", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "ademo,bdemo") {
		t.Fatalf("question leak/status: %d %s", rec.Code, rec.Body.String())
	}

	rec = call("POST", "/api/ctf/hint?n=200", "")
	if rec.Code != 200 {
		t.Fatalf("hint 2 status %d: %s", rec.Code, rec.Body.String())
	}
	var h struct {
		HintsUsed int `json:"hintsUsed"`
		Potential int `json:"potential"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&h); err != nil {
		t.Fatal(err)
	}
	if h.HintsUsed != 2 || h.Potential != 100 {
		t.Fatalf("hint 2: %+v", h)
	}

	// Exact match: case-insensitive guesses are rejected.
	rec = call("POST", "/api/ctf/flag?n=200", `{"flag":"ADEMOBDEMO"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"correct":false`) {
		t.Fatalf("expected incorrect flag: %d %s", rec.Code, rec.Body.String())
	}

	// Report is optional: the correct flag solves even with no report saved.
	rec = call("POST", "/api/ctf/flag?n=200", `{"flag":"ademo,bdemo"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"correct":true`) {
		t.Fatalf("expected correct flag: %d %s", rec.Code, rec.Body.String())
	}
	var solved struct {
		Points int            `json:"points"`
		Bonus  int            `json:"bonus"`
		Score  map[string]int `json:"score"`
	}
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&solved); err != nil {
		t.Fatal(err)
	}
	if solved.Points != 100 || solved.Bonus != 0 || solved.Score["earned"] != 200 || solved.Score["solved"] != 2 {
		t.Fatalf("unexpected solve scoring: %+v", solved)
	}

	// Locked after solve; bypass endpoints are blocked.
	if rec := call("POST", "/api/ctf/flag?n=200", `{"flag":"ademo,bdemo"}`); rec.Code != 409 {
		t.Fatalf("expected 409 on re-solve: %d", rec.Code)
	}
	if rec := call("POST", "/api/status?key=ctf/q200", `{"status":"open"}`); rec.Code != 400 {
		t.Fatalf("expected 400 on status bypass: %d", rec.Code)
	}
	if rec := call("POST", "/api/delete?key=ctf/q200", `{}`); rec.Code != 400 {
		t.Fatalf("expected 400 on delete bypass: %d", rec.Code)
	}
	if _, err := filepath.Abs(ticketsDir); err != nil {
		t.Fatal(err)
	}
}

func TestCTFHintsAreFree(t *testing.T) {
	oldDir, oldRepo, oldCTF := ticketsDir, ticketsRepo, ctfContent
	defer func() { ticketsDir, ticketsRepo, ctfContent = oldDir, oldRepo, oldCTF }()
	ticketsDir = t.TempDir()
	ticketsRepo = ""
	ctfContent = testCTFBank(t)

	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		api(rec, req)
		return rec
	}

	// With 0 earned points, every hint on every question can still be revealed
	// in order without changing the question's potential score.
	for _, n := range ctfContent.order {
		q := ctfContent.byNum[n]
		for i, h := range q.Hints {
			rec := call("POST", "/api/ctf/hint?n="+n, "")
			if rec.Code != 200 {
				t.Fatalf("q%s hint %d: %d %s", n, h.Number, rec.Code, rec.Body.String())
			}
			var out struct {
				Number    int `json:"number"`
				HintsUsed int `json:"hintsUsed"`
				Potential int `json:"potential"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			if out.Number != h.Number || out.HintsUsed != i+1 || out.Potential != q.BasePoints {
				t.Fatalf("q%s hint %d: %+v", n, h.Number, out)
			}
		}
		rec := call("POST", "/api/ctf/hint?n="+n, "")
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "no hints remaining") {
			t.Fatalf("q%s expected no hints remaining: %d %s", n, rec.Code, rec.Body.String())
		}
	}
	if got := ctfScore(ctfContent)["earned"]; got != 0 {
		t.Fatalf("earned = %d, want 0", got)
	}
}

func TestExactFlagForEveryQuestion(t *testing.T) {
	oldDir, oldRepo, oldCTF := ticketsDir, ticketsRepo, ctfContent
	defer func() { ticketsDir, ticketsRepo, ctfContent = oldDir, oldRepo, oldCTF }()
	ticketsDir = t.TempDir()
	ticketsRepo = ""

	// Sweep the full 58-question BOTSv3 bank when the local CSVs are present,
	// otherwise exercise the checked-in sample bank.
	dir := sampleCTFDir(t)
	if real := repoPath("botsv3content"); func() bool { _, err := os.Stat(real); return err == nil }() {
		dir = real
	}
	bank, err := loadCTFBank(dir)
	if err != nil {
		t.Fatalf("loadCTFBank(%s): %v", dir, err)
	}
	ctfContent = bank

	data := map[string]string{
		"obj": "Objective", "spl": "index=botsv3", "expl": "Base search",
		"evid": "![screenshot](screenshots/01.png)", "find": "Finding", "rec": "Recommendation",
	}
	b, _ := json.Marshal(data)
	for _, n := range ctfContent.order {
		req := httptest.NewRequest("POST", "/api/save?key=ctf/q"+n, bytes.NewReader(b))
		rec := httptest.NewRecorder()
		api(rec, req)
		if rec.Code != 200 {
			t.Fatalf("save q%s: %d %s", n, rec.Code, rec.Body.String())
		}
		payload, _ := json.Marshal(map[string]string{"flag": ctfContent.byNum[n].Answer})
		req = httptest.NewRequest("POST", "/api/ctf/flag?n="+n, bytes.NewReader(payload))
		rec = httptest.NewRecorder()
		api(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"correct":true`) {
			t.Fatalf("exact flag q%s failed: %d %s", n, rec.Code, rec.Body.String())
		}
	}
	if got := ctfScore(ctfContent)["earned"]; got != ctfContent.maxScore {
		t.Fatalf("earned = %d, want %d", got, ctfContent.maxScore)
	}
}

func TestCTFOptionalReportBonus(t *testing.T) {
	oldDir, oldRepo, oldCTF := ticketsDir, ticketsRepo, ctfContent
	defer func() { ticketsDir, ticketsRepo, ctfContent = oldDir, oldRepo, oldCTF }()
	ticketsDir = t.TempDir()
	ticketsRepo = ""
	ctfContent = testCTFBank(t)

	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		api(rec, req)
		return rec
	}
	solve := func(n string) struct {
		Points int `json:"points"`
		Bonus  int `json:"bonus"`
	} {
		t.Helper()
		payload, _ := json.Marshal(map[string]string{"flag": ctfContent.byNum[n].Answer})
		rec := call("POST", "/api/ctf/flag?n="+n, string(payload))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"correct":true`) {
			t.Fatalf("flag q%s: %d %s", n, rec.Code, rec.Body.String())
		}
		var out struct {
			Points int `json:"points"`
			Bonus  int `json:"bonus"`
		}
		if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Empty save and no-report solve must not create an empty report.md.
	if rec := call("POST", "/api/save?key=ctf/q1", `{}`); rec.Code != 200 {
		t.Fatalf("empty save: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(ticketsDir, "ctf", "q1", "report.md")); !os.IsNotExist(err) {
		t.Fatalf("empty report.md was created: %v", err)
	}
	if got := solve("1"); got.Points != 100 || got.Bonus != 0 {
		t.Fatalf("no report: %+v", got)
	}
	if _, err := os.Stat(filepath.Join(ticketsDir, "ctf", "q1", "report.md")); !os.IsNotExist(err) {
		t.Fatalf("empty report.md was created on solve: %v", err)
	}

	// SPL query alone earns the technique bonus.
	b, _ := json.Marshal(map[string]string{"spl": "index=demo | head"})
	if rec := call("POST", "/api/save?key=ctf/q100", string(b)); rec.Code != 200 {
		t.Fatalf("save q100: %d %s", rec.Code, rec.Body.String())
	}
	if got := solve("100"); got.Points != ctfContent.byNum["100"].BasePoints+5 || got.Bonus != 5 {
		t.Fatalf("spl bonus q100: %+v", got)
	}

	// Technique explanation alone (no SPL, screenshots, findings, or recommendations) also earns the bonus.
	b, _ = json.Marshal(map[string]string{"expl": "Searched auth events for the analytics service."})
	if rec := call("POST", "/api/save?key=ctf/q200", string(b)); rec.Code != 200 {
		t.Fatalf("save q200: %d %s", rec.Code, rec.Body.String())
	}
	if got := solve("200"); got.Points != ctfContent.byNum["200"].BasePoints+5 || got.Bonus != 5 {
		t.Fatalf("expl bonus q200: %+v", got)
	}

	// Purchasing a hint reports the current potential including the bonus eligibility.
	b, _ = json.Marshal(map[string]string{"spl": "index=demo sourcetype=aws:demoaudit"})
	if rec := call("POST", "/api/save?key=ctf/q300", string(b)); rec.Code != 200 {
		t.Fatalf("save q300: %d %s", rec.Code, rec.Body.String())
	}
	rec := call("POST", "/api/ctf/hint?n=300", "")
	if rec.Code != 200 {
		t.Fatalf("hint q300: %d %s", rec.Code, rec.Body.String())
	}
	var h struct {
		Potential int `json:"potential"`
	}
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&h); err != nil {
		t.Fatal(err)
	}
	want := ctfContent.byNum["300"].BasePoints + 5
	if h.Potential != want {
		t.Fatalf("potential = %d, want %d", h.Potential, want)
	}
	if got := solve("300"); got.Points != want || got.Bonus != 5 {
		t.Fatalf("hint + bonus q300: %+v", got)
	}
}

func TestCTFReset(t *testing.T) {
	oldDir, oldRepo, oldCTF := ticketsDir, ticketsRepo, ctfContent
	defer func() { ticketsDir, ticketsRepo, ctfContent = oldDir, oldRepo, oldCTF }()
	ticketsDir = t.TempDir()
	ticketsRepo = ""
	ctfContent = testCTFBank(t)

	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		api(rec, req)
		return rec
	}

	// Reveal a hint, write a report with bonus, and solve.
	if rec := call("POST", "/api/ctf/hint?n=200", ""); rec.Code != 200 {
		t.Fatalf("hint: %d %s", rec.Code, rec.Body.String())
	}
	b, _ := json.Marshal(map[string]string{"spl": "index=demo sourcetype=demo:auth"})
	if rec := call("POST", "/api/save?key=ctf/q200", string(b)); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call("POST", "/api/ctf/flag?n=200", `{"flag":"ademo,bdemo"}`); rec.Code != 200 {
		t.Fatalf("solve: %d %s", rec.Code, rec.Body.String())
	}
	if got := ctfScore(ctfContent)["earned"]; got != 105 {
		t.Fatalf("earned before reset = %d, want 105", got)
	}

	rec := call("POST", "/api/ctf/reset?n=200", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "ademo,bdemo") {
		t.Fatalf("reset status/leak: %d %s", rec.Code, rec.Body.String())
	}
	var reset struct {
		Question ctfQuestionView `json:"question"`
		Score    map[string]int  `json:"score"`
	}
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&reset); err != nil {
		t.Fatal(err)
	}
	q := reset.Question
	if q.Status != "open" || q.Points != 0 || q.Bonus != 0 || q.HintsUsed != 0 || len(q.Hints) != 2 || q.Hints[0].Purchased {
		t.Fatalf("question not reset: %+v", q)
	}
	if reset.Score["earned"] != 0 || reset.Score["solved"] != 0 {
		t.Fatalf("score not reset: %+v", reset.Score)
	}
	if _, _, d, ok := load("ctf/q200"); !ok || strings.TrimSpace(d["spl"]) != "" {
		t.Fatalf("report not cleared: ok=%v data=%+v", ok, d)
	}

	// Fresh solve awards base points only (no bonus, no hints).
	fresh := call("POST", "/api/ctf/flag?n=200", `{"flag":"ademo,bdemo"}`)
	if fresh.Code != 200 || !strings.Contains(fresh.Body.String(), `"points":100`) {
		t.Fatalf("fresh solve: %d %s", fresh.Code, fresh.Body.String())
	}
}
