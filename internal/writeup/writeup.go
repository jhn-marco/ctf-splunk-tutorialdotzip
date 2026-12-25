// Package writeup regenerates docs/WRITEUP.md (assignments) and
// docs/CTF_WRITEUP.md (CTF) from the current ticket state. It intentionally
// accepts only public question metadata: answers and hint text never enter
// this package.
package writeup

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	markerStart    = "<!-- BEGIN AUTO-GENERATED CONTENT — edit docs/templates/writeup-intro.md or docs/templates/writeup-outro.md instead -->"
	markerEnd      = "<!-- END AUTO-GENERATED CONTENT -->"
	ctfMarkerStart = "<!-- BEGIN AUTO-GENERATED CTF CONTENT — edit docs/templates/ctf-writeup-intro.md or docs/templates/ctf-writeup-outro.md instead -->"
	ctfMarkerEnd   = "<!-- END AUTO-GENERATED CTF CONTENT -->"
)

// QuestionMeta is the only CTF bank data passed to the generator.
// Answer strings and hint text are deliberately excluded.
type QuestionMeta struct {
	Number      string
	Text        string
	BasePoints  int
	BonusPoints int
}

type Config struct {
	TicketsDir string
	RepoRoot   string
	Questions  []QuestionMeta

	// Relative link prefixes for generated evidence links. Empty values default
	// to "../tickets" (docs/ output). Portfolio sync uses "assignments" and "ctf".
	AssignmentLinkPrefix string
	CTFLinkPrefix        string

	// TemplatesDir overrides docs/templates under RepoRoot (used by portfolio sync).
	TemplatesDir string
}

func (cfg Config) templatesDir() string {
	if cfg.TemplatesDir != "" {
		return cfg.TemplatesDir
	}
	return filepath.Join(cfg.RepoRoot, "docs", "templates")
}

func (cfg Config) assignmentLink(base string) string {
	return link(cfg.AssignmentLinkPrefix, base)
}

func (cfg Config) ctfLink(base string) string {
	return link(cfg.CTFLinkPrefix, base)
}

func link(prefix, base string) string {
	if prefix == "" {
		prefix = "../tickets"
	}
	return path.Join(prefix, filepath.ToSlash(base))
}

type assignment struct {
	ID, Title, Level, Category, QueryFile string
	Key, Dir                              string
	Status, Submitted                     string
	SplFiles                              []string
	Screenshots                           []string
	ReportExists                          bool
}

var deepDiveNotes = map[string]string{
	"A01": "Establishes a data inventory before any hunt: groups events by index, sourcetype, source, and host with counts and time coverage (`stats`, `convert ctime`).",
	"A05": "Isolates failed purchase attempts with wildcard status and URI-query filters, then projects a clean evidence table (`table`).",
	"A09": "Derives response sizes in KB and classifies large responses with `eval`/`if`, then summarizes the breakdown with `stats count BY`.",
	"A12": "Extracts username and source IP from raw SSH text with `rex`, validates extraction completeness with `isnull`, and ranks the top offending IPs.",
}

type statusFile struct {
	Status    string `json:"status"`
	Submitted string `json:"submitted,omitempty"`
}

type ctfProgress struct {
	HintsUsed int    `json:"hintsUsed"`
	SolvedAt  string `json:"solvedAt,omitempty"`
	Bonus     int    `json:"bonus,omitempty"`
	Points    int    `json:"points,omitempty"`
}

// Render produces both complete write-up documents (assignment, CTF) without
// writing any files. Callers can use custom link prefixes for a public mirror.
func Render(cfg Config) (assignments, ctf string, err error) {
	templatesDir := cfg.templatesDir()
	assignBody, err := renderAssignments(cfg)
	if err != nil {
		return "", "", err
	}
	assignments, err = renderTarget(templatesDir, "writeup-intro.md", "writeup-outro.md",
		"# Splunk Investigation Workspace\n\n", markerStart, markerEnd, assignBody)
	if err != nil {
		return "", "", err
	}
	ctf, err = renderTarget(templatesDir, "ctf-writeup-intro.md", "ctf-writeup-outro.md",
		"# BOTSv3 Capture the Flag Write-up\n\n", ctfMarkerStart, ctfMarkerEnd, renderCTF(cfg))
	if err != nil {
		return "", "", err
	}
	return assignments, ctf, nil
}

