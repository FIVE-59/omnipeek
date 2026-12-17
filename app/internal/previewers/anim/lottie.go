package anim

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var lottieExt = map[string]bool{".lottie": true, ".tgs": true}

// LottiePreviewer 处理 dotLottie（.lottie，zip）和 Telegram 动画（.tgs，gzip JSON）。
type LottiePreviewer struct{}

func NewLottiePreviewer() *LottiePreviewer { return &LottiePreviewer{} }

func (p *LottiePreviewer) ID() string    { return "lottie" }
func (p *LottiePreviewer) Priority() int { return 100 }

func (p *LottiePreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && lottieExt[req.Ext]
}

func (p *LottiePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取动画")
	}
	jsonData, err := extractLottieJSON(req.Path, data)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache(jsonData, ".json")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成动画数据失败")
	}
	return preview.Result{Kind: preview.KindLottie, URL: u, Meta: map[string]string{"lottie": "1"}}, nil
}

func extractLottieJSON(path string, data []byte) ([]byte, error) {
	if strings.EqualFold(pathExt(path), ".tgs") {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, support.ErrRead("TGS 解压失败")
		}
		defer zr.Close()
		out, err := io.ReadAll(io.LimitReader(zr, 32<<20))
		if err != nil {
			return nil, support.ErrRead("TGS 解压失败")
		}
		return out, nil
	}

	// .lottie = zip，取第一个 animations/*.json
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, support.ErrRead("dotLottie 解析失败")
	}
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		if strings.HasSuffix(name, ".json") {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			out, _ := io.ReadAll(io.LimitReader(rc, 32<<20))
			rc.Close()
			if len(out) > 0 {
				return out, nil
			}
		}
	}
	return nil, errors.New("dotLottie 里没有动画 JSON")
}

func pathExt(p string) string {
	if i := strings.LastIndexByte(p, '.'); i >= 0 {
		return p[i:]
	}
	return ""
}
