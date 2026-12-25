package ticketing

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"splunk-ticketing/internal/writeup"
)

var (
	portfolioDir         string // absolute path to the public portfolio git repo; empty disables sync
	portfolioTemplateDir string // absolute path to docs/templates/portfolio
	tutorialDataSrc      string // absolute path to tutorialdata.zip
	ctfQuestionsSrc      string // absolute path to ctf_questions.csv (prompts only)
)

// resolvePortfolioConfig picks up the public storage repo and source assets.
// PORTFOLIO_DIR defaults to a sibling folder named writeups.
func resolvePortfolioConfig() {
	base := detectCodeRepoRoot()
	if base == "" {
		if wd, err := os.Getwd(); err == nil {
			base = wd
		}
	}
	parent := filepath.Dir(base)

	if strings.EqualFold(strings.TrimSpace(os.Getenv("PORTFOLIO_AUTO_SYNC")), "0") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("PORTFOLIO_AUTO_SYNC")), "false") {
		return
	}

	dir := expandHome(strings.TrimSpace(os.Getenv("PORTFOLIO_DIR")))
	if dir == "" && base != "" {
		dir = filepath.Join(parent, "writeups")
	}
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			portfolioDir = abs
			if root, err := detectRepoRoot(abs); err == nil {
				portfolioDir = root
			}
		}
	}

	if v := expandHome(strings.TrimSpace(os.Getenv("PORTFOLIO_TEMPLATES"))); v != "" {
		portfolioTemplateDir = v
	} else if base != "" {
		portfolioTemplateDir = filepath.Join(base, "docs", "templates", "portfolio")
	}

	if v := expandHome(strings.TrimSpace(os.Getenv("TUTORIAL_DATA"))); v != "" {
		tutorialDataSrc = v
	} else if v := expandHome(strings.TrimSpace(os.Getenv("SPLUNK_DOCKER_LAB_DIR"))); v != "" {
		tutorialDataSrc = filepath.Join(v, "tutorialdata.zip")
	} else if base != "" {
		tutorialDataSrc = filepath.Join(parent, "splunk-docker-lab", "tutorialdata.zip")
	}

	if v := expandHome(strings.TrimSpace(os.Getenv("CTF_QUESTIONS_CSV"))); v != "" {
		ctfQuestionsSrc = v
	} else if dir, err := resolveCTFContentDir(); err == nil {
		ctfQuestionsSrc = filepath.Join(dir, "ctf_questions.csv")
	}

	if portfolioDir != "" {
		if _, err := os.Stat(portfolioDir); err == nil {
			log.Printf("Portfolio auto-sync: %s", portfolioDir)
		} else {
			log.Printf("Portfolio auto-sync: %s (will be created)", portfolioDir)
		}
	}
}

