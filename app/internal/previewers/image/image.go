package image

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"image/png"
	"io"
	"os"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"

	"OmniPeek/internal/previewers/support"
	"golang.org/x/image/tiff"
)

type ImagePreviewer struct{}

func NewImagePreviewer() *ImagePreviewer { return &ImagePreviewer{} }

func (p *ImagePreviewer) ID() string    { return "image" }
func (p *ImagePreviewer) Priority() int { return 100 }

func (p *ImagePreviewer) CanHandle(req preview.Request) bool {
	_, ok := support.ImageMIME[req.Ext]
	return ok
}

func (p *ImagePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	mime := support.ImageMIME[req.Ext]

	// 普通图片直接走 /local/<token>，别整成 base64 塞进 JSON：
	// 大图能省掉一次 1/3 体积的拷贝和几 MB 的 IPC。
	if req.Ext != ".tif" && req.Ext != ".tiff" && req.Ext != ".svgz" {
		if req.Size > 256<<20 {
			return preview.Result{}, support.ErrTooLarge("图片超过 256 MB，暂不预览")
		}
		if u := localfiles.Register(req.Path); u != "" {
			return preview.Result{Kind: preview.KindImage, MIME: mime, URL: u}, nil
		}
	}

	const max = 64 * 1024 * 1024
	if req.Size > max {
		return preview.Result{}, support.ErrTooLarge("图片超过 64 MB，暂不预览")
	}
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("读取图片失败")
	}

	switch req.Ext {
	case ".svgz":
		// gzip 过的 SVG，解压后按 SVG 显示
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return preview.Result{}, support.ErrRead("SVGZ 解压失败")
		}
		raw, err := io.ReadAll(io.LimitReader(zr, max))
		zr.Close()
		if err != nil {
			return preview.Result{}, support.ErrRead("SVGZ 解压失败")
		}
		data = raw
		mime = "image/svg+xml"

	case ".tif", ".tiff":
		// Chromium 不认 TIFF，解成 PNG 再给前端
		img, err := tiff.Decode(bytes.NewReader(data))
		if err != nil {
			return preview.Result{}, support.ErrRead("TIFF 解码失败")
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return preview.Result{}, support.ErrRead("TIFF 转换失败")
		}
		data = buf.Bytes()
		mime = "image/png"
	}

	return preview.Result{
		Kind:    preview.KindImage,
		MIME:    mime,
		DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data),
	}, nil
}
