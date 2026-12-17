package appcore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers"
)

// 悬停解析必须把「文件夹」也算目标：以前只返回文件，导致鼠标停在文件夹上按空格没反应。
func TestResolveDirEntryAllowsFolders(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "资料")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := resolveDirEntry(root, "资料"); got != sub {
		t.Fatalf("folder: got %q want %q", got, sub)
	}
	if got := resolveDirEntry(root, "a.txt"); got != file {
		t.Fatalf("file: got %q want %q", got, file)
	}
	// 资源管理器隐藏扩展名时，MSAA 名称只有 a
	if got := resolveDirEntry(root, "a"); got != file {
		t.Fatalf("hidden ext: got %q want %q", got, file)
	}
	if got := resolveDirEntry(root, "nope"); got != "" {
		t.Fatalf("missing entry should be empty, got %q", got)
	}
}

// 整个链路：目录 -> FolderPreviewer -> KindFolder + 条目。
func TestFolderPreviewResult(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := preview.NewService(preview.NewRegistry(previewers.All()...))
	res := svc.Render(context.Background(), root)
	if res.Error != "" {
		t.Fatalf("folder preview error: %s", res.Error)
	}
	if res.Kind != preview.KindFolder {
		t.Fatalf("kind=%q want folder", res.Kind)
	}
	if len(res.Entries) < 2 {
		t.Fatalf("entries=%d want >=2", len(res.Entries))
	}
}
