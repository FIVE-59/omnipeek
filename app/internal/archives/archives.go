// Package archives 读取常见压缩包（zip/7z/rar/tar 系列）并提供单条目解压。
package archives

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bodgit/sevenzip"
	"github.com/klauspost/compress/zstd"
	"github.com/nwaples/rardecode/v2"
	"github.com/pierrec/lz4/v4"
	"github.com/ulikunitz/xz"
	"github.com/ulikunitz/xz/lzma"
)

// Entry 压缩包里的一个条目。
type Entry struct {
	Name    string
	Size    int64
	ModTime time.Time
	IsDir   bool
}

const maxExtract = 1 << 30 // 单条目最大 1GB

// IsSupported 按文件名判断是否支持。
func IsSupported(name string) bool {
	return formatOf(name) != ""
}

func formatOf(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.HasSuffix(l, ".tar.gz"), strings.HasSuffix(l, ".tgz"):
		return "tgz"
	case strings.HasSuffix(l, ".tar.bz2"), strings.HasSuffix(l, ".tbz2"), strings.HasSuffix(l, ".tbz"):
		return "tbz2"
	case strings.HasSuffix(l, ".tar.xz"), strings.HasSuffix(l, ".txz"):
		return "txz"
	case strings.HasSuffix(l, ".tar.zst"), strings.HasSuffix(l, ".tzst"):
		return "tzst"
	case strings.HasSuffix(l, ".tar"):
		return "tar"
	case strings.HasSuffix(l, ".zip"),
		strings.HasSuffix(l, ".apk"), strings.HasSuffix(l, ".jar"),
		strings.HasSuffix(l, ".war"), strings.HasSuffix(l, ".ear"),
		strings.HasSuffix(l, ".nupkg"), strings.HasSuffix(l, ".snupkg"),
		strings.HasSuffix(l, ".vsix"), strings.HasSuffix(l, ".whl"),
		strings.HasSuffix(l, ".egg"), strings.HasSuffix(l, ".cbz"),
		strings.HasSuffix(l, ".xpi"):
		return "zip"
	case strings.HasSuffix(l, ".7z"):
		return "7z"
	case strings.HasSuffix(l, ".rar"):
		return "rar"
	case strings.HasSuffix(l, ".cb7"):
		return "7z"
	case strings.HasSuffix(l, ".cbr"):
		return "rar"
	case strings.HasSuffix(l, ".cbt"):
		return "tar"
	case strings.HasSuffix(l, ".deb"):
		return "ar"
	case strings.HasSuffix(l, ".gz"), strings.HasSuffix(l, ".gzip"):
		return "gz"
	case strings.HasSuffix(l, ".bz2"):
		return "bz2"
	case strings.HasSuffix(l, ".xz"):
		return "xz"
	case strings.HasSuffix(l, ".zst"):
		return "zst"
	case strings.HasSuffix(l, ".lzma"):
		return "lzma"
	case strings.HasSuffix(l, ".lz4"):
		return "lz4"
	// 这些交给本机 7-Zip CLI 兜底
	case strings.HasSuffix(l, ".cab"), strings.HasSuffix(l, ".iso"),
		strings.HasSuffix(l, ".lzh"), strings.HasSuffix(l, ".lha"),
		strings.HasSuffix(l, ".cpio"), strings.HasSuffix(l, ".xar"),
		strings.HasSuffix(l, ".wim"):
		return "7zcli"
	}
	return ""
}

// List 列出压缩包内容（不递归、不读取数据）。
func List(p string) ([]Entry, error) {
	switch formatOf(p) {
	case "zip":
		r, err := zip.OpenReader(p)
		if err != nil {
			return nil, err
		}
		defer r.Close()
		out := make([]Entry, 0, len(r.File))
		for _, f := range r.File {
			out = append(out, Entry{
				Name:    f.Name,
				Size:    int64(f.UncompressedSize64),
				ModTime: f.Modified,
				IsDir:   f.FileInfo().IsDir(),
			})
		}
		return out, nil

	case "7z":
		r, err := sevenzip.OpenReader(p)
		if err != nil {
			return nil, err
		}
		defer r.Close()
		out := make([]Entry, 0, len(r.File))
		for _, f := range r.File {
			out = append(out, Entry{
				Name:    f.Name,
				Size:    int64(f.UncompressedSize),
				ModTime: f.Modified,
				IsDir:   f.Attributes&0x10 != 0 || strings.HasSuffix(f.Name, "/"),
			})
		}
		return out, nil

	case "rar":
		files, err := rardecode.List(p)
		if err != nil {
			return nil, err
		}
		out := make([]Entry, 0, len(files))
		for _, f := range files {
			out = append(out, Entry{
				Name:    f.Name,
				Size:    f.UnPackedSize,
				ModTime: f.ModificationTime,
				IsDir:   f.IsDir,
			})
		}
		return out, nil

	case "tar", "tgz", "tbz2", "txz", "tzst":
		return listTar(p)

	case "gz", "bz2", "xz", "zst", "lzma", "lz4":
		st, _ := os.Stat(p)
		size := int64(-1)
		var mt time.Time
		if st != nil {
			mt = st.ModTime()
		}
		name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		return []Entry{{Name: name, Size: size, ModTime: mt}}, nil

	case "ar":
		return listAR(p)

	case "7zcli":
		return list7z(p)
	}
	return nil, errors.New("不支持的压缩包格式")
}

