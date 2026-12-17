package appcore

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"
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

// IAccessible 继承 IDispatch（4 个槽位）；少写会让 GetAccName 错位调用 Invoke。
func TestIAccessibleVtableLayout(t *testing.T) {
	var v iaccessibleVtbl
	slot := unsafe.Sizeof(uintptr(0))
	if got := unsafe.Offsetof(v.GetAccName) / slot; got != 10 {
		t.Fatalf("GetAccName slot = %d, want 10", got)
	}
	if got := unsafe.Offsetof(v.GetAccRole) / slot; got != 13 {
		t.Fatalf("GetAccRole slot = %d, want 13", got)
	}
}

func TestUTF16PtrToString(t *testing.T) {
	buf := []uint16{'a', 'b', 0}
	if got := utf16PtrToString(&buf[0]); got != "ab" {
		t.Fatalf("utf16PtrToString = %q, want ab", got)
	}
	if got := utf16PtrToString(nil); got != "" {
		t.Fatalf("utf16PtrToString(nil) = %q", got)
	}
}
