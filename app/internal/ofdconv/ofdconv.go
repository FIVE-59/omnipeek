// Package ofdconv 用纯 Go 的 xiaoqidun/ofdgo 把 OFD 渲染成 PDF，复用现有 PDF 查看器。
//
// 选型说明：早期用的是 zc310/ofd，但它的依赖链带 LGPL-2.1（textprocessing）和
// 没有许可证文件的 scanx，对 Apache-2.0 分发有风险；ofdgo 是 Apache-2.0、
// 纯 Go、无 CGO，依赖全为 Apache/MIT/BSD/Unlicense。
package ofdconv

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/xiaoqidun/ofdgo"
)

var convertMu sync.Mutex

// Convert 返回 OFD 对应的 PDF 路径（有缓存）。
func Convert(ctx context.Context, src string) (string, error) {
	st, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}

	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", src, st.Size(), st.ModTime().UnixNano())))
	key := hex.EncodeToString(sum[:])[:32]
	pdfPath := filepath.Join(dir, key+".pdf")
	if fi, err := os.Stat(pdfPath); err == nil && fi.Size() > 0 {
		return pdfPath, nil
	}

	convertMu.Lock()
	defer convertMu.Unlock()

	if fi, err := os.Stat(pdfPath); err == nil && fi.Size() > 0 {
		return pdfPath, nil
	}

	tmp := strings.TrimSuffix(pdfPath, ".pdf") + ".tmp.pdf"
	_ = os.Remove(tmp)

	if err := renderPDF(ctx, src, tmp); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if fi, err := os.Stat(tmp); err != nil || fi.Size() == 0 {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("OFD 没有生成 PDF")
	}
	if err := os.Rename(tmp, pdfPath); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return pdfPath, nil
}

func renderPDF(ctx context.Context, src, out string) error {
	input, err := ofdgo.OpenFile(ctx, src, ofdgo.InputOptions{})
	if err != nil {
		return fmt.Errorf("打不开这个 OFD：%w", err)
	}
	defer input.Close()

	reader, err := ofdgo.NewReader(input)
	if err != nil {
		return fmt.Errorf("OFD 结构无法解析：%w", err)
	}
	defer reader.Close()

	f, err := os.Create(out)
	if err != nil {
		return err
	}
	renderer := ofdgo.NewRenderer(reader)
	renderErr := renderer.RenderToMultiPagePDF(f)
	closeErr := f.Close()
	if renderErr != nil {
		return fmt.Errorf("OFD 转 PDF 失败：%w", renderErr)
	}
	return closeErr
}

func cacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "OmniPeek", "ofd")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
