package system

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"image"
	"image/png"
	"os"
	"strings"

	"OmniPeek/internal/preview"

	"OmniPeek/internal/previewers/support"
	"github.com/suyashkumar/dicom"
	"github.com/suyashkumar/dicom/pkg/frame"
	"github.com/suyashkumar/dicom/pkg/tag"
)

var dicomExt = map[string]bool{".dcm": true, ".dicom": true, ".acr": true}

// DICOMPreviewer 解析医学影像（未压缩像素），显示首帧 + 元信息。
type DICOMPreviewer struct{}

func NewDICOMPreviewer() *DICOMPreviewer { return &DICOMPreviewer{} }

func (p *DICOMPreviewer) ID() string    { return "dicom" }
func (p *DICOMPreviewer) Priority() int { return 100 }

func (p *DICOMPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && dicomExt[req.Ext]
}

func (p *DICOMPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	if req.Size > 512<<20 {
		return preview.Result{}, support.ErrTooLarge("DICOM 超过 512 MB，暂不预览")
	}
	page, err := buildDICOMPage(req.Path)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成 DICOM 预览失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func buildDICOMPage(path string) (string, error) {
	if _, err := os.Stat(path); err != nil {
		return "", support.ErrRead("无法读取 DICOM")
	}
	// 解析时把帧收下来；只渲染第一帧，其余丢弃
	ch := make(chan *frame.Frame, 8)
	var first *frame.Frame
	drained := make(chan struct{})
	go func() {
		for f := range ch {
			if first == nil {
				first = f
			}
		}
		close(drained)
	}()

	ds, err := dicom.ParseFile(path, ch)
	// ParseFile 结束时会自己 close(ch)
	<-drained
	if err != nil {
		return "", support.ErrRead("DICOM 解析失败")
	}

	rows := dicomInt(&ds, tag.Rows)
	cols := dicomInt(&ds, tag.Columns)
	bits := dicomInt(&ds, tag.BitsAllocated)
	samples := dicomInt(&ds, tag.SamplesPerPixel)
	photo := dicomString(&ds, tag.PhotometricInterpretation)

	var pngData []byte
	if first != nil {
		if img, err := first.GetImage(); err == nil {
			pngData = encodePNG(img)
		}
	}

	imageTag := `<div class="note">这张 DICOM 的像素数据是压缩格式或非标准编码，暂只显示元信息。</div>`
	if len(pngData) > 0 {
		if u, err := support.ServeCache(pngData, ".png"); err == nil {
			imageTag = `<div class="imgwrap"><img src="` + u + `" alt="DICOM"></div>`
		}
	}

	meta := [][2]string{
		{"患者", dicomString(&ds, tag.PatientName)},
		{"患者 ID", dicomString(&ds, tag.PatientID)},
		{"检查", dicomString(&ds, tag.StudyDescription)},
		{"序列", dicomString(&ds, tag.SeriesDescription)},
		{"设备", dicomString(&ds, tag.Modality)},
		{"尺寸", fmt.Sprintf("%d × %d", cols, rows)},
		{"位深", fmt.Sprintf("%d bit", bits)},
		{"采样", fmt.Sprintf("%d", samples)},
		{"光度", photo},
	}

	var rowsHTML strings.Builder
	for _, r := range meta {
		if strings.TrimSpace(r[1]) == "" || strings.TrimSpace(r[1]) == "0" {
			continue
		}
		rowsHTML.WriteString(`<div class="row"><span>` + html.EscapeString(r[0]) + `</span><span>` + html.EscapeString(r[1]) + `</span></div>`)
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:980px;margin:0 auto 12px;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:16px 20px;}
.imgwrap{background:#000;border-radius:10px;display:grid;place-items:center;padding:8px;margin-bottom:14px;}
.imgwrap img{max-width:100%;max-height:70vh;image-rendering:auto;}
.row{display:flex;gap:12px;padding:4px 0;border-top:1px solid var(--line);}
.row:first-of-type{border-top:0;}
.row span:first-child{width:86px;flex:none;color:var(--sub);}
.row span:last-child{overflow-wrap:anywhere;}
.note{color:var(--sub);padding:10px 0;}
</style></head><body><div id="wrap"><div class="card">` + imageTag + rowsHTML.String() + `</div></div></body></html>`, nil
}

func dicomString(ds *dicom.Dataset, t tag.Tag) string {
	e, err := ds.FindElementByTagNested(t)
	if err != nil || e == nil {
		return ""
	}
	s := strings.TrimSpace(e.Value.String())
	return s
}

func dicomInt(ds *dicom.Dataset, t tag.Tag) (out int) {
	e, err := ds.FindElementByTagNested(t)
	if err != nil || e == nil {
		return 0
	}
	defer func() {
		if r := recover(); r != nil {
			out = 0
		}
	}()
	vals := dicom.MustGetInts(e.Value)
	if len(vals) == 0 {
		return 0
	}
	return vals[0]
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
