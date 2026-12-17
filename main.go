package main

import (
	"embed"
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
)

//go:embed index.html
var ui embed.FS

var (
	ticketsDir     string // absolute path to tickets root (may be a subfolder of a git repo)
	ticketsRepo    string // absolute path to git repo root containing ticketsDir; empty disables auto-commit
	ticketsRepoErr string
	gitMu          sync.Mutex
)

var levelNames = map[string]string{"1": "spl fundamentals", "2": "data analysis", "3": "intermediate spl", "4": "advanced spl", "5": "production simulations"}

type sec struct{ k, h, ph string }

var secs = []sec{
	{"obj", "## 1. Investigation Objective", "[Describe what you intend to investigate.]"},
	{"spl", "## 2. SPL Query", "# Paste your final SPL query here"},
	{"expl", "## 3. Query Explanation", "[Explain how the query works and why you used each command.]"},
	{"evid", "## 4. Screenshots / Evidence", "[Insert actual Splunk screenshots and results.]"},
	{"find", "## 5. Findings and Conclusion", "[Actual results, what they reveal, unusual activity, outcome.]"},
	{"fp", "### False Positives", "[Legitimate activity that could trigger the detection.]"},
	{"fn", "### False Negatives", "[Suspicious activity the detection might miss.]"},
	{"lim", "### Detection Limitations", "[Blind spots, missing fields, data limits, assumptions.]"},
	{"rec", "## 7. Recommendations", "[Actions based on findings.]"},
}