// RefreshAll regenerates both the assignment write-up and the CTF write-up,
// returning the paths (relative to the repo root) whose contents changed.
func RefreshAll(cfg Config) ([]string, error) {
	if cfg.RepoRoot == "" {
		return nil, fmt.Errorf("repo root is empty")
	}
	docsDir := filepath.Join(cfg.RepoRoot, "docs")
	templatesDir := cfg.templatesDir()
	assignBody, err := renderAssignments(cfg)
	if err != nil {
		return nil, err
	}
	var changed []string
	if ok, err := writeTarget(docsDir, templatesDir, "WRITEUP.md", "writeup-intro.md", "writeup-outro.md",
		"# Splunk Investigation Workspace\n\n", markerStart, markerEnd, assignBody); err != nil {
		return nil, err
	} else if ok {
		changed = append(changed, "docs/WRITEUP.md")
	}
	if ok, err := writeTarget(docsDir, templatesDir, "CTF_WRITEUP.md", "ctf-writeup-intro.md", "ctf-writeup-outro.md",
		"# BOTSv3 Capture the Flag Write-up\n\n", ctfMarkerStart, ctfMarkerEnd, renderCTF(cfg)); err != nil {
		return nil, err
	} else if ok {
		changed = append(changed, "docs/CTF_WRITEUP.md")
	}
	return changed, nil
}

// Refresh rebuilds only docs/WRITEUP.md (assignments).
func Refresh(cfg Config) (bool, error) {
	changed, err := RefreshAll(cfg)
	if err != nil {
		return false, err
	}
	for _, p := range changed {
		if p == "docs/WRITEUP.md" {
			return true, nil
		}
	}
	return false, nil
}

func renderTarget(templatesDir, introFile, outroFile, defaultIntro, start, end, body string) (string, error) {
	intro, err := readOptional(filepath.Join(templatesDir, introFile))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	outro, err := readOptional(filepath.Join(templatesDir, outroFile))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if strings.TrimSpace(intro) == "" {
		intro = defaultIntro
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(intro, "\n") + "\n\n")
	b.WriteString(start + "\n\n")
	b.WriteString(strings.TrimSpace(body) + "\n\n")
	b.WriteString(end + "\n")
	if s := strings.TrimSpace(outro); s != "" {
		b.WriteString("\n" + s + "\n")
	}
	return b.String(), nil
}

