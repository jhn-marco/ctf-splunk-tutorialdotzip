package writeup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCodeFenceEscapesNestedFences(t *testing.T) {
	if got := codeFence("index=tutorial | stats count"); got != "```" {
		t.Fatalf("codeFence(plain) = %q, want 3 backticks", got)
	}
	nested := "--- Query 1 ---\n```spl\nindex=tutorial\n```\n"
	if got := codeFence(nested); got != "````" {
		t.Fatalf("codeFence(nested) = %q, want 4 backticks", got)
	}
}

func TestReportSectionsIgnoreFencedHeadings(t *testing.T) {
	body := "## 3. Query Explanation\n\n```spl\n## not a section\nindex=demo\n```\n\n- real note\n\n## 5. Findings and Conclusion\n\nFact: kept.\n"
	sections := parseReportSections(body)
	if got := sectionText(sections, "query explanation"); !strings.Contains(got, "## not a section") || !strings.Contains(got, "- real note") {
		t.Fatalf("query explanation = %q", got)
	}
	if got := sectionText(sections, "findings and conclusion"); got != "Fact: kept." {
		t.Fatalf("findings = %q", got)
	}
}

func TestQueryExplanationTextKeepsAllSections(t *testing.T) {
	body := "# PART 2: INVESTIGATION REPORT\n\n## SPL Queries & Evidence\n\n" +
		"--- Query 1 ---\n```spl\nindex=a | head 1\n```\n\n### Query Explanation\nfirst note\n\n### Evidence\n![screenshot 01.png](screenshots/01.png)\n\n" +
		"--- Query 2 ---\n```spl\nindex=a | stats count\n```\n\n### Query Explanation\nsecond note\n\n" +
		"--- Query 3 ---\n```spl\nindex=a | stats count by host\n```\n\n### Query Explanation\nthird note\n\n" +
		"**End of Investigation Report**\n"
	got := queryExplanationText(parseReportSections(body))
	for _, want := range []string{"**Query 1**", "first note", "**Query 2**", "second note", "**Query 3**", "third note"} {
		if !strings.Contains(got, want) {
			t.Errorf("query explanation missing %q in %q", want, got)
		}
	}
}

