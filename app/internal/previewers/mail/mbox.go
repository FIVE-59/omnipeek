package mail

import (
	"context"
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var mboxExt = map[string]bool{".mbox": true}

// MBOXPreviewer 把 mbox 里的多封邮件列成可展开的列表。
type MBOXPreviewer struct{}

func NewMBOXPreviewer() *MBOXPreviewer { return &MBOXPreviewer{} }

func (p *MBOXPreviewer) ID() string    { return "mbox" }
func (p *MBOXPreviewer) Priority() int { return 100 }

func (p *MBOXPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && mboxExt[req.Ext]
}

func (p *MBOXPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	const max = 64 << 20
	if req.Size > max {
		return preview.Result{}, support.ErrTooLarge("mbox 超过 64 MB，暂不预览")
	}
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取 mbox")
	}
	msgs := parseMBox(data)
	if len(msgs) == 0 {
		return preview.Result{}, support.ErrRead("mbox 里没有解析出邮件")
	}
	page := buildMBoxHTML(req.Name, msgs)
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成邮件列表失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

var reMBoxFrom = regexp.MustCompile(`(?m)^From [^\n]*\n`)

func parseMBox(data []byte) []*emailMsg {
	locs := reMBoxFrom.FindAllIndex(data, -1)
	var out []*emailMsg
	for i, loc := range locs {
		if len(out) >= 200 {
			break
		}
		end := len(data)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		if loc[1] >= end {
			continue
		}
		msg, err := parseEML(data[loc[1]:end])
		if err == nil {
			out = append(out, msg)
		}
	}
	return out
}

func buildMBoxHTML(name string, msgs []*emailMsg) string {
	var b strings.Builder
	for i, m := range msgs {
		open := ""
		if i == 0 {
			open = " open"
		}
		b.WriteString(`<details` + open + `><summary><b>` + html.EscapeString(m.Subject) + `</b><span class="meta">` +
			html.EscapeString(m.From) + ` · ` + html.EscapeString(m.Date) + `</span></summary><div class="body">`)
		if strings.TrimSpace(m.HTML) != "" {
			b.WriteString(`<div class="mailbody">` + sanitizeEmailHTML(m.HTML) + `</div>`)
		} else {
			text := m.Text
			if len(text) > 64*1024 {
				text = text[:64*1024] + "\n…（截断）"
			}
			b.WriteString(`<pre>` + html.EscapeString(text) + `</pre>`)
		}
		if len(m.Attachments) > 0 {
			b.WriteString(`<div class="att">附件：` + html.EscapeString(strings.Join(m.Attachments, "、")) + `</div>`)
		}
		b.WriteString(`</div></details>`)
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);--accent:#007aff;}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);--accent:#4c9aff;}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:960px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:12px 18px;}
details{border-bottom:1px solid var(--line);padding:8px 0;}
details:last-child{border-bottom:0;}
summary{cursor:pointer;}
.meta{color:var(--sub);margin-left:10px;font-size:12px;}
.body{padding:8px 2px 4px 16px;}
pre{white-space:pre-wrap;background:rgba(120,120,128,.08);padding:10px 12px;border-radius:8px;font-family:inherit;margin:6px 0;}
.mailbody img{max-width:100%;}
.att{margin-top:8px;color:var(--sub);font-size:12px;}
.h{font-size:15px;font-weight:600;margin:4px 0 8px;}
</style></head><body><div id="wrap"><div class="card"><div class="h">` + html.EscapeString(name) + ` · ` + strconv.Itoa(len(msgs)) + ` 封</div>` + b.String() + `</div></div></body></html>`
}
