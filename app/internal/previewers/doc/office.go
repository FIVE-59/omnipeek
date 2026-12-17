package doc

import (
	"context"
	"errors"
	"time"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/office"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// OfficePreviewer 用本机 Office 把 doc/docx/xls/xlsx/ppt/pptx 导出成 PDF，
// 再交给 PDF 查看器显示。
type OfficePreviewer struct{}

func NewOfficePreviewer() *OfficePreviewer { return &OfficePreviewer{} }

func (p *OfficePreviewer) ID() string    { return "office" }
func (p *OfficePreviewer) Priority() int { return 95 }

// Timeout 冷启动 Word/Excel/PowerPoint 可能要好几百毫秒到几秒，给足预算
func (p *OfficePreviewer) Timeout() time.Duration { return 60 * time.Second }

func (p *OfficePreviewer) CanHandle(req preview.Request) bool {
	if req.IsDir {
		return false
	}
	// .dot 可能是 Graphviz 图（文本），别当 Word 模板
	if req.Ext == ".dot" && support.LooksText(req.Magic, req.Size) {
		return false
	}
	return office.KindOf(req.Ext) != ""
}

func (p *OfficePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	type outcome struct {
		pdf string
		err error
	}
	ch := make(chan outcome, 1)
	go func() {
		pdf, err := office.Convert(req.Path)
		ch <- outcome{pdf, err}
	}()

	select {
	case <-ctx.Done():
		return preview.Result{}, errors.New("转换超时：文档较大或 Office 没有响应")
	case out := <-ch:
		if out.err != nil {
			return preview.Result{}, out.err
		}
		u := localfiles.Register(out.pdf)
		if u == "" {
			return preview.Result{}, support.ErrRead("无法提供转换后的 PDF")
		}
		return preview.Result{
			Kind: preview.KindPDF,
			MIME: "application/pdf",
			URL:  u,
			Meta: map[string]string{"office": string(office.KindOf(req.Ext))},
		}, nil
	}
}
