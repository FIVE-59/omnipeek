package system

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strconv"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var torrentExt = map[string]bool{".torrent": true}

// TorrentPreviewer 解析 .torrent（bencode），列出名称、总大小和文件清单。
type TorrentPreviewer struct{}

func NewTorrentPreviewer() *TorrentPreviewer { return &TorrentPreviewer{} }

func (p *TorrentPreviewer) ID() string    { return "torrent" }
func (p *TorrentPreviewer) Priority() int { return 100 }

func (p *TorrentPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && torrentExt[req.Ext]
}

func (p *TorrentPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取种子")
	}
	page, err := buildTorrentHTML(data)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成种子预览失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func buildTorrentHTML(data []byte) (string, error) {
	v, err := decodeBencode(data)
	if err != nil {
		return "", support.ErrRead("种子解析失败")
	}
	root, ok := v.(map[string]any)
	if !ok {
		return "", support.ErrRead("不是合法的 .torrent")
	}
	info, ok := root["info"].(map[string]any)
	if !ok {
		return "", support.ErrRead("种子里没有 info")
	}

	name := toString(info["name"])
	var files [][2]string
	var total int64

	if arr, ok := info["files"].([]any); ok {
		for _, item := range arr {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			size := toInt(m["length"])
			total += size
			parts, _ := m["path"].([]any)
			var pp []string
			for _, p := range parts {
				pp = append(pp, toString(p))
			}
			files = append(files, [2]string{strings.Join(pp, "/"), support.HumanBytes(size)})
		}
	} else {
		size := toInt(info["length"])
		total = size
		files = append(files, [2]string{name, support.HumanBytes(size)})
	}

	trackers := ""
	if a := toString(root["announce"]); a != "" {
		trackers = `<div class="row"><span>Tracker</span><span>` + html.EscapeString(a) + `</span></div>`
	}
	comment := ""
	if c := toString(root["comment"]); c != "" {
		comment = `<div class="row"><span>备注</span><span>` + html.EscapeString(c) + `</span></div>`
	}

	var fileRows strings.Builder
	for i, f := range files {
		if i >= 500 {
			fileRows.WriteString(`<tr><td colspan="2">…（只显示前 500 个）</td></tr>`)
			break
		}
		fileRows.WriteString(`<tr><td>` + html.EscapeString(f[0]) + `</td><td class="sz">` + f[1] + `</td></tr>`)
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:900px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:16px 20px;}
.h{font-size:16px;font-weight:600;margin:0 0 10px;overflow-wrap:anywhere;}
.row{display:flex;gap:12px;padding:4px 0;border-top:1px solid var(--line);}
.row span:first-child{width:76px;flex:none;color:var(--sub);}
.row span:last-child{overflow-wrap:anywhere;}
table{border-collapse:collapse;width:100%;margin-top:12px;font-size:12px;}
th,td{border-bottom:1px solid var(--line);padding:5px 8px;text-align:left;}
td.sz{text-align:right;white-space:nowrap;color:var(--sub);}
th{color:var(--sub);font-weight:600;}
</style></head><body><div id="wrap"><div class="card">
<div class="h">` + html.EscapeString(name) + `</div>
<div class="row"><span>总大小</span><span>` + support.HumanBytes(total) + `</span></div>
<div class="row"><span>文件数</span><span>` + strconv.Itoa(len(files)) + `</span></div>` + trackers + comment + `
<table><thead><tr><th>文件</th><th style="text-align:right">大小</th></tr></thead><tbody>` + fileRows.String() + `</tbody></table>
</div></div></body></html>`, nil
}

// ---------------------------------------------------------------- bencode

type bdecoder struct {
	b []byte
	i int
}

func decodeBencode(data []byte) (any, error) {
	d := &bdecoder{b: data}
	v, err := d.parse()
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (d *bdecoder) parse() (any, error) {
	if d.i >= len(d.b) {
		return nil, fmt.Errorf("eof")
	}
	switch c := d.b[d.i]; {
	case c == 'i':
		d.i++
		start := d.i
		for d.i < len(d.b) && d.b[d.i] != 'e' {
			d.i++
		}
		if d.i >= len(d.b) {
			return nil, fmt.Errorf("bad int")
		}
		n, err := strconv.ParseInt(string(d.b[start:d.i]), 10, 64)
		d.i++
		if err != nil {
			return nil, err
		}
		return n, nil
	case c == 'l':
		d.i++
		var arr []any
		for d.i < len(d.b) && d.b[d.i] != 'e' {
			v, err := d.parse()
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		d.i++
		return arr, nil
	case c == 'd':
		d.i++
		m := map[string]any{}
		for d.i < len(d.b) && d.b[d.i] != 'e' {
			k, err := d.parse()
			if err != nil {
				return nil, err
			}
			v, err := d.parse()
			if err != nil {
				return nil, err
			}
			m[toString(k)] = v
		}
		d.i++
		return m, nil
	case c >= '0' && c <= '9':
		start := d.i
		for d.i < len(d.b) && d.b[d.i] != ':' {
			d.i++
		}
		if d.i >= len(d.b) {
			return nil, fmt.Errorf("bad string")
		}
		n, err := strconv.Atoi(string(d.b[start:d.i]))
		d.i++
		if err != nil || n < 0 || d.i+n > len(d.b) {
			return nil, fmt.Errorf("bad string len")
		}
		s := string(d.b[d.i : d.i+n])
		d.i += n
		return s, nil
	}
	return nil, fmt.Errorf("unknown token %q", d.b[d.i])
}

func toString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func toInt(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	}
	return 0
}