var (
	keyRe   = regexp.MustCompile(`^level-0[1-5]/[a-z0-9][a-z0-9-]*$`)
	part2Re = regexp.MustCompile(`(?m)^#\s*PART 2`)
	rowRe   = regexp.MustCompile("^\\|\\s*(.+?)\\s*\\|\\s*(.+?)\\s*\\|\\s*$")
	slugRe  = regexp.MustCompile(`[^a-z0-9]+`)
	imgRe   = regexp.MustCompile(`^[0-9]{2,}\.(png|jpg|gif|webp)$`)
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
		if s.k == "fp" {
			b.WriteString("## 6. False Positive / False Negative Assessment\n")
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

func normalizeStatus(st status, dir string) status {
	switch st.Status {
	case "submitted", "reviewed":
		st.Status = "closed"
	case "draft", "closed":
		// already new model
	case "open", "":
		st.Status = "open"
		raw, err := os.ReadFile(filepath.Join(dir, "report.md"))
		if err == nil {
			_, p2 := splitReport(string(raw))
			if hasRealContent(parse(p2)) {
				st.Status = "draft"
			}
		}
	default:
		// unknown legacy value: treat as open and migrate by content
		st.Status = "open"
		raw, err := os.ReadFile(filepath.Join(dir, "report.md"))
		if err == nil {
			_, p2 := splitReport(string(raw))
			if hasRealContent(parse(p2)) {
				st.Status = "draft"
			}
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

	add := exec.Command("git", "-C", ticketsRepo, "add", "-A", "--", rel)
	if out, err := add.CombinedOutput(); err != nil {
		return "git add failed: " + strings.TrimSpace(string(out)) + " (" + err.Error() + ")"
	}

	// Skip silently if there is nothing staged for this path.
	diff := exec.Command("git", "-C", ticketsRepo, "diff", "--cached", "--quiet", "--", rel)
	if err := diff.Run(); err == nil {
		// exit 0 => no staged changes
		return ""
	} else {
		// exit 1 means there are staged changes; other errors are real failures.
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			return "git diff --cached failed: " + err.Error()
		}
	}

	commit := exec.Command("git", "-C", ticketsRepo, "commit", "-m", message, "--", rel)
	if out, err := commit.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "git commit failed: " + msg
	}
	return gitPushAfterCommitLocked()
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
	// Prefer the ID from report metadata; fall back to key.
	raw, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err == nil {
		p1, _ := splitReport(string(raw))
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
	raw, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil {
		return dir, "", nil, false
	}
	var p2 string
	p1, p2 = splitReport(string(raw))
	return dir, p1, parse(p2), true
}

func api(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	switch r.URL.Path {
	case "/api/tickets":
		out := []map[string]string{}
		files, _ := filepath.Glob(filepath.Join(ticketsDir, "level-0?", "*", "report.md"))
		sort.Strings(files)
		for _, f := range files {
			dir := filepath.Dir(f)
			raw, _ := os.ReadFile(f)
			p1, _ := splitReport(string(raw))
			m := parseMeta(p1)
			st := readStatus(dir)
			updated := ""
			if info, err := os.Stat(f); err == nil {
				updated = info.ModTime().Format("2006-01-02 15:04")
			}
			out = append(out, map[string]string{"key": filepath.ToSlash(strings.TrimPrefix(dir, ticketsDir+string(filepath.Separator))), "id": m.ID, "title": m.Title, "level": m.Level, "category": m.Category, "status": st.Status, "submitted": st.Submitted, "updated": updated})
		}
		js(w, out, 200)
	case "/api/import":
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		p1, _ := splitReport(string(b))
		m := parseMeta(p1)
		ld, ok := levelDir(m.Level)
		if m.ID == "" || m.Title == "" || !ok {
			fail(w, 400, "Import rejected: need Assignment/Incident ID, Title, and a valid Level (1 - SPL Fundamentals ... 5 - Production Simulations).")
			return
		}
		k := ld + "/" + slug(m.ID+" "+m.Title)
		dir, _ := dirOf(k)
		if _, err := os.Stat(filepath.Join(dir, "report.md")); err == nil {
			js(w, map[string]any{"key": k, "existed": true}, 200)
			return
		}
		os.MkdirAll(filepath.Join(dir, "screenshots"), 0o755)
		os.WriteFile(filepath.Join(dir, "report.md"), []byte(p1+"\n\n---\n\n"+render(nil)), 0o644)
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
		os.WriteFile(filepath.Join(dir, "report.md"), []byte(p1+"\n\n---\n\n"+render(d)), 0o644)
		if v := strings.TrimSpace(d["spl"]); v != "" {
			os.WriteFile(filepath.Join(dir, queryFile(parseMeta(p1))), []byte(v+"\n"), 0o644)
		}
		startedDraft := false
		if st.Status == "open" && hasRealContent(d) {
			st.Status = "draft"
			writeStatus(dir, st)
			startedDraft = true
		}
		resp := map[string]any{"ok": true, "status": st.Status}
		if startedDraft {
			if warn := gitCommitTicket(dir, ticketCommitID(dir, key)+": draft started"); warn != "" {
				resp["git_warning"] = warn
			}
		}
		js(w, resp, 200)
	case "/api/status":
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
		n := 1
		for {
			if m, _ := filepath.Glob(filepath.Join(sd, fmt.Sprintf("%02d.*", n))); len(m) == 0 {
				break
			}
			n++
		}
		name := fmt.Sprintf("%02d.%s", n, ext)
		os.WriteFile(filepath.Join(sd, name), data, 0o644)
		js(w, map[string]string{"name": name}, 200)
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
		js(w, map[string]bool{"ok": true}, 200)
	case "/api/report":
		dir, p1, _, ok := load(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		raw, err := os.ReadFile(filepath.Join(dir, "report.md"))
		if err != nil {
			fail(w, 404, "report not found")
			return
		}
		m := parseMeta(p1)
		js(w, map[string]string{"name": slug(m.ID+" "+m.Title) + ".md", "content": string(raw)}, 200)
	case "/api/delete":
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

func main() {
	var err error
	ticketsDir, err = resolveTicketsDir()
	if err != nil {
		log.Fatal(err)
	}
	info, err := os.Stat(ticketsDir)
	if err != nil {
		log.Fatalf("tickets dir %s not found (create it first): %v", ticketsDir, err)
	}
	if !info.IsDir() {
		log.Fatalf("tickets path %s is not a directory", ticketsDir)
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
		b, _ := ui.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "127.0.0.1:" + port
	log.Printf("Ticketing running at http://%s (tickets: %s)", addr, ticketsDir)
	log.Fatal(http.ListenAndServe(addr, guard(mux)))
}
