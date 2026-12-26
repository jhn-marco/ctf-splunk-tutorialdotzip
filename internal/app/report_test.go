package app

import (
	"path/filepath"
	"strings"
	"testing"
)

func repoPath(parts ...string) string {
	p := append([]string{"..", ".."}, parts...)
	return filepath.Join(p...)
}

func testCTFDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "ctf_questions.csv"), "_key,AdditionalBonusInstructions,AdditionalBonusPoints,BasePoints,EndTime,Number,Question,StartTime\n"+
		",Paste SPL,5,100,0,1,\"What is the name of the SIEM platform in this demo dataset? Answer guidance: hyphenated lowercase word.\",0\n"+
		",Paste SPL,5,100,0,100,\"How many failed login events are in the demo dataset? Answer guidance: a single integer.\",0\n"+
		",Paste SPL,5,100,0,200,\"List the two demo usernames that accessed the analytics service. Answer guidance: comma separated without spaces, in alphabetical order.\",0\n"+
		",Paste SPL,5,100,0,300,\"Which sourcetype contains audit events in the demo data? Answer guidance: lowercase with a colon.\",0\n")
	writeFile(t, filepath.Join(dir, "ctf_answers.csv"), "_key,Answer,Number\n,demo-siem,1\n,42,100\n,\"ademo,bdemo\",200\n,aws:demoaudit,300\n")
	writeFile(t, filepath.Join(dir, "ctf_hints.csv"), "_key,Hint,HintCost,HintNumber,Number\n"+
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

func testCTFBank(t *testing.T) *ctfBank {
	t.Helper()
	bank, err := loadCTFBank(testCTFDir(t))
	if err != nil {
		t.Fatalf("loadCTFBank: %v", err)
	}
	return bank
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	writeFile(t, path, content)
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
