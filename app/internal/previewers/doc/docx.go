package doc

import (
	"context"
	"errors"
	"time"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/office"
	"OmniPeek/internal/ooxmlcrypto"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// DOCXPreviewer 用前端 docx-preview 直接渲染 docx（不经过 Word，毫秒级）。
type DOCXPreviewer struct{}

func NewDOCXPreviewer() *DOCXPreviewer { return &DOCXPreviewer{} }

func (p *DOCXPreviewer) ID() string    { return "docx" }
func (p *DOCXPreviewer) Priority() int { return 99 } // 高于 office(95)

func (p *DOCXPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && (req.Ext == ".docx" || req.Ext == ".docm")
}

// Timeout 未加密走前端渲染（很快）；加密的要解密或调 Word，给足预算
func (p *DOCXPreviewer) Timeout() time.Duration { return 60 * time.Second }

func (p *DOCXPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	if !office.IsEncryptedOOXML(req.Path) {
		// 先验证 zip 结构：0 字节或下载中断的文件，不该把前端库的原始报错甩到界面上
		if !support.LooksZip(req.Path) {
			return preview.Result{}, support.ErrRead("这不是有效的 Word 文档（内容不是 zip 结构，可能保存不完整或只是改了扩展名）")
		}
		u := localfiles.Register(req.Path)
		if u == "" {
			return preview.Result{}, support.ErrRead("无法读取文档")
		}
		return preview.Result{
			Kind: preview.KindDocx,
			URL:  u,
			Meta: map[string]string{"docx": "1"},
		}, nil
	}

	// 加密的 docx：先内置解密（Agile 加密），解出来仍是 zip，前端直接排版
	pw := office.Password()
	if pw == "" {
		return preview.Result{}, support.ErrRead("文档有密码保护，请在托盘「设置」里填写 Office 密码")
	}
	plain, err := ooxmlcrypto.DecryptCached(req.Path, pw)
	if err == nil {
		if u := localfiles.Register(plain); u != "" {
			return preview.Result{
				Kind: preview.KindDocx,
				URL:  u,
				Meta: map[string]string{"docx": "1", "decrypted": "1"},
			}, nil
		}
	}
	if errors.Is(err, ooxmlcrypto.ErrWrongPassword) {
		return preview.Result{}, support.ErrRead("Office 密码不对，请在托盘「设置」里改一下")
	}

	// 不支持的加密方式（如 Standard Encryption）再用 Word 兜底
	pdf, cerr := office.Convert(req.Path)
	if cerr != nil {
		return preview.Result{}, cerr
	}
	u := localfiles.Register(pdf)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法提供转换后的 PDF")
	}
	return preview.Result{
		Kind: preview.KindPDF,
		MIME: "application/pdf",
		URL:  u,
		Meta: map[string]string{"office": "word", "encrypted": "1"},
	}, nil
}
