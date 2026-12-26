package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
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

func (a *App) relToRepo(absPath string) (string, error) {
	rel, err := filepath.Rel(a.cfg.TicketsRepo, absPath)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(filepath.Clean(rel))
	if rel == "." || strings.HasPrefix(rel, "../") || rel == ".." {
		return "", fmt.Errorf("path %s is outside tickets repo %s", absPath, a.cfg.TicketsRepo)
	}
	return rel, nil
}

// RefreshWriteup regenerates the public portfolio write-ups from the configured
// tickets folder and CTF content directory. Used by cmd/writeup.
func (a *App) RefreshWriteup() ([]string, error) {
	if a.cfg.PortfolioDir == "" {
		return nil, fmt.Errorf("portfolio repo not found (set PORTFOLIO_DIR)")
	}
	if err := a.hydrateTicketsFromPortfolio(); err != nil {
		return nil, err
	}
	tutorialDir := filepath.Join(a.cfg.PortfolioDir, "splunktutorial")
	botsDir := filepath.Join(a.cfg.PortfolioDir, "splunkbotsv3")
	if err := os.MkdirAll(tutorialDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(botsDir, 0o755); err != nil {
		return nil, err
	}
	if err := a.writePortfolioWriteups(tutorialDir, botsDir); err != nil {
		return nil, err
	}
	return []string{
		filepath.Join("splunktutorial", "tutorial-write-up.md"),
		filepath.Join("splunkbotsv3", "botsv3-write-up.md"),
	}, nil
}

func (a *App) gitCommitTicket(ticketDir, message string) string {
	if a.cfg.TicketsRepo == "" {
		return "git repo not found for the tickets folder"
	}
	// The workspace repo tracks only ticket assignment briefs; generated
	// reports, SPL files, screenshots, and status files live in the public
	// writeups repo. Stage assignment.md explicitly instead of the whole
	// ticket folder so this stays true even when .gitignore is unavailable
	// (for example in a container).
	assignmentPath := filepath.Join(ticketDir, "assignment.md")
	paths := []string{}
	addArgs := []string{"-C", a.cfg.TicketsRepo}
	if info, err := os.Stat(assignmentPath); err == nil && !info.IsDir() {
		rel, err := a.relToRepo(assignmentPath)
		if err != nil {
			return "auto-commit skipped: " + err.Error()
		}
		paths = append(paths, rel)
		addArgs = append(addArgs, "add", "--", rel)
	} else if os.IsNotExist(err) {
		// A deleted ticket has no assignment file; stage only deletions of
		// already-tracked files under the ticket folder.
		rel, err := a.relToRepo(ticketDir)
		if err != nil {
			return "auto-commit skipped: " + err.Error()
		}
		paths = append(paths, rel)
		addArgs = append(addArgs, "add", "-u", "--", rel)
	} else {
		return "auto-commit skipped: could not inspect assignment brief"
	}

	a.gitMu.Lock()
	defer a.gitMu.Unlock()

	add := exec.Command("git", addArgs...)
	if out, err := add.CombinedOutput(); err != nil {
		return "git add failed: " + strings.TrimSpace(string(out)) + " (" + err.Error() + ")"
	}

	// Skip silently if there is nothing staged for these paths.
	diffArgs := append([]string{"-C", a.cfg.TicketsRepo, "diff", "--cached", "--quiet", "--"}, paths...)
	diff := exec.Command("git", diffArgs...)
	if err := diff.Run(); err == nil {
		// exit 0 => no staged changes in the working repo; still mirror the
		// current state so a previously failed portfolio sync can recover.
		return a.syncPortfolioLocked(message)
	} else {
		// exit 1 means there are staged changes; other errors are real failures.
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			return "git diff --cached failed: " + err.Error()
		}
	}

	commitArgs := append([]string{"-C", a.cfg.TicketsRepo, "commit", "-m", message, "--"}, paths...)
	commit := exec.Command("git", commitArgs...)
	if out, err := commit.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "git commit failed: " + msg
	}
	var warnings []string
	if warn := gitPushRepoLocked(a.cfg.TicketsRepo); warn != "" {
		warnings = append(warnings, warn)
	}
	if warn := a.syncPortfolioLocked(message); warn != "" {
		warnings = append(warnings, warn)
	}
	return strings.Join(warnings, "; ")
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
