package doc

import (
	"context"
	"time"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/ofdconv"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// OFDPreviewer 把 OFD 转成 PDF 再显示（纯 Go，无需额外运行时）。
type OFDPreviewer struct{}

func NewOFDPreviewer() *OFDPreviewer { return &OFDPreviewer{} }

func (p *OFDPreviewer) ID() string    { return "ofd" }
func (p *OFDPreviewer) Priority() int { return 94 }

func (p *OFDPreviewer) Timeout() time.Duration { return 30 * time.Second }

func (p *OFDPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && req.Ext == ".ofd"
}

func (p *OFDPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	pdf, err := ofdconv.Convert(ctx, req.Path)
	if err != nil {
		return preview.Result{}, err
	}
	u := localfiles.Register(pdf)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法提供转换后的 PDF")
	}
	return preview.Result{
		Kind: preview.KindPDF,
		MIME: "application/pdf",
		URL:  u,
		Meta: map[string]string{"ofd": "1"},
	}, nil
}
