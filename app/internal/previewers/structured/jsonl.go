package structured

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var jsonlExt = map[string]bool{".jsonl": true, ".ndjson": true}

// JSONLPreviewer 把 JSON Lines 每行一条列成卡片（可展开格式化后的 JSON）。
type JSONLPreviewer struct{}

func NewJSONLPreviewer() *JSONLPreviewer { return &JSONLPreviewer{} }

func (p *JSONLPreviewer) ID() string    { return "jsonl" }
func (p *JSONLPreviewer) Priority() int { return 61 }

func (p *JSONLPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && jsonlExt[req.Ext]
}

func (p *JSONLPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	const max = 16 << 20
	if req.Size > max {
		return preview.Result{}, support.ErrTooLarge("JSONL 超过 16 MB，暂不预览")
	}
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取 JSONL")
	}
	page := buildJSONLHTML(req.Name, data)
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成 JSONL 预览失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func buildJSONLHTML(name string, data []byte) string {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var body strings.Builder
	shown := 0
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if shown >= 200 {
			body.WriteString(`<div class="more">只显示前 200 条</div>`)
			break
		}
		shown++

		var pretty bytes.Buffer
		err := json.Indent(&pretty, []byte(line), "", "  ")
		ok := err == nil
		text := pretty.String()
		if !ok {
			text = line
		}
		if len(text) > 16*1024 {
			text = text[:16*1024] + "\n…（截断）"
		}

		summary := line
		if len(summary) > 90 {
			summary = summary[:90] + "…"
		}
		badge := ""
		if !ok {
			badge = `<span class="bad">无效 JSON</span>`
		}

		fmt.Fprintf(&body, `<details%s><summary><span class="n">#%d</span> %s %s</summary><pre>%s</pre></details>`,
			openAttr(shown), i+1, badge, html.EscapeString(summary), html.EscapeString(text))
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);--code:#f6f6f8;--accent:#007aff;}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);--code:#242426;--accent:#4c9aff;}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:960px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:12px 18px;}
.h{font-size:15px;font-weight:600;margin:4px 0 10px;}
details{border-bottom:1px solid var(--line);padding:7px 0;}
details:last-child{border-bottom:0;}
summary{cursor:pointer;font-family:Consolas,"Cascadia Mono",monospace;font-size:12px;overflow-wrap:anywhere;}
.n{color:var(--sub);margin-right:6px;}
.bad{color:#d70015;font-family:inherit;margin-right:6px;}
pre{background:var(--code);padding:10px 12px;border-radius:8px;overflow:auto;font-family:Consolas,monospace;font-size:12px;}
.more{color:var(--sub);font-size:12px;padding-top:8px;}
</style></head><body><div id="wrap"><div class="card"><div class="h">` + html.EscapeString(name) + ` · ` + fmt.Sprint(shown) + ` 条</div>` + body.String() + `</div></div></body></html>`
}

func openAttr(n int) string {
	if n == 1 {
		return " open"
	}
	return ""
}