func writeTarget(docsDir, templatesDir, file, introFile, outroFile, defaultIntro, start, end, body string) (bool, error) {
	out, err := renderTarget(templatesDir, introFile, outroFile, defaultIntro, start, end, body)
	if err != nil {
		return false, err
	}
	target := filepath.Join(docsDir, file)
	if old, err := os.ReadFile(target); err == nil && string(old) == out {
		return false, nil
	}
	if err := os.WriteFile(target, []byte(out), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func readOptional(path string) (string, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", os.ErrNotExist
	}
	return string(b), err
}

func renderAssignments(cfg Config) (string, error) {
	assignments, err := collectAssignments(cfg.TicketsDir)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("## Assignment progress\n\n")
	published := make([]assignment, 0, len(assignments))
	for _, a := range assignments {
		if a.Status == "closed" {
			published = append(published, a)
		}
	}
	fmt.Fprintf(&b, "%d of %d assignments closed with a saved report and evidence.\n\n", len(published), len(assignments))
	b.WriteString("| ID | Assignment | Level | Status | Submitted | Query | Report |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, a := range published {
		title := a.Title
		if title == "" {
			title = strings.ReplaceAll(strings.ReplaceAll(filepath.Base(a.Dir), "-", " "), "_", " ")
		}
		q := "—"
		if len(a.SplFiles) > 0 {
			q = fmt.Sprintf("[SPL](%s)", cfg.assignmentLink(a.Key+"/"+filepath.Base(a.SplFiles[0])))
		}
		r := "—"
		if a.ReportExists {
			r = fmt.Sprintf("[Report](%s)", cfg.assignmentLink(a.Key+"/report.md"))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n",
			a.ID, escapeCell(title), escapeCell(a.Level), a.Status, a.Submitted, q, r)
	}
	b.WriteString("\n## Investigation deep dives\n\n")
	for _, a := range published {
		writeAssignmentDeepDive(&b, a, cfg.AssignmentLinkPrefix)
	}
	return b.String(), nil
}

func writeAssignmentDeepDive(b *strings.Builder, a assignment, linkPrefix string) {
	title := a.Title
	if title == "" {
		title = a.ID
	}
	fmt.Fprintf(b, "### %s — %s\n\n", a.ID, title)
	statusLine := "**Status:** " + a.Status
	if a.Submitted != "" {
		statusLine += " · submitted " + a.Submitted
	}
	if a.ReportExists {
		statusLine += fmt.Sprintf(" · [Report](%s)", link(linkPrefix, a.Key+"/report.md"))
	}
	b.WriteString(statusLine + "\n\n")
	b.WriteString(deepDiveNote(a) + "\n\n")

	query := splBody(a.SplFiles)
	if query == "" {
		query = "# Query not saved for this ticket"
	}
	fence := codeFence(query)
	b.WriteString("**SPL query**\n\n" + fence + "spl\n" + query + "\n" + fence + "\n\n")

	_, p2 := readTicketParts(a.Dir)
	sections := parseReportSections(p2)
	writeReportSubsection(b, "Query explanation", queryExplanationText(sections))
	b.WriteString(renderEvidence(a, linkPrefix))
	writeReportSubsection(b, "Findings", sectionText(sections, "findings and conclusion", "findings"))
	writeReportSubsection(b, "Verdict", sectionText(sections, "verdict"))
	writeReportSubsection(b, "Explanation", sectionText(sections, "explanation"))
	writeReportSubsection(b, "Detection limitations", sectionText(sections, "detection limitations"))
	writeReportSubsection(b, "Recommendations", sectionText(sections, "recommendations"))
}

func queryExplanationText(sections []reportSection) string {
	var texts []string
	for _, sec := range sections {
		if sec.heading != "query explanation" {
			continue
		}
		if t := cleanReportText(strings.Join(sec.lines, "\n")); t != "" {
			texts = append(texts, t)
		}
	}
	switch len(texts) {
	case 0:
		return ""
	case 1:
		return texts[0]
	}
	var b strings.Builder
	for i, t := range texts {
		if i > 0 {
			b.WriteString("\n\n")
		}
		fmt.Fprintf(&b, "**Query %d**\n\n%s", i+1, t)
	}
	return b.String()
}

func writeReportSubsection(b *strings.Builder, heading, content string) {
	if content == "" {
		return
	}
	fmt.Fprintf(b, "**%s**\n\n%s\n\n", heading, content)
}

func renderEvidence(a assignment, linkPrefix string) string {
	if len(a.Screenshots) == 0 {
		return "**Evidence**\n\nNo screenshot attached yet.\n\n"
	}
	n := len(a.Screenshots)
	label := "screenshot"
	if n != 1 {
		label = "screenshots"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "**Evidence (%d %s)**\n\n", n, label)
	const perRow = 3
	for start := 0; start < n; start += perRow {
		end := min(start+perRow, n)
		b.WriteString("|")
		for i := start; i < end; i++ {
			fmt.Fprintf(&b, " Screenshot %d |", i+1)
		}
		b.WriteString("\n|")
		for i := start; i < end; i++ {
			b.WriteString(" --- |")
		}
		b.WriteString("\n|")
		for i := start; i < end; i++ {
			name := a.Screenshots[i]
			alt := fmt.Sprintf("%s screenshot %s", a.ID, name)
			fmt.Fprintf(&b, " ![%s](%s) |", alt, link(linkPrefix, a.Key+"/screenshots/"+name))
		}
		b.WriteString("\n\n")
	}
	return b.String()
}

// reportSection is a markdown heading and the raw lines beneath it. Headings
// inside fenced code blocks are ignored.
type reportSection struct {
	heading string
	lines   []string
}

var queryLabelRe = regexp.MustCompile(`(?i)^-{2,}\s*(Query\s+\d+)\s*-{2,}$`)

func parseReportSections(body string) []reportSection {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	var sections []reportSection
	var cur *reportSection
	fenceLen := 0
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimRight(raw, " \t\r")
		trimmed := strings.TrimSpace(line)
		if fenceLen > 0 {
			if cur != nil {
				cur.lines = append(cur.lines, line)
			}
			if run := leadingBackticks(trimmed); run >= fenceLen && strings.TrimSpace(trimmed[run:]) == "" {
				fenceLen = 0
			}
			continue
		}
		if run := leadingBackticks(trimmed); run >= 3 {
			fenceLen = run
			if cur != nil {
				cur.lines = append(cur.lines, line)
			}
			continue
		}
		if heading, ok := parseMarkdownHeading(line); ok {
			if cur != nil {
				sections = append(sections, *cur)
			}
			cur = &reportSection{heading: normalizeReportHeading(heading)}
			continue
		}
		if cur != nil {
			cur.lines = append(cur.lines, line)
		}
	}
	if cur != nil {
		sections = append(sections, *cur)
	}
	return sections
}

