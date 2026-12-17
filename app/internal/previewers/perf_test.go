package previewers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"OmniPeek/internal/logx"
	"OmniPeek/internal/preview"
)

// TestRenderLatency 用真实预览器跑一遍常见格式，打印后端 Render 耗时。
//
//	go test ./previewers -run TestRenderLatency -v -count=1
//
// 这是「空格到首帧 100ms」里唯一能离线量的一段：窗口显示与 WebView2 绘制
// 需要在真机上按空格才能测（日志里 space->paint 那条）。
func TestRenderLatency(t *testing.T) {
	if err := logx.Init(logx.Options{Dir: t.TempDir(), Level: logx.LevelWarn}); err != nil {
		t.Logf("logx init: %v", err)
	}
	defer logx.Close()

	dir := t.TempDir()
	files := map[string]string{}
	add := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		files[name] = p
		return p
	}

	// 图片：1920×1080 PNG（走 /local，后端零拷贝）
	add("photo.png", makePNG(t, 1920, 1080))
	add("photo.tif", makePNG(t, 1200, 800)) // 扩展名决定走 TIFF 转码分支
	add("icon.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><circle cx="32" cy="32" r="30" fill="#07f"/></svg>`))

	// 文本：普通日志 / 带高亮的源码 / 大 JSON
	var logBuf bytes.Buffer
	for i := 0; i < 8000; i++ {
		fmt.Fprintf(&logBuf, "2026-12-14 10:00:00.%03d INFO [preview] render took=1.2ms kind=text cache=miss\n", i%1000)
	}
	add("app.log", logBuf.Bytes())

	var srcBuf bytes.Buffer
	srcBuf.WriteString("package demo\n\n")
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&srcBuf, "func f%d(a int) int { return a*%d + len(\"text\") }\n", i, i)
	}
	add("demo.go", srcBuf.Bytes())

	jsonBuf, _ := json.MarshalIndent(buildJSON(400), "", "  ")
	add("data.json", jsonBuf)

	// 文档：最小 docx / xlsx（后端只登记 URL，渲染在前端）
	add("doc.docx", makeDOCX(t))
	add("sheet.xlsx", makeXLSX(t))
	add("paper.pdf", makePDF())

	// 压缩包与邮件
	add("bundle.zip", makeZIP(t, 20))
	add("mail.eml", []byte("From: a@example.com\r\nTo: b@example.com\r\nSubject: latency\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nhello\r\n"))
	if b, err := os.ReadFile("testdata/sample.msg"); err == nil {
		add("mail.msg", b)
	}

	names := []string{
		"photo.png", "photo.tif", "icon.svg",
		"app.log", "demo.go", "data.json",
		"doc.docx", "sheet.xlsx", "paper.pdf",
		"bundle.zip", "mail.eml", "mail.msg",
	}

	for _, name := range names {
		path, ok := files[name]
		if !ok {
			continue
		}
		cold := measureRender(t, path)
		warm := measureRender(t, path) // 每轮新建 Service，所以这里仍是冷启动；缓存另测
		t.Logf("%-12s cold=%-8s second=%-8s", name, logx.Ms(cold), logx.Ms(warm))
	}

	// 缓存命中：同一 Service 连续两次
	svc := preview.NewService(preview.NewRegistry(All()...))
	ctx := context.Background()
	p := files["photo.png"]
	first := time.Now()
	_ = svc.Render(ctx, p)
	d1 := time.Since(first)
	second := time.Now()
	_ = svc.Render(ctx, p)
	d2 := time.Since(second)
	t.Logf("cache       miss=%-8s hit=%-8s", logx.Ms(d1), logx.Ms(d2))
}

func measureRender(t *testing.T, path string) time.Duration {
	t.Helper()
	svc := preview.NewService(preview.NewRegistry(All()...))
	start := time.Now()
	res := svc.Render(context.Background(), path)
	d := time.Since(start)
	if res.Error != "" && !strings.Contains(res.Error, "不支持") {
		t.Logf("  %s -> %s", filepath.Base(path), res.Error)
	}
	return d
}

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y += 4 {
		for x := 0; x < w; x += 4 {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 200, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func buildJSON(n int) any {
	items := make([]map[string]any, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, map[string]any{
			"id":    i,
			"name":  fmt.Sprintf("item-%d", i),
			"tags":  []string{"preview", "space", "fast"},
			"ready": i%2 == 0,
		})
	}
	return map[string]any{"version": "0.3.2", "items": items}
}

func makeDOCX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeZipFile(t, zw, "[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`)
	writeZipFile(t, zw, "_rels/.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`)
	body := strings.Repeat(`<w:p><w:r><w:t>OmniPeek latency paragraph</w:t></w:r></w:p>`, 200)
	writeZipFile(t, zw, "word/document.xml", `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`+body+`</w:body></w:document>`)
	_ = zw.Close()
	return buf.Bytes()
}

func makeXLSX(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeZipFile(t, zw, "[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/></Types>`)
	writeZipFile(t, zw, "xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheets><sheet name="Sheet1" sheetId="1"/></sheets></workbook>`)
	_ = zw.Close()
	return buf.Bytes()
}

func makePDF() []byte {
	// 最小可被阅读器接受的一页 PDF（不含字体，纯空白页）
	obj := []string{
		"1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj\n",
		"2 0 obj<< /Type /Pages /Kids [3 0 R] /Count 1 >>endobj\n",
		"3 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>endobj\n",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offset := buf.Len()
	var offsets []int
	for _, o := range obj {
		offsets = append(offsets, offset)
		buf.WriteString(o)
		offset = buf.Len()
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(obj)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(obj)+1, xref)
	return buf.Bytes()
}

func makeZIP(t *testing.T, entries int) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i < entries; i++ {
		w, err := zw.Create(fmt.Sprintf("dir%d/file%d.txt", i%4, i))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(strings.Repeat("payload ", 200)))
	}
	_ = zw.Close()
	return buf.Bytes()
}

func writeZipFile(t *testing.T, zw *zip.Writer, name, body string) {
	t.Helper()
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
}
