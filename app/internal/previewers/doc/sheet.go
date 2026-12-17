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

var sheetExt = map[string]bool{
	".xlsx": true, ".xlsm": true, ".xls": true, ".xlsb": true,
}

// SheetPreviewer 用前端 SheetJS 直接读表格（网格显示，不经过 Excel/PDF 分页）。
type SheetPreviewer struct{}

func NewSheetPreviewer() *SheetPreviewer { return &SheetPreviewer{} }

func (p *SheetPreviewer) ID() string    { return "sheet" }
func (p *SheetPreviewer) Priority() int { return 98 }

func (p *SheetPreviewer) Timeout() time.Duration { return 60 * time.Second }

func (p *SheetPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && sheetExt[req.Ext]
}

func (p *SheetPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	if !office.IsEncryptedOOXML(req.Path) {
		// xls 是 OLE 复合文档，其余（xlsx/xlsm/xlsb）是 zip 容器
		ok := support.LooksZip(req.Path)
		if req.Ext == ".xls" {
			ok = support.LooksOLE(req.Path)
		}
		if !ok {
			return preview.Result{}, support.ErrRead("这不是有效的 Excel 文件（结构损坏，可能保存不完整或只是改了扩展名）")
		}
		u := localfiles.Register(req.Path)
		if u == "" {
			return preview.Result{}, support.ErrRead("无法读取表格")
		}
		return preview.Result{
			Kind: preview.KindSheet,
			URL:  u,
			Meta: map[string]string{"sheet": "1"},
		}, nil
	}

	// 加密的 xlsx：内置解密后交给 SheetJS
	pw := office.Password()
	if pw == "" {
		return preview.Result{}, support.ErrRead("表格有密码保护，请在托盘「设置」里填写 Office 密码")
	}
	plain, err := ooxmlcrypto.DecryptCached(req.Path, pw)
	if err == nil {
		if u := localfiles.Register(plain); u != "" {
			return preview.Result{
				Kind: preview.KindSheet,
				URL:  u,
				Meta: map[string]string{"sheet": "1", "decrypted": "1"},
			}, nil
		}
	}
	if errors.Is(err, ooxmlcrypto.ErrWrongPassword) {
		return preview.Result{}, support.ErrRead("Office 密码不对，请在托盘「设置」里改一下")
	}

	// 不支持时用 Excel 兜底导 PDF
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
		Meta: map[string]string{"office": "excel", "encrypted": "1"},
	}, nil
}
