package ticketing

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"splunk-ticketing/internal/writeup"
)

type reportBlock struct {
	Type    string `json:"type"`
	Heading string `json:"heading,omitempty"`
	Content string `json:"content,omitempty"`
}

func defaultReportBlocks() []reportBlock {
	// Open report: start empty; user adds sections by choice.
	return []reportBlock{}
}

func normalizeHeading(h string) string {
	h = strings.TrimSpace(h)
	h = strings.TrimLeft(h, "#")
	h = strings.TrimSpace(h)
	h = strings.TrimLeft(h, "0123456789. )-")
	return strings.TrimSpace(h)
}

func blockTypeForHeading(h string) string {
	n := strings.ToLower(normalizeHeading(h))
	switch n {
	case "investigation objective", "objective":
		return "objective"
	case "spl query", "spl queries", "spl queries & evidence", "queries and evidence":
		return "spl_evidence"
	case "query explanation":
		return "query_explanation"
	case "screenshots / evidence", "screenshots/evidence", "evidence":
		return "evidence"
	case "findings and conclusion", "findings":
		return "findings"
	case "verdict":
		return "verdict"
	case "recommendations", "recommendation":
		return "recommendations"
	default:
		return "custom"
	}
}

func headingForBlock(b reportBlock) string {
	h := strings.TrimSpace(b.Heading)
	if h != "" {
		return normalizeHeading(h)
	}
	switch b.Type {
	case "objective":
		return "Investigation Objective"
	case "spl_evidence":
		return "SPL Queries & Evidence"
	case "query_explanation":
		return "Query Explanation"
	case "evidence":
		return "Screenshots / Evidence"
	case "findings":
		return "Findings and Conclusion"
	case "verdict":
		return "Verdict"
	case "recommendations":
		return "Recommendations"
	default:
		return "Notes"
	}
}

func isPlaceholderContent(s string) bool {
	v := strings.TrimSpace(s)
	switch v {
	case "[Describe what you intend to investigate.]", "[Explain how the query works and why you used each command.]", "[Insert actual Splunk screenshots and results.]", "[Actual results, what they reveal, unusual activity, outcome.]", "[True Positive / False Positive]", "[Explain why this is a true positive or false positive.]", "[Actions based on findings.]":
		return true
	}
	if strings.HasPrefix(v, "```spl") && strings.Contains(v, "# Paste your final SPL query here") {
		return true
	}
	if strings.HasPrefix(v, "<!-- No report content yet -->") {
		return true
	}
	return false
}

func normalizeBlock(b reportBlock) reportBlock {
	b.Type = strings.TrimSpace(b.Type)
	b.Heading = headingForBlock(b)
	if b.Type == "" {
		b.Type = blockTypeForHeading(b.Heading)
	}
	b.Content = strings.ReplaceAll(b.Content, "\r\n", "\n")
	b.Content = strings.TrimSpace(b.Content)
	if isPlaceholderContent(b.Content) {
		b.Content = ""
	}
	return b
}

