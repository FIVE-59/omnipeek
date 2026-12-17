package text

import (
	"context"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var mdExt = map[string]bool{
	".md": true, ".markdown": true, ".mdx": true, ".mkd": true, ".mdwn": true,
	".mdown": true, ".mdc": true, ".qmd": true, ".rmd": true, ".rmarkdown": true,
	".apib": true, ".mdtxt": true, ".mdtext": true,
}

// MarkdownPreviewer 用前端 marked 渲染 Markdown（带 DOMPurify 清洗）。
type MarkdownPreviewer struct{}

func NewMarkdownPreviewer() *MarkdownPreviewer { return &MarkdownPreviewer{} }

func (p *MarkdownPreviewer) ID() string    { return "markdown" }
func (p *MarkdownPreviewer) Priority() int { return 60 }

func (p *MarkdownPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && mdExt[req.Ext]
}

func (p *MarkdownPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法读取 Markdown")
	}
	return preview.Result{
		Kind: preview.KindMarkdown,
		URL:  u,
		Meta: map[string]string{"markdown": "1"},
	}, nil
}
