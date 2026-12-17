package diagram

import (
	"context"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var diagramExt = map[string]bool{".mmd": true, ".mermaid": true}

// DiagramPreviewer 用前端 mermaid 渲染 Mermaid 图。
type DiagramPreviewer struct{}

func NewDiagramPreviewer() *DiagramPreviewer { return &DiagramPreviewer{} }

func (p *DiagramPreviewer) ID() string    { return "diagram" }
func (p *DiagramPreviewer) Priority() int { return 100 }

func (p *DiagramPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && diagramExt[req.Ext]
}

func (p *DiagramPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法读取图表")
	}
	return preview.Result{Kind: preview.KindDiagram, URL: u, Meta: map[string]string{"mermaid": "1"}}, nil
}
