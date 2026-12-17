package structured

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"OmniPeek/internal/preview"

	"OmniPeek/internal/previewers/support"
	"gopkg.in/yaml.v3"
)

var structuredExt = map[string]string{
	".json": "json", ".xml": "xml", ".xbrl": "xml", ".yaml": "yaml", ".yml": "yaml",
	".cda": "xml",
}

// StructuredPreviewer 把 JSON/XML/YAML 渲染成可折叠的树（服务端生成 HTML，前端不用 JS）。
type StructuredPreviewer struct{}

func NewStructuredPreviewer() *StructuredPreviewer { return &StructuredPreviewer{} }

func (p *StructuredPreviewer) ID() string    { return "structured" }
func (p *StructuredPreviewer) Priority() int { return 61 }

func (p *StructuredPreviewer) CanHandle(req preview.Request) bool {
	if req.IsDir {
		return false
	}
	_, ok := structuredExt[req.Ext]
	return ok
}

type treeNode struct {
	Key      string
	Value    string
	Kind     string // map / seq / elem / text
	Attrs    [][2]string
	Children []*treeNode
}

func (p *StructuredPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	const max = 4 << 20
	if req.Size > max {
		return preview.Result{}, support.ErrTooLarge("结构化文件超过 4 MB，先按文本显示")
	}
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取文件")
	}

	format := structuredExt[req.Ext]
	var root *treeNode
	var parseErr error
	note := ""
	switch format {
	case "json":
		root, parseErr = jsonTree(data)
		// 常见情况：工具导出的 JSON 里 Windows 路径没转义（D:\code\temp），
		// 严格解析必然失败。这里做一次「补齐反斜杠」的容错，让树还能看，
		// 值可能有偏差，所以提示以原文为准。
		if parseErr != nil {
			if fixed, ok := repairJSONEscapes(data); ok {
				if r2, err2 := jsonTree(fixed); err2 == nil {
					root, parseErr = r2, nil
					note = "内容里的反斜杠没有转义，已自动修正后解析；具体值请以「原始文本」为准"
				}
			}
		}
	case "yaml":
		root, parseErr = yamlTree(data)
	case "xml":
		root, parseErr = xmlTree(data)
	}

	page := buildStructuredHTML(req.Name, format, root, parseErr, note, data)
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成结构化预览失败")
	}
	return preview.Result{
		Kind: preview.KindHTML,
		MIME: "text/html",
		URL:  u,
		Meta: map[string]string{"structured": format},
	}, nil
}

func jsonTree(data []byte) (*treeNode, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	count := 0
	return nodeFromValue("JSON", v, 0, &count), nil
}

// repairJSONEscapes 修补「JSON 字符串里 Windows 路径没转义」的常见问题：
// 只把不合法的转义（\c、\uffxx 之类）补成字面反斜杠，合法转义原样保留。
func repairJSONEscapes(data []byte) ([]byte, bool) {
	out := make([]byte, 0, len(data)+32)
	inStr := false
	changed := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if !inStr {
			if c == '"' {
				inStr = true
			}
			out = append(out, c)
			continue
		}
		switch c {
		case '\\':
			if i+1 >= len(data) {
				out = append(out, '\\', '\\')
				changed = true
				continue
			}
			n := data[i+1]
			switch n {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				out = append(out, c, n)
				i++
			case 'u':
				if i+5 < len(data) && isHex4(data[i+2:i+6]) {
					out = append(out, c, n)
					i++
				} else {
					out = append(out, '\\', '\\')
					changed = true
				}
			default:
				out = append(out, '\\', '\\')
				changed = true
			}
		case '"':
			inStr = false
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out, changed
}

func isHex4(b []byte) bool {
	if len(b) != 4 {
		return false
	}
	for _, c := range b {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func yamlTree(data []byte) (*treeNode, error) {
	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	count := 0
	return nodeFromValue("YAML", normalizeYAML(v), 0, &count), nil
}

func normalizeYAML(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[k] = normalizeYAML(vv)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, vv := range x {
			out[fmt.Sprint(k)] = normalizeYAML(vv)
		}
		return out
	case []any:
		for i := range x {
			x[i] = normalizeYAML(x[i])
		}
		return x
	default:
		return v
	}
}

func nodeFromValue(key string, v any, depth int, count *int) *treeNode {
	if *count > 20000 || depth > 60 {
		return &treeNode{Key: key, Value: "…（内容太多，已截断）", Kind: "text"}
	}
	*count++

	switch x := v.(type) {
	case map[string]any:
		n := &treeNode{Key: key, Kind: "map"}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			n.Children = append(n.Children, nodeFromValue(k, x[k], depth+1, count))
		}
		return n
	case []any:
		n := &treeNode{Key: key, Kind: "seq"}
		for i, item := range x {
			n.Children = append(n.Children, nodeFromValue("["+strconv.Itoa(i)+"]", item, depth+1, count))
		}
		return n
	default:
		return &treeNode{Key: key, Value: scalarString(x), Kind: "text"}
	}
}

func scalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(x)
	}
}

