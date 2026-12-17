package structured

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildXMindHTML(t *testing.T) {
	content := `[{"title":"Sheet 1","rootTopic":{"title":"根","children":{"attached":[{"title":"子1"},{"title":"子2","children":{"attached":[{"title":"孙"}]}}]}}}]`
	dir := t.TempDir()
	path := filepath.Join(dir, "a.xmind")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("content.json")
	_, _ = w.Write([]byte(content))
	_ = zw.Close()
	_ = f.Close()

	page, err := buildXMindHTML(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"根", "子1", "孙", "Sheet 1"} {
		if !strings.Contains(page, want) {
			t.Fatalf("xmind html missing %q", want)
		}
	}
}

func TestLegacyXMind(t *testing.T) {
	content := `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
<xmap-content xmlns="urn:xmind:xmap:xmlns:content:2.0">
<sheet id="s1"><title>旧版表</title>
<topic id="t0"><title>根节点</title>
<children><topics type="attached">
<topic id="t1"><title>子节点</title></topic>
</topics></children>
</topic></sheet>
</xmap-content>`
	dir := t.TempDir()
	path := filepath.Join(dir, "old.xmind")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("content.xml")
	_, _ = w.Write([]byte(content))
	_ = zw.Close()
	_ = f.Close()

	page, err := buildXMindHTML(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"旧版表", "根节点", "子节点"} {
		if !strings.Contains(page, want) {
			t.Fatalf("legacy xmind missing %q", want)
		}
	}
}