func TestRefreshAllSeparatesAssignmentsAndCTF(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	writeFile(t, filepath.Join(root, "docs", "templates", "writeup-intro.md"), "# Assignment Intro\n\nCurated assignment framing.\n")
	writeFile(t, filepath.Join(root, "docs", "templates", "writeup-outro.md"), "## Assignment Outro\n\nCurated assignment reflection.\n")
	writeFile(t, filepath.Join(root, "docs", "templates", "ctf-writeup-intro.md"), "# CTF Intro\n\nCurated CTF methodology.\n")
	writeFile(t, filepath.Join(root, "docs", "templates", "ctf-writeup-outro.md"), "## CTF Outro\n\nCurated CTF reflection.\n")

	a01 := filepath.Join(tickets, "level-01", "a01-build-inventory")
	writeFile(t, filepath.Join(a01, "report.md"), "# PART 1: ASSIGNMENT\n\n| Assignment ID | `A01` |\n| Assignment Title | Build a Data Inventory |\n| Level | `1 - SPL Fundamentals` |\n\n---\n\n# PART 2: INVESTIGATION REPORT\n")
	writeFile(t, filepath.Join(a01, "A01_explore.spl"), "index=tutorial earliest=0\n| stats count by index, sourcetype\n")
	writeFile(t, filepath.Join(a01, "screenshots", "01.png"), "png")
	writeFile(t, filepath.Join(a01, "screenshots", "02.png"), "png")
	writeFile(t, filepath.Join(a01, ".status"), `{"status":"closed","submitted":"2026-12-19"}`)

	a12 := filepath.Join(tickets, "level-02", "a12-extract-ssh-ip")
	writeFile(t, filepath.Join(a12, "assignment.md"), "| Assignment ID | `A12` |\n| Assignment Title | Extract SSH User and IP |\n")
	writeFile(t, filepath.Join(a12, "report.md"), `# PART 2: INVESTIGATION REPORT

## 5. Findings and Conclusion

Fact: 143 unique source IPs failed SSH login.

Conclusion: Rank the IPs before acting.

## 6. Verdict

### Verdict

True Positive

### Explanation

Confirmed by failed login evidence.

## 7. Recommendations

Review the top IPs.
`)
	writeFile(t, filepath.Join(a12, "A12_extract.spl"), `index=tutorial "Failed password" | rex "(?<ssh_user>\S+)"`)
	writeFile(t, filepath.Join(a12, "screenshots", "03.png"), "png")
	writeFile(t, filepath.Join(a12, ".status"), `{"status":"open"}`)

	a02 := filepath.Join(tickets, "level-01", "a02-web-404")
	writeFile(t, filepath.Join(a02, "report.md"), `# PART 1: ASSIGNMENT

| Assignment ID | `+"`A02`"+` |
| Assignment Title | Find Page Not Found Errors |
| Level | `+"`1 - SPL Fundamentals`"+` |

---

# PART 2: INVESTIGATION REPORT

## 1. Investigation Objective

Find all HTTP 404 events on the web servers.

## 2. SPL Query

`+"```spl\nindex=tutorial sourcetype=access_combined status=404\n```"+`

## 3. Query Explanation

-index=tutorial limits the search.
-status=404 filters on status.

--- Query 1 ---
first query note

## 4. Screenshots / Evidence

![screenshot 01.png](screenshots/01.png)

## 5. Findings and Conclusion

Fact: 690 events were returned.

Conclusion: The search isolates 404 events.

## 6. False Positive / False Negative Assessment

### False Positives
Not applicable

### False Negatives
Not applicable

### Detection Limitations
Counts only events logged as status 404.

## 7. Verdict

### Verdict
[True Positive / False Positive]

### Explanation
N/A

## 8. Recommendations

Review the 690 events.

**End of Investigation Report**
`)
	writeFile(t, filepath.Join(a02, "A02_404.spl"), "index=tutorial sourcetype=access_combined status=404\n")
	writeFile(t, filepath.Join(a02, "screenshots", "01.png"), "png")
	writeFile(t, filepath.Join(a02, ".status"), `{"status":"closed","submitted":"2026-12-20"}`)

	a03 := filepath.Join(tickets, "level-01", "a03-404-single-day")
	writeFile(t, filepath.Join(a03, "assignment.md"), "| Assignment ID | `A03` |\n| Assignment Title | Limit the 404 Search to a Single Day |\n| Level | `1 - SPL Fundamentals` |\n")
	// Legacy draft statuses load as open.
	writeFile(t, filepath.Join(a03, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n**End of Investigation Report**\n")
	writeFile(t, filepath.Join(a03, ".status"), `{"status":"draft"}`)

	q200Dir := filepath.Join(tickets, "ctf", "q200")
	writeFile(t, filepath.Join(q200Dir, ".ctf"), `{"number":"200","hintsUsed":1,"solvedAt":"2026-12-23","bonus":5,"points":105}`)
	writeFile(t, filepath.Join(q200Dir, "report.md"), "# PART 2: INVESTIGATION REPORT\n")
	writeFile(t, filepath.Join(q200Dir, "query.spl"), "index=demo | head\n")
	writeFile(t, filepath.Join(q200Dir, "screenshots", "01.png"), "png")

	q201Dir := filepath.Join(tickets, "ctf", "q201")
	writeFile(t, filepath.Join(q201Dir, ".ctf"), `{"number":"201","hintsUsed":2}`)
	writeFile(t, filepath.Join(q201Dir, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nOpen work.\n")
	writeFile(t, filepath.Join(q201Dir, "screenshots", "01.png"), "png")

	cfg := Config{
		TicketsDir: tickets,
		RepoRoot:   root,
		Questions: []QuestionMeta{
			{Number: "200", Text: "List the users that accessed AWS? Answer guidance: comma separated.", BasePoints: 100, BonusPoints: 5},
			{Number: "201", Text: "Which S3 bucket held the leaked data?", BasePoints: 100, BonusPoints: 5},
		},
	}

	changed, err := RefreshAll(cfg)
	if err != nil {
		t.Fatalf("RefreshAll: %v", err)
	}
	if len(changed) != 2 {
		t.Fatalf("changed = %v, want both write-ups", changed)
	}
	assign, err := os.ReadFile(filepath.Join(root, "docs", "WRITEUP.md"))
	if err != nil {
		t.Fatal(err)
	}
	ctf, err := os.ReadFile(filepath.Join(root, "docs", "CTF_WRITEUP.md"))
	if err != nil {
		t.Fatal(err)
	}
	a, c := string(assign), string(ctf)

	for _, want := range []string{
		"Curated assignment framing.", "Curated assignment reflection.", markerStart, markerEnd,
		"## Assignment progress", "A01", "Build a Data Inventory", "closed", "2026-12-19",
		"## Investigation deep dives",
		"### A01 — Build a Data Inventory", "stats count by index, sourcetype",
		"**SPL query**",
		"**Evidence (2 screenshots)**",
		"../tickets/level-01/a01-build-inventory/screenshots/01.png",
		"../tickets/level-01/a01-build-inventory/screenshots/02.png",
		"### A02 — Find Page Not Found Errors", "Find all HTTP 404 events on the web servers.",
		"**Status:** closed · submitted 2026-12-20 · [Report](../tickets/level-01/a02-web-404/report.md)",
		"index=tutorial sourcetype=access_combined status=404",
		"**Query explanation**", "- index=tutorial limits the search.", "**Query 1**", "first query note",
		"**Findings**", "Fact: 690 events were returned.", "Conclusion: The search isolates 404 events.",
		"**Detection limitations**", "Counts only events logged as status 404.",
		"**Recommendations**", "Review the 690 events.",
	} {
		if !strings.Contains(a, want) {
			t.Errorf("assignment write-up missing %q", want)
		}
	}
	for _, unwanted := range []string{
		"### A03 — Limit the 404 Search to a Single Day",
		"### A12 — Extract SSH User and IP",
		"Open assignment — the investigation report is still in progress.",
		"# Query not saved for this ticket",
		"a12-extract-ssh-ip", "a03-404-single-day",
	} {
		if strings.Contains(a, unwanted) {
			t.Errorf("assignment write-up should exclude open item %q", unwanted)
		}
	}
	if strings.Contains(a, "## Selected investigation deep dives") {
		t.Error("assignment write-up still uses the old selected-only deep dives heading")
	}
	for _, unwanted := range []string{"## Scoreboard", "| Points earned |", "Curated CTF", "Q200", "[True Positive / False Positive]", "N/A", "**End of Investigation Report**"} {
		if strings.Contains(a, unwanted) {
			t.Errorf("assignment write-up should not contain %q", unwanted)
		}
	}
	for _, want := range []string{
		"Curated CTF methodology.", "Curated CTF reflection.", ctfMarkerStart, ctfMarkerEnd,
		"## Scoreboard", "| Solved points | 105 |", "| Solved | 1 |",
		"### Solved questions", "### Investigation notes", "### Hints revealed", "| Q200 | 1 | solved |",
		"AWS / CloudTrail / S3 / IAM",
		"../tickets/ctf/q200/report.md", "../tickets/ctf/q200/query.spl", "../tickets/ctf/q200/screenshots/01.png",
	} {
		if !strings.Contains(c, want) {
			t.Errorf("CTF write-up missing %q", want)
		}
	}
	for _, unwanted := range []string{"Q201", "Which S3 bucket", "Open work", "in progress"} {
		if strings.Contains(c, unwanted) {
			t.Errorf("CTF write-up should exclude unsolved item %q", unwanted)
		}
	}
	for _, unwanted := range []string{"## Assignment progress", "## Investigation deep dives", "## Selected investigation deep dives", "Curated assignment", "A01", "| Points earned |", "| Points spent on hints |"} {
		if strings.Contains(c, unwanted) {
			t.Errorf("CTF write-up should not contain assignment content %q", unwanted)
		}
	}
	// Sensitive values must never appear, even if a caller accidentally passed them.
	for _, secret := range []string{"supersecretflag", "buy-hint-secret", "ctf_answers.csv"} {
		if strings.Contains(a, secret) || strings.Contains(c, secret) {
			t.Errorf("generated write-up leaked %q", secret)
		}
	}

	changed, err = RefreshAll(cfg)
	if err != nil {
		t.Fatalf("second RefreshAll: %v", err)
	}
	if len(changed) != 0 {
		t.Fatalf("second RefreshAll should be a no-op, changed = %v", changed)
	}
}
