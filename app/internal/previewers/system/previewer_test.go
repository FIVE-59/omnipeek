package system

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"OmniPeek/internal/preview"
)

func TestFallbackAlwaysMatches(t *testing.T) {
	if !NewFallbackPreviewer().CanHandle(preview.Request{}) {
		t.Fatal("fallback should always match")
	}
}

func TestFolderPreviewer(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := NewFolderPreviewer()
	if !p.CanHandle(preview.Request{IsDir: true}) {
		t.Fatal("folder should be handled")
	}
	res, err := p.Render(context.Background(), preview.Request{Path: dir, IsDir: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Kind != preview.KindFolder || len(res.Entries) != 3 {
		t.Fatalf("unexpected: %#v", res)
	}
	if !res.Entries[0].IsDir || res.Entries[0].Kind != "folder" {
		t.Fatalf("dirs should sort first: %#v", res.Entries[0])
	}
	if res.Entries[1].Kind != "image" || res.Entries[2].Kind != "text" {
		t.Fatalf("classification wrong: %#v", res.Entries)
	}
}
