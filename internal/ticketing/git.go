package ticketing

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"splunk-ticketing/internal/writeup"
)

func sanitizeCommitID(id string) string {
	var b strings.Builder
	for _, r := range id {
		if r == '\n' || r == '\r' || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
		if b.Len() >= 80 {
			break
		}
	}
	s := strings.TrimSpace(b.String())
	if s == "" {
		return "ticket"
	}
	return s
}

func relToRepo(absPath string) (string, error) {
	rel, err := filepath.Rel(ticketsRepo, absPath)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(filepath.Clean(rel))
	if rel == "." || strings.HasPrefix(rel, "../") || rel == ".." {
		return "", fmt.Errorf("path %s is outside tickets repo %s", absPath, ticketsRepo)
	}
	return rel, nil
}

// publicCTFQuestions exports only non-sensitive question metadata for the
// generated write-up. Answers and hint text are deliberately excluded.
func publicCTFQuestions(bank *ctfBank) []writeup.QuestionMeta {
	if bank == nil {
		return nil
	}
	out := make([]writeup.QuestionMeta, 0, len(bank.order))
	for _, n := range bank.order {
		q := bank.byNum[n]
		out = append(out, writeup.QuestionMeta{
			Number:      q.Number,
			Text:        q.Question,
			BasePoints:  q.BasePoints,
			BonusPoints: q.BonusPoints,
		})
	}
	return out
}

// writeupBank returns the CTF bank to use for the generated write-up. It never
// writes the global ctfContent, so handlers can keep reading it safely.
func writeupBank() *ctfBank {
	if ctfContent != nil {
		return ctfContent
	}
	if ctfDir, err := resolveCTFContentDir(); err == nil {
		if bank, err := loadCTFBank(ctfDir); err == nil {
			return bank
		}
	}
	return nil
}

// RefreshWriteup regenerates the public portfolio write-ups from the configured
// tickets folder and CTF content directory. Used by cmd/writeup.
func RefreshWriteup() ([]string, error) {
	dir, err := resolveTicketsDir()
	if err != nil {
		return nil, err
	}
	ticketsDir = dir
	resolvePortfolioConfig()
	if portfolioDir == "" {
		return nil, fmt.Errorf("portfolio repo not found (set PORTFOLIO_DIR)")
	}
	if err := hydrateTicketsFromPortfolio(); err != nil {
		return nil, err
	}
	tutorialDir := filepath.Join(portfolioDir, "splunktutorial")
	botsDir := filepath.Join(portfolioDir, "splunkbotsv3")
	if err := os.MkdirAll(tutorialDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(botsDir, 0o755); err != nil {
		return nil, err
	}
	if err := writePortfolioWriteups(tutorialDir, botsDir); err != nil {
		return nil, err
	}
	return []string{
		filepath.Join("splunktutorial", "tutorial-write-up.md"),
		filepath.Join("splunkbotsv3", "botsv3-write-up.md"),
	}, nil
}

func gitCommitTicket(ticketDir, message string) string {
	if ticketsRepo == "" {
		return "git repo not found for the tickets folder"
	}
	rel, err := relToRepo(ticketDir)
	if err != nil {
		return "auto-commit skipped: " + err.Error()
	}

	gitMu.Lock()
	defer gitMu.Unlock()

	// The workspace repo tracks only ticket assignment briefs; generated
	// write-ups are written to the public writeups repo by syncPortfolioLocked.
	paths := []string{rel}

	addArgs := append([]string{"-C", ticketsRepo, "add", "-A", "--"}, paths...)
	add := exec.Command("git", addArgs...)
	if out, err := add.CombinedOutput(); err != nil {
		return "git add failed: " + strings.TrimSpace(string(out)) + " (" + err.Error() + ")"
	}

	// Skip silently if there is nothing staged for these paths.
	diffArgs := append([]string{"-C", ticketsRepo, "diff", "--cached", "--quiet", "--"}, paths...)
	diff := exec.Command("git", diffArgs...)
	if err := diff.Run(); err == nil {
		// exit 0 => no staged changes in the working repo; still mirror the
		// current state so a previously failed portfolio sync can recover.
		return syncPortfolioLocked(message)
	} else {
		// exit 1 means there are staged changes; other errors are real failures.
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			return "git diff --cached failed: " + err.Error()
		}
	}

	commitArgs := append([]string{"-C", ticketsRepo, "commit", "-m", message, "--"}, paths...)
	commit := exec.Command("git", commitArgs...)
	if out, err := commit.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "git commit failed: " + msg
	}
	var warnings []string
	if warn := gitPushAfterCommitLocked(); warn != "" {
		warnings = append(warnings, warn)
	}
	if warn := syncPortfolioLocked(message); warn != "" {
		warnings = append(warnings, warn)
	}
	return strings.Join(warnings, "; ")
}

// gitPushAfterCommitLocked pushes the current branch once a ticket commit succeeded.
// The caller must hold gitMu.
func gitPushAfterCommitLocked() string {
	return gitPushRepoLocked(ticketsRepo)
}

// gitPushRepoLocked pushes the current branch of repo. The caller must hold gitMu.
// If the repo has no origin remote, the push is skipped silently so the app
// works fine fully offline/local-only.
func gitPushRepoLocked(repo string) string {
	if !hasRemoteOrigin(repo) {
		return ""
	}
	branchCmd := exec.Command("git", "-C", repo, "symbolic-ref", "--quiet", "--short", "HEAD")
	out, err := branchCmd.Output()
	if err != nil {
		return "committed locally, but push failed: could not determine current branch: " + err.Error()
	}
	branch := strings.TrimSpace(string(out))
	if branch == "" || strings.ContainsAny(branch, "\r\n") {
		return "committed locally, but push failed: invalid current branch"
	}

	push := exec.Command("git", "-C", repo, "push", "origin", branch)
	push.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := push.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "committed locally, but push failed: " + msg
	}
	return ""
}

// hasRemoteOrigin reports whether the repo has a remote named origin, matching
// the push target used in gitPushRepoLocked. Any error or empty output means
// no origin is available, so the caller should skip pushing.
func hasRemoteOrigin(repo string) bool {
	out, err := exec.Command("git", "-C", repo, "remote").Output()
	if err != nil {
		return false
	}
	for _, name := range strings.Fields(string(out)) {
		if name == "origin" {
			return true
		}
	}
	return false
}

func ticketCommitID(dir, key string) string {
	if strings.HasPrefix(key, "ctf/") {
		return "CTF " + strings.TrimPrefix(key, "ctf/q")
	}
	// Prefer the assignment title from assignment/report metadata; fall back to ID then key.
	if p1, _, ok := loadParts(dir); ok {
		if m := parseMeta(p1); strings.TrimSpace(m.Title) != "" {
			return sanitizeCommitID(m.Title)
		} else if strings.TrimSpace(m.ID) != "" {
			return sanitizeCommitID(m.ID)
		}
	}
	// fallback: last path segment or key
	base := filepath.Base(filepath.FromSlash(key))
	if base == "." || base == "" {
		base = key
	}
	return sanitizeCommitID(base)
}
