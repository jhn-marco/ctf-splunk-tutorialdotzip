package ticketing

import (
	"os"
	"path/filepath"
)

type writeupDoc struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	File    string `json:"file"`
	Exists  bool   `json:"exists"`
	Updated string `json:"updated,omitempty"`
	Content string `json:"content,omitempty"`
}

var writeupDocSpecs = []struct {
	Kind  string
	Title string
	File  string
}{
	{Kind: "assignments", Title: "Assignment Write-up", File: "docs/WRITEUP.md"},
	{Kind: "ctf", Title: "CTF Write-up", File: "docs/CTF_WRITEUP.md"},
}

func loadWriteupDocs() []writeupDoc {
	docsDir := resolveWriteupsDir()
	out := make([]writeupDoc, 0, len(writeupDocSpecs))
	for _, spec := range writeupDocSpecs {
		doc := writeupDoc{Kind: spec.Kind, Title: spec.Title, File: spec.File}
		if docsDir != "" {
			path := filepath.Join(docsDir, filepath.Base(spec.File))
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				if data, err := os.ReadFile(path); err == nil {
					doc.Exists = true
					doc.Updated = info.ModTime().Format("2006-01-02 15:04")
					doc.Content = string(data)
				}
			}
		}
		out = append(out, doc)
	}
	return out
}

// resolveWriteupsDir finds the docs folder that holds the generated write-ups.
// In the usual repo layout it sits beside tickets/, but the tickets folder may
// be configured separately from the code repo.
func resolveWriteupsDir() string {
	seen := map[string]bool{}
	try := func(root string) string {
		if root == "" {
			return ""
		}
		root = filepath.Clean(root)
		if seen[root] {
			return ""
		}
		seen[root] = true
		docs := filepath.Join(root, "docs")
		for _, spec := range writeupDocSpecs {
			path := filepath.Join(docs, filepath.Base(spec.File))
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return docs
			}
		}
		return ""
	}
	if dir := try(ticketsRepo); dir != "" {
		return dir
	}
	if dir := try(detectCodeRepoRoot()); dir != "" {
		return dir
	}
	if wd, err := os.Getwd(); err == nil {
		if dir := try(wd); dir != "" {
			return dir
		}
	}
	return ""
}