func parseReportBlocks(p2 string) []reportBlock {
	text := strings.ReplaceAll(p2, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	blocks := []reportBlock{}
	var cur *reportBlock
	flush := func() {
		if cur == nil {
			return
		}
		b := normalizeBlock(*cur)
		// drop top-level synthetic wrappers
		if strings.EqualFold(b.Heading, "PART 2: INVESTIGATION REPORT") || strings.EqualFold(b.Heading, "PART 2: Report") {
			cur = nil
			return
		}
		if b.Heading == "" && b.Content == "" {
			cur = nil
			return
		}
		blocks = append(blocks, b)
		cur = nil
	}
	for _, ln := range lines {
		t := strings.TrimRight(ln, " \r")
		if strings.HasPrefix(t, "# PART 2") || strings.HasPrefix(t, "**End of Investigation") {
			continue
		}
		if strings.HasPrefix(t, "## ") {
			flush()
			h := strings.TrimSpace(strings.TrimPrefix(t, "## "))
			// legacy section 6 wrapper -> verdict block follows via ### headings
			if strings.EqualFold(normalizeHeading(h), "Verdict") {
				cur = &reportBlock{Type: "verdict", Heading: "Verdict"}
				continue
			}
			cur = &reportBlock{Type: blockTypeForHeading(h), Heading: normalizeHeading(h)}
			continue
		}
		if cur == nil {
			// ignore stray preamble lines unless they look meaningful
			if strings.TrimSpace(t) == "" {
				continue
			}
			cur = &reportBlock{Type: "custom", Heading: "Notes"}
		}
		if cur.Content == "" {
			cur.Content = ln
		} else {
			cur.Content += "\n" + ln
		}
	}
	flush()
	// merge adjacent query explanation/evidence into spl_evidence block for compatibility
	merged := []reportBlock{}
	for i := 0; i < len(blocks); i++ {
		b := blocks[i]
		if b.Type == "query_explanation" || b.Type == "evidence" {
			// attach to previous spl_evidence/custom
			if len(merged) > 0 {
				prev := &merged[len(merged)-1]
				if prev.Type == "spl_evidence" || prev.Type == "custom" {
					sec := "## " + b.Heading
					if strings.TrimSpace(prev.Content) != "" {
						prev.Content = strings.TrimSpace(prev.Content) + "\n\n" + sec + "\n" + b.Content
					} else {
						prev.Content = sec + "\n" + b.Content
					}
					prev.Type = "spl_evidence"
					prev.Heading = "SPL Queries & Evidence"
					continue
				}
			}
			b.Type = "spl_evidence"
			b.Heading = "SPL Queries & Evidence"
			b.Content = "## " + headingForBlock(blocks[i]) + "\n" + b.Content
		}
		merged = append(merged, b)
	}
	// remove empty blocks
	out := []reportBlock{}
	for _, b := range merged {
		b = normalizeBlock(b)
		if b.Content == "" && b.Type != "objective" && b.Type != "recommendations" && b.Type != "spl_evidence" && b.Type != "verdict" {
			continue
		}
		out = append(out, b)
	}
	return out
}

func renderReportBlocks(blocks []reportBlock) string {
	var b strings.Builder
	b.WriteString("# PART 2: INVESTIGATION REPORT\n\n")
	for _, blk := range blocks {
		blk = normalizeBlock(blk)
		if blk.Content == "" && blk.Heading == "" {
			continue
		}
		if blk.Content == "" {
			continue
		} // don't emit empty fixed sections
		b.WriteString("## " + headingForBlock(blk) + "\n")
		content := blk.Content
		if blk.Type == "spl_evidence" {
			// preserve raw markdown (may include fenced spl blocks / markers)
			b.WriteString(content + "\n\n")
		} else if blk.Type == "verdict" {
			// allow either full markdown or plain explanation
			if strings.Contains(content, "### Verdict") || strings.Contains(content, "### Explanation") {
				b.WriteString(content + "\n\n")
			} else {
				b.WriteString("### Verdict\n[True Positive / False Positive]\n\n### Explanation\n" + content + "\n\n")
			}
		} else {
			b.WriteString(content + "\n\n")
		}
	}
	// Keep an empty report as just the section wrapper; parseReportBlocks
	// treats it as having no blocks so fresh imports stay untouched.
	b.WriteString("**End of Investigation Report**\n")
	return b.String()
}

func blocksToLegacyMap(blocks []reportBlock) map[string]string {
	out := map[string]string{}
	var splParts []string
	var explParts []string
	var evidParts []string
	for _, blk := range blocks {
		blk = normalizeBlock(blk)
		c := blk.Content
		switch blk.Type {
		case "objective":
			out["obj"] = c
		case "spl_evidence":
			// Keep the saved .spl file and legacy SPL field limited to query text.
			out["spl"] = writeup.ExtractSplQueries(c)
			out["evid"] = c
			out["expl"] = c
		case "query_explanation":
			explParts = append(explParts, c)
		case "evidence":
			evidParts = append(evidParts, c)
		case "findings":
			out["find"] = c
		case "verdict":
			// parse verdict lines
			for _, ln := range strings.Split(c, "\n") {
				t := strings.TrimSpace(ln)
				if strings.EqualFold(t, "True Positive") || strings.EqualFold(t, "False Positive") {
					out["verdict"] = t
				}
			}
			// explanation is content minus verdict heading markers
			exp := c
			exp = strings.ReplaceAll(exp, "### Verdict", "")
			exp = strings.ReplaceAll(exp, "### Explanation", "")
			exp = strings.ReplaceAll(exp, "True Positive", "")
			exp = strings.ReplaceAll(exp, "False Positive", "")
			out["vexp"] = strings.TrimSpace(exp)
		case "recommendations":
			out["rec"] = c
		default:
			// append to findings bucket as fallback for old UI
			if strings.TrimSpace(out["find"]) == "" {
				out["find"] = c
			} else {
				out["find"] = strings.TrimSpace(out["find"]) + "\n\n## " + blk.Heading + "\n" + c
			}
		}
		_ = splParts
	}
	if len(explParts) > 0 && strings.TrimSpace(out["expl"]) == "" {
		out["expl"] = strings.Join(explParts, "\n\n")
	}
	if len(evidParts) > 0 && strings.TrimSpace(out["evid"]) == "" {
		out["evid"] = strings.Join(evidParts, "\n\n")
	}
	return out
}

func hasRealReportContent(blocks []reportBlock) bool {
	for _, b := range blocks {
		b = normalizeBlock(b)
		if strings.TrimSpace(b.Content) != "" {
			return true
		}
	}
	return false
}

func legacyPayloadToBlocks(d map[string]string) []reportBlock {
	// convert old fixed payload into blocks
	blocks := []reportBlock{}
	if strings.TrimSpace(d["obj"]) != "" {
		blocks = append(blocks, reportBlock{Type: "objective", Heading: "Investigation Objective", Content: d["obj"]})
	}
	// reconstruct spl_evidence from old fields
	spl := strings.TrimSpace(d["spl"])
	expl := strings.TrimSpace(d["expl"])
	evid := strings.TrimSpace(d["evid"])
	if spl != "" || expl != "" || evid != "" {
		var parts []string
		if spl != "" {
			if strings.Contains(spl, "```") {
				parts = append(parts, spl)
			} else {
				parts = append(parts, "```spl\n"+spl+"\n```")
			}
		}
		if expl != "" {
			parts = append(parts, "### Explanation\n"+expl)
		}
		if evid != "" {
			parts = append(parts, "### Evidence\n"+evid)
		}
		blocks = append(blocks, reportBlock{Type: "spl_evidence", Heading: "SPL Queries & Evidence", Content: strings.Join(parts, "\n\n")})
	}
	if strings.TrimSpace(d["find"]) != "" {
		blocks = append(blocks, reportBlock{Type: "findings", Heading: "Findings and Conclusion", Content: d["find"]})
	}
	verdict := strings.TrimSpace(d["verdict"])
	vexp := strings.TrimSpace(d["vexp"])
	if verdict != "" || vexp != "" {
		v := verdict
		if v == "" {
			v = "[True Positive / False Positive]"
		}
		blocks = append(blocks, reportBlock{Type: "verdict", Heading: "Verdict", Content: "### Verdict\n" + v + "\n\n### Explanation\n" + vexp})
	}
	if strings.TrimSpace(d["rec"]) != "" {
		blocks = append(blocks, reportBlock{Type: "recommendations", Heading: "Recommendations", Content: d["rec"]})
	}
	if len(blocks) == 0 {
		return nil
	}
	return blocks
}

func loadReportData(dir string) (map[string]string, bool) {
	blocks, ok := loadReportBlocks(dir)
	if !ok {
		return nil, false
	}
	return blocksToLegacyMap(blocks), true
}

func loadReportBlocks(dir string) ([]reportBlock, bool) {
	_, p2, ok := loadParts(dir)
	if !ok {
		return nil, false
	}
	return parseReportBlocks(p2), true
}

func parse(p2 string) map[string]string {
	return blocksToLegacyMap(parseReportBlocks(p2))
}

func render(d map[string]string) string {
	blocks := legacyPayloadToBlocks(d)
	if len(blocks) == 0 {
		// keep backward-compatible empty template for legacy callers
		blocks = defaultReportBlocks()
		return renderReportBlocks(blocks)
	}
	return renderReportBlocks(blocks)
}

func hasRealContent(d map[string]string) bool {
	blocks := legacyPayloadToBlocks(d)
	if len(blocks) > 0 {
		return hasRealReportContent(blocks)
	}
	for _, v := range d {
		if strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

func referencedScreenshotsInBlocks(blocks []reportBlock) map[string]bool {
	refs := map[string]bool{}
	for _, b := range blocks {
		for _, m := range shotRef.FindAllStringSubmatch(b.Content, -1) {
			if len(m) > 1 && imgRe.MatchString(m[1]) {
				refs[m[1]] = true
			}
		}
	}
	return refs
}

// submitScreenshotOK reports whether the report references at least one
// screenshot file that exists in the ticket folder.
func submitScreenshotOK(dir string, blocks []reportBlock) bool {
	for name := range referencedScreenshotsInBlocks(blocks) {
		if info, err := os.Stat(filepath.Join(dir, "screenshots", name)); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func cleanupOrphanScreenshotsBlocks(dir string, blocks []reportBlock) {
	sd := filepath.Join(dir, "screenshots")
	entries, err := os.ReadDir(sd)
	if err != nil {
		return
	}
	refs := referencedScreenshotsInBlocks(blocks)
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
