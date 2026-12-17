package table

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// CSVPreviewer 把 csv/tsv 读成表格（带编码嗅探：UTF-8 / UTF-16 / GB18030）。
type CSVPreviewer struct{}

func NewCSVPreviewer() *CSVPreviewer { return &CSVPreviewer{} }

func (p *CSVPreviewer) ID() string    { return "csv" }
func (p *CSVPreviewer) Priority() int { return 100 }

func (p *CSVPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && (req.Ext == ".csv" || req.Ext == ".tsv" || req.Ext == ".tab")
}

func (p *CSVPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	const maxBytes = 32 << 20
	f, err := os.Open(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取表格")
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取表格")
	}
	text := decodeTableText(data)

	delim := ','
	if req.Ext != ".csv" {
		delim = '\t'
	} else {
		// 有些 .csv 实际是 tab 分隔的
		line := text
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			line = text[:i]
		}
		if strings.Count(line, "\t") > strings.Count(line, ",") {
			delim = '\t'
		}
	}

	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.FieldsPerRecord = -1
	r.LazyQuotes = true

	const maxRows = 800
	const maxCols = 300
	var records [][]string
	truncated := false
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			if len(records) > 0 {
				break // 尾部坏行不影响前面
			}
			return preview.Result{}, support.ErrRead("CSV 解析失败")
		}
		if len(rec) > maxCols {
			rec = rec[:maxCols]
			truncated = true
		}
		records = append(records, rec)
		if len(records) >= maxRows+1 {
			truncated = true
			break
		}
	}

	columns := []string{}
	rows := [][]string{}
	if len(records) > 0 {
		columns = records[0]
		rows = records[1:]
	}

	payload := map[string]any{
		"columns":   columns,
		"rows":      rows,
		"total":     len(rows),
		"truncated": truncated,
		"delimiter": string(delim),
	}
	raw, _ := json.Marshal(payload)

	return preview.Result{
		Kind: preview.KindCSV,
		Text: string(raw),
		Meta: map[string]string{"csv": "1"},
	}, nil
}

func decodeTableText(b []byte) string {
	return support.DecodeText(b)
}
