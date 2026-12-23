package ticketing

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"splunk-ticketing/internal/writeup"
	"splunk-ticketing/web"
)

var (
	ticketsDir     string // absolute path to tickets root (may be a subfolder of a git repo)
	ticketsRepo    string // absolute path to git repo root containing ticketsDir; empty disables auto-commit
	ticketsRepoErr string
	gitMu          sync.Mutex
	ctfContent     *ctfBank // read-only BOTSv3 CTF questions/answers/hints loaded at startup
)

var levelNames = map[string]string{"1": "spl fundamentals", "2": "data analysis", "3": "intermediate spl", "4": "advanced spl", "5": "production simulations"}

type sec struct{ k, h, ph string }

var secs = []sec{
	{"obj", "## 1. Investigation Objective", "[Describe what you intend to investigate.]"},
	{"spl", "## 2. SPL Query", "# Paste your final SPL query here"},
	{"expl", "## 3. Query Explanation", "[Explain how the query works and why you used each command.]"},
	{"evid", "## 4. Screenshots / Evidence", "[Insert actual Splunk screenshots and results.]"},
	{"find", "## 5. Findings and Conclusion", "[Actual results, what they reveal, unusual activity, outcome.]"},
	{"verdict", "### Verdict", "[True Positive / False Positive]"},
	{"vexp", "### Explanation", "[Explain why this is a true positive or false positive.]"},
	{"rec", "## 7. Recommendations", "[Actions based on findings.]"},
}

var (
	keyRe   = regexp.MustCompile(`^(level-0[1-5]/[a-z0-9][a-z0-9-]*|ctf/q[0-9]+)$`)
	part2Re = regexp.MustCompile(`(?m)^#\s*PART 2`)
	rowRe   = regexp.MustCompile("^\\|\\s*(.+?)\\s*\\|\\s*(.+?)\\s*\\|\\s*$")
	slugRe  = regexp.MustCompile(`[^a-z0-9]+`)
	imgRe   = regexp.MustCompile(`^[0-9]{2,}\.(png|jpg|gif|webp)$`)
	shotRef = regexp.MustCompile(`!\[[^\]]*\]\(screenshots/([0-9]{2,}\.(?:png|jpg|gif|webp))\)`)
)

type meta struct{ ID, Title, Level, Category, Query string }
type status struct {
	Status    string `json:"status"`
	Submitted string `json:"submitted,omitempty"`
}

func slug(s string) string {
	return strings.Trim(slugRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

func parseMeta(p1 string) meta {
	m := map[string]string{}
	for _, l := range strings.Split(p1, "\n") {
		if r := rowRe.FindStringSubmatch(strings.TrimSpace(l)); r != nil {
			m[r[1]] = strings.Trim(r[2], "` ")
		}
	}
	pick := func(ks ...string) string {
		for _, k := range ks {
			if v := m[k]; v != "" {
				return v
			}
		}
		return ""
	}
	return meta{pick("Incident ID", "Assignment ID"), pick("Incident Title", "Assignment Title", "Title"), m["Level"], m["Category"], pick("Query File")}
}

func levelDir(level string) (string, bool) {
	if len(level) == 0 || levelNames[level[:1]] == "" || !strings.Contains(strings.ToLower(level), levelNames[level[:1]]) {
		return "", false
	}
	return "level-0" + level[:1], true
}

func splitReport(raw string) (string, string) {
	loc := part2Re.FindStringIndex(raw)
	if loc == nil {
		return strings.TrimSpace(raw), ""
	}
	p1 := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(raw[:loc[0]]), "-"))
	return p1, raw[loc[0]:]
}

func readText(path string) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(b), true
}

func reportPath(dir string) string     { return filepath.Join(dir, "report.md") }
func assignmentPath(dir string) string { return filepath.Join(dir, "assignment.md") }