func leadingBackticks(s string) int {
	i := 0
	for i < len(s) && s[i] == '`' {
		i++
	}
	return i
}

func parseMarkdownHeading(line string) (string, bool) {
	if !strings.HasPrefix(line, "#") {
		return "", false
	}
	i := 0
	for i < len(line) && line[i] == '#' {
		i++
	}
	if i == 0 || i > 6 || i >= len(line) || (line[i] != ' ' && line[i] != '\t') {
		return "", false
	}
	return strings.TrimSpace(line[i:]), true
}

func normalizeReportHeading(h string) string {
	h = strings.TrimSpace(h)
	i := 0
	for i < len(h) && h[i] >= '0' && h[i] <= '9' {
		i++
	}
	if i > 0 && i < len(h) && strings.ContainsRune(".)-:", rune(h[i])) {
		h = strings.TrimSpace(strings.TrimLeft(h[i:], ".)-: "))
	}
	return strings.Join(strings.Fields(strings.ToLower(h)), " ")
}

func sectionText(sections []reportSection, names ...string) string {
	want := make(map[string]bool, len(names))
	for _, n := range names {
		want[n] = true
	}
	for _, sec := range sections {
		if !want[sec.heading] {
			continue
		}
		if text := cleanReportText(strings.Join(sec.lines, "\n")); text != "" {
			return text
		}
	}
	return ""
}

func cleanReportText(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, line := range lines {
		t := strings.TrimSpace(strings.TrimRight(line, " \t"))
		if t == "" {
			if len(out) > 0 && !blank {
				out = append(out, "")
				blank = true
			}
			continue
		}
		lower := strings.ToLower(t)
		if strings.HasPrefix(t, "![") && strings.Contains(t, "](") {
			continue
		}
		if lower == "**end of investigation report**" || strings.HasPrefix(lower, "<!--") && strings.HasSuffix(lower, "-->") {
			continue
		}
		if m := queryLabelRe.FindStringSubmatch(t); m != nil {
			t = "**" + m[1] + "**"
		} else if strings.HasPrefix(t, "-") && !strings.HasPrefix(t, "- ") && !strings.HasPrefix(t, "--") && len(t) > 1 {
			t = "- " + strings.TrimSpace(t[1:])
		}
		out = append(out, t)
		blank = false
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	text := strings.Join(out, "\n")
	if isPlaceholderReportText(text) {
		return ""
	}
	return text
}

func isPlaceholderReportText(s string) bool {
	v := strings.ToLower(strings.TrimSpace(s))
	v = strings.Trim(v, "*_` \t\n")
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		v = strings.TrimSpace(v[1 : len(v)-1])
	}
	v = strings.TrimRight(v, ".!")
	v = strings.Join(strings.Fields(v), " ")
	switch v {
	case "", "n/a", "na", "none", "nil", "not applicable", "not available", "tbd", "todo", "true positive / false positive":
		return true
	}
	return false
}

