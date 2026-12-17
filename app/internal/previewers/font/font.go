package font

import (
	"context"
	"strings"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var fontExt = map[string]bool{
	".ttf": true, ".otf": true, ".ttc": true, ".woff": true, ".woff2": true,
}

type FontPreviewer struct{}

func NewFontPreviewer() *FontPreviewer { return &FontPreviewer{} }

func (p *FontPreviewer) ID() string    { return "font" }
func (p *FontPreviewer) Priority() int { return 100 }

func (p *FontPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && fontExt[req.Ext]
}

func (p *FontPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法读取字体文件")
	}
	return preview.Result{
		Kind: preview.KindFont,
		URL:  u,
		Meta: map[string]string{"format": strings.ToUpper(strings.TrimPrefix(req.Ext, "."))},
	}, nil
}