func xmlTree(data []byte) (*treeNode, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	root := &treeNode{Key: "(document)", Kind: "elem"}
	stack := []*treeNode{root}
	count := 0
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
			count++
			if count > 20000 {
				return root, nil
			}
			n := &treeNode{Key: t.Name.Local, Kind: "elem"}
			for _, a := range t.Attr {
				n.Attrs = append(n.Attrs, [2]string{a.Name.Local, a.Value})
			}
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, n)
			stack = append(stack, n)
		case xml.CharData:
			s := strings.TrimSpace(string(t))
			if s != "" {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, &treeNode{Key: "#text", Value: s, Kind: "text"})
			}
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return root, nil
}

func buildStructuredHTML(name, format string, root *treeNode, parseErr error, note string, raw []byte) string {
	var tree strings.Builder
	if root != nil {
		renderTree(root, 0, &tree)
	}
	if note != "" {
		fmt.Fprintf(&tree, `<div class="note">%s</div>`, html.EscapeString(note))
	}
	if parseErr != nil {
		fmt.Fprintf(&tree, `<div class="note" title="%s">这段内容不是严格合法的 %s，已按原文显示</div>`,
			html.EscapeString(parseErr.Error()), strings.ToUpper(format))
	}

	rawText := string(raw)
	if len(rawText) > 256*1024 {
		rawText = rawText[:256*1024] + "\n\n…（只显示前 256 KB）"
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);--accent:#007aff;--code:#f6f6f8;--key:#7c3aed;--str:#1a7f37;--num:#0550ae;}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);--accent:#4c9aff;--code:#242426;--key:#c4a7ff;--str:#7ee787;--num:#79c0ff;}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:1000px;margin:0 auto 12px;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:16px 20px;}
.h{font-size:15px;font-weight:600;margin:0 0 10px;}
.h span{font-weight:400;color:var(--sub);margin-left:8px;font-size:12px;}
details{margin-left:14px;}
details>summary{cursor:pointer;list-style:none;padding:1px 0;}
details>summary::-webkit-details-marker{display:none;}
details>summary::before{content:"▸";display:inline-block;width:14px;color:var(--sub);}
details[open]>summary::before{content:"▾";}
.k{color:var(--key);}
.meta{color:var(--sub);margin-left:6px;font-size:12px;}
.v{font-family:Consolas,"Cascadia Mono",monospace;white-space:pre-wrap;overflow-wrap:anywhere;margin-left:6px;}
.v.s{color:var(--str);}
.v.n{color:var(--num);}
.row{padding:1px 0 1px 14px;}
.err{color:#d70015;background:rgba(215,0,21,.08);padding:8px 12px;border-radius:8px;margin-bottom:10px;}
.note{color:var(--sub);background:rgba(120,120,128,.10);padding:8px 12px;border-radius:8px;margin:0 0 10px;font-size:12px;}
pre{background:var(--code);padding:12px 14px;border-radius:10px;overflow:auto;font-family:Consolas,monospace;font-size:12px;}
</style></head><body><div id="wrap">
<div class="card"><div class="h">` + html.EscapeString(name) + `<span>` + strings.ToUpper(format) + `</span></div>` + tree.String() + `</div>
<div class="card"><details><summary class="h" style="margin:0">原始文本</summary><pre>` + html.EscapeString(rawText) + `</pre></details></div>
</div></body></html>`
}

func renderTree(n *treeNode, depth int, b *strings.Builder) {
	switch n.Kind {
	case "map", "seq", "elem":
		label := html.EscapeString(n.Key)
		meta := ""
		switch n.Kind {
		case "map":
			meta = fmt.Sprintf("{%d}", len(n.Children))
		case "seq":
			meta = fmt.Sprintf("[%d]", len(n.Children))
		case "elem":
			meta = ""
		}
		if len(n.Attrs) > 0 {
			var ab strings.Builder
			for _, a := range n.Attrs {
				ab.WriteString(` <span class="k">` + html.EscapeString(a[0]) + `</span>=<span class="v s">` + html.EscapeString(a[1]) + `</span>`)
			}
			meta += ab.String()
		}
		open := ""
		if depth == 0 {
			open = " open"
		}
		fmt.Fprintf(b, `<details%s><summary><span class="k">%s</span>%s</summary>`, open, label, meta)
		for _, c := range n.Children {
			renderTree(c, depth+1, b)
		}
		b.WriteString(`</details>`)
	default:
		cls := "v"
		v := n.Value
		if v == "null" || v == "true" || v == "false" {
			cls = "v n"
		} else if _, err := strconv.ParseFloat(v, 64); err == nil {
			cls = "v n"
		} else if n.Key == "#text" {
			cls = "v s"
		}
		fmt.Fprintf(b, `<div class="row"><span class="k">%s</span><span class="%s">%s</span></div>`,
			html.EscapeString(n.Key), cls, html.EscapeString(v))
	}
}
