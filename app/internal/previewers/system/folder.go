package system

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

type FolderPreviewer struct{}

func NewFolderPreviewer() *FolderPreviewer { return &FolderPreviewer{} }

func (p *FolderPreviewer) ID() string    { return "folder" }
func (p *FolderPreviewer) Priority() int { return 200 }

func (p *FolderPreviewer) CanHandle(req preview.Request) bool { return req.IsDir }

func (p *FolderPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	items, err := os.ReadDir(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取文件夹")
	}

	const maxEntries = 2000
	total := len(items)
	if len(items) > maxEntries {
		items = items[:maxEntries]
	}

	entries := make([]preview.Entry, 0, len(items))
	for _, it := range items {
		info, err := it.Info()
		if err != nil {
			continue
		}
		ext := strings.ToLower(filepath.Ext(it.Name()))
		kind := support.ClassifyEntry(it.IsDir(), ext)
		entries = append(entries, preview.Entry{
			Name:    it.Name(),
			Path:    filepath.Join(req.Path, it.Name()),
			IsDir:   it.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
			Ext:     ext,
			Kind:    kind,
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return preview.Result{
		Kind:    preview.KindFolder,
		Entries: entries,
		Meta: map[string]string{
			"total": strconv.Itoa(total),
			"shown": strconv.Itoa(len(entries)),
		},
	}, nil
}
