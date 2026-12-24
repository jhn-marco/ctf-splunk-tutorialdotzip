package ticketing

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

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

func dirOf(key string) (string, bool) {
	if !keyRe.MatchString(key) {
		return "", false
	}
	return filepath.Join(ticketsDir, filepath.FromSlash(key)), true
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

func loadFull(key string) (dir, p1 string, blocks []reportBlock, ok bool) {
	dir, ok = dirOf(key)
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
