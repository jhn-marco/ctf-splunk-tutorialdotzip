package ticketing

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteupsAPI(t *testing.T) {
	oldRepo := ticketsRepo
	defer func() { ticketsRepo = oldRepo }()

	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "WRITEUP.md"), []byte("# Assignment Write-up\n\nBody."), 0o644); err != nil {
		t.Fatal(err)
	}
	ticketsRepo = root

	req := httptest.NewRequest("GET", "/api/writeups", nil)
	rec := httptest.NewRecorder()
	api(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Docs []writeupDoc `json:"docs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Docs) != 2 {
		t.Fatalf("docs = %d, want 2", len(resp.Docs))
	}
	byKind := map[string]writeupDoc{}
	for _, d := range resp.Docs {
		byKind[d.Kind] = d
	}
	a := byKind["assignments"]
	if !a.Exists || a.Title != "Assignment Write-up" || a.File != "docs/WRITEUP.md" || a.Content != "# Assignment Write-up\n\nBody." || a.Updated == "" {
		t.Fatalf("assignment doc = %+v", a)
	}
	ctf := byKind["ctf"]
	if ctf.Exists || ctf.Title != "CTF Write-up" || ctf.File != "docs/CTF_WRITEUP.md" || ctf.Content != "" {
		t.Fatalf("missing CTF doc = %+v", ctf)
	}
}
