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
	writeFile(t, filepath.Join(a01, ".status"), `{"status":"closed","submitted":"2026-12-19"}`)

	a12 := filepath.Join(tickets, "level-02", "a12-extract-ssh-ip")
	writeFile(t, filepath.Join(a12, "assignment.md"), "| Assignment ID | `A12` |\n| Assignment Title | Extract SSH User and IP |\n")
	writeFile(t, filepath.Join(a12, "report.md"), "# PART 2: INVESTIGATION REPORT\n")
	writeFile(t, filepath.Join(a12, "A12_extract.spl"), `index=tutorial "Failed password" | rex "(?<ssh_user>\S+)"`)
	writeFile(t, filepath.Join(a12, "screenshots", "03.png"), "png")
	writeFile(t, filepath.Join(a12, ".status"), `{"status":"draft"}`)

	q200Dir := filepath.Join(tickets, "ctf", "q200")
	writeFile(t, filepath.Join(q200Dir, ".ctf"), `{"number":"200","hintsUsed":1,"hintSpent":10,"solvedAt":"2026-12-23","bonus":5,"points":95}`)
	writeFile(t, filepath.Join(q200Dir, "report.md"), "# PART 2: INVESTIGATION REPORT\n")
	writeFile(t, filepath.Join(q200Dir, "query.spl"), "index=demo | head\n")
	writeFile(t, filepath.Join(q200Dir, "screenshots", "01.png"), "png")

	cfg := Config{
		TicketsDir: tickets,
		RepoRoot:   root,
		Questions: []QuestionMeta{
			{Number: "200", Text: "List the users that accessed AWS? Answer guidance: comma separated.", BasePoints: 100, BonusPoints: 5, HintCosts: []int{10, 25}},
			{Number: "201", Text: "Which S3 bucket held the leaked data?", BasePoints: 100, BonusPoints: 5, HintCosts: []int{10, 25}},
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
		"a12-extract-ssh-ip", "draft",
		"## Selected investigation deep dives", "stats count by index, sourcetype",
		"../tickets/level-01/a01-build-inventory/screenshots/01.png",
	} {
		if !strings.Contains(a, want) {
			t.Errorf("assignment write-up missing %q", want)
		}
	}
	for _, unwanted := range []string{"## Scoreboard", "| Points earned |", "Curated CTF", "Q200"} {
		if strings.Contains(a, unwanted) {
			t.Errorf("assignment write-up should not contain CTF content %q", unwanted)
		}
	}
	for _, want := range []string{
		"Curated CTF methodology.", "Curated CTF reflection.", ctfMarkerStart, ctfMarkerEnd,
		"## Scoreboard", "| Points earned | 95 |", "| Solved | 1 |",
		"### Solved questions", "### Investigation notes", "### Hint investment", "| Q200 | 1 | 10 | solved |",
		"AWS / CloudTrail / S3 / IAM",
		"../tickets/ctf/q200/report.md", "../tickets/ctf/q200/query.spl", "../tickets/ctf/q200/screenshots/01.png",
	} {
		if !strings.Contains(c, want) {
			t.Errorf("CTF write-up missing %q", want)
		}
	}
	for _, unwanted := range []string{"## Assignment progress", "## Selected investigation deep dives", "Curated assignment", "A01"} {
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
