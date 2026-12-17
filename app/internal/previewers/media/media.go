package media

import (
	"context"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var videoMIME = map[string]string{
	".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/quicktime",
	".mkv": "video/x-matroska", ".webm": "video/webm", ".avi": "video/x-msvideo",
	".flv": "video/x-flv", ".ts": "video/mp2t", ".m2ts": "video/mp2t",
	".wmv": "video/x-ms-wmv", ".rmvb": "application/vnd.rn-realmedia",
}

var audioMIME = map[string]string{
	".mp3": "audio/mpeg", ".flac": "audio/flac", ".wav": "audio/wav",
	".aac": "audio/aac", ".m4a": "audio/mp4", ".ogg": "audio/ogg",
	".opus": "audio/ogg", ".wma": "audio/x-ms-wma",
}

type MediaPreviewer struct{}

func NewMediaPreviewer() *MediaPreviewer { return &MediaPreviewer{} }

func (p *MediaPreviewer) ID() string    { return "media" }
func (p *MediaPreviewer) Priority() int { return 70 }

func (p *MediaPreviewer) CanHandle(req preview.Request) bool {
	if req.Ext == ".ts" {
		return support.LooksMPEGTS(req.Magic)
	}
	if _, ok := videoMIME[req.Ext]; ok {
		return true
	}
	_, ok := audioMIME[req.Ext]
	return ok
}

func (p *MediaPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	mime, isVideo := videoMIME[req.Ext]
	media := "video"
	if !isVideo {
		mime = audioMIME[req.Ext]
		media = "audio"
	}
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法提供媒体文件")
	}
	return preview.Result{
		Kind: preview.KindMedia,
		MIME: mime,
		URL:  u,
		Meta: map[string]string{"media": media},
	}, nil
}

type HTMLPreviewer struct{}

func NewHTMLPreviewer() *HTMLPreviewer { return &HTMLPreviewer{} }

func (p *HTMLPreviewer) ID() string    { return "html" }
func (p *HTMLPreviewer) Priority() int { return 60 }

func (p *HTMLPreviewer) CanHandle(req preview.Request) bool {
	return req.Ext == ".html" || req.Ext == ".htm"
}

func (p *HTMLPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法提供 HTML 文件")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}
