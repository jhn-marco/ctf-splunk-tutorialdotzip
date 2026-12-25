package ticketing

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmptyReportParsesAsNoBlocks(t *testing.T) {
	rendered := render(nil)
	blocks := parseReportBlocks(rendered)
	if len(blocks) != 0 {
		t.Fatalf("empty template parsed into %d blocks: %+v", len(blocks), blocks)
	}
	if hasRealReportContent(blocks) {
		t.Fatal("empty template should not count as real report content")
	}
	// Older empty templates may still contain the placeholder comment.
	if got := parseReportBlocks("# PART 2: INVESTIGATION REPORT\n\n<!-- No report content yet -->\n"); len(got) != 0 {
		t.Fatalf("placeholder comment parsed into blocks: %+v", got)
	}
}

func TestBlockReportRoundTrip(t *testing.T) {
	blocks := []reportBlock{
		{Type: "objective", Heading: "Investigation Objective", Content: "Find suspicious logins."},
		{Type: "spl_evidence", Heading: "SPL Queries & Evidence", Content: "--- Query 1 ---\n```spl\nindex=main | head 1\n```\n\n### Query Explanation\nShow one event.\n\n### Evidence\n![screenshot 01.png](screenshots/01.png)\n\n--- Query 2 ---\n```spl\nindex=main | stats count\n```\n\n### Query Explanation\nCount events.\n\n### Evidence"},
		{Type: "custom", Heading: "Additional Notes", Content: "Custom **markdown**."},
		{Type: "verdict", Heading: "Verdict", Content: "### Verdict\nTrue Positive\n\n### Explanation\nConfirmed."},
		{Type: "recommendations", Heading: "Recommendations", Content: "Review the account."},
	}
	rendered := renderReportBlocks(blocks)
	parsed := parseReportBlocks(rendered)
	if len(parsed) != len(blocks) {
		t.Fatalf("parsed %d blocks, want %d:\n%s", len(parsed), len(blocks), rendered)
	}
	for i, want := range blocks {
		if parsed[i].Type != want.Type || parsed[i].Heading != want.Heading {
			t.Fatalf("block %d = %s/%s, want %s/%s", i, parsed[i].Type, parsed[i].Heading, want.Type, want.Heading)
		}
		if !strings.Contains(parsed[i].Content, strings.TrimSpace(strings.Split(want.Content, "\n")[0])) {
			t.Fatalf("block %d content lost:\n%s", i, parsed[i].Content)
		}
	}
	if !hasRealReportContent(parsed) {
		t.Fatal("round-tripped report should have real content")
	}
}

func TestImportStartsOpenWithNoReportBlocks(t *testing.T) {
	oldDir, oldRepo := ticketsDir, ticketsRepo
	defer func() { ticketsDir, ticketsRepo = oldDir, oldRepo }()
	ticketsDir = t.TempDir()
	ticketsRepo = ""

	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		api(rec, req)
		return rec
	}
	brief := "# PART 1: ASSIGNMENT\n\n| Field | Details |\n|---|---|\n| Assignment ID | `T01` |\n| Title | `Test Assignment` |\n| Level | `1 - SPL Fundamentals` |\n| Category | `Testing` |\n| Query File | `test.spl` |\n"
	rec := call("POST", "/api/import", brief)
	if rec.Code != 200 {
		t.Fatalf("import status %d: %s", rec.Code, rec.Body.String())
	}
	var imported struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &imported); err != nil {
		t.Fatal(err)
	}
	rec = call("GET", "/api/ticket?key="+imported.Key, "")
	if rec.Code != 200 {
		t.Fatalf("ticket status %d: %s", rec.Code, rec.Body.String())
	}
	var ticket struct {
		Blocks []reportBlock `json:"blocks"`
		Status status        `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	if ticket.Status.Status != "open" {
		t.Fatalf("fresh import status = %q, want open", ticket.Status.Status)
	}
	if len(ticket.Blocks) != 0 {
		t.Fatalf("fresh import blocks = %+v, want none", ticket.Blocks)
	}

	// Saving blocks through /api/save round-trips structured sections.
	payload, _ := json.Marshal(map[string]any{
		"blocks": []reportBlock{
			{Type: "objective", Heading: "Investigation Objective", Content: "Test the open report."},
			{Type: "spl_evidence", Heading: "SPL Queries & Evidence", Content: "```spl\nindex=main | head 1\n```\n\n### Query Explanation\nOne event.\n\n### Evidence\n![screenshot 01.png](screenshots/01.png)"},
			{Type: "verdict", Heading: "Verdict", Content: "### Verdict\nFalse Positive\n\n### Explanation\nBenign."},
			{Type: "custom", Heading: "Extra", Content: "More detail."},
		},
	})
	rec = call("POST", "/api/save?key="+imported.Key, string(payload))
	if rec.Code != 200 {
		t.Fatalf("save status %d: %s", rec.Code, rec.Body.String())
	}
	rec = call("GET", "/api/ticket?key="+imported.Key, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	if len(ticket.Blocks) != 4 || ticket.Status.Status != "open" {
		t.Fatalf("saved ticket = %d blocks status %q: %+v", len(ticket.Blocks), ticket.Status.Status, ticket.Blocks)
	}

	// The referenced screenshot file must exist before submit.
	dir, _ := dirOf(imported.Key)
	if err := os.MkdirAll(filepath.Join(dir, "screenshots"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "screenshots", "01.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec = call("POST", "/api/status?key="+imported.Key, `{"status":"closed"}`)
	if rec.Code != 200 {
		t.Fatalf("close status %d: %s", rec.Code, rec.Body.String())
	}
	rec = call("GET", "/api/ticket?key="+imported.Key, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	if ticket.Status.Status != "closed" || ticket.Status.Submitted == "" {
		t.Fatalf("closed ticket status = %+v", ticket.Status)
	}
	rec = call("POST", "/api/status?key="+imported.Key, `{"status":"open"}`)
	if rec.Code != 200 {
		t.Fatalf("reopen status %d: %s", rec.Code, rec.Body.String())
	}
	rec = call("GET", "/api/ticket?key="+imported.Key, "")
	var reopened struct {
		Status status `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &reopened); err != nil {
		t.Fatal(err)
	}
	if reopened.Status.Status != "open" || reopened.Status.Submitted != "" {
		t.Fatalf("reopened ticket status = %+v", reopened.Status)
	}
	rec = call("POST", "/api/status?key="+imported.Key, `{"status":"draft"}`)
	if rec.Code != 400 {
		t.Fatalf("draft status = %d, want 400", rec.Code)
	}
}