func removeIfPresent(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// loadParts returns assignment (part 1) and report (part 2) content.
// Supports legacy combined report.md files that contain both parts.
func loadParts(dir string) (p1, p2 string, ok bool) {
	reportRaw, hasReport := readText(reportPath(dir))
	assignRaw, hasAssign := readText(assignmentPath(dir))

	switch {
	case hasAssign:
		p1 = strings.TrimSpace(assignRaw)
		if hasReport {
			// New format: report.md is part 2 only (or may be legacy combined; tolerate).
			if _, rp2 := splitReport(reportRaw); part2Re.MatchString(reportRaw) {
				p2 = rp2
			} else {
				p2 = reportRaw
			}
		}
		return p1, p2, true
	case hasReport:
		// Legacy combined format, or a report-only/assignment-only file.
		p1, p2 = splitReport(reportRaw)
		if part2Re.MatchString(reportRaw) {
			return p1, p2, true
		}
		// No PART 2 marker: could be assignment-only or report-only. Heuristic: treat as assignment.
		if strings.TrimSpace(p2) == "" {
			p2 = ""
		}
		return p1, p2, true
	default:
		return "", "", false
	}
}

func loadReportData(dir string) (map[string]string, bool) {
	_, p2, ok := loadParts(dir)
	if !ok {
		return nil, false
	}
	return parse(p2), true
}

func parse(p2 string) map[string]string {
	buf := map[string][]string{}
	cur := ""
	for _, ln := range strings.Split(p2, "\n") {
		t := strings.TrimRight(ln, " \r")
		hit := false
		for _, s := range secs {
			if t == s.h {
				cur, hit = s.k, true
			}
		}
		if hit {
			continue
		}
		if strings.HasPrefix(t, "## 6.") || strings.HasPrefix(t, "**End of Investigation") {
			cur = ""
			continue
		}
		if cur != "" {
			buf[cur] = append(buf[cur], ln)
		}
	}
	out := map[string]string{}
	for _, s := range secs {
		v := strings.TrimSpace(strings.Join(buf[s.k], "\n"))
		if s.k == "spl" {
			// Backward compatible: unwrap a single fenced block. If multiple fenced
			// blocks are present, preserve the full content.
			if strings.HasPrefix(v, "```") && strings.Count(v, "```") == 2 {
				lines := strings.Split(v, "\n")
				if len(lines) >= 2 {
					lines = lines[1:]
					if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
						lines = lines[:len(lines)-1]
					}
					v = strings.TrimSpace(strings.Join(lines, "\n"))
				}
			}
		}
		if v == s.ph {
			v = ""
		}
		out[s.k] = v
	}
	return out
}

func render(d map[string]string) string {
	var b strings.Builder
	b.WriteString("# PART 2: INVESTIGATION REPORT\n\n")
	for _, s := range secs {
		if s.k == "verdict" {
			b.WriteString("## 6. Verdict\n")
		}
		b.WriteString(s.h + "\n")
		v := strings.TrimSpace(d[s.k])
		if v == "" {
			v = s.ph
		}
		if s.k == "spl" {
			// Support one or more queries. If the user already included fenced blocks,
			// store as-is to avoid double-wrapping.
			if strings.HasPrefix(v, "```") {
				b.WriteString(v + "\n\n")
			} else {
				b.WriteString("```spl\n" + v + "\n```\n\n")
			}
		} else {
			b.WriteString(v + "\n\n")
		}
	}
	b.WriteString("**End of Investigation Report**\n")
	return b.String()
}

func dirOf(key string) (string, bool) {
	if !keyRe.MatchString(key) {
		return "", false
	}
	return filepath.Join(ticketsDir, filepath.FromSlash(key)), true
}

func hasRealContent(d map[string]string) bool {
	for _, s := range secs {
		if strings.TrimSpace(d[s.k]) != "" {
			return true
		}
	}
	return false
}

func referencedScreenshots(d map[string]string) map[string]bool {
	refs := map[string]bool{}
	for _, v := range d {
		for _, m := range shotRef.FindAllStringSubmatch(v, -1) {
			if len(m) > 1 && imgRe.MatchString(m[1]) {
				refs[m[1]] = true
			}
		}
	}
	return refs
}

