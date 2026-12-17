package text

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"OmniPeek/internal/preview"
)

func TestTextPreviewerDotfiles(t *testing.T) {
	p := NewTextPreviewer()
	for _, name := range []string{".gitignore", ".env.local", "Makefile", "README", ".editorconfig"} {
		if !p.CanHandle(preview.Request{Name: name, Ext: filepath.Ext(name)}) {
			t.Fatalf("%s should be handled as text", name)
		}
	}
	if p.CanHandle(preview.Request{Name: "a.bin", Ext: ".bin", Magic: []byte{0, 1, 2}, Size: 3}) {
		t.Fatal("binary should not be text")
	}
}

func TestTextPreviewerRender(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := NewTextPreviewer()
	res, err := p.Render(context.Background(), preview.Request{Path: path, Size: 5, Ext: ".txt"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Kind != preview.KindText || res.Text != "hello" {
		t.Fatalf("unexpected result: %#v", res)
	}
}
