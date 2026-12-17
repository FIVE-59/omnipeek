package mail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"regexp"
	"strings"

	"OmniPeek/internal/preview"

	"OmniPeek/internal/previewers/support"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// EMLPreviewer 解析 .eml / .emlx，输出一张 HTML 邮件页（正文 + 附件列表）。
type EMLPreviewer struct{}

func NewEMLPreviewer() *EMLPreviewer { return &EMLPreviewer{} }

func (p *EMLPreviewer) ID() string    { return "eml" }
func (p *EMLPreviewer) Priority() int { return 100 }

func (p *EMLPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && (req.Ext == ".eml" || req.Ext == ".emlx")
}

func (p *EMLPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取邮件")
	}
	// .emlx：第一行是字节数，后面才是 RFC822
	if req.Ext == ".emlx" {
		if i := bytes.IndexByte(data, '\n'); i > 0 && i < 32 {
			data = data[i+1:]
		}
	}
	msg, err := parseEML(data)
	if err != nil {
		return preview.Result{}, support.ErrRead("邮件解析失败")
	}
	page := buildEmailHTML(msg)
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成邮件预览失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u, Meta: map[string]string{"eml": "1"}}, nil
}

type emailMsg struct {
	Subject     string
	From        string
	To          string
	Date        string
	Text        string
	HTML        string
	Attachments []string
}

func parseEML(data []byte) (*emailMsg, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	m := &emailMsg{
		Subject: decodeMIMEHeader(msg.Header.Get("Subject")),
		From:    decodeMIMEHeader(msg.Header.Get("From")),
		To:      decodeMIMEHeader(msg.Header.Get("To")),
		Date:    msg.Header.Get("Date"),
	}

	mediaType, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "" {
		walkParts(multipart.NewReader(msg.Body, params["boundary"]), m, 0)
	} else {
		body, _ := io.ReadAll(io.LimitReader(msg.Body, 8<<20))
		body = decodeTransfer(body, msg.Header.Get("Content-Transfer-Encoding"))
		s := decodeCharset(body, params["charset"])
		if mediaType == "text/html" {
			m.HTML = s
		} else {
			m.Text = s
		}
	}
	return m, nil
}

func walkParts(r *multipart.Reader, m *emailMsg, depth int) {
	if depth > 6 {
		return
	}
	for {
		part, err := r.NextPart()
		if err != nil {
			return
		}
		disp, dparams, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		mediaType, params, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))

		if disp == "attachment" || dparams["filename"] != "" {
			name := decodeMIMEHeader(dparams["filename"])
			if name == "" {
				name = "attachment"
			}
			buf, _ := io.ReadAll(io.LimitReader(part, 1<<20))
			m.Attachments = append(m.Attachments, fmt.Sprintf("%s (%s)", name, support.HumanBytes(int64(len(buf)))))
			continue
		}

		if strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "" {
			walkParts(multipart.NewReader(part, params["boundary"]), m, depth+1)
			continue
		}

		body, _ := io.ReadAll(io.LimitReader(part, 8<<20))
		body = decodeTransfer(body, part.Header.Get("Content-Transfer-Encoding"))
		s := decodeCharset(body, params["charset"])
		switch mediaType {
		case "text/html":
			if m.HTML == "" {
				m.HTML = s
			}
		case "text/plain":
			if m.Text == "" {
				m.Text = s
			}
		}
	}
}

func decodeTransfer(b []byte, enc string) []byte {
	switch strings.ToLower(strings.TrimSpace(enc)) {
	case "base64":
		out := make([]byte, base64.StdEncoding.DecodedLen(len(b)))
		n, err := base64.StdEncoding.Decode(out, b)
		if err == nil {
			return out[:n]
		}
	case "quoted-printable":
		if out, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(b))); err == nil {
			return out
		}
	}
	return b
}

func decodeCharset(b []byte, charset string) string {
	cs := strings.ToLower(strings.TrimSpace(charset))
	switch cs {
	case "", "utf-8", "us-ascii":
		return string(b)
	case "gbk", "gb2312", "gb18030", "x-gbk":
		if out, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), b); err == nil {
			return string(out)
		}
	}
	return string(b)
}

