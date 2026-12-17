package doc

import (
	"context"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

type EPUBPreviewer struct{}

func NewEPUBPreviewer() *EPUBPreviewer { return &EPUBPreviewer{} }

func (p *EPUBPreviewer) ID() string    { return "epub" }
func (p *EPUBPreviewer) Priority() int { return 100 }

func (p *EPUBPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && req.Ext == ".epub"
}

func (p *EPUBPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	if !support.LooksZip(req.Path) {
		return preview.Result{}, support.ErrRead("这不是有效的 EPUB（zip 结构损坏，可能保存不完整或只是改了扩展名）")
	}
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法读取 EPUB 文件")
	}
	return preview.Result{Kind: preview.KindEPUB, URL: u}, nil
}
