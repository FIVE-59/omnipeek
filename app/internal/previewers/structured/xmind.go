package structured

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"html"
	"io"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var xmindExt = map[string]bool{".xmind": true}

type XMindPreviewer struct{}

func NewXMindPreviewer() *XMindPreviewer { return &XMindPreviewer{} }

func (p *XMindPreviewer) ID() string    { return "xmind" }
func (p *XMindPreviewer) Priority() int { return 100 }

func (p *XMindPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && xmindExt[req.Ext]
}

func (p *XMindPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	if !support.LooksZip(req.Path) {
		return preview.Result{}, support.ErrRead("这不是有效的 XMind 文件（zip 结构损坏，可能保存不完整或只是改了扩展名）")
	}
	page, err := buildXMindHTML(req.Path)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成思维导图失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

type xmTopic struct {
	Title    string `json:"title"`
	Children *struct {
		Attached []xmTopic `json:"attached"`
	} `json:"children"`
}

type xmSheet struct {
	Title     string  `json:"title"`
	RootTopic xmTopic `json:"rootTopic"`
}

type mindNode struct {
	Title    string
	Children []*mindNode
}

type mindSheet struct {
	Title string
	Root  *mindNode
}

func buildXMindHTML(path string) (string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", support.ErrRead("无法读取 XMind")
	}
	defer zr.Close()

	var js, xmlData []byte
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		if name == "content.json" || name == "content.xml" {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			buf, _ := io.ReadAll(io.LimitReader(rc, 32<<20))
			rc.Close()
			if name == "content.json" {
				js = buf
			} else {
				xmlData = buf
			}
		}
	}

	var sheets []mindSheet
	if len(js) > 0 {
		var raw []xmSheet
		if err := json.Unmarshal(js, &raw); err != nil {
			return "", support.ErrRead("XMind 内容解析失败")
		}
		for _, s := range raw {
			sheets = append(sheets, mindSheet{Title: s.Title, Root: topicToNode(&s.RootTopic)})
		}
	} else if len(xmlData) > 0 {
		sheets, err = parseXMindXML(xmlData)
		if err != nil {
			return "", support.ErrRead("旧版 XMind 解析失败")
		}
	} else {
		return "", support.ErrRead("XMind 缺少 content.json/content.xml")
	}

	var body strings.Builder
	for _, s := range sheets {
		if s.Title != "" {
			body.WriteString(`<div class="sheet">` + html.EscapeString(s.Title) + `</div>`)
		}
		if s.Root != nil {
			body.WriteString(`<ul class="tree">`)
			renderMindNode(s.Root, &body)
			body.WriteString(`</ul>`)
		}
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);--accent:#007aff;}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);--accent:#4c9aff;}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:14px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:900px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:18px 22px;}
.sheet{font-size:12px;color:var(--sub);margin:6px 0 10px;}
ul.tree{list-style:none;margin:0;padding-left:16px;border-left:1px solid var(--line);}
ul.tree li{margin:3px 0;}
ul.tree li>span{display:inline-block;padding:2px 8px;border-radius:7px;background:rgba(120,120,128,.1);}
ul.tree>li>span{background:rgba(0,122,255,.14);color:var(--accent);font-weight:600;}
</style></head><body><div id="wrap"><div class="card">` + body.String() + `</div></div></body></html>`, nil
}

func topicToNode(t *xmTopic) *mindNode {
	if t == nil {
		return nil
	}
	n := &mindNode{Title: t.Title}
	if t.Children != nil {
		for i := range t.Children.Attached {
			if c := topicToNode(&t.Children.Attached[i]); c != nil {
				n.Children = append(n.Children, c)
			}
		}
	}
	return n
}

func renderMindNode(n *mindNode, b *strings.Builder) {
	b.WriteString(`<li><span>` + html.EscapeString(n.Title) + `</span>`)
	if len(n.Children) > 0 {
		b.WriteString(`<ul class="tree">`)
		for _, c := range n.Children {
			renderMindNode(c, b)
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</li>`)
}

// parseXMindXML 解析 XMind 8（content.xml）里的 sheet/topic 树。
func parseXMindXML(data []byte) ([]mindSheet, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var sheets []mindSheet
	var cur *mindSheet
	var stack []*mindNode
	inTitle := false
	var title strings.Builder

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "sheet":
				cur = &mindSheet{}
			case "topic":
				if cur == nil {
					continue
				}
				n := &mindNode{}
				if len(stack) == 0 {
					cur.Root = n
				} else {
					p := stack[len(stack)-1]
					p.Children = append(p.Children, n)
				}
				stack = append(stack, n)
			case "title":
				inTitle = true
				title.Reset()
			}
		case xml.CharData:
			if inTitle {
				title.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "title":
				if inTitle {
					inTitle = false
					if len(stack) > 0 {
						stack[len(stack)-1].Title = strings.TrimSpace(title.String())
					} else if cur != nil {
						cur.Title = strings.TrimSpace(title.String())
					}
				}
			case "topic":
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			case "sheet":
				if cur != nil {
					sheets = append(sheets, *cur)
					cur = nil
				}
			}
		}
	}
	return sheets, nil
}
