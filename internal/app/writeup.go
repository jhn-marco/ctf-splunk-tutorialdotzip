// Write-up rendering lives in package app. This file turns ticket and CTF
// state collected through the shared app readers into the public assignment
// and CTF write-ups. Answers and hint text never enter the rendered output.
package app

import (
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

type writeupConfig struct {
	RepoRoot string

	// Relative link prefixes for generated evidence links. Empty values default
	// to "../tickets" (docs/ output). Portfolio sync uses "assignments" and "ctf".
	AssignmentLinkPrefix string
	CTFLinkPrefix        string

	// TemplatesDir overrides docs/templates under RepoRoot (used by portfolio sync).
	TemplatesDir string

	Assignments []assignment
	CTF         []ctfWriteupQuestion
}

// ctfWriteupQuestion is a CTF question plus the ticket state needed to render
// its write-up, gathered through the shared CTF and ticket readers.
type ctfWriteupQuestion struct {
	QuestionMeta
	Progress       ctfProgress
	HasReport      bool
	SPLFile        string
	ScreenshotFile string
}

func (cfg writeupConfig) templatesDir() string {
	if cfg.TemplatesDir != "" {
		return cfg.TemplatesDir
	}
	return filepath.Join(cfg.RepoRoot, "docs", "templates")
}

func (cfg writeupConfig) assignmentLink(base string) string {
	return link(cfg.AssignmentLinkPrefix, base)
}

func (cfg writeupConfig) ctfLink(base string) string {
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
	Key                                   string
	Status, Submitted                     string
	SPL                                   string
	SPLFile                               string
	Screenshots                           []string
	ReportBody                            string
	ReportExists                          bool
}

var deepDiveNotes = map[string]string{
	"A01": "Establishes a data inventory before any hunt: groups events by index, sourcetype, source, and host with counts and time coverage (`stats`, `convert ctime`).",
	"A05": "Isolates failed purchase attempts with wildcard status and URI-query filters, then projects a clean evidence table (`table`).",
	"A09": "Derives response sizes in KB and classifies large responses with `eval`/`if`, then summarizes the breakdown with `stats count BY`.",
	"A12": "Extracts username and source IP from raw SSH text with `rex`, validates extraction completeness with `isnull`, and ranks the top offending IPs.",
}

// renderWriteups produces both complete write-up documents (assignment, CTF)
// without writing any files. Callers can use custom link prefixes for a public mirror.
func renderWriteups(cfg writeupConfig) (assignments, ctf string, err error) {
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

func readOptional(path string) (string, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", os.ErrNotExist
	}
	return string(b), err
}

func renderAssignments(cfg writeupConfig) (string, error) {
	assignments := cfg.Assignments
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
			title = strings.ReplaceAll(strings.ReplaceAll(filepath.Base(a.Key), "-", " "), "_", " ")
		}
		q := "—"
		if a.SPLFile != "" {
			q = fmt.Sprintf("[SPL](%s)", cfg.assignmentLink(a.Key+"/"+a.SPLFile))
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

	query := a.SPL
	if query == "" {
		query = "# Query not saved for this ticket"
	}
	fence := codeFence(query)
	b.WriteString("**SPL query**\n\n" + fence + "spl\n" + query + "\n" + fence + "\n\n")

	sections := parseReportSections(a.ReportBody)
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
	sections := parseReportSections(a.ReportBody)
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

func renderCTF(cfg writeupConfig) string {
	if len(cfg.CTF) == 0 {
		return "## Progress\n\nCTF content not loaded.\n"
	}
	maxScore, earned, solved := 0, 0, 0
	type solvedRow struct {
		num, text, points, bonus, date string
		hints                          int
	}
	var rows []solvedRow
	for _, item := range cfg.CTF {
		q := item.QuestionMeta
		maxScore += q.BasePoints + q.BonusPoints
		p := item.Progress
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
	fmt.Fprintf(&b, "| Questions | %d |\n", len(cfg.CTF))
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
	for _, item := range cfg.CTF {
		p := item.Progress
		if p.SolvedAt == "" {
			continue
		}
		q := item.QuestionMeta
		parts := []string{}
		if item.HasReport {
			parts = append(parts, fmt.Sprintf("[Report](%s)", cfg.ctfLink("ctf/q"+q.Number+"/report.md")))
		}
		if item.SPLFile != "" {
			parts = append(parts, fmt.Sprintf("[SPL](%s)", cfg.ctfLink("ctf/q"+q.Number+"/"+item.SPLFile)))
		}
		if item.ScreenshotFile != "" {
			parts = append(parts, fmt.Sprintf("[Evidence](%s)", cfg.ctfLink("ctf/q"+q.Number+"/screenshots/"+item.ScreenshotFile)))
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
	for _, item := range cfg.CTF {
		p := item.Progress
		if p.HintsUsed == 0 || p.SolvedAt == "" {
			continue
		}
		hintLines = append(hintLines, fmt.Sprintf("| Q%s | %d | solved |\n", item.Number, p.HintsUsed))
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
		for _, item := range cfg.CTF {
			low := strings.ToLower(item.Text)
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

// writeupConfig collects ticket and CTF state through the shared app readers
// and wires link prefixes/templates for the rendered output.
func (a *App) writeupConfigFor(templatesDir, assignmentPrefix, ctfPrefix string) writeupConfig {
	cfg := writeupConfig{
		RepoRoot:             detectCodeRepoRoot(),
		TemplatesDir:         templatesDir,
		AssignmentLinkPrefix: assignmentPrefix,
		CTFLinkPrefix:        ctfPrefix,
	}
	for _, loc := range a.assignmentLocations() {
		p1, p2, ok := loadParts(loc.Dir)
		if !ok {
			continue
		}
		m := parseMeta(p1)
		st := readStatus(loc.Dir)
		item := assignment{
			ID:           m.ID,
			Title:        m.Title,
			Level:        m.Level,
			Category:     m.Category,
			QueryFile:    m.Query,
			Key:          loc.Key,
			Status:       st.Status,
			Submitted:    st.Submitted,
			Screenshots:  ticketScreenshots(loc.Dir),
			ReportBody:   p2,
			ReportExists: ticketHasReport(loc.Dir),
		}
		if files := ticketSplFiles(loc.Dir); len(files) > 0 {
			item.SPL = splFromFiles(files)
			item.SPLFile = filepath.Base(files[0])
		}
		cfg.Assignments = append(cfg.Assignments, item)
	}
	if bank := a.ctf; bank != nil {
		for _, n := range bank.order {
			q := bank.byNum[n]
			dir, _, ok := a.ctfDirOf(n)
			if !ok {
				continue
			}
			item := ctfWriteupQuestion{
				QuestionMeta: QuestionMeta{
					Number:      q.Number,
					Text:        q.Question,
					BasePoints:  q.BasePoints,
					BonusPoints: q.BonusPoints,
				},
				Progress:  readCTFProgress(dir, n),
				HasReport: ticketHasReport(dir),
			}
			if files := ticketSplFiles(dir); len(files) > 0 {
				item.SPLFile = filepath.Base(files[0])
			}
			if shots := ticketScreenshots(dir); len(shots) > 0 {
				item.ScreenshotFile = shots[0]
			}
			cfg.CTF = append(cfg.CTF, item)
		}
	}
	return cfg
}

func escapeCell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(s), "|", "\\|"), "\n", " ")
}
