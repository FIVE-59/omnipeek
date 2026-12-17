package appcore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDirEntryHiddenExtension(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "photo.jpg")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := resolveDirEntry(dir, "photo.jpg"); got != path {
		t.Fatalf("exact: got %q want %q", got, path)
	}
	if got := resolveDirEntry(dir, "photo"); got != path {
		t.Fatalf("hidden ext: got %q want %q", got, path)
	}
	if got := resolveDirEntry(dir, "missing"); got != "" {
		t.Fatalf("missing: got %q", got)
	}
}

func TestCleanAccName(t *testing.T) {
	cases := map[string]string{
		"  a.txt  ":    "a.txt",
		"b.txt - 快捷方式": "b.txt",
		"c":            "c",
	}
	for in, want := range cases {
		if got := cleanAccName(in); got != want {
			t.Fatalf("cleanAccName(%q)=%q want %q", in, got, want)
		}
	}
}
