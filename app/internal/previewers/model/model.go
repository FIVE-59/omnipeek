package model

import (
	"context"
	"strings"

	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var modelExt = map[string]bool{
	".stl": true, ".obj": true, ".gltf": true, ".glb": true,
	".ply": true, ".3ds": true, ".dae": true, ".3mf": true, ".amf": true,
	".off": true, ".wrl": true, ".vrml": true,
}

type ModelPreviewer struct{}

func NewModelPreviewer() *ModelPreviewer { return &ModelPreviewer{} }

func (p *ModelPreviewer) ID() string    { return "model" }
func (p *ModelPreviewer) Priority() int { return 100 }

func (p *ModelPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && modelExt[req.Ext]
}

func (p *ModelPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	u := localfiles.Register(req.Path)
	if u == "" {
		return preview.Result{}, support.ErrRead("无法读取模型文件")
	}
	return preview.Result{
		Kind: preview.KindModel,
		URL:  u,
		Meta: map[string]string{"model": strings.ToUpper(strings.TrimPrefix(req.Ext, "."))},
	}, nil
}