func decodeMIMEHeader(s string) string {
	if s == "" {
		return ""
	}
	dec := &mime.WordDecoder{CharsetReader: func(charset string, input io.Reader) (io.Reader, error) {
		b, err := io.ReadAll(io.LimitReader(input, 1<<20))
		if err != nil {
			return nil, err
		}
		return strings.NewReader(decodeCharset(b, charset)), nil
	}}
	if out, err := dec.DecodeHeader(s); err == nil {
		return out
	}
	return s
}

var (
	dangerTags = []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script[^>]*>.*?</script\s*>`),
		regexp.MustCompile(`(?is)<iframe[^>]*>.*?</iframe\s*>`),
		regexp.MustCompile(`(?is)<object[^>]*>.*?</object\s*>`),
		regexp.MustCompile(`(?is)<embed[^>]*/?>`),
		regexp.MustCompile(`(?is)<form[^>]*>.*?</form\s*>`),
	}
	reDangerSelfClose = regexp.MustCompile(`(?is)</?(script|iframe|object|embed|form)[^>]*>`)
	reLinkMeta        = regexp.MustCompile(`(?is)<(link|meta|base)[^>]*>`)
	reOnAttr          = regexp.MustCompile(`(?i)\son\w+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	reJSURL           = regexp.MustCompile(`(?i)(href|src)\s*=\s*("|')\s*javascript:[^"']*("|')`)
)

func sanitizeEmailHTML(s string) string {
	for _, re := range dangerTags {
		s = re.ReplaceAllString(s, "")
	}
	s = reDangerSelfClose.ReplaceAllString(s, "")
	s = reLinkMeta.ReplaceAllString(s, "")
	s = reOnAttr.ReplaceAllString(s, ` data-removed="1"`)
	s = reJSURL.ReplaceAllString(s, `$1="#"`)
	return s
}

func buildEmailHTML(m *emailMsg) string {
	body := ""
	if strings.TrimSpace(m.HTML) != "" {
		body = `<div class="mailbody">` + sanitizeEmailHTML(m.HTML) + `</div>`
	} else {
		body = `<pre class="mailtext">` + html.EscapeString(m.Text) + `</pre>`
	}

	att := ""
	if len(m.Attachments) > 0 {
		var b strings.Builder
		b.WriteString(`<div class="att"><div class="att-t">附件（` + fmt.Sprint(len(m.Attachments)) + `）</div><ul>`)
		for _, a := range m.Attachments {
			b.WriteString(`<li>` + html.EscapeString(a) + `</li>`)
		}
		b.WriteString(`</ul></div>`)
		att = b.String()
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);--accent:#007aff;}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);--accent:#4c9aff;}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:14px/1.65 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:900px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);overflow:hidden;}
.head{padding:16px 20px;border-bottom:1px solid var(--line);}
.subj{font-size:17px;font-weight:600;margin:0 0 8px;}
.meta{font-size:12px;color:var(--sub);line-height:1.7;}
.meta b{color:var(--text);font-weight:500;}
.body{padding:18px 20px;}
.mailtext{white-space:pre-wrap;font-family:inherit;margin:0;}
.mailbody img{max-width:100%;}
.att{padding:12px 20px 18px;border-top:1px solid var(--line);font-size:13px;color:var(--sub);}
.att-t{font-weight:600;color:var(--text);margin-bottom:6px;}
.att ul{margin:0;padding-left:18px;}
</style></head><body><div id="wrap"><div class="card">
<div class="head">
<div class="subj">` + html.EscapeString(m.Subject) + `</div>
<div class="meta"><div><b>发件人：</b>` + html.EscapeString(m.From) + `</div>
<div><b>收件人：</b>` + html.EscapeString(m.To) + `</div>
<div><b>时间：</b>` + html.EscapeString(m.Date) + `</div></div>
</div>
<div class="body">` + body + `</div>
` + att + `
</div></div></body></html>`
}
