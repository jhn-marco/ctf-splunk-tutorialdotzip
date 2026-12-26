package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	keyRe   = regexp.MustCompile(`^(level-0[1-5]/[a-z0-9][a-z0-9-]*|ctf/q[0-9]+)$`)
	part2Re = regexp.MustCompile(`(?m)^#\s*PART 2`)
	rowRe   = regexp.MustCompile("^\\|\\s*(.+?)\\s*\\|\\s*(.+?)\\s*\\|\\s*$")
	slugRe  = regexp.MustCompile(`[^a-z0-9]+`)
	imgRe   = regexp.MustCompile(`^[0-9]{2,}\.(png|jpg|gif|webp)$`)
	shotRef = regexp.MustCompile(`!\[[^\]]*\]\(screenshots/([0-9]{2,}\.(?:png|jpg|gif|webp))\)`)
)

var levelNames = map[string]string{"1": "spl fundamentals", "2": "data analysis", "3": "intermediate spl", "4": "advanced spl", "5": "production simulations"}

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

func (a *App) dirOf(key string) (string, bool) {
	if !keyRe.MatchString(key) {
		return "", false
	}
	return filepath.Join(a.cfg.TicketsDir, filepath.FromSlash(key)), true
}

// TicketDir returns the folder for a validated ticket key.
func (a *App) TicketDir(key string) (string, bool) { return a.dirOf(key) }

// ScreenshotFile returns the path for a validated ticket screenshot name.
func (a *App) ScreenshotFile(key, name string) (string, bool) {
	if !imgRe.MatchString(name) {
		return "", false
	}
	dir, ok := a.dirOf(key)
	if !ok {
		return "", false
	}
	return filepath.Join(dir, "screenshots", name), true
}

func normalizeStatus(st status) status {
	switch st.Status {
	case "closed", "submitted", "reviewed":
		st.Status = "closed"
	default:
		st.Status = "open"
	}
	return st
}