func expandHome(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

// SyncPortfolio mirrors the current investigation data into the public
// portfolio repo and commits/pushes it. Used to bootstrap or manually resync;
// the server calls syncPortfolioLocked automatically on every ticket action.
func SyncPortfolio(message string) (string, error) {
	dir, err := resolveTicketsDir()
	if err != nil {
		return "", err
	}
	ticketsDir = dir
	resolvePortfolioConfig()
	if portfolioDir == "" {
		return "", fmt.Errorf("portfolio repo not found (set PORTFOLIO_DIR)")
	}
	if err := hydrateTicketsFromPortfolio(); err != nil {
		return "", err
	}
	gitMu.Lock()
	defer gitMu.Unlock()
	return syncPortfolioLocked(message), nil
}

// hydrateTicketsFromPortfolio copies missing or older ticket data from the
// public writeups repo into the local tickets folder. The workspace repo only
// tracks assignment.md, so a fresh clone gets reports, SPL, screenshots, and
// status files from the writeups repo.
func hydrateTicketsFromPortfolio() error {
	if portfolioDir == "" || ticketsDir == "" {
		return nil
	}
	if err := hydrateTicketMirror(filepath.Join(portfolioDir, "splunktutorial", "assignments"), ticketsDir, "level-", isAssignmentEvidence); err != nil {
		return err
	}
	return hydrateTicketMirror(filepath.Join(portfolioDir, "splunkbotsv3", "ctf"), filepath.Join(ticketsDir, "ctf"), "", isCTFEvidence)
}

func hydrateTicketMirror(srcRoot, dstRoot, prefix string, allowed func(string) bool) error {
	entries, err := os.ReadDir(srcRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || (prefix != "" && !strings.HasPrefix(entry.Name(), prefix)) {
			continue
		}
		ticketDir := filepath.Join(srcRoot, entry.Name())
		err := filepath.WalkDir(ticketDir, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			relTop, err := filepath.Rel(ticketDir, p)
			if err != nil {
				return err
			}
			if !allowed(filepath.ToSlash(relTop)) {
				return nil
			}
			relRoot, err := filepath.Rel(srcRoot, p)
			if err != nil {
				return err
			}
			dst := filepath.Join(dstRoot, filepath.FromSlash(filepath.ToSlash(relRoot)))
			if info, err := os.Stat(dst); err == nil && !info.IsDir() {
				srcInfo, err := d.Info()
				if err == nil && !srcInfo.ModTime().After(info.ModTime()) {
					return nil
				}
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			return copyFileIfChanged(p, dst)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// syncPortfolioLocked mirrors investigation data into the public portfolio
// repo and commits/pushes it. The caller must hold gitMu. Errors are returned
// as warnings so the primary ticket action is never blocked.
func syncPortfolioLocked(message string) string {
	if portfolioDir == "" {
		return ""
	}
	if ticketsDir == "" {
		return "portfolio auto-sync skipped: tickets dir not set"
	}
	if err := os.MkdirAll(portfolioDir, 0o755); err != nil {
		return "portfolio auto-sync failed: " + err.Error()
	}

	tutorialDir := filepath.Join(portfolioDir, "splunktutorial")
	botsDir := filepath.Join(portfolioDir, "splunkbotsv3")
	assignDir := filepath.Join(tutorialDir, "assignments")
	ctfDir := filepath.Join(botsDir, "ctf")
	for _, dir := range []string{assignDir, ctfDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "portfolio auto-sync failed: " + err.Error()
		}
	}

	var warnings []string
	if err := mirrorTicketEvidence(ticketsDir, assignDir, "level-", isAssignmentEvidence, isAssignmentPublished); err != nil {
		return "portfolio auto-sync failed: " + err.Error()
	}
	if err := mirrorTicketEvidence(filepath.Join(ticketsDir, "ctf"), ctfDir, "", isCTFEvidence, isCTFSolved); err != nil {
		return "portfolio auto-sync failed: " + err.Error()
	}

	if err := writePortfolioWriteups(tutorialDir, botsDir); err != nil {
		return "portfolio auto-sync failed: " + err.Error()
	}
	if err := copyPortfolioAssets(tutorialDir, botsDir, &warnings); err != nil {
		return "portfolio auto-sync failed: " + err.Error()
	}

	// A freshly generated writeups folder may not be a git repo yet. Keep the
	// generated files and skip commit/push until the folder has its own repo.
	if root, err := detectRepoRoot(portfolioDir); err != nil || filepath.Clean(root) != filepath.Clean(portfolioDir) {
		return strings.Join(warnings, "; ")
	}
	add := exec.Command("git", "-C", portfolioDir, "add", "-A")
	if out, err := add.CombinedOutput(); err != nil {
		return "portfolio git add failed: " + strings.TrimSpace(string(out)) + " (" + err.Error() + ")"
	}
	diff := exec.Command("git", "-C", portfolioDir, "diff", "--cached", "--quiet")
	if err := diff.Run(); err == nil {
		// Nothing changed in the portfolio; skip commit/push.
		return strings.Join(warnings, "; ")
	} else {
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			return "portfolio git diff failed: " + err.Error()
		}
	}
	commit := exec.Command("git", "-C", portfolioDir, "commit", "-m", message)
	if out, err := commit.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "portfolio git commit failed: " + msg
	}
	if warn := gitPushRepoLocked(portfolioDir); warn != "" {
		warnings = append(warnings, "portfolio "+warn)
	}
	return strings.Join(warnings, "; ")
}

func isAssignmentEvidence(rel string) bool {
	base := filepath.Base(rel)
	if filepath.Base(filepath.Dir(rel)) == "screenshots" {
		return imgRe.MatchString(base)
	}
	return base == "assignment.md" || base == "report.md" || base == ".status" || strings.HasSuffix(base, ".spl")
}

func isCTFEvidence(rel string) bool {
	base := filepath.Base(rel)
	if filepath.Base(filepath.Dir(rel)) == "screenshots" {
		return imgRe.MatchString(base)
	}
	return base == "report.md" || base == ".status" || base == ".ctf" || strings.HasSuffix(base, ".spl")
}

func isAssignmentPublished(dir string) bool {
	return readStatus(dir).Status == "closed"
}

func isCTFSolved(dir string) bool {
	return strings.TrimSpace(readCTFProgress(dir, "").SolvedAt) != ""
}

// mirrorTicketEvidence copies allowlisted files from the top-level folders of
// ticketsDir that match prefix ("level-" or "ctf"), and removes destination
// files that no longer exist in the source. Only folders accepted by publish
// are mirrored; open assignments and unsolved CTF questions are left out.
// Paths under dstRoot mirror the relative paths under srcRoot (e.g.
// level-01/a01-.../report.md).
func mirrorTicketEvidence(srcRoot, dstRoot, prefix string, allowed func(string) bool, publish func(string) bool) error {
	entries, err := os.ReadDir(srcRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	keep := map[string]bool{}
	mirrorTicket := func(ticketDir string) error {
		return filepath.WalkDir(ticketDir, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			relTop, err := filepath.Rel(ticketDir, p)
			if err != nil {
				return err
			}
			if !allowed(filepath.ToSlash(relTop)) {
				return nil
			}
			relRoot, err := filepath.Rel(srcRoot, p)
			if err != nil {
				return err
			}
			relRoot = filepath.ToSlash(relRoot)
			dst := filepath.Join(dstRoot, filepath.FromSlash(relRoot))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := copyFileIfChanged(p, dst); err != nil {
				return err
			}
			keep[relRoot] = true
			return nil
		})
	}
	for _, entry := range entries {
		if !entry.IsDir() || (prefix != "" && !strings.HasPrefix(entry.Name(), prefix)) {
			continue
		}
		base := filepath.Join(srcRoot, entry.Name())
		if prefix != "" {
			levels, err := os.ReadDir(base)
			if err != nil {
				return err
			}
			for _, level := range levels {
				if !level.IsDir() {
					continue
				}
				ticketDir := filepath.Join(base, level.Name())
				if publish != nil && !publish(ticketDir) {
					continue
				}
				if err := mirrorTicket(ticketDir); err != nil {
					return err
				}
			}
			continue
		}
		if publish != nil && !publish(base) {
			continue
		}
		if err := mirrorTicket(base); err != nil {
			return err
		}
	}
	return pruneExtraFiles(dstRoot, keep)
}

func copyFileIfChanged(src, dst string) error {
	in, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFileIfChanged(dst, in)
}

func writeFileIfChanged(dst string, in []byte) error {
	if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, in) {
		return nil
	}
	return os.WriteFile(dst, in, 0o644)
}

func pruneExtraFiles(root string, keep map[string]bool) error {
	var extra []string
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		if !keep[rel] {
			extra = append(extra, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, p := range extra {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	// Remove empty directories deepest-first.
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err == nil && len(entries) == 0 {
			_ = os.Remove(dir)
		}
	}
	return nil
}

func writePortfolioWriteups(tutorialDir, botsDir string) error {
	assignDoc, ctfDoc, err := writeup.Render(writeup.Config{
		TicketsDir:           ticketsDir,
		RepoRoot:             detectCodeRepoRoot(),
		TemplatesDir:         portfolioTemplateDir,
		Questions:            publicCTFQuestions(writeupBank()),
		AssignmentLinkPrefix: "assignments",
		CTFLinkPrefix:        "ctf",
	})
	if err != nil {
		return err
	}
	for _, item := range []struct{ path, content string }{
		{filepath.Join(tutorialDir, "tutorial-write-up.md"), assignDoc},
		{filepath.Join(botsDir, "botsv3-write-up.md"), ctfDoc},
	} {
		if err := os.WriteFile(item.path, []byte(item.content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func copyPortfolioAssets(tutorialDir, botsDir string, warnings *[]string) error {
	if portfolioTemplateDir != "" {
		// Embed the write-ups and all report/brief markdown into index.html so
		// the viewer works from file:// as well as GitHub Pages (browsers block
		// fetch() on local files), and report links render in-page.
		tpl, err := os.ReadFile(filepath.Join(portfolioTemplateDir, "index.html"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil {
			docs, err := collectPortfolioMarkdown(portfolioDir)
			if err != nil {
				return err
			}
			payload, err := json.Marshal(struct {
				Tutorial string            `json:"tutorial"`
				Botsv3   string            `json:"botsv3"`
				Docs     map[string]string `json:"docs"`
			}{
				Tutorial: docs["splunktutorial/tutorial-write-up.md"],
				Botsv3:   docs["splunkbotsv3/botsv3-write-up.md"],
				Docs:     docs,
			})
			if err != nil {
				return err
			}
			out := strings.Replace(string(tpl), "__PORTFOLIO_WRITEUPS__", string(payload), 1)
			if err := writeFileIfChanged(filepath.Join(portfolioDir, "index.html"), []byte(out)); err != nil {
				return err
			}
		}
		if err := copyFileIfChanged(filepath.Join(portfolioTemplateDir, "README.md"), filepath.Join(portfolioDir, "README.md")); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if tutorialDataSrc != "" {
		dst := filepath.Join(tutorialDir, "tutorialdata.zip")
		if err := copyFileIfChanged(tutorialDataSrc, dst); err != nil && !os.IsNotExist(err) {
			*warnings = append(*warnings, "tutorial dataset not synced: "+err.Error())
		}
	}
	if ctfQuestionsSrc != "" {
		if err := copyQuestionsCSV(ctfQuestionsSrc, filepath.Join(botsDir, "questions.csv")); err != nil {
			*warnings = append(*warnings, "CTF questions not synced: "+err.Error())
		}
	}
	return nil
}

// collectPortfolioMarkdown reads every .md file in the portfolio repo, keyed by
// its slash-separated path relative to the portfolio root.
func collectPortfolioMarkdown(root string) (map[string]string, error) {
	docs := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(p), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		docs[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	return docs, err
}

// copyQuestionsCSV exports only the question prompts, refusing any file that
// contains answer or hint columns.
func copyQuestionsCSV(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return err
	}
	keep := map[int]bool{}
	for i, col := range header {
		col = strings.ToLower(strings.TrimSpace(col))
		if col == "answer" || strings.Contains(col, "hint") || strings.Contains(col, "credential") || strings.Contains(col, "password") {
			return fmt.Errorf("refusing to publish %s: sensitive column %q", src, col)
		}
		keep[i] = true
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(header); err != nil {
		return err
	}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		row := make([]string, len(header))
		for i := range header {
			if i < len(rec) && keep[i] {
				row[i] = rec[i]
			}
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return os.WriteFile(dst, buf.Bytes(), 0o644)
}
