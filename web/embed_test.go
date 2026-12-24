package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

func TestIndexAssetsAreEmbedded(t *testing.T) {
	refs := regexp.MustCompile(`(?:href|src)="(/assets/[^"]+)"`).FindAllStringSubmatch(string(IndexHTML), -1)
	if len(refs) == 0 {
		t.Fatal("index.html does not reference any /assets/ files")
	}
	for _, m := range refs {
		path := "assets/" + strings.TrimPrefix(m[1], "/assets/")
		if _, err := fs.Stat(Assets, path); err != nil {
			t.Errorf("referenced asset %s is not embedded: %v", m[1], err)
		}
	}
}
