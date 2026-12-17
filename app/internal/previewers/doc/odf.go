package doc

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var odfExt = map[string]string{
	".odt": "text", ".ott": "text", ".fodt": "text",
	".ods": "sheet", ".ots": "sheet", ".fods": "sheet",
	".odp": "slides", ".otp": "slides", ".fodp": "slides",
}

// ODFPreviewer 读 ODF 文档（odt/ods/odp），把正文/表格/页面转成 HTML。
type ODFPreviewer struct{}

func NewODFPreviewer() *ODFPreviewer { return &ODFPreviewer{} }

func (p *ODFPreviewer) ID() string    { return "odf" }
func (p *ODFPreviewer) Priority() int { return 100 }

func (p *ODFPreviewer) CanHandle(req preview.Request) bool {
	if req.IsDir {
		return false
	}
	_, ok := odfExt[req.Ext]
	return ok
}

func (p *ODFPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	// 扁平 ODF（.fodt/.fods/.fodp）本身就是 XML，不是 zip；只有打包式 ODF 才校验容器头
	switch req.Ext {
	case ".fodt", ".fods", ".fodp":
	default:
		if !support.LooksZip(req.Path) {
			return preview.Result{}, support.ErrRead("这不是有效的 ODF 文档（zip 结构损坏，可能保存不完整或只是改了扩展名）")
		}
	}
	content, err := readODFContent(req.Path, req.Ext)
	if err != nil {
		return preview.Result{}, err
	}
	body, err := odfBodyHTML(content)
	if err != nil {
		return preview.Result{}, support.ErrRead("ODF 内容解析失败")
	}
	page := buildODFHTML(req.Name, body)
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成 ODF 预览失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func readODFContent(path, ext string) ([]byte, error) {
	switch ext {
	case ".fodt", ".fods", ".fodp":
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, support.ErrRead("无法读取 ODF")
		}
		return b, nil
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, support.ErrRead("无法读取 ODF")
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "content.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, support.ErrRead("无法读取 ODF 内容")
			}
			defer rc.Close()
			return io.ReadAll(io.LimitReader(rc, 32<<20))
		}
	}
	return nil, support.ErrRead("ODF 缺少 content.xml")
}

type odfOpen struct {
	depth int
	tag   string
}

func odfBodyHTML(content []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(content))
	var b strings.Builder
	var stack []odfOpen
	depth := 0

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			open, closeTag := odfTag(t)
			if open != "" {
				b.WriteString(open)
				if closeTag != "" {
					stack = append(stack, odfOpen{depth, closeTag})
				}
			}
		case xml.EndElement:
			if len(stack) > 0 && stack[len(stack)-1].depth == depth {
				b.WriteString(stack[len(stack)-1].tag)
				stack = stack[:len(stack)-1]
			}
			depth--
		case xml.CharData:
			s := string(t)
			if strings.TrimSpace(s) == "" && len(stack) == 0 {
				continue
			}
			b.WriteString(html.EscapeString(s))
		}
	}
	return b.String(), nil
}

func odfTag(t xml.StartElement) (string, string) {
	switch t.Name.Local {
	case "h":
		lvl := odfAttr(t, "outline-level")
		if lvl == "" {
			lvl = "1"
		}
		if len(lvl) > 1 {
			lvl = lvl[:1]
		}
		return "<h" + lvl + ">", "</h" + lvl + ">"
	case "p":
		return "<p>", "</p>"
	case "span":
		return "<span>", "</span>"
	case "a":
		href := odfAttr(t, "href")
		return `<a href="` + html.EscapeString(href) + `">`, "</a>"
	case "line-break":
		return "<br>", ""
	case "tab":
		return "&emsp;", ""
	case "s":
		n := 1
		if v := odfAttr(t, "c"); v != "" {
			fmt.Sscan(v, &n)
		}
		if n > 8 {
			n = 8
		}
		return strings.Repeat("&nbsp;", n), ""
	case "list":
		return "<ul>", "</ul>"
	case "list-item":
		return "<li>", "</li>"
	case "table":
		name := odfAttr(t, "name")
		if name != "" {
			return `<div class="sheet">` + html.EscapeString(name) + `</div><table class="odf">`, "</table>"
		}
		return `<table class="odf">`, "</table>"
	case "table-row":
		return "<tr>", "</tr>"
	case "table-cell":
		span := odfAttr(t, "number-columns-repeated")
		if span != "" && span != "1" {
			return `<td colspan="` + html.EscapeString(span) + `">`, "</td>"
		}
		return "<td>", "</td>"
	case "covered-table-cell":
		return "", ""
	case "page":
		return `<section class="slide">`, "</section>"
	case "frame":
		return `<div class="frame">`, "</div>"
	case "title":
		return `<div class="slide-title">`, "</div>"
	}
	return "", ""
}

func odfAttr(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func buildODFHTML(name, body string) string {
	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:14px/1.7 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:900px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:26px 32px;}
h1,h2,h3,h4{line-height:1.3;margin:1.1em 0 .5em;}
p{margin:.6em 0;}
table.odf{border-collapse:collapse;margin:.8em 0;font-size:13px;}
table.odf td{border:1px solid var(--line);padding:5px 9px;vertical-align:top;}
.sheet{font-size:12px;color:var(--sub);margin-top:14px;}
section.slide{border:1px solid var(--line);border-radius:10px;padding:18px 22px;margin:12px 0;}
.slide-title{font-size:20px;font-weight:600;margin-bottom:8px;}
a{color:#007aff;}
</style></head><body><div id="wrap"><div class="card">` + body + `</div></div></body></html>`
}