func listTar(p string) ([]Entry, error) {
	r, closeFn, err := openTar(p)
	if err != nil {
		return nil, err
	}
	defer closeFn()

	tr := tar.NewReader(r)
	var out []Entry
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		out = append(out, Entry{
			Name:    hdr.Name,
			Size:    hdr.Size,
			ModTime: hdr.ModTime,
			IsDir:   hdr.Typeflag == tar.TypeDir,
		})
	}
	return out, nil
}

func openTar(p string) (io.Reader, func(), error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	closeFn := func() { f.Close() }

	switch formatOf(p) {
	case "tgz":
		zr, err := gzip.NewReader(f)
		if err != nil {
			closeFn()
			return nil, nil, err
		}
		return zr, func() { zr.Close(); closeFn() }, nil
	case "tbz2":
		return bzip2.NewReader(f), closeFn, nil
	case "txz":
		xr, err := xz.NewReader(f)
		if err != nil {
			closeFn()
			return nil, nil, err
		}
		return xr, closeFn, nil
	case "tzst":
		zr, err := zstd.NewReader(f)
		if err != nil {
			closeFn()
			return nil, nil, err
		}
		return zr, func() { zr.Close(); closeFn() }, nil
	}
	return f, closeFn, nil
}

// Extract 把 name 解压到 root 下，返回落盘路径。
func Extract(p, name, root string) (string, error) {
	rel, err := safeName(name)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(root, rel)
	if fi, err := os.Stat(dest); err == nil && fi.Size() > 0 {
		return dest, nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}

	switch formatOf(p) {
	case "zip":
		return dest, extractZip(p, name, dest)
	case "7z":
		return dest, extract7z(p, name, dest)
	case "rar":
		return dest, extractRar(p, name, dest)
	case "tar", "tgz", "tbz2", "txz", "tzst":
		return dest, extractTar(p, name, dest)
	case "gz", "bz2", "xz", "zst", "lzma", "lz4":
		return dest, extractSingle(p, dest)
	case "ar":
		return dest, extractAR(p, name, dest)
	case "7zcli":
		return dest, extract7zCLI(p, name, dest)
	}
	return "", errors.New("不支持的压缩包格式")
}

// ---------------------------------------------------------------- ar (.deb)

func listAR(p string) ([]Entry, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if len(b) < 8 || string(b[:8]) != "!<arch>\n" {
		return nil, errors.New("不是 ar 归档")
	}

	pos := 8
	var out []Entry
	for pos+60 <= len(b) {
		h := b[pos : pos+60]
		rawName := strings.TrimSpace(string(h[0:16]))
		size, err := strconv.Atoi(strings.TrimSpace(string(h[48:58])))
		if err != nil || size < 0 {
			return nil, errors.New("ar 头损坏")
		}
		pos += 60
		if pos+size > len(b) {
			break
		}

		name := strings.TrimSuffix(rawName, "/")
		if name != "" && name != "/" {
			var mod int64
			if sec, err := strconv.ParseInt(strings.TrimSpace(string(h[16:28])), 10, 64); err == nil && sec > 0 {
				mod = sec
			}
			out = append(out, Entry{Name: name, Size: int64(size), ModTime: time.Unix(mod, 0)})
		}

		pos += size
		if size%2 == 1 {
			pos++
		}
	}
	return out, nil
}

func extractAR(p, name, dest string) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	if len(b) < 8 || string(b[:8]) != "!<arch>\n" {
		return errors.New("不是 ar 归档")
	}

	pos := 8
	for pos+60 <= len(b) {
		h := b[pos : pos+60]
		n := strings.TrimSuffix(strings.TrimSpace(string(h[0:16])), "/")
		size, err := strconv.Atoi(strings.TrimSpace(string(h[48:58])))
		if err != nil || size < 0 {
			break
		}
		pos += 60
		if pos+size > len(b) {
			break
		}
		if n == name {
			if int64(size) > maxExtract {
				return errors.New("条目太大（超过 1GB）")
			}
			return os.WriteFile(dest, b[pos:pos+size], 0o644)
		}
		pos += size
		if size%2 == 1 {
			pos++
		}
	}
	return fmt.Errorf("归档里没有 %s", name)
}

// ---------------------------------------------------------------- 7-Zip 兜底

