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

func TestRefreshGeneratesAndIsIdempotent(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	writeFile(t, filepath.Join(root, "docs", "writeup-intro.md"), "# My Workspace\n\nCurated intro.\n")
	writeFile(t, filepath.Join(root, "docs", "writeup-outro.md"), "## Reflection\n\nCurated outro.\n")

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

	writeFile(t, filepath.Join(tickets, "ctf", "q200", ".ctf"), `{"number":"200","hintsUsed":1,"hintSpent":10,"solvedAt":"2026-12-23","bonus":5,"points":95}`)

	cfg := Config{
		TicketsDir: tickets,
		RepoRoot:   root,
		Questions: []QuestionMeta{
			{Number: "200", Text: "List the users that accessed AWS? Answer guidance: comma separated.", BasePoints: 100, BonusPoints: 5, HintCosts: []int{10, 25}},
			{Number: "201", Text: "Which S3 bucket held the leaked data?", BasePoints: 100, BonusPoints: 5, HintCosts: []int{10, 25}},
		},
	}

	changed, err := Refresh(cfg)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if !changed {
		t.Fatal("first Refresh should create the file")
	}
	out, err := os.ReadFile(filepath.Join(root, "docs", "WRITEUP.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"Curated intro.", "Curated outro.", markerStart, markerEnd,
		"## Assignment progress", "A01", "Build a Data Inventory", "closed", "2026-12-19",
		"a12-extract-ssh-ip", "draft",
		"## Selected investigation deep dives", "stats count by index, sourcetype",
		"../tickets/level-01/a01-build-inventory/screenshots/01.png",
		"## Capture the Flag (BOTSv3)", "| Points earned | 95 |", "| Solved | 1 |",
		"AWS / CloudTrail / S3 / IAM",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("generated write-up missing %q", want)
		}
	}
	// Sensitive values must never appear, even if a caller accidentally passed them.
	for _, secret := range []string{"supersecretflag", "buy-hint-secret", "ctf_answers.csv"} {
		if strings.Contains(s, secret) {
			t.Errorf("generated write-up leaked %q", secret)
		}
	}

	changed, err = Refresh(cfg)
	if err != nil {
		t.Fatalf("second Refresh: %v", err)
	}
	if changed {
		t.Fatal("second Refresh should be a no-op")
	}
}
