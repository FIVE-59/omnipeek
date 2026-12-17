package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
	"github.com/ulikunitz/xz/lzma"
)

type namedData struct {
	Name string
	Data []byte
}

func archiveFiles() []namedData {
	return []namedData{
		{Name: "readme.txt", Data: []byte("OmniPeek 压缩包样本\n\n包含中文文本、JSON 与 Go 源码。\n")},
		{Name: "data.json", Data: []byte("{\n  \"name\": \"OmniPeek\",\n  \"count\": 3,\n  \"items\": [\"图片\", \"文档\", \"压缩包\"]\n}\n")},
		{Name: "src/main.go", Data: []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"你好，OmniPeek\")\n}\n")},
	}
}

func makeTar(files []namedData) ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range files {
		h := &tar.Header{
			Name:     f.Name,
			Mode:     0o644,
			Size:     int64(len(f.Data)),
			ModTime:  fixedTime,
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gzipBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Header.ModTime = fixedTime
	zw.Header.OS = 3
	if _, err := zw.Write(data); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func xzBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := xz.NewWriter(&buf)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func lzmaBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := lzma.NewWriter(&buf)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func zstdBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zstd.NewWriter(&buf)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func zipEntries(files []namedData) []zipEntry {
	out := make([]zipEntry, 0, len(files))
	for _, f := range files {
		out = append(out, zipEntry{Name: f.Name, Data: f.Data})
	}
	return out
}

func genArchive(ext, path string) (string, string, error) {
	files := archiveFiles()
	readme := files[0].Data
	switch ext {
	case "zip", "apk", "jar", "war", "ear", "nupkg", "snupkg", "vsix", "whl", "egg", "xpi", "cbz":
		note := "zip 容器（内容为通用小文件）"
		if ext != "zip" && ext != "cbz" {
			note = "别名样本：内容与 zip 相同（" + ext + " 允许使用 zip 结构）"
		}
		return "ok", note, createZip(path, zipEntries(files))

	case "tar", "cbt":
		data, err := makeTar(files)
		if err != nil {
			return "", "", err
		}
		return "ok", "tar 归档（3 个文件）", writeFile(path, data)

	case "gz", "gzip":
		data, err := gzipBytes(readme)
		if err != nil {
			return "", "", err
		}
		return "ok", "gzip 单文件", writeFile(path, data)

	case "xz":
		data, err := xzBytes(readme)
		if err != nil {
			return "", "", err
		}
		return "ok", "xz 单文件", writeFile(path, data)

	case "zst":
		data, err := zstdBytes(readme)
		if err != nil {
			return "", "", err
		}
		return "ok", "zstd 单文件", writeFile(path, data)

	case "lzma":
		data, err := lzmaBytes(readme)
		if err != nil {
			return "", "", err
		}
		return "ok", "lzma 单文件", writeFile(path, data)

	case "tgz", "tar.gz", "tar.bz2", "tbz2", "tbz", "tar.xz", "txz", "tar.zst", "tzst":
		tarData, err := makeTar(files)
		if err != nil {
			return "", "", err
		}
		switch ext {
		case "tgz", "tar.gz":
			data, err := gzipBytes(tarData)
			if err != nil {
				return "", "", err
			}
			return "ok", "tar.gz（3 个文件）", writeFile(path, data)
		case "tar.xz", "txz":
			data, err := xzBytes(tarData)
			if err != nil {
				return "", "", err
			}
			return "ok", "tar.xz（3 个文件）", writeFile(path, data)
		case "tar.zst", "tzst":
			data, err := zstdBytes(tarData)
			if err != nil {
				return "", "", err
			}
			return "ok", "tar.zst（3 个文件）", writeFile(path, data)
		default:
			if err := createCompressedWith7z(path, "bzip2", "sample.tar", tarData); err != nil {
				return skipWithPlaceholder(path, ext, "需要 7-Zip 生成 bzip2："+err.Error())
			}
			return "ok", "tar.bz2（7-Zip 生成）", nil
		}

	case "bz2":
		if err := createCompressedWith7z(path, "bzip2", "payload.txt", readme); err != nil {
			return skipWithPlaceholder(path, ext, "需要 7-Zip 生成 bzip2："+err.Error())
		}
		return "ok", "bzip2 单文件（7-Zip 生成）", nil

	case "7z", "cb7":
		if err := create7z(path); err != nil {
			return skipWithPlaceholder(path, ext, "需要 7-Zip："+err.Error())
		}
		return "ok", "7z 归档（7-Zip 生成）", nil

	case "rar", "cbr":
		return skipWithPlaceholder(path, ext, "需要 7-Zip/WinRAR 生成 rar（7-Zip 不能创建 rar）")

	case "cab":
		if err := create7zWithType(path, "Cab"); err != nil {
			return skipWithPlaceholder(path, ext, "需要 7-Zip 生成 cab（本机 NanaZip 不支持创建该格式）")
		}
		return "ok", "cab 归档（7-Zip 生成）", nil
	case "cpio":
		if err := create7zWithType(path, "Cpio"); err != nil {
			return skipWithPlaceholder(path, ext, "需要 7-Zip 生成 cpio（本机 NanaZip 不支持创建该格式）")
		}
		return "ok", "cpio 归档（7-Zip 生成）", nil
	case "wim":
		return skipWithPlaceholder(path, ext, "需要真实 WIM 样本（7-Zip 生成的 WIM 含随机 GUID，不能保证幂等）")
	case "iso":
		if err := create7zWithType(path, "Iso"); err != nil {
			return skipWithPlaceholder(path, ext, "需要 7-Zip 生成 iso（本机 NanaZip 不支持创建该格式）")
		}
		return "ok", "iso 镜像（7-Zip 生成）", nil

	case "lz4":
		return skipWithPlaceholder(path, ext, "需要 7-Zip 生成 lz4（当前 7-Zip 不支持创建 lz4）")
	case "lzh", "lha":
		return skipWithPlaceholder(path, ext, "需要真实 LZH/LHA 样本（7-Zip 只能解压）")
	case "xar":
		return skipWithPlaceholder(path, ext, "需要真实 XAR 样本（7-Zip 只能解压）")

	case "deb":
		return "ok", "ar 归档（debian-binary + data.tar）", writeFile(path, makeAR(files))
	}
	return skipWithPlaceholder(path, ext, "生成器没有该压缩格式的样本")
}

func sevenZipPath() string {
	for _, name := range []string{"7z.exe", "7za.exe", "7zr.exe", "7z"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range []string{
		`C:\Program Files\7-Zip\7z.exe`,
		`C:\Program Files (x86)\7-Zip\7z.exe`,
		`C:\Program Files\NanaZip\NanaZipC.exe`,
	} {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

func run7z(args ...string) error {
	exe := sevenZipPath()
	if exe == "" {
		return fmt.Errorf("没有找到 7-Zip")
	}
	cmd := exec.Command(exe, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("7z %v: %v: %s", args, err, trimOutput(out))
	}
	return nil
}

func trimOutput(b []byte) string {
	s := string(b)
	if len(s) > 400 {
		s = s[:400]
	}
	return s
}

// create7z 在临时目录写入样本后用 7z 打包；临时文件时间固定，输出稳定。
func create7z(out string) error {
	return withTempFiles(archiveFiles(), func(dir string) error {
		args := []string{"a", "-t7z", "-y", out}
		for _, f := range archiveFiles() {
			args = append(args, f.Name)
		}
		cmd := exec.Command(sevenZipPath(), args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %s", err, trimOutput(b))
		}
		return nil
	})
}

func create7zWithType(out, typ string) error {
	files := archiveFiles()
	return withTempFiles(files, func(dir string) error {
		args := []string{"a", "-t" + typ, "-y", out}
		for _, f := range files {
			args = append(args, f.Name)
		}
		cmd := exec.Command(sevenZipPath(), args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %s", err, trimOutput(b))
		}
		return nil
	})
}

func createCompressedWith7z(out, typ, inputName string, input []byte) error {
	dir, err := os.MkdirTemp("", "omnipetest-arc-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	inPath := filepath.Join(dir, inputName)
	if err := os.WriteFile(inPath, input, 0o644); err != nil {
		return err
	}
	_ = os.Chtimes(inPath, fixedTime, fixedTime)
	_ = os.Remove(out)
	cmd := exec.Command(sevenZipPath(), "a", "-t"+typ, "-y", out, inputName)
	cmd.Dir = dir
	b, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, trimOutput(b))
	}
	if !fileExists(out) {
		return fmt.Errorf("7z 没有生成 %s", out)
	}
	return nil
}

func withTempFiles(files []namedData, fn func(dir string) error) error {
	dir, err := os.MkdirTemp("", "omnipetest-arc-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Data, 0o644); err != nil {
			return err
		}
		_ = os.Chtimes(p, fixedTime, fixedTime)
	}
	return fn(dir)
}

// makeAR 手工拼一个最小 ar 归档（.deb 的容器格式）。
func makeAR(files []namedData) []byte {
	var buf bytes.Buffer
	buf.WriteString("!<arch>\n")
	writeMember := func(name string, data []byte) {
		hdr := fmt.Sprintf("%-16s%-12d%-6d%-6d%-8s%-10d", name, 0, 0, 0, "100644", len(data))
		buf.WriteString(hdr)
		buf.WriteString("`\n")
		buf.Write(data)
		if len(data)%2 == 1 {
			buf.WriteByte('\n')
		}
	}
	writeMember("debian-binary", []byte("2.0\n"))
	tarData, _ := makeTar(files)
	writeMember("data.tar", tarData)
	return buf.Bytes()
}

// 保留 time 引用：部分构建下归档时间常量会用到。
