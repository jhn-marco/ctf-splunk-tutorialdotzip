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
	if got := bank.byNum["1"].Hints; len(got) != 3 || got[0].Cost != 10 || got[1].Cost != 25 || got[2].Cost != 40 {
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

	// Hints require earned points: with none solved, buying a hint is blocked.
	rec = call("POST", "/api/ctf/hint?n=200", "")
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "not enough earned points") {
		t.Fatalf("expected hint budget rejection: %d %s", rec.Code, rec.Body.String())
	}
	// Solve Q1 (base 100, no report) to fund hints.
	rec = call("POST", "/api/ctf/flag?n=1", `{"flag":"demo-siem"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"correct":true`) {
		t.Fatalf("solve q1: %d %s", rec.Code, rec.Body.String())
	}

	rec = call("GET", "/api/ctf/question?n=200", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "ademo,bdemo") {
		t.Fatalf("question leak/status: %d %s", rec.Code, rec.Body.String())
	}

	for i, want := range []struct{ cost, spent int }{{10, 10}, {25, 35}} {
		rec = call("POST", "/api/ctf/hint?n=200", "")
		if rec.Code != 200 {
			t.Fatalf("hint %d status %d: %s", i+1, rec.Code, rec.Body.String())
		}
		var h struct {
			Cost      int `json:"cost"`
			HintSpent int `json:"hintSpent"`
			Potential int `json:"potential"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&h); err != nil {
			t.Fatal(err)
		}
		if h.Cost != want.cost || h.HintSpent != want.spent || h.Potential != 100-h.HintSpent {
			t.Fatalf("hint %d: %+v", i+1, h)
		}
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
	if solved.Points != 65 || solved.Bonus != 0 || solved.Score["earned"] != 165 || solved.Score["solved"] != 2 || solved.Score["hintSpent"] != 35 {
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

func TestCTFHintNeedsAvailableEarnedPoints(t *testing.T) {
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
	if rec := call("POST", "/api/ctf/flag?n=1", `{"flag":"demo-siem"}`); rec.Code != 200 {
		t.Fatalf("solve q1: %d %s", rec.Code, rec.Body.String())
	}
	for _, want := range []int{10, 35} {
		rec := call("POST", "/api/ctf/hint?n=200", "")
		if rec.Code != 200 {
			t.Fatalf("q200 hint: %d %s", rec.Code, rec.Body.String())
		}
		var h struct {
			HintSpent int `json:"hintSpent"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
			t.Fatal(err)
		}
		if h.HintSpent != want {
			t.Fatalf("q200 hintSpent = %d, want %d", h.HintSpent, want)
		}
	}
	for _, want := range []int{10, 35} {
		rec := call("POST", "/api/ctf/hint?n=100", "")
		if rec.Code != 200 {
			t.Fatalf("q100 hint: %d %s", rec.Code, rec.Body.String())
		}
		var h struct {
			HintSpent int `json:"hintSpent"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
			t.Fatal(err)
		}
		if h.HintSpent != want {
			t.Fatalf("q100 hintSpent = %d, want %d", h.HintSpent, want)
		}
	}
	// 100 earned - 70 spent = 30 available; the 40-point third hint must fail.
	rec := call("POST", "/api/ctf/hint?n=100", "")
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "not enough earned points") {
		t.Fatalf("expected budget rejection: %d %s", rec.Code, rec.Body.String())
	}
	// Solving Q200 adds 65 net points, raising the available balance enough for
	// the previously blocked 40-point hint.
	if rec := call("POST", "/api/ctf/flag?n=200", `{"flag":"ademo,bdemo"}`); rec.Code != 200 {
		t.Fatalf("solve q200: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call("POST", "/api/ctf/hint?n=100", ""); rec.Code != 200 {
		t.Fatalf("expected affordable hint after solve: %d %s", rec.Code, rec.Body.String())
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
		Cost      int `json:"cost"`
		Potential int `json:"potential"`
	}
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&h); err != nil {
		t.Fatal(err)
	}
	want := ctfContent.byNum["300"].BasePoints - h.Cost + 5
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

	// Earn points first: hints require an available earned balance.
	if rec := call("POST", "/api/ctf/flag?n=1", `{"flag":"demo-siem"}`); rec.Code != 200 {
		t.Fatalf("solve q1: %d %s", rec.Code, rec.Body.String())
	}

	// Buy a hint, write a report with bonus, and solve.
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
	if got := ctfScore(ctfContent)["earned"]; got != 195 {
		t.Fatalf("earned before reset = %d, want 195", got)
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
	if q.Status != "open" || q.Points != 0 || q.Bonus != 0 || q.HintSpent != 0 || q.HintsUsed != 0 || len(q.Hints) != 2 || q.Hints[0].Purchased {
		t.Fatalf("question not reset: %+v", q)
	}
	if reset.Score["earned"] != 100 || reset.Score["solved"] != 1 || reset.Score["hintSpent"] != 0 {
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
