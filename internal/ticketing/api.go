package ticketing

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func js(w http.ResponseWriter, v any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) { js(w, map[string]string{"error": msg}, code) }

func api(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/ctf/") {
		handleCTF(w, r, ctfContent)
		return
	}
	key := r.URL.Query().Get("key")
	switch r.URL.Path {
	case "/api/writeups":
		js(w, map[string]any{"docs": loadWriteupDocs()}, 200)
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
		label := m.Title
		if strings.TrimSpace(label) == "" {
			label = m.ID
		}
		if warn := gitCommitTicket(dir, sanitizeCommitID(label)+": imported"); warn != "" {
			resp["git_warning"] = warn
		}
		js(w, resp, 200)
	case "/api/ticket":
		if strings.HasPrefix(key, "ctf/") && !ctfKeyValid(key) {
			fail(w, 404, "question not found")
			return
		}
		dir, p1, blocks, ok := loadFull(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		js(w, map[string]any{"key": key, "meta": parseMeta(p1), "part1": p1, "blocks": blocks, "data": blocksToLegacyMap(blocks), "status": readStatus(dir)}, 200)
	case "/api/save":
		if strings.HasPrefix(key, "ctf/") {
			if !ctfKeyValid(key) {
				fail(w, 404, "question not found")
				return
			}
			if d, _, ok := ctfDirOf(ctfContent, strings.TrimPrefix(key, "ctf/q")); ok {
				_ = ensureCTFDir(d)
			}
		}
		dir, p1, oldBlocks, ok := loadFull(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		st := readStatus(dir)
		if st.Status == "closed" {
			fail(w, 409, "ticket is locked; reopen it to edit")
			return
		}
		var payload struct {
			Blocks []reportBlock     `json:"blocks"`
			Data   map[string]string `json:"data"`
		}
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if len(bytes.TrimSpace(raw)) == 0 {
			fail(w, 400, "bad json")
			return
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			// backward compat: old payload was the data map itself
			var legacy map[string]string
			if err2 := json.Unmarshal(raw, &legacy); err2 != nil {
				fail(w, 400, "bad json")
				return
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
		dir, _, blocks, ok := loadFull(key)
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
			if !hasRealReportContent(blocks) || !submitScreenshotOK(dir, blocks) {
				fail(w, 400, "Submit needs report content and at least one screenshot.")
				return
			}
			if st.Status == "closed" {
				fail(w, 400, "ticket is already closed")
				return
			}
			st.Status, st.Submitted = "closed", time.Now().Format("2006-01-02")
			action = "closed"
		case "open":
			if st.Status != "closed" {
				fail(w, 400, "ticket is not closed")
				return
			}
			st.Status, st.Submitted = "open", ""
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
		if strings.HasPrefix(key, "ctf/") {
			if !ctfKeyValid(key) {
				fail(w, 404, "question not found")
				return
			}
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
		_, p1, blocks, ok := loadFull(key)
		if !ok {
			fail(w, 404, "ticket not found")
			return
		}
		m := parseMeta(p1)
		kind := strings.TrimSpace(r.URL.Query().Get("kind"))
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