// codeFence returns a backtick fence long enough to wrap body even when a
// saved query file already contains nested markdown code fences.
func codeFence(body string) string {
	longest, run := 0, 0
	for _, r := range body {
		if r == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	n := longest + 1
	if n < 3 {
		n = 3
	}
	return strings.Repeat("`", n)
}

// deepDiveNote returns the curated note for key assignments or derives a
// short summary from the ticket report so every assignment gets a deep dive.
func deepDiveNote(a assignment) string {
	if note := deepDiveNotes[strings.ToUpper(strings.TrimSpace(a.ID))]; note != "" {
		return note
	}
	_, p2 := readTicketParts(a.Dir)
	sections := parseReportSections(p2)
	for _, names := range [][]string{
		{"investigation objective", "objective"},
		{"findings and conclusion", "findings"},
	} {
		if s := cleanSummary(sectionText(sections, names...)); s != "" {
			return s
		}
	}
	if a.Status == "open" {
		return "Open assignment — the investigation report is still in progress."
	}
	if cat := strings.TrimSpace(a.Category); cat != "" {
		return fmt.Sprintf("%s investigation — see the saved SPL and report for details.", cat)
	}
	return "See the saved SPL and report for the investigation details."
}

func cleanSummary(s string) string {
	s = strings.TrimSpace(s)
	for _, prefix := range []string{"- ", "* ", "• "} {
		s = strings.TrimPrefix(s, prefix)
	}
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || isPlaceholderReportText(s) {
		return ""
	}
	r := []rune(s)
	if len(r) > 240 {
		s = strings.TrimSpace(string(r[:239])) + "…"
	}
	return s
}

func renderCTF(cfg Config) string {
	if len(cfg.Questions) == 0 {
		return "## Progress\n\nCTF content not loaded.\n"
	}
	maxScore, earned, solved := 0, 0, 0
	type solvedRow struct {
		num, text, points, bonus, date string
		hints                          int
	}
	var rows []solvedRow
	for _, q := range cfg.Questions {
		maxScore += q.BasePoints + q.BonusPoints
		p := readProgress(filepath.Join(cfg.TicketsDir, "ctf", "q"+q.Number))
		earned += p.Points
		if p.SolvedAt == "" {
			continue
		}
		solved++
		text := q.Text
		if i := strings.Index(text, " Answer guidance:"); i >= 0 {
			text = text[:i]
		}
		runes := []rune(strings.TrimSpace(text))
		if len(runes) > 110 {
			text = string(runes[:110]) + "…"
		}
		rows = append(rows, solvedRow{
			num:    q.Number,
			text:   text,
			points: strconv.Itoa(p.Points),
			bonus:  strconv.Itoa(p.Bonus),
			hints:  p.HintsUsed,
			date:   p.SolvedAt,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		a, _ := strconv.Atoi(rows[i].num)
		b, _ := strconv.Atoi(rows[j].num)
		return a < b
	})

	var b strings.Builder
	b.WriteString("## Scoreboard\n\n")
	b.WriteString("| Metric | Value |\n| --- | --- |\n")
	fmt.Fprintf(&b, "| Questions | %d |\n", len(cfg.Questions))
	fmt.Fprintf(&b, "| Max points | %d |\n", maxScore)
	fmt.Fprintf(&b, "| Solved | %d |\n", solved)
	fmt.Fprintf(&b, "| Solved points | %d |\n\n", earned)
	b.WriteString("### Solved questions\n\n")
	if len(rows) == 0 {
		b.WriteString("No flags submitted yet.\n\n")
	} else {
		b.WriteString("| # | Question | Points | Bonus | Hints | Solved |\n")
		b.WriteString("| --- | --- | ---: | ---: | ---: | --- |\n")
		for _, r := range rows {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %s |\n",
				r.num, escapeCell(r.text), r.points, r.bonus, r.hints, r.date)
		}
		b.WriteString("\n")
	}
	b.WriteString("### Investigation notes\n\n")
	notes := 0
	for _, q := range cfg.Questions {
		p := readProgress(filepath.Join(cfg.TicketsDir, "ctf", "q"+q.Number))
		if p.SolvedAt == "" {
			continue
		}
		dir := filepath.Join(cfg.TicketsDir, "ctf", "q"+q.Number)
		parts := []string{}
		if _, err := os.Stat(filepath.Join(dir, "report.md")); err == nil {
			parts = append(parts, fmt.Sprintf("[Report](%s)", cfg.ctfLink("ctf/q"+q.Number+"/report.md")))
		}
		if spls, err := filepath.Glob(filepath.Join(dir, "*.spl")); err == nil && len(spls) > 0 {
			parts = append(parts, fmt.Sprintf("[SPL](%s)", cfg.ctfLink("ctf/q"+q.Number+"/"+filepath.Base(spls[0]))))
		}
		if shots, err := filepath.Glob(filepath.Join(dir, "screenshots", "*")); err == nil && len(shots) > 0 {
			parts = append(parts, fmt.Sprintf("[Evidence](%s)", cfg.ctfLink("ctf/q"+q.Number+"/screenshots/"+filepath.Base(shots[0]))))
		}
		if len(parts) == 0 {
			continue
		}
		notes++
		fmt.Fprintf(&b, "- **Q%s** (%d pts): %s\n", q.Number, p.Points, strings.Join(parts, " · "))
	}
	if notes == 0 {
		b.WriteString("No reports or evidence files attached to solved questions yet. Add a report to a CTF question to earn the 5-point technique bonus and link it here.\n")
	}
	b.WriteString("\n### Hints revealed\n\n")
	var hintLines []string
	for _, q := range cfg.Questions {
		p := readProgress(filepath.Join(cfg.TicketsDir, "ctf", "q"+q.Number))
		if p.HintsUsed == 0 || p.SolvedAt == "" {
			continue
		}
		hintLines = append(hintLines, fmt.Sprintf("| Q%s | %d | solved |\n", q.Number, p.HintsUsed))
	}
	if len(hintLines) == 0 {
		b.WriteString("No hints revealed yet.\n")
	} else {
		b.WriteString("| Question | Hints revealed | Status |\n| --- | ---: | --- |\n")
		b.WriteString(strings.Join(hintLines, ""))
		b.WriteString("\n")
	}
	b.WriteString("### Question bank coverage\n\n")
	topics := []struct {
		name string
		keys []string
	}{
		{"AWS / CloudTrail / S3 / IAM", []string{"aws", "cloudtrail", "s3", "ec2", "iam"}},
		{"Email / phishing", []string{"email", "phish", "mail"}},
		{"Web / HTTP", []string{"web", "http", "url", "www"}},
		{"Windows / processes / registry", []string{"windows", "process", "registry", "powershell"}},
		{"DNS / network", []string{"dns", "network", "pcap"}},
	}
	b.WriteString("| Topic family | Questions |\n| --- | ---: |\n")
	for _, t := range topics {
		n := 0
		for _, q := range cfg.Questions {
			low := strings.ToLower(q.Text)
			for _, k := range t.keys {
				if strings.Contains(low, k) {
					n++
					break
				}
			}
		}
		fmt.Fprintf(&b, "| %s | %d |\n", t.name, n)
	}
	b.WriteString("\n")
	return b.String()
}

func readProgress(dir string) ctfProgress {
	b, err := os.ReadFile(filepath.Join(dir, ".ctf"))
	if err != nil {
		return ctfProgress{}
	}
	var p ctfProgress
	if json.Unmarshal(b, &p) != nil {
		return ctfProgress{}
	}
	return p
}

func collectAssignments(ticketsDir string) ([]assignment, error) {
	dirs, err := filepath.Glob(filepath.Join(ticketsDir, "level-0?", "*"))
	if err != nil {
		return nil, err
	}
	var out []assignment
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		key := filepath.ToSlash(strings.TrimPrefix(dir, ticketsDir+string(filepath.Separator)))
		a := assignment{Key: key, Dir: dir, Status: "open"}
		p1, p2 := readTicketParts(dir)
		meta := parseAssignmentMeta(p1)
		a.ID, a.Title, a.Level, a.Category, a.QueryFile = meta[0], meta[1], meta[2], meta[3], meta[4]
		if b, err := os.ReadFile(filepath.Join(dir, ".status")); err == nil {
			var st statusFile
			if json.Unmarshal(b, &st) == nil {
				switch st.Status {
				case "submitted", "reviewed", "closed":
					a.Status, a.Submitted = "closed", st.Submitted
				}
			}
		}
		if p2 != "" {
			a.ReportExists = true
		} else if _, err := os.Stat(filepath.Join(dir, "report.md")); err == nil {
			a.ReportExists = true
		}
		if spls, err := filepath.Glob(filepath.Join(dir, "*.spl")); err == nil {
			sort.Strings(spls)
			a.SplFiles = append(a.SplFiles, spls...)
		}
		if shots, err := filepath.Glob(filepath.Join(dir, "screenshots", "*")); err == nil {
			sort.Strings(shots)
			for _, s := range shots {
				a.Screenshots = append(a.Screenshots, filepath.Base(s))
			}
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

// readTicketParts mirrors the app's support for both split (assignment.md +
// report.md) and legacy combined (report.md with PART 1 + PART 2) tickets.
func readTicketParts(dir string) (p1, p2 string) {
	assignRaw, assignErr := readOptional(filepath.Join(dir, "assignment.md"))
	reportRaw, reportErr := readOptional(filepath.Join(dir, "report.md"))
	hasAssign, hasReport := assignErr == nil, reportErr == nil
	switch {
	case hasAssign:
		p1 = strings.TrimSpace(assignRaw)
		if hasReport {
			if idx := strings.Index(reportRaw, "# PART 2"); idx >= 0 {
				p2 = reportRaw[idx:]
			} else {
				p2 = reportRaw
			}
		}
	case hasReport:
		if idx := strings.Index(reportRaw, "# PART 2"); idx >= 0 {
			p1 = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(reportRaw[:idx]), "-"))
			p2 = reportRaw[idx:]
		} else {
			p1 = reportRaw
		}
	}
	return p1, p2
}

func parseAssignmentMeta(p1 string) [5]string {
	var out [5]string
	vals := map[string]string{}
	for _, ln := range strings.Split(p1, "\n") {
		ln = strings.TrimSpace(ln)
		if !strings.HasPrefix(ln, "|") || !strings.HasSuffix(ln, "|") {
			continue
		}
		cells := strings.Split(ln, "|")
		if len(cells) < 3 {
			continue
		}
		k := strings.TrimSpace(cells[1])
		v := strings.Trim(strings.TrimSpace(cells[2]), "` ")
		vals[k] = v
	}
	get := func(keys ...string) string {
		for _, k := range keys {
			if vals[k] != "" {
				return vals[k]
			}
		}
		return ""
	}
	out[0] = get("Assignment ID", "Incident ID")
	out[1] = get("Assignment Title", "Incident Title", "Title")
	out[2] = get("Level")
	out[3] = get("Category")
	out[4] = get("Query File")
	return out
}

func splBody(files []string) string {
	var parts []string
	for _, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		s := strings.TrimSpace(ExtractSplQueries(string(b)))
		if s == "" {
			continue
		}
		s = trimTrailingWhitespace(s)
		if len(files) > 1 {
			s = "--- Query " + strconv.Itoa(len(parts)+1) + " ---\n" + s
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, "\n\n")
}

var (
	queryMarkerRe    = regexp.MustCompile(`(?m)^[ \t]*---[ \t]*Query[ \t]+\d+[ \t]*---[ \t]*$`)
	splSectionStopRe = regexp.MustCompile(`(?i)^#{2,3}[ \t]+(?:Query[ \t]+)?(?:Explanation|Screenshots?[ \t]*/?[ \t]*Evidence|Evidence)[ \t]*$`)
)

// ExtractSplQueries returns only the SPL query text from a block or saved
// .spl file. It strips markdown code fences and explanation/evidence sections
// that older saves wrote into the same content.
func ExtractSplQueries(content string) string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	chunks := queryMarkerRe.Split(content, -1)
	var parts []string
	for _, chunk := range chunks {
		if strings.TrimSpace(chunk) == "" {
			continue
		}
		if q := extractSplFromChunk(chunk); q != "" {
			parts = append(parts, q)
		}
	}
	if len(parts) <= 1 {
		if len(parts) == 1 {
			return parts[0]
		}
		return ""
	}
	for i := range parts {
		parts[i] = "--- Query " + strconv.Itoa(i+1) + " ---\n" + parts[i]
	}
	return strings.Join(parts, "\n\n")
}

func extractSplFromChunk(chunk string) string {
	var fenced, plain []string
	inFence := false
	fenceTicks := 0
	sawFence := false
	for _, raw := range strings.Split(chunk, "\n") {
		t := strings.TrimSpace(raw)
		if inFence {
			if run := leadingBackticks(t); run >= fenceTicks && strings.TrimSpace(t[run:]) == "" {
				inFence = false
				continue
			}
			fenced = append(fenced, raw)
			continue
		}
		if run := leadingBackticks(t); run >= 3 {
			rest := strings.ToLower(strings.TrimSpace(t[run:]))
			if rest == "" || rest == "spl" {
				inFence = true
				fenceTicks = run
				sawFence = true
				continue
			}
		}
		if splSectionStopRe.MatchString(t) {
			break
		}
		plain = append(plain, raw)
	}
	if sawFence {
		return strings.TrimSpace(strings.Join(fenced, "\n"))
	}
	return strings.TrimSpace(strings.Join(plain, "\n"))
}

func trimTrailingWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t\r")
	}
	return strings.Join(lines, "\n")
}

func escapeCell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(s), "|", "\\|"), "\n", " ")
}