func cleanupOrphanScreenshots(dir string, d map[string]string) {
	sd := filepath.Join(dir, "screenshots")
	entries, err := os.ReadDir(sd)
	if err != nil {
		return
	}
	refs := referencedScreenshots(d)
	now := time.Now()
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !imgRe.MatchString(name) || refs[name] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		// Grace window: avoid deleting a just-uploaded file before its reference is saved.
		if now.Sub(info.ModTime()) < 10*time.Second {
			continue
		}
		_ = os.Remove(filepath.Join(sd, name))
	}
}

func normalizeStatus(st status, dir string) status {
	switch st.Status {
	case "submitted", "reviewed":
		st.Status = "closed"
	case "draft", "closed":
		// already new model
	case "open", "":
		st.Status = "open"
		if d, ok := loadReportData(dir); ok && hasRealContent(d) {
			st.Status = "draft"
		}
	default:
		// unknown legacy value: treat as open and migrate by content
		st.Status = "open"
		if d, ok := loadReportData(dir); ok && hasRealContent(d) {
			st.Status = "draft"
		}
	}
	return st
}

func readStatus(dir string) status {
	st := status{Status: "open"}
	if b, err := os.ReadFile(filepath.Join(dir, ".status")); err == nil {
		json.Unmarshal(b, &st)
	}
	return normalizeStatus(st, dir)
}

func writeStatus(dir string, st status) error {
	b, _ := json.Marshal(st)
	return os.WriteFile(filepath.Join(dir, ".status"), b, 0o644)
}

func queryFile(m meta) string {
	q := filepath.Base(strings.TrimSpace(m.Query))
	if q == "." || q == "/" || !strings.HasSuffix(q, ".spl") || strings.ContainsAny(q, `\/`) {
		return "query.spl"
	}
	return q
}

func resolveTicketsDir() (string, error) {
	v := strings.TrimSpace(os.Getenv("TICKETS_DIR"))
	if v == "" {
		v = "tickets"
	}
	if strings.HasPrefix(v, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve TICKETS_DIR: %w", err)
		}
		v = filepath.Join(home, strings.TrimPrefix(v, "~"))
	}
	abs, err := filepath.Abs(v)
	if err != nil {
		return "", fmt.Errorf("resolve TICKETS_DIR: %w", err)
	}
	return filepath.Clean(abs), nil
}

func detectRepoRoot(dir string) (string, error) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return filepath.Clean(strings.TrimSpace(string(out))), nil
}

func detectCodeRepoRoot() string {
	// The code repo is the repo containing main.go; when run from the ticketing
	// folder this resolves to the splunk-docker-lab repo root.
	root, err := detectRepoRoot(".")
	if err != nil {
		return ""
	}
	return root
}

func isWithin(parent, child string) bool {
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	rel = filepath.Clean(rel)
	return rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..")
}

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
func js(w http.ResponseWriter, v any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) { js(w, map[string]string{"error": msg}, code) }

func load(key string) (dir, p1 string, d map[string]string, ok bool) {
	dir, ok = dirOf(key)
	if !ok {
		return
	}
	p1, p2, found := loadParts(dir)
	if !found {
		if strings.HasPrefix(key, "ctf/") {
			return dir, "", map[string]string{}, true
		}
		return dir, "", nil, false
	}
	return dir, p1, parse(p2), true
}