func readStatus(dir string) status {
	st := status{Status: "open"}
	if b, err := os.ReadFile(filepath.Join(dir, ".status")); err == nil {
		json.Unmarshal(b, &st)
	}
	return normalizeStatus(st)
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

func (a *App) load(key string) (dir, p1 string, d map[string]string, ok bool) {
	dir, ok = a.dirOf(key)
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

func (a *App) loadFull(key string) (dir, p1 string, blocks []reportBlock, ok bool) {
	dir, ok = a.dirOf(key)
	if !ok {
		return
	}
	p1, p2, found := loadParts(dir)
	if !found {
		if strings.HasPrefix(key, "ctf/") {
			return dir, "", []reportBlock{}, true
		}
		return dir, "", nil, false
	}
	return dir, p1, parseReportBlocks(p2), true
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

type ticketLocation struct {
	Key string
	Dir string
}

// assignmentLocations lists assignment ticket folders in deterministic order.
func (a *App) assignmentLocations() []ticketLocation {
	levels, err := os.ReadDir(a.cfg.TicketsDir)
	if err != nil {
		return nil
	}
	var out []ticketLocation
	for _, level := range levels {
		if !level.IsDir() || !strings.HasPrefix(level.Name(), "level-") {
			continue
		}
		base := filepath.Join(a.cfg.TicketsDir, level.Name())
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			key := level.Name() + "/" + entry.Name()
			if !keyRe.MatchString(key) {
				continue
			}
			out = append(out, ticketLocation{Key: key, Dir: filepath.Join(base, entry.Name())})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// ticketSplFiles returns the ticket's .spl files in deterministic order.
func ticketSplFiles(dir string) []string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.spl"))
	sort.Strings(files)
	return files
}

// ticketScreenshots returns the ticket's screenshot filenames in deterministic order.
func ticketScreenshots(dir string) []string {
	files, _ := filepath.Glob(filepath.Join(dir, "screenshots", "*"))
	sort.Strings(files)
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = filepath.Base(f)
	}
	return names
}

func ticketHasReport(dir string) bool {
	_, err := os.Stat(reportPath(dir))
	return err == nil
}

// ListTickets returns the assignment ticket summaries for the sidebar.
func (a *App) ListTickets() []map[string]string {
	out := []map[string]string{}
	for _, loc := range a.assignmentLocations() {
		p1, _, ok := loadParts(loc.Dir)
		if !ok {
			continue
		}
		m := parseMeta(p1)
		st := readStatus(loc.Dir)
		updated := ""
		// Prefer report mtime, fall back to assignment.
		for _, name := range []string{"report.md", "assignment.md"} {
			if info, err := os.Stat(filepath.Join(loc.Dir, name)); err == nil {
				updated = info.ModTime().Format("2006-01-02 15:04")
				if name == "report.md" {
					break
				}
			}
		}
		out = append(out, map[string]string{"key": loc.Key, "id": m.ID, "title": m.Title, "level": m.Level, "category": m.Category, "status": st.Status, "submitted": st.Submitted, "updated": updated})
	}
	return out
}

// ImportTicket imports a Part 1 assignment brief and creates a fresh report template.
func (a *App) ImportTicket(raw string) (map[string]any, error) {
	// Import is Part 1 (assignment brief) only. Ignore any included Part 2.
	p1, _ := splitReport(raw)
	m := parseMeta(p1)
	ld, ok := levelDir(m.Level)
	if m.ID == "" || m.Title == "" || !ok {
		return nil, httpErr(400, "Import rejected: need Assignment/Incident ID, Title, and a valid Level (1 - SPL Fundamentals ... 5 - Production Simulations).")
	}
	k := ld + "/" + slug(m.ID+" "+m.Title)
	dir, _ := a.dirOf(k)
	if _, err := os.Stat(filepath.Join(dir, "assignment.md")); err == nil {
		return map[string]any{"key": k, "existed": true}, nil
	}
	if _, err := os.Stat(filepath.Join(dir, "report.md")); err == nil {
		return map[string]any{"key": k, "existed": true}, nil
	}
	os.MkdirAll(filepath.Join(dir, "screenshots"), 0o755)
	if err := os.WriteFile(filepath.Join(dir, "assignment.md"), []byte(strings.TrimSpace(p1)+"\n"), 0o644); err != nil {
		return nil, httpErr(500, "could not write assignment")
	}
	// Always create a fresh Part 2 report template.
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(render(nil)), 0o644); err != nil {
		return nil, httpErr(500, "could not write report")
	}
	writeStatus(dir, status{Status: "open"})
	resp := map[string]any{"key": k, "existed": false}
	label := m.Title
	if strings.TrimSpace(label) == "" {
		label = m.ID
	}
	if warn := a.gitCommitTicket(dir, sanitizeCommitID(label)+": imported"); warn != "" {
		resp["git_warning"] = warn
	}
	return resp, nil
}

// GetTicket returns the full ticket view (metadata, assignment, report blocks, status).
func (a *App) GetTicket(key string) (map[string]any, error) {
	if strings.HasPrefix(key, "ctf/") && !a.ctfKeyValid(key) {
		return nil, httpErr(404, "question not found")
	}
	dir, p1, blocks, ok := a.loadFull(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	return map[string]any{"key": key, "meta": parseMeta(p1), "part1": p1, "blocks": blocks, "data": blocksToLegacyMap(blocks), "status": readStatus(dir)}, nil
}

// SaveTicket saves report blocks for a ticket.
func (a *App) SaveTicket(key string, raw []byte) (map[string]any, error) {
	if strings.HasPrefix(key, "ctf/") {
		if !a.ctfKeyValid(key) {
			return nil, httpErr(404, "question not found")
		}
		if d, _, ok := a.ctfDirOf(strings.TrimPrefix(key, "ctf/q")); ok {
			_ = ensureCTFDir(d)
		}
	}
	dir, p1, oldBlocks, ok := a.loadFull(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	st := readStatus(dir)
	if st.Status == "closed" {
		return nil, httpErr(409, "ticket is locked; reopen it to edit")
	}
	var payload struct {
		Blocks []reportBlock     `json:"blocks"`
		Data   map[string]string `json:"data"`
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, httpErr(400, "bad json")
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		// backward compat: old payload was the data map itself
		var legacy map[string]string
		if err2 := json.Unmarshal(raw, &legacy); err2 != nil {
			return nil, httpErr(400, "bad json")
		}
		payload.Data = legacy
	}
	// Backward compat: flat legacy map decodes into empty struct (unknown keys ignored).
	if len(payload.Blocks) == 0 && len(payload.Data) == 0 {
		var legacy map[string]string
		if err := json.Unmarshal(raw, &legacy); err == nil {
			// Distinguish {} (clear) from legacy content.
			if len(legacy) > 0 {
				payload.Data = legacy
			}
		}
	}
	blocks := payload.Blocks
	if len(blocks) == 0 && len(payload.Data) > 0 {
		blocks = legacyPayloadToBlocks(payload.Data)
	}
	// normalize and keep non-empty/custom structure
	norm := make([]reportBlock, 0, len(blocks))
	for _, b := range blocks {
		b = normalizeBlock(b)
		if b.Content == "" {
			// keep explicitly named custom section? no, drop empty to stay clean
			continue
		}
		norm = append(norm, b)
	}
	blocks = norm
	// Save report only; assignment is immutable after import.
	isCTFKey := strings.HasPrefix(key, "ctf/")
	reportSaved := hasRealReportContent(blocks)
	if !isCTFKey || reportSaved {
		content := renderReportBlocks(blocks)
		if !reportSaved {
			// for non-CTF keep a minimal file (empty report) rather than deleting
			content = renderReportBlocks([]reportBlock{})
		}
		if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(content), 0o644); err != nil {
			return nil, httpErr(500, "could not save report")
		}
	} else {
		if err := removeIfPresent(filepath.Join(dir, "report.md")); err != nil {
			return nil, httpErr(500, "could not remove empty report")
		}
	}
	// Opportunistically migrate legacy combined file to split files.
	if !isCTFKey {
		if _, err := os.Stat(filepath.Join(dir, "assignment.md")); err != nil {
			_ = os.WriteFile(filepath.Join(dir, "assignment.md"), []byte(strings.TrimSpace(p1)+"\n"), 0o644)
		}
	}
	legacy := blocksToLegacyMap(blocks)
	if v := strings.TrimSpace(legacy["spl"]); v != "" {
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
	cleanupOrphanScreenshotsBlocks(dir, blocks)
	firstReport := st.Status == "open" && reportSaved && !hasRealReportContent(oldBlocks)
	resp := map[string]any{"ok": true, "status": st.Status}
	commitMsg := ""
	if isCTFKey {
		commitMsg = "CTF " + strings.TrimPrefix(key, "ctf/q") + ": save report"
	} else if firstReport {
		commitMsg = ticketCommitID(dir, key) + ": report started"
	}
	if commitMsg != "" {
		if warn := a.gitCommitTicket(dir, commitMsg); warn != "" {
			resp["git_warning"] = warn
		}
	}
	return resp, nil
}

// SetStatus closes or reopens an assignment ticket.
func (a *App) SetStatus(key, statusValue string) (map[string]any, error) {
	if strings.HasPrefix(key, "ctf/") {
		return nil, httpErr(400, "CTF progress is managed through flag submission")
	}
	dir, _, blocks, ok := a.loadFull(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	st := readStatus(dir)
	action := ""
	switch statusValue {
	case "closed":
		if !hasRealReportContent(blocks) || !submitScreenshotOK(dir, blocks) {
			return nil, httpErr(400, "Submit needs report content and at least one screenshot.")
		}
		if st.Status == "closed" {
			return nil, httpErr(400, "ticket is already closed")
		}
		st.Status, st.Submitted = "closed", time.Now().Format("2006-01-02")
		action = "closed"
	case "open":
		if st.Status != "closed" {
			return nil, httpErr(400, "ticket is not closed")
		}
		st.Status, st.Submitted = "open", ""
		action = "reopened"
	default:
		return nil, httpErr(400, "bad status")
	}
	writeStatus(dir, st)
	resp := map[string]any{"status": st.Status, "submitted": st.Submitted}
	if warn := a.gitCommitTicket(dir, ticketCommitID(dir, key)+": "+action); warn != "" {
		resp["git_warning"] = warn
	}
	return resp, nil
}

// SaveScreenshot stores a screenshot for a ticket, deduplicating identical bytes.
func (a *App) SaveScreenshot(key, contentType string, data []byte) (map[string]any, error) {
	if strings.HasPrefix(key, "ctf/") {
		if !a.ctfKeyValid(key) {
			return nil, httpErr(404, "question not found")
		}
		if d, _, ok := a.ctfDirOf(strings.TrimPrefix(key, "ctf/q")); ok {
			_ = ensureCTFDir(d)
		}
	}
	dir, _, _, ok := a.load(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	ext := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp"}[contentType]
	if ext == "" || len(data) == 0 || len(data) > 10<<20 {
		return nil, httpErr(400, "need a png/jpeg/gif/webp image up to 10 MB")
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
			return map[string]any{"name": name, "deduped": "true"}, nil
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
		return nil, httpErr(500, "could not save screenshot")
	}
	resp := map[string]any{"name": name}
	if strings.HasPrefix(key, "ctf/") {
		if warn := a.gitCommitTicket(dir, "CTF "+strings.TrimPrefix(key, "ctf/q")+": screenshot"); warn != "" {
			resp["git_warning"] = warn
		}
	}
	return resp, nil
}

// DeleteScreenshot removes a screenshot from an open ticket.
func (a *App) DeleteScreenshot(key, name string) (map[string]any, error) {
	dir, _, _, ok := a.load(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	if readStatus(dir).Status == "closed" {
		return nil, httpErr(409, "ticket is locked; reopen it to edit")
	}
	if !imgRe.MatchString(name) {
		return nil, httpErr(400, "bad screenshot name")
	}
	if err := os.Remove(filepath.Join(dir, "screenshots", name)); err != nil && !os.IsNotExist(err) {
		return nil, httpErr(500, "could not delete screenshot")
	}
	resp := map[string]any{"ok": true}
	if strings.HasPrefix(key, "ctf/") {
		if warn := a.gitCommitTicket(dir, "CTF "+strings.TrimPrefix(key, "ctf/q")+": remove screenshot"); warn != "" {
			resp["git_warning"] = warn
		}
	}
	return resp, nil
}

// ExportTicket renders a downloadable report or full ticket markdown.
func (a *App) ExportTicket(key, kind string) (map[string]any, error) {
	_, p1, blocks, ok := a.loadFull(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	m := parseMeta(p1)
	kind = strings.TrimSpace(kind)
	part2 := strings.TrimSpace(renderReportBlocks(blocks))
	if !hasRealReportContent(blocks) {
		part2 = strings.TrimSpace(renderReportBlocks([]reportBlock{}))
	}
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
	return map[string]any{"name": name, "content": content}, nil
}

// DeleteTicket removes an assignment ticket folder.
func (a *App) DeleteTicket(key string) (map[string]any, error) {
	if strings.HasPrefix(key, "ctf/") {
		return nil, httpErr(400, "CTF progress cannot be deleted")
	}
	dir, _, _, ok := a.load(key)
	if !ok {
		return nil, httpErr(404, "ticket not found")
	}
	commitID := ticketCommitID(dir, key)
	if err := os.RemoveAll(dir); err != nil {
		return nil, httpErr(500, "could not delete ticket")
	}
	resp := map[string]any{"ok": true}
	if warn := a.gitCommitTicket(dir, commitID+": deleted"); warn != "" {
		resp["git_warning"] = warn
	}
	return resp, nil
}
