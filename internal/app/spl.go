package app

import (
	"os"
	"regexp"
	"strconv"
	"strings"
)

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

// splFromFiles reads the given .spl files and extracts their query text.
func splFromFiles(files []string) string {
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

func trimTrailingWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t\r")
	}
	return strings.Join(lines, "\n")
}
