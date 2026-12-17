package text

import (
	"context"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var textNames = map[string]bool{
	".gitignore": true, ".gitattributes": true, ".gitmodules": true,
	".editorconfig": true, ".env": true, ".npmrc": true, ".yarnrc": true,
	".prettierrc": true, ".eslintrc": true, ".babelrc": true, ".dockerignore": true,
	"makefile": true, "dockerfile": true, "license": true, "readme": true,
	"changelog": true, "authors": true, "vagrantfile": true, "procfile": true,
	"cmakelists.txt": true, "cargo.toml": true, "go.mod": true, "go.sum": true,
	"requirements.txt": true, "gemfile": true, "rakefile": true, "jenkinsfile": true,
}

type TextPreviewer struct{}

func NewTextPreviewer() *TextPreviewer { return &TextPreviewer{} }

func (p *TextPreviewer) ID() string    { return "text" }
func (p *TextPreviewer) Priority() int { return 50 }

func (p *TextPreviewer) CanHandle(req preview.Request) bool {
	if support.TextExt[req.Ext] || textNames[strings.ToLower(req.Name)] {
		return true
	}
	// 没扩展名的 dotfile：.gitignore / .env.local 等
	if strings.HasPrefix(req.Name, ".") && !strings.Contains(req.Name[1:], ".") {
		return true
	}
	return support.LooksText(req.Magic, req.Size)
}

func (p *TextPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	f, err := os.Open(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("读取文本失败")
	}
	defer f.Close()

	const max = 512 * 1024
	buf := make([]byte, max)
	n, _ := f.Read(buf)

	text := support.DecodeText(buf[:n])
	meta := map[string]string{}
	if req.Size == 0 {
		meta["empty"] = "1"
	}
	if req.Size > int64(n) {
		text += "\n\n（文件已截断，仅显示前 512 KB）"
	}
	res := preview.Result{Kind: preview.KindText, Text: text, Meta: meta}

	// 源码语法高亮：只高亮前 32KB，其余原文照发（高亮成本约 1.8µs/字节）
	if req.Size <= 512*1024 && codeExt[req.Ext] {
		if h, ok := highlightCode(req.Name, text); ok {
			res.HTML = h
		}
	}
	return res, nil
}
