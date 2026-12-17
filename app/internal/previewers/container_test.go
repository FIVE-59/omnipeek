package previewers

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"OmniPeek/internal/preview"
)

// TestEmptyFileState：0 字节文件不管什么扩展名都要进「空文件」状态，
// 不能再把前端库的 "End of data reached ... Corrupted zip ?" 抛给用户。
func TestEmptyFileState(t *testing.T) {
	dir := t.TempDir()
	svc := preview.NewService(preview.NewRegistry(All()...))

	for _, name := range []string{"empty.docx", "empty.xlsx", "empty.epub", "empty.png", "empty.txt"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		res := svc.Render(context.Background(), p)
		if res.Error != "" {
			t.Fatalf("%s: 0 字节不该报错，得到 %q", name, res.Error)
		}
		if res.Meta["empty"] != "1" {
			t.Fatalf("%s: 期望 meta.empty=1，得到 %+v", name, res.Meta)
		}
		if res.Kind != preview.KindText {
			t.Fatalf("%s: 期望 kind=text，得到 %q", name, res.Kind)
		}
	}
}

// TestCorruptContainers：扩展名是 docx/xlsx/epub/odf/xmind 但内容不是 zip 时，
// 要给出中文的可操作提示，而不是底层库的英文异常。
func TestCorruptContainers(t *testing.T) {
	dir := t.TempDir()
	svc := preview.NewService(preview.NewRegistry(All()...))

	cases := map[string]string{
		"broken.docx":  "Word",
		"broken.xlsx":  "Excel",
		"broken.epub":  "EPUB",
		"broken.odt":   "ODF",
		"broken.xmind": "XMind",
	}
	for name, want := range cases {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("definitely not a zip container"), 0o644); err != nil {
			t.Fatal(err)
		}
		res := svc.Render(context.Background(), p)
		if res.Error == "" {
			t.Fatalf("%s: 期望报错", name)
		}
		if !strings.Contains(res.Error, "不是有效") || !strings.Contains(res.Error, want) {
			t.Fatalf("%s: 错误信息不够友好：%q", name, res.Error)
		}
	}
}
