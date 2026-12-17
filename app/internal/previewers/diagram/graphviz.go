package diagram

import (
	"context"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var graphExt = map[string]bool{".dot": true, ".gv": true}

// GraphvizPreviewer 用前端 viz.js（WASM）渲染 .dot/.gv。
type GraphvizPreviewer struct{}

func NewGraphvizPreviewer() *GraphvizPreviewer { return &GraphvizPreviewer{} }

func (p *GraphvizPreviewer) ID() string    { return "graphviz" }
func (p *GraphvizPreviewer) Priority() int { return 96 }

func (p *GraphvizPreviewer) CanHandle(req preview.Request) bool {
	if req.IsDir || !graphExt[req.Ext] {
		return false
	}
	// .dot 也可能是 Word 模板（二进制），只有文本才当 Graphviz
	return support.LooksText(req.Magic, req.Size)
}

func (p *GraphvizPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法读取图表")
	}
	return preview.Result{Kind: preview.KindGraphviz, URL: u, Meta: map[string]string{"graphviz": "1"}}, nil
}