func sevenZip() string {
	for _, name := range []string{"7z.exe", "7za.exe", "7zr.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range []string{
		`C:\Program Files\7-Zip\7z.exe`,
		`C:\Program Files (x86)\7-Zip\7z.exe`,
	} {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}

func list7z(p string) ([]Entry, error) {
	exe := sevenZip()
	if exe == "" {
		return nil, errors.New("预览这种压缩包需要安装 7-Zip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, "l", "-slt", "-sccUTF-8", "-pOMNIPEEK-NO", "--", p)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("读取压缩包超时")
		}
		return nil, err
	}

	var entries []Entry
	var cur Entry
	flush := func() {
		if cur.Name != "" {
			entries = append(entries, cur)
		}
		cur = Entry{}
	}

	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimRight(raw, "\r")
		if line == "" {
			flush()
			continue
		}
		k, v, ok := strings.Cut(line, " = ")
		if !ok {
			continue
		}
		switch k {
		case "Path":
			cur.Name = v
		case "Size":
			cur.Size, _ = strconv.ParseInt(v, 10, 64)
		case "Modified":
			if t, err := time.Parse("2006-01-02 15:04:05", v); err == nil {
				cur.ModTime = t
			}
		case "Folder":
			if v == "+" {
				cur.IsDir = true
			}
		}
	}
	flush()

	// 第一段是压缩包本身
	if len(entries) > 0 {
		entries = entries[1:]
	}
	return entries, nil
}

func extract7zCLI(p, name, dest string) error {
	exe := sevenZip()
	if exe == "" {
		return errors.New("解压这种压缩包需要安装 7-Zip")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, exe, "e", "-so", "-sccUTF-8", "-pOMNIPEEK-NO", "--", p, name)
	cmd.Stdout = out
	runErr := cmd.Run()
	closeErr := out.Close()
	if runErr != nil {
		os.Remove(dest)
		if ctx.Err() != nil {
			return errors.New("解压超时")
		}
		return fmt.Errorf("7-Zip 解压失败: %w", runErr)
	}
	if closeErr != nil {
		os.Remove(dest)
		return closeErr
	}
	return nil
}

func extractZip(p, name, dest string) error {
	r, err := zip.OpenReader(p)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()
		return writeLimited(dest, rc)
	}
	return fmt.Errorf("压缩包里没有 %s", name)
}

func extract7z(p, name, dest string) error {
	r, err := sevenzip.OpenReader(p)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()
		return writeLimited(dest, rc)
	}
	return fmt.Errorf("压缩包里没有 %s", name)
}

func extractRar(p, name, dest string) error {
	files, err := rardecode.List(p)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()
		return writeLimited(dest, rc)
	}
	return fmt.Errorf("压缩包里没有 %s", name)
}

func extractTar(p, name, dest string) error {
	r, closeFn, err := openTar(p)
	if err != nil {
		return err
	}
	defer closeFn()

	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Name != name {
			continue
		}
		return writeLimited(dest, tr)
	}
	return fmt.Errorf("压缩包里没有 %s", name)
}

func extractSingle(p, dest string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()

	var r io.Reader
	switch formatOf(p) {
	case "gz":
		zr, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer zr.Close()
		r = zr
	case "bz2":
		r = bzip2.NewReader(f)
	case "xz":
		xr, err := xz.NewReader(f)
		if err != nil {
			return err
		}
		r = xr
	case "zst":
		zr, err := zstd.NewReader(f)
		if err != nil {
			return err
		}
		defer zr.Close()
		r = zr
	case "lz4":
		lr := lz4.NewReader(f)
		r = lr
	case "lzma":
		lr, err := lzma.NewReader(f)
		if err != nil {
			return err
		}
		r = lr
	default:
		r = f
	}
	return writeLimited(dest, r)
}

func writeLimited(dest string, r io.Reader) error {
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(r, maxExtract+1))
	closeErr := out.Close()
	if err != nil {
		os.Remove(dest)
		return err
	}
	if closeErr != nil {
		os.Remove(dest)
		return closeErr
	}
	if n > maxExtract {
		os.Remove(dest)
		return errors.New("条目太大（超过 1GB）")
	}
	return nil
}

// safeName 把压缩包内的路径变成安全的 Windows 相对路径。
func safeName(name string) (string, error) {
	s := strings.ReplaceAll(name, "\\", "/")
	s = strings.TrimPrefix(s, "/")
	clean := path.Clean(s)
	if clean == "." || clean == "" {
		return "", errors.New("条目名为空")
	}
	if strings.HasPrefix(clean, "../") || clean == ".." || strings.Contains(clean, "/../") {
		return "", errors.New("条目路径非法")
	}
	parts := strings.Split(clean, "/")
	for i, part := range parts {
		part = strings.Map(func(r rune) rune {
			switch r {
			case '<', '>', ':', '"', '|', '?', '*', 0:
				return '_'
			}
			if r < 32 {
				return '_'
			}
			return r
		}, part)
		part = strings.TrimRight(part, " .")
		if part == "" {
			part = "_"
		}
		parts[i] = part
	}
	return filepath.Join(parts...), nil
}
