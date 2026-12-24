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
func publicCTFQuestions() []writeup.QuestionMeta {
	if ctfContent == nil {
		return nil
	}
	out := make([]writeup.QuestionMeta, 0, len(ctfContent.order))
	for _, n := range ctfContent.order {
		q := ctfContent.byNum[n]
		costs := make([]int, 0, len(q.Hints))
		for _, h := range q.Hints {
			costs = append(costs, h.Cost)
		}
		out = append(out, writeup.QuestionMeta{
			Number:      q.Number,
			Text:        q.Question,
			BasePoints:  q.BasePoints,
			BonusPoints: q.BonusPoints,
			HintCosts:   costs,
		})
	}
	return out
}

func refreshWriteupFor(dir, repoRoot string) ([]string, error) {
	old := ctfContent
	defer func() { ctfContent = old }()
	if ctfContent == nil {
		if ctfDir, err := resolveCTFContentDir(); err == nil {
			if bank, err := loadCTFBank(ctfDir); err == nil {
				ctfContent = bank
			}
		}
	}
	return writeup.RefreshAll(writeup.Config{
		TicketsDir: dir,
		RepoRoot:   repoRoot,
		Questions:  publicCTFQuestions(),
	})
}

// RefreshWriteup regenerates docs/WRITEUP.md and docs/CTF_WRITEUP.md from the
// configured tickets folder and CTF content directory. Used by cmd/writeup.
func RefreshWriteup() ([]string, error) {
	dir, err := resolveTicketsDir()
	if err != nil {
		return nil, err
	}
	repo := detectCodeRepoRoot()
	if repo == "" {
		return nil, fmt.Errorf("could not detect repo root")
	}
	return refreshWriteupFor(dir, repo)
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

	paths := []string{rel}
	writeupWarning := ""
	if ticketsRepo == detectCodeRepoRoot() {
		if changed, err := refreshWriteupFor(ticketsDir, ticketsRepo); err != nil {
			writeupWarning = "write-up refresh failed: " + err.Error()
		} else {
			paths = append(paths, changed...)
		}
	}

	addArgs := append([]string{"-C", ticketsRepo, "add", "-A", "--"}, paths...)
	add := exec.Command("git", addArgs...)
	if out, err := add.CombinedOutput(); err != nil {
		return "git add failed: " + strings.TrimSpace(string(out)) + " (" + err.Error() + ")"
	}

	// Skip silently if there is nothing staged for these paths.
	diffArgs := append([]string{"-C", ticketsRepo, "diff", "--cached", "--quiet", "--"}, paths...)
	diff := exec.Command("git", diffArgs...)
	if err := diff.Run(); err == nil {
		// exit 0 => no staged changes
		return writeupWarning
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
	warn := gitPushAfterCommitLocked()
	if writeupWarning != "" {
		if warn != "" {
			return writeupWarning + "; " + warn
		}
		return writeupWarning
	}
	return warn
}

// gitPushAfterCommitLocked pushes the current branch once a ticket commit succeeded.
// The caller must hold gitMu.
func gitPushAfterCommitLocked() string {
	branchCmd := exec.Command("git", "-C", ticketsRepo, "symbolic-ref", "--quiet", "--short", "HEAD")
	out, err := branchCmd.Output()
	if err != nil {
		return "committed locally, but push failed: could not determine current branch: " + err.Error()
	}
	branch := strings.TrimSpace(string(out))
	if branch == "" || strings.ContainsAny(branch, "\r\n") {
		return "committed locally, but push failed: invalid current branch"
	}

	push := exec.Command("git", "-C", ticketsRepo, "push", "origin", branch)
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

func ticketCommitID(dir, key string) string {
	if strings.HasPrefix(key, "ctf/") {
		return "CTF " + strings.TrimPrefix(key, "ctf/q")
	}
	// Prefer the ID from assignment/report metadata; fall back to key.
	if p1, _, ok := loadParts(dir); ok {
		if m := parseMeta(p1); strings.TrimSpace(m.ID) != "" {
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