func api(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/ctf/") {
		handleCTF(w, r, ctfContent)
		return
	}
	key := r.URL.Query().Get("key")
	switch r.URL.Path {
	case "/api/tickets":
		out := []map[string]string{}
		seen := map[string]bool{}
		for _, pat := range []string{"level-0?/*/report.md", "level-0?/*/assignment.md"} {
			files, _ := filepath.Glob(filepath.Join(ticketsDir, filepath.FromSlash(pat)))
			sort.Strings(files)
			for _, f := range files {
				dir := filepath.Dir(f)
				key := filepath.ToSlash(strings.TrimPrefix(dir, ticketsDir+string(filepath.Separator)))
				if !keyRe.MatchString(key) || seen[key] {
					continue
				}
				seen[key] = true
				p1, _, ok := loadParts(dir)
				if !ok {
					continue
				}
				m := parseMeta(p1)
				st := readStatus(dir)
				updated := ""
				// Prefer report mtime, fall back to assignment.
				for _, name := range []string{"report.md", "assignment.md"} {
					if info, err := os.Stat(filepath.Join(dir, name)); err == nil {
						updated = info.ModTime().Format("2006-01-02 15:04")
						if name == "report.md" {
							break
						}
					}
				}
				out = append(out, map[string]string{"key": key, "id": m.ID, "title": m.Title, "level": m.Level, "category": m.Category, "status": st.Status, "submitted": st.Submitted, "updated": updated})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i]["key"] < out[j]["key"] })
		js(w, out, 200)
	case "/api/import":
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		// Import is Part 1 (assignment brief) only. Ignore any included Part 2.
		p1, _ := splitReport(string(b))
		m := parseMeta(p1)
		ld, ok := levelDir(m.Level)
		if m.ID == "" || m.Title == "" || !ok {
			fail(w, 400, "Import rejected: need Assignment/Incident ID, Title, and a valid Level (1 - SPL Fundamentals ... 5 - Production Simulations).")
			return
		}
		k := ld + "/" + slug(m.ID+" "+m.Title)
		dir, _ := dirOf(k)
		if _, err := os.Stat(filepath.Join(dir, "assignment.md")); err == nil {
			js(w, map[string]any{"key": k, "existed": true}, 200)
			return
		}
		if _, err := os.Stat(filepath.Join(dir, "report.md")); err == nil {
			js(w, map[string]any{"key": k, "existed": true}, 200)
			return
		}
		os.MkdirAll(filepath.Join(dir, "screenshots"), 0o755)
		if err := os.WriteFile(filepath.Join(dir, "assignment.md"), []byte(strings.TrimSpace(p1)+"\n"), 0o644); err != nil {
			fail(w, 500, "could not write assignment")
			return
		}
		// Always create a fresh Part 2 report template.
		if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(render(nil)), 0o644); err != nil {
			fail(w, 500, "could not write report")
			return
		}
		writeStatus(dir, status{Status: "open"})
		resp := map[string]any{"key": k, "existed": false}
		if warn := gitCommitTicket(dir, sanitizeCommitID(m.ID)+": imported"); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	case "/api/ticket":
		dir, p1, d, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		js(w, map[string]any{"key": key, "meta": parseMeta(p1), "part1": p1, "data": d, "status": readStatus(dir)}, 200)
	case "/api/save":
		if strings.HasPrefix(key, "ctf/") && ctfContent != nil {
			if d, _, ok := ctfDirOf(ctfContent, strings.TrimPrefix(key, "ctf/q")); ok {
				_ = ensureCTFDir(d)
			}
		}
		dir, p1, _, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		st := readStatus(dir)
		if st.Status == "closed" {
			fail(w, 409, "ticket is locked; reopen it to edit")
			return
		}
		var d map[string]string
		if json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&d) != nil {
			fail(w, 400, "bad json")
			return
		}
		// Save report only; assignment is immutable after import.
		isCTFKey := strings.HasPrefix(key, "ctf/")
		reportSaved := hasRealContent(d)
		if !isCTFKey || reportSaved {
			if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(render(d)), 0o644); err != nil {
				fail(w, 500, "could not save report")
				return
			}
		} else {
			if err := removeIfPresent(filepath.Join(dir, "report.md")); err != nil {
				fail(w, 500, "could not remove empty report")
				return
			}
		}
		// Opportunistically migrate legacy combined file to split files.
		if !isCTFKey {
			if _, err := os.Stat(filepath.Join(dir, "assignment.md")); err != nil {
				_ = os.WriteFile(filepath.Join(dir, "assignment.md"), []byte(strings.TrimSpace(p1)+"\n"), 0o644)
			}
		}
		if v := strings.TrimSpace(d["spl"]); v != "" {
			name := "query.spl"
			if !isCTFKey {
				name = queryFile(parseMeta(p1))
			}
			os.WriteFile(filepath.Join(dir, name), []byte(v+"\n"), 0o644)
		} else {
			// Keep CTF folders free of stale empty-query files.
			if isCTFKey {
				_ = removeIfPresent(filepath.Join(dir, "query.spl"))
			}
		}
		cleanupOrphanScreenshots(dir, d)
		startedDraft := false
		if st.Status == "open" && hasRealContent(d) {
			st.Status = "draft"
			writeStatus(dir, st)
			startedDraft = true
		}
		resp := map[string]any{"ok": true, "status": st.Status}
		commitMsg := ""
		if startedDraft {
			commitMsg = ticketCommitID(dir, key) + ": draft started"
		} else if isCTFKey {
			commitMsg = "CTF " + strings.TrimPrefix(key, "ctf/q") + ": save report"
		}
		if commitMsg != "" {
			if warn := gitCommitTicket(dir, commitMsg); warn != "" {
				resp["git_warning"] = warn
			}
		}
		js(w, resp, 200)
	case "/api/status":
		if strings.HasPrefix(key, "ctf/") {
			fail(w, 400, "CTF progress is managed through flag submission")
			return
		}
		dir, _, d, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		var in status
		json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in)
		st := readStatus(dir)
		action := ""
		switch in.Status {
		case "closed":
			if d["spl"] == "" || d["find"] == "" || !strings.Contains(d["evid"], "![") {
				fail(w, 400, "Submit needs SPL, Findings, and at least one screenshot.")
				return
			}
			if st.Status == "draft" {
				action = "closed"
			}
			st.Status, st.Submitted = "closed", time.Now().Format("2006-01-02")
		case "draft":
			if st.Status != "closed" {
				fail(w, 400, "ticket is not closed")
				return
			}
			st.Status, st.Submitted = "draft", ""
			action = "reopened"
		default:
			fail(w, 400, "bad status")
			return
		}
		writeStatus(dir, st)
		resp := map[string]any{"status": st.Status, "submitted": st.Submitted}
		if warn := gitCommitTicket(dir, ticketCommitID(dir, key)+": "+action); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	case "/api/screenshot":
		if strings.HasPrefix(key, "ctf/") && ctfContent != nil {
			if d, _, ok := ctfDirOf(ctfContent, strings.TrimPrefix(key, "ctf/q")); ok {
				_ = ensureCTFDir(d)
			}
		}
		dir, _, _, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		ext := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp"}[r.Header.Get("Content-Type")]
		data, _ := io.ReadAll(io.LimitReader(r.Body, 10<<20+1))
		if ext == "" || len(data) == 0 || len(data) > 10<<20 {
			fail(w, 400, "need a png/jpeg/gif/webp image up to 10 MB")
			return
		}
		sd := filepath.Join(dir, "screenshots")
		os.MkdirAll(sd, 0o755)
		// Dedupe: if identical bytes already exist, reuse the existing file.
		entries, _ := os.ReadDir(sd)
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() && imgRe.MatchString(e.Name()) {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, name := range names {
			existing, err := os.ReadFile(filepath.Join(sd, name))
			if err == nil && bytes.Equal(existing, data) {
				js(w, map[string]string{"name": name, "deduped": "true"}, 200)
				return
			}
		}
		n := 1
		for {
			if m, _ := filepath.Glob(filepath.Join(sd, fmt.Sprintf("%02d.*", n))); len(m) == 0 {
				break
			}
			n++
		}
		name := fmt.Sprintf("%02d.%s", n, ext)
		if err := os.WriteFile(filepath.Join(sd, name), data, 0o644); err != nil {
			fail(w, 500, "could not save screenshot")
			return
		}
		resp := map[string]any{"name": name}
		if strings.HasPrefix(key, "ctf/") {
			if warn := gitCommitTicket(dir, "CTF "+strings.TrimPrefix(key, "ctf/q")+": screenshot"); warn != "" {
				resp["git_warning"] = warn
			}
		}
		js(w, resp, 200)
	case "/api/screenshot-delete":
		dir, _, _, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		if readStatus(dir).Status == "closed" {
			fail(w, 409, "ticket is locked; reopen it to edit")
			return
		}
		var in struct {
			Name string `json:"name"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in) != nil || !imgRe.MatchString(in.Name) {
			fail(w, 400, "bad screenshot name")
			return
		}
		if err := os.Remove(filepath.Join(dir, "screenshots", in.Name)); err != nil && !os.IsNotExist(err) {
			fail(w, 500, "could not delete screenshot")
			return
		}
		resp := map[string]any{"ok": true}
		if strings.HasPrefix(key, "ctf/") {
			if warn := gitCommitTicket(dir, "CTF "+strings.TrimPrefix(key, "ctf/q")+": remove screenshot"); warn != "" {
				resp["git_warning"] = warn
			}
		}
		js(w, resp, 200)
	case "/api/report":
		_, p1, d, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		m := parseMeta(p1)
		kind := strings.TrimSpace(r.URL.Query().Get("kind"))
		part2 := strings.TrimSpace(render(d))
		base := slug(m.ID + " " + m.Title)
		if strings.HasPrefix(key, "ctf/") {
			base = "ctf-" + strings.TrimPrefix(key, "ctf/q")
		}
		var name, content string
		switch kind {
		case "report":
			name = base + "-report.md"
			content = part2 + "\n"
		default: // "ticket" (full assignment + report), default for backward compatibility
			name = base + ".md"
			content = part2 + "\n"
			if strings.TrimSpace(p1) != "" {
				content = strings.TrimSpace(p1) + "\n\n---\n\n" + part2 + "\n"
			}
		}
		js(w, map[string]string{"name": name, "content": content}, 200)
	case "/api/delete":
		if strings.HasPrefix(key, "ctf/") {
			fail(w, 400, "CTF progress cannot be deleted")
			return
		}
		dir, _, _, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		commitID := ticketCommitID(dir, key)
		if err := os.RemoveAll(dir); err != nil {
			fail(w, 500, "could not delete ticket")
			return
		}
		resp := map[string]any{"ok": true}
		if warn := gitCommitTicket(dir, commitID+": deleted"); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	default:
		http.NotFound(w, r)
	}
}

func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, _, _ := net.SplitHostPort(r.Host)
		if h != "localhost" && h != "127.0.0.1" {
			http.Error(w, "forbidden", 403)
			return
		}
		if r.Method == "POST" && r.Header.Get("X-Requested-With") != "ticketing" {
			http.Error(w, "forbidden", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Run starts the local ticketing server. Configuration comes from TICKETS_DIR,
// CTF_CONTENT_DIR, and PORT environment variables.
func Run() error {
	var err error
	ticketsDir, err = resolveTicketsDir()
	if err != nil {
		return err
	}
	info, err := os.Stat(ticketsDir)
	if err != nil {
		return fmt.Errorf("tickets dir %s not found (create it first): %w", ticketsDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("tickets path %s is not a directory", ticketsDir)
	}

	ticketsRepo, err = detectRepoRoot(ticketsDir)
	if err != nil {
		ticketsRepo = ""
		ticketsRepoErr = err.Error()
		log.Printf("WARNING: auto-commit disabled for tickets dir %s: no git repo found (%v)", ticketsDir, err)
	} else {
		log.Printf("Tickets dir: %s", ticketsDir)
		log.Printf("Tickets git repo: %s", ticketsRepo)
	}

	if dir, err := resolveCTFContentDir(); err != nil {
		log.Printf("WARNING: CTF mode disabled: %v", err)
	} else if bank, err := loadCTFBank(dir); err != nil {
		log.Printf("WARNING: CTF mode disabled: %v", err)
	} else {
		ctfContent = bank
		log.Printf("CTF content: %s (%d questions, max %d pts)", dir, len(bank.order), bank.maxScore)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/", api)
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.Split(strings.TrimPrefix(r.URL.Path, "/files/"), "/")
		if len(p) != 4 || p[2] != "screenshots" || !imgRe.MatchString(p[3]) {
			http.NotFound(w, r)
			return
		}
		dir, ok := dirOf(p[0] + "/" + p[1])
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "screenshots", p[3]))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(web.IndexHTML)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "127.0.0.1:" + port
	log.Printf("Ticketing running at http://%s (tickets: %s)", addr, ticketsDir)
	return http.ListenAndServe(addr, guard(mux))
}
