package archives

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/pierrec/lz4/v4"
)

// 列条目 -> 解压单个条目 -> 内容正确（用户点压缩包里的文件就是这条链路）。
func TestZipListAndExtract(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "bundle.zip")

	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("dir/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("hello from zip")); err != nil {
		t.Fatal(err)
	}
	if _, err := zw.Create("empty/"); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if !IsSupported(zipPath) {
		t.Fatal("zip 应该被支持")
	}

	entries, err := List(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("没有列出任何条目")
	}
	found := false
	for _, e := range entries {
		if e.Name == "dir/hello.txt" {
			found = true
			if e.IsDir {
				t.Fatal("文件条目被标成目录")
			}
			if e.Size == 0 {
				t.Fatal("条目大小应为 15")
			}
		}
	}
	if !found {
		t.Fatalf("没找到 dir/hello.txt，条目：%+v", entries)
	}

	out, err := Extract(zipPath, "dir/hello.txt", filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hello from zip" {
		t.Fatalf("解压内容 = %q", b)
	}

	// 不存在的条目要报错，而不是返回空文件
	if _, err := Extract(zipPath, "nope.txt", filepath.Join(dir, "out2")); err == nil {
		t.Fatal("解压不存在的条目应该报错")
	}
}

// lz4 是单文件压缩流：列出一个条目，解压后内容一致。
func TestLZ4SingleStream(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt.lz4")

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := lz4.NewWriter(f)
	if _, err := zw.Write([]byte("lz4 round trip")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if !IsSupported(path) {
		t.Fatal("lz4 应该被支持")
	}
	entries, err := List(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "note.txt" {
		t.Fatalf("条目不对：%+v", entries)
	}

	out, err := Extract(path, entries[0].Name, filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "lz4 round trip" {
		t.Fatalf("内容 = %q", b)
	}
}
