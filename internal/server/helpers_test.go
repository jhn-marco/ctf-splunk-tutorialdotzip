package server

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"splunk-ticketing/internal/app"
)

func repoPath(parts ...string) string {
	p := append([]string{"..", ".."}, parts...)
	return filepath.Join(p...)
}

func testCTFDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "ctf_questions.csv"), "_key,AdditionalBonusInstructions,AdditionalBonusPoints,BasePoints,EndTime,Number,Question,StartTime\n"+
		",Paste SPL,5,100,0,1,\"What is the name of the SIEM platform in this demo dataset? Answer guidance: hyphenated lowercase word.\",0\n"+
		",Paste SPL,5,100,0,100,\"How many failed login events are in the demo dataset? Answer guidance: a single integer.\",0\n"+
		",Paste SPL,5,100,0,200,\"List the two demo usernames that accessed the analytics service. Answer guidance: comma separated without spaces, in alphabetical order.\",0\n"+
		",Paste SPL,5,100,0,300,\"Which sourcetype contains audit events in the demo data? Answer guidance: lowercase with a colon.\",0\n")
	writeTestFile(t, filepath.Join(dir, "ctf_answers.csv"), "_key,Answer,Number\n,demo-siem,1\n,42,100\n,\"ademo,bdemo\",200\n,aws:demoaudit,300\n")
	writeTestFile(t, filepath.Join(dir, "ctf_hints.csv"), "_key,Hint,HintCost,HintNumber,Number\n"+
		",Start by listing the distinct sourcetypes in the index.,10,1,1\n"+
		",Look at the sourcetype named demo:siem.,25,2,1\n"+
		",The platform name begins with the letter d.,40,3,1\n"+
		",Search for events where action=failure.,10,1,100\n"+
		",Count the matching events with stats count.,25,2,100\n"+
		",The answer is a two-digit number.,40,3,100\n"+
		",Use sourcetype=demo:auth as the base search.,10,1,200\n"+
		",Look at the values of the user field for analytics access.,25,2,200\n"+
		",Search sourcetype=aws:demoaudit.,10,1,300\n")
	return dir
}

func newTestServer(t *testing.T, ticketsDir, ctfDir string) *Server {
	t.Helper()
	return &Server{app: app.New(app.Config{TicketsDir: ticketsDir, CTFContentDir: ctfDir})}
}

func callAPI(s *Server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.api(rec, req)
	return rec
}

type questionMeta struct {
	BasePoints  int `json:"basePoints"`
	BonusPoints int `json:"bonusPoints"`
	Hints       []struct {
		Number int `json:"number"`
	} `json:"hints"`
}

func questionsAndScore(t *testing.T, s *Server) (map[string]questionMeta, map[string]int) {
	t.Helper()
	rec := callAPI(s, "GET", "/api/ctf/questions", "")
	if rec.Code != 200 {
		t.Fatalf("questions status %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Questions []struct {
			Number string `json:"number"`
			questionMeta
		} `json:"questions"`
		Score map[string]int `json:"score"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	out := map[string]questionMeta{}
	for _, q := range resp.Questions {
		out[q.Number] = q.questionMeta
	}
	return out, resp.Score
}

func readAnswersCSV(t *testing.T, dir string) map[string]string {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "ctf_answers.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	numCol, ansCol := -1, -1
	for i, h := range header {
		switch strings.TrimSpace(h) {
		case "Number":
			numCol = i
		case "Answer":
			ansCol = i
		}
	}
	if numCol < 0 || ansCol < 0 {
		t.Fatalf("unexpected answers CSV header: %v", header)
	}
	out := map[string]string{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		out[strings.TrimSpace(rec[numCol])] = rec[ansCol]
	}
	return out
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
