package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestImportStartsOpenWithNoReportBlocks(t *testing.T) {
	tickets := t.TempDir()
	s := newTestServer(t, tickets, "")
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		return callAPI(s, method, path, body)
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
	type block struct {
		Type    string `json:"type"`
		Heading string `json:"heading"`
		Content string `json:"content"`
	}
	type ticketStatus struct {
		Status    string `json:"status"`
		Submitted string `json:"submitted"`
	}
	var ticket struct {
		Blocks []block      `json:"blocks"`
		Status ticketStatus `json:"status"`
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
		"blocks": []block{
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
	dir := filepath.Join(tickets, filepath.FromSlash(imported.Key))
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
		Status ticketStatus `json:"status"`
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
