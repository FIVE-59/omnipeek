package system

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var certExt = map[string]bool{
	".pem": true, ".crt": true, ".cer": true, ".der": true,
	".p12": true, ".pfx": true,
}

// CertPreviewer 显示证书/密钥的结构化信息（不输出私钥内容）。
type CertPreviewer struct{}

func NewCertPreviewer() *CertPreviewer { return &CertPreviewer{} }

func (p *CertPreviewer) ID() string    { return "cert" }
func (p *CertPreviewer) Priority() int { return 100 }

func (p *CertPreviewer) CanHandle(req preview.Request) bool {
	if req.IsDir {
		return false
	}
	if certExt[req.Ext] {
		return true
	}
	// .key 可能是一把私钥（PEM），也可能是 Keynote；看内容
	if req.Ext == ".key" {
		return strings.Contains(string(req.Magic), "-----BEGIN")
	}
	return false
}

func (p *CertPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取文件")
	}
	if len(data) > 8<<20 {
		return preview.Result{}, support.ErrTooLarge("证书文件超过 8 MB")
	}
	if req.Ext == ".p12" || req.Ext == ".pfx" {
		return preview.Result{}, support.ErrRead("PKCS#12 需要密码，暂只支持 PEM/DER 证书")
	}
	page, err := buildCertHTML(data)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成证书页失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func buildCertHTML(data []byte) (string, error) {
	var cards []string

	rest := data
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type == "CERTIFICATE" {
			cert, err := x509.ParseCertificate(block.Bytes)
			if err == nil {
				cards = append(cards, certCard(cert))
				continue
			}
		}
		cards = append(cards, `<div class="card"><div class="t">`+html.EscapeString(block.Type)+`</div>
<div class="row"><span>内容</span><span>PEM 块，`+fmt.Sprint(len(block.Bytes))+` 字节（私钥内容不显示）</span></div></div>`)
	}

	if len(cards) == 0 {
		if cert, err := x509.ParseCertificate(data); err == nil {
			cards = append(cards, certCard(cert))
		} else {
			return "", support.ErrRead("无法识别这个证书/密钥格式")
		}
	}

	return `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);--accent:#007aff;}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);--accent:#4c9aff;}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:900px;margin:0 auto 12px;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:16px 20px;}
.t{font-size:16px;font-weight:600;margin-bottom:10px;overflow-wrap:anywhere;}
.badge{display:inline-block;font-size:11px;padding:2px 8px;border-radius:999px;background:rgba(0,122,255,.12);color:var(--accent);margin-left:6px;vertical-align:middle;}
.row{display:flex;gap:12px;padding:4px 0;border-top:1px solid var(--line);}
.row:first-of-type{border-top:0;}
.row span:first-child{width:92px;flex:none;color:var(--sub);}
.row span:last-child{overflow-wrap:anywhere;}
</style></head><body><div id="wrap">` + strings.Join(cards, "") + `</div></body></html>`, nil
}

func certCard(cert *x509.Certificate) string {
	sans := append([]string{}, cert.DNSNames...)
	for _, ip := range cert.IPAddresses {
		sans = append(sans, ip.String())
	}
	for _, u := range cert.URIs {
		sans = append(sans, u.String())
	}
	sanText := strings.Join(sans, ", ")
	if sanText == "" {
		sanText = "—"
	}

	now := timeNow()
	state := "有效"
	if now.After(cert.NotAfter) {
		state = "已过期"
	} else if now.Before(cert.NotBefore) {
		state = "未生效"
	}

	var b strings.Builder
	b.WriteString(`<div class="card"><div class="t">` + html.EscapeString(cert.Subject.String()) + `</div>`)
	b.WriteString(rowHTML("状态", state))
	b.WriteString(rowHTML("颁发者", cert.Issuer.String()))
	b.WriteString(rowHTML("有效期", cert.NotBefore.Format("2006-01-02 15:04")+" → "+cert.NotAfter.Format("2006-01-02 15:04")))
	b.WriteString(rowHTML("序列号", cert.SerialNumber.Text(16)))
	b.WriteString(rowHTML("公钥", fmt.Sprintf("%s %d bit", cert.PublicKeyAlgorithm, keyBits(cert))))
	b.WriteString(rowHTML("签名算法", cert.SignatureAlgorithm.String()))
	b.WriteString(rowHTML("SAN", sanText))
	b.WriteString(`</div>`)
	return b.String()
}

func rowHTML(k, v string) string {
	return `<div class="row"><span>` + html.EscapeString(k) + `</span><span>` + html.EscapeString(v) + `</span></div>`
}

func keyBits(cert *x509.Certificate) int {
	switch k := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		return k.N.BitLen()
	case *ecdsa.PublicKey:
		if k.Curve != nil && k.Curve.Params() != nil {
			return k.Curve.Params().BitSize
		}
	case ed25519.PublicKey:
		return 256
	}
	return 0
}

func defaultNow() time.Time { return time.Now() }

// 便于测试替换
var timeNow = defaultNow
