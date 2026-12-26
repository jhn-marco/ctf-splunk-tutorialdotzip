package app

import (
	"os"
	"path/filepath"
)

type WriteupDoc struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	File    string `json:"file"`
	Exists  bool   `json:"exists"`
	Updated string `json:"updated,omitempty"`
	Content string `json:"content,omitempty"`
}

var writeupDocSpecs = []struct {
	Kind          string
	Title         string
	File          string
	PortfolioFile string
}{
	{Kind: "assignments", Title: "Assignment Write-up", File: "docs/WRITEUP.md", PortfolioFile: "splunktutorial/tutorial-write-up.md"},
	{Kind: "ctf", Title: "CTF Write-up", File: "docs/CTF_WRITEUP.md", PortfolioFile: "splunkbotsv3/botsv3-write-up.md"},
}

// WriteupDocs loads the generated assignment and CTF write-ups for the viewer.
func (a *App) WriteupDocs() []WriteupDoc {
	return a.loadWriteupDocs()
}

func (a *App) loadWriteupDocs() []WriteupDoc {
	docsDir := a.resolveWriteupsDir()
	out := make([]WriteupDoc, 0, len(writeupDocSpecs))
	for _, spec := range writeupDocSpecs {
		doc := WriteupDoc{Kind: spec.Kind, Title: spec.Title, File: spec.File}
		var candidates []string
		if docsDir != "" {
			candidates = append(candidates, filepath.Join(docsDir, filepath.Base(spec.File)))
		}
		if a.cfg.PortfolioDir != "" && spec.PortfolioFile != "" {
			candidates = append(candidates, filepath.Join(a.cfg.PortfolioDir, filepath.FromSlash(spec.PortfolioFile)))
		}
		for _, path := range candidates {
			info, err := os.Stat(path)
			if err != nil || info.IsDir() {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			doc.Exists = true
			doc.Updated = info.ModTime().Format("2006-01-02 15:04")
			doc.Content = string(data)
			break
		}
		out = append(out, doc)
	}
	return out
}

// resolveWriteupsDir finds the docs folder that holds the generated write-ups.
// In the usual repo layout it sits beside tickets/, but the tickets folder may
// be configured separately from the code repo.
func (a *App) resolveWriteupsDir() string {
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
	if dir := try(a.cfg.TicketsRepo); dir != "" {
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
