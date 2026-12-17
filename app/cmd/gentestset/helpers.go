package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// fixedTime 让 zip/tar 的元数据稳定，重复生成得到同样的内容。
var fixedTime = time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func fileExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func relSlash(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func placeholder(name, reason string) []byte {
	return []byte(fmt.Sprintf("OmniPeek 测试集占位文件\n文件名：%s\n原因：%s\n", name, reason))
}

func skipWithPlaceholder(path, name, reason string) (string, string, error) {
	return "skip", reason, writeFile(path, placeholder(name, reason))
}

type zipEntry struct {
	Name  string
	Data  []byte
	Store bool
}

func createZip(path string, entries []zipEntry) error {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.Name, Method: zip.Deflate, Modified: fixedTime}
		if e.Store {
			h.Method = zip.Store
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := w.Write(e.Data); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return writeFile(path, buf.Bytes())
}

func copyIfExists(src, dst string) (bool, error) {
	in, err := os.Open(src)
	if err != nil {
		return false, err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return false, err
	}
	if fi.IsDir() {
		return false, fmt.Errorf("%s 是目录", src)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return false, err
	}
	out, err := os.Create(dst)
	if err != nil {
		return false, err
	}
	if _, err := out.ReadFrom(in); err != nil {
		out.Close()
		os.Remove(dst)
		return false, err
	}
	if err := out.Close(); err != nil {
		os.Remove(dst)
		return false, err
	}
	return true, nil
}

// 常见 Windows 字体/系统文件位置。
const (
	fontsDir  = `C:\Windows\Fonts`
	systemDir = `C:\Windows\System32`
)

func trimLower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
