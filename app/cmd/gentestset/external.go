package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// 有些归档格式只能用系统自带工具现造：cab（makecab）、iso/cpio（bsdtar）。
// 工具不存在或失败时返回 err，生成器会把该条目标成 skip。
// 注意：这三类工具会写入时间戳，所以不像其它格式那样字节级幂等。

func makecabSample(path string) (string, string, error) {
	dir := filepath.Dir(path)
	src := filepath.Join(dir, "cab-payload.txt")
	if err := writeFile(src, []byte("OmniPeek cab sample\n")); err != nil {
		return "", "", err
	}
	defer os.Remove(src)

	out, err := exec.Command("makecab", "/D", "CompressionType=LZX", src, path).CombinedOutput()
	if err != nil {
		return "", "", &toolError{Tool: "makecab", Out: string(out), Err: err}
	}
	if !fileExists(path) {
		return "", "", &toolError{Tool: "makecab", Out: string(out)}
	}
	return "ok", "makecab 生成（LZX）", nil
}

func tarFormatSample(path, format string) (string, string, error) {
	dir := filepath.Dir(path)
	tmp := filepath.Join(dir, "tar-payload")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return "", "", err
	}
	defer os.RemoveAll(tmp)
	if err := writeFile(filepath.Join(tmp, "hello.txt"), []byte("OmniPeek archive sample\n")); err != nil {
		return "", "", err
	}

	out, err := exec.Command(bsdtarPath(), "--format="+format, "-cf", path, "-C", tmp, "hello.txt").CombinedOutput()
	if err != nil {
		return "", "", &toolError{Tool: "tar --format " + format, Out: string(out), Err: err}
	}
	if !fileExists(path) {
		return "", "", &toolError{Tool: "tar --format " + format, Out: string(out)}
	}
	return "ok", "bsdtar 生成（" + format + "）", nil
}

type toolError struct {
	Tool string
	Out  string
	Err  error
}

func (e *toolError) Error() string {
	msg := strings.TrimSpace(e.Out)
	if len(msg) > 200 {
		msg = msg[:200]
	}
	if e.Err != nil {
		return e.Tool + ": " + e.Err.Error() + " " + msg
	}
	return e.Tool + ": 没有生成文件 " + msg
}

// bsdtarPath 必须用系统自带的 tar（libarchive），Git 自带的是 GNU tar，
// 不认识 iso9660/cpio 这些 --format。
func bsdtarPath() string {
	if root := os.Getenv("SystemRoot"); root != "" {
		p := filepath.Join(root, "System32", "tar.exe")
		if fileExists(p) {
			return p
		}
	}
	return "tar"
}
