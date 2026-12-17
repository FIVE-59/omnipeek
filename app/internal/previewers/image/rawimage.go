package image

import (
	"context"
	"io"
	"os"
	"time"

	"OmniPeek/embedded"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
	"OmniPeek/internal/shellthumb"
)

// RAW / PSD / AI：不解全图，先抽容器里内嵌的 JPEG/PNG 预览图，速度是毫秒级。
var rawPreviewExt = map[string]bool{
	".cr2": true, ".cr3": true, ".nef": true, ".nrw": true, ".arw": true,
	".sr2": true, ".srf": true, ".srw": true, ".raf": true, ".orf": true,
	".rw2": true, ".rwl": true, ".rwz": true, ".pef": true, ".ptx": true,
	".3fr": true, ".fff": true, ".iiq": true, ".cap": true, ".eip": true,
	".x3f": true, ".raw": true, ".dng": true, ".r3d": true, ".pxn": true,
	".k25": true, ".kdc": true,
	".psd": true, ".psb": true, ".pdd": true, ".psdt": true,
	".ai": true, ".ait": true,
}

type RawImagePreviewer struct{}

func NewRawImagePreviewer() *RawImagePreviewer { return &RawImagePreviewer{} }

func (p *RawImagePreviewer) ID() string    { return "rawimage" }
func (p *RawImagePreviewer) Priority() int { return 102 }

func (p *RawImagePreviewer) Timeout() time.Duration { return 20 * time.Second }

func (p *RawImagePreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && rawPreviewExt[req.Ext]
}

func (p *RawImagePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	const max = 512 << 20
	if req.Size > max {
		return preview.Result{}, support.ErrTooLarge("文件超过 512 MB，暂不提取内嵌预览")
	}
	f, err := os.Open(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取文件")
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, max))
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取文件")
	}

	if jpg := embedded.LargestJPEG(data); len(jpg) > 0 {
		u, err := support.ServeCache(jpg, ".jpg")
		if err == nil {
			return preview.Result{Kind: preview.KindImage, MIME: "image/jpeg", URL: u, Meta: map[string]string{"embedded": "1"}}, nil
		}
	}
	if pngData := embedded.LargestPNG(data); len(pngData) > 0 {
		u, err := support.ServeCache(pngData, ".png")
		if err == nil {
			return preview.Result{Kind: preview.KindImage, MIME: "image/png", URL: u, Meta: map[string]string{"embedded": "1"}}, nil
		}
	}

	// 没有内嵌预览图就试试系统缩略图（PSD 扩展、RAW 扩展）
	if pngData, err := shellthumb.Render(req.Path, 1024); err == nil {
		if u, err := support.ServeCache(pngData, ".png"); err == nil {
			return preview.Result{Kind: preview.KindImage, MIME: "image/png", URL: u, Meta: map[string]string{"shell": "1"}}, nil
		}
	}
	return preview.Result{}, support.ErrRead("没有找到内嵌预览图（装系统 RAW/PSD 扩展后可显示缩略图）")
}

// 系统有解码器就能显示的图片（HEIC/WMF/EMF/JXR/JP2…）
var systemImageExt = map[string]bool{
	".heic": true, ".heif": true, ".wmf": true, ".emf": true,
	".jxr": true, ".wdp": true, ".jp2": true, ".j2k": true,
	".dds": true, ".exr": true, ".hdr": true, ".tga": true,
	".pcx": true, ".qoi": true, ".pnm": true, ".pbm": true,
	".pgm": true, ".ppm": true, ".xbm": true, ".xpm": true,
	".icns": true, ".mpo": true, ".clip": true,
}

type SystemImagePreviewer struct{}

func NewSystemImagePreviewer() *SystemImagePreviewer { return &SystemImagePreviewer{} }

func (p *SystemImagePreviewer) ID() string    { return "systemimage" }
func (p *SystemImagePreviewer) Priority() int { return 101 }

func (p *SystemImagePreviewer) Timeout() time.Duration { return 20 * time.Second }

func (p *SystemImagePreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && systemImageExt[req.Ext]
}

func (p *SystemImagePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	pngData, err := shellthumb.Render(req.Path, 1024)
	if err != nil {
		return preview.Result{}, support.ErrRead(err.Error())
	}
	u, err := support.ServeCache(pngData, ".png")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成缩略图失败")
	}
	return preview.Result{Kind: preview.KindImage, MIME: "image/png", URL: u, Meta: map[string]string{"shell": "1"}}, nil
}
