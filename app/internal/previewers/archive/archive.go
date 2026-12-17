package archive

import (
	"context"
	"path"
	"sort"
	"strconv"
	"strings"

	"OmniPeek/internal/archives"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// ArchivePreviewer 列出压缩包内容；点条目时由前端调用 ExtractArchiveEntry 解压预览。
type ArchivePreviewer struct{}

func NewArchivePreviewer() *ArchivePreviewer { return &ArchivePreviewer{} }

func (p *ArchivePreviewer) ID() string    { return "archive" }
func (p *ArchivePreviewer) Priority() int { return 120 }

func (p *ArchivePreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && archives.IsSupported(req.Name)
}

func (p *ArchivePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	list, err := archives.List(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取压缩包（可能已加密或损坏）")
	}

	const maxEntries = 2000
	total := 0
	entries := make([]preview.Entry, 0, min(len(list), maxEntries))
	for _, e := range list {
		if e.IsDir {
			continue
		}
		total++
		if len(entries) >= maxEntries {
			continue
		}
		ext := strings.ToLower(path.Ext(e.Name))
		entries = append(entries, preview.Entry{
			Name:    e.Name,
			Path:    e.Name, // 压缩包内路径，解压时用
			IsDir:   false,
			Size:    e.Size,
			ModTime: e.ModTime.Unix(),
			Ext:     ext,
			Kind:    support.ClassifyEntry(false, ext),
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return preview.Result{
		Kind:    preview.KindArchive,
		Entries: entries,
		Meta: map[string]string{
			"total":   strconv.Itoa(total),
			"shown":   strconv.Itoa(len(entries)),
			"archive": "1",
		},
	}, nil
}
