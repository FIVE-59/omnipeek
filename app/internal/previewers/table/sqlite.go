package table

import (
	"context"
	"encoding/json"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
	"OmniPeek/internal/sqlitepreview"
)

type SQLitePreviewer struct{}

func NewSQLitePreviewer() *SQLitePreviewer { return &SQLitePreviewer{} }

func (p *SQLitePreviewer) ID() string    { return "sqlite" }
func (p *SQLitePreviewer) Priority() int { return 110 }

func (p *SQLitePreviewer) CanHandle(req preview.Request) bool {
	if req.IsDir {
		return false
	}
	switch req.Ext {
	case ".sqlite", ".sqlite3", ".db", ".db3":
		return true
	}
	return len(req.Magic) >= 16 && string(req.Magic[:16]) == "SQLite format 3\x00"
}

func (p *SQLitePreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	tables, err := sqlitepreview.Tables(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取 SQLite 数据库（可能已加密或损坏）")
	}
	raw, _ := json.Marshal(map[string]any{"tables": tables})
	return preview.Result{
		Kind: preview.KindSQLite,
		Text: string(raw),
		Meta: map[string]string{"sqlite": "1"},
	}, nil
}
