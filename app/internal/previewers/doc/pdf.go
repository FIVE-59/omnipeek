package doc

import (
	"bytes"
	"context"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

type PDFPreviewer struct{}

func NewPDFPreviewer() *PDFPreviewer { return &PDFPreviewer{} }

func (p *PDFPreviewer) ID() string    { return "pdf" }
func (p *PDFPreviewer) Priority() int { return 90 }

func (p *PDFPreviewer) CanHandle(req preview.Request) bool {
	return req.Ext == ".pdf" || bytes.HasPrefix(req.Magic, []byte("%PDF"))
}

func (p *PDFPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法提供 PDF 文件")
	}
	return preview.Result{Kind: preview.KindPDF, MIME: "application/pdf", URL: u}, nil
}
