package ofdconv

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/xiaoqidun/ofdgo"
)

// 用 ofdgo 的编辑器造一份真实 OFD（一页 + 一段文字），再走 Convert 渲染成 PDF。
// 这样不依赖外部样本，也能验证「打开 → 解析 → 渲染 → 缓存」整条链。
func makeSampleOFD(t *testing.T, path string) {
	t.Helper()

	editor := ofdgo.NewEditor()
	defer editor.Close()
	editor.Info.Title = "OmniPeek OFD 测试"

	page, err := editor.AddPage(210, 297)
	if err != nil {
		t.Fatalf("AddPage: %v", err)
	}

	// 有系统字体就写段文字；没有就只画一个矩形，同样能验证渲染管线
	if fontPath := firstExisting(
		`C:\Windows\Fonts\arial.ttf`,
		`C:\Windows\Fonts\segoeui.ttf`,
		`C:\Windows\Fonts\msyh.ttf`,
	); fontPath != "" {
		data, err := os.ReadFile(fontPath)
		if err == nil {
			if fontID, err := editor.AddFont(ofdgo.FontFile{Data: data}, 0); err == nil {
				_, _ = editor.AddText(page, ofdgo.Box{X: 20, Y: 20, W: 170, H: 15}, "OmniPeek OFD sample", fontID, 6)
			}
		}
	}

	out, err := ofdgo.NewFileOutput(path)
	if err != nil {
		t.Fatalf("NewFileOutput: %v", err)
	}
	if _, err := editor.SaveAs(context.Background(), out, ofdgo.WriteOptions{}); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
}

func firstExisting(paths ...string) string {
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func TestConvertGeneratedOFD(t *testing.T) {
	dir := t.TempDir()
	ofdPath := filepath.Join(dir, "sample.ofd")
	makeSampleOFD(t, ofdPath)

	if st, err := os.Stat(ofdPath); err != nil || st.Size() == 0 {
		t.Fatalf("示例 OFD 没生成：%v", err)
	}

	pdf, err := Convert(context.Background(), ofdPath)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	b, err := os.ReadFile(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 5 || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("输出不是 PDF：%q", b[:min(8, len(b))])
	}

	// 第二次应命中缓存（同一路径）
	pdf2, err := Convert(context.Background(), ofdPath)
	if err != nil || pdf2 != pdf {
		t.Fatalf("缓存未命中：%q / %v", pdf2, err)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
