package table

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// DBFPreviewer 读 dBASE/Visual FoxPro 表（.dbf），复用 CSV/SQLite 的网格视图。
type DBFPreviewer struct{}

func NewDBFPreviewer() *DBFPreviewer { return &DBFPreviewer{} }

func (p *DBFPreviewer) ID() string    { return "dbf" }
func (p *DBFPreviewer) Priority() int { return 100 }

func (p *DBFPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && req.Ext == ".dbf"
}

type dbfField struct {
	Name string
	Type byte
	Len  int
	Dec  int
}

func (p *DBFPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取 DBF")
	}
	columns, rows, total, err := parseDBF(data)
	if err != nil {
		return preview.Result{}, err
	}
	payload := map[string]any{
		"columns":   columns,
		"rows":      rows,
		"total":     total,
		"truncated": total > len(rows),
	}
	raw, _ := json.Marshal(payload)
	return preview.Result{
		Kind: preview.KindCSV,
		Text: string(raw),
		Meta: map[string]string{"dbf": "1"},
	}, nil
}

func parseDBF(data []byte) ([]string, [][]string, int, error) {
	if len(data) < 32 {
		return nil, nil, 0, support.ErrRead("DBF 文件不完整")
	}
	count := int(binary.LittleEndian.Uint32(data[4:8]))
	headerLen := int(binary.LittleEndian.Uint16(data[8:10]))
	recordLen := int(binary.LittleEndian.Uint16(data[10:12]))
	if headerLen < 33 || headerLen > len(data) || recordLen <= 0 {
		return nil, nil, 0, support.ErrRead("DBF 头看起来不对")
	}

	var fields []dbfField
	pos := 32
	for pos+32 <= headerLen && data[pos] != 0x0D {
		raw := data[pos : pos+32]
		fields = append(fields, dbfField{
			Name: strings.TrimRight(string(raw[0:11]), "\x00 "),
			Type: raw[11],
			Len:  int(raw[16]),
			Dec:  int(raw[17]),
		})
		pos += 32
	}
	if len(fields) == 0 {
		return nil, nil, 0, support.ErrRead("DBF 没有字段")
	}

	columns := make([]string, 0, len(fields))
	for _, f := range fields {
		columns = append(columns, f.Name)
	}

	const maxRows = 500
	rows := make([][]string, 0, min(count, maxRows))
	recPos := headerLen
	for i := 0; i < count && i < maxRows && recPos+recordLen <= len(data); i++ {
		rec := data[recPos : recPos+recordLen]
		recPos += recordLen
		if len(rec) == 0 || rec[0] == '*' {
			continue
		}
		line := make([]string, 0, len(fields))
		off := 1
		for _, f := range fields {
			if off+f.Len > len(rec) {
				break
			}
			line = append(line, dbfCell(f, rec[off:off+f.Len]))
			off += f.Len
		}
		rows = append(rows, line)
	}
	return columns, rows, count, nil
}

func dbfCell(f dbfField, b []byte) string {
	s := strings.TrimSpace(string(b))
	switch f.Type {
	case 'C', 'M':
		if s == "" {
			return ""
		}
		if !utf8.ValidString(s) {
			return support.DecodeText(b)
		}
		return s
	case 'D':
		if len(s) == 8 {
			return s[0:4] + "-" + s[4:6] + "-" + s[6:8]
		}
		return s
	case 'L':
		switch strings.ToUpper(s) {
		case "T", "Y":
			return "true"
		case "F", "N":
			return "false"
		}
		return ""
	case 'I':
		if len(b) >= 4 {
			return strconv.FormatInt(int64(int32(binary.LittleEndian.Uint32(b))), 10)
		}
		return s
	case 'B':
		if len(b) >= 8 {
			return strconv.FormatFloat(float64(binary.LittleEndian.Uint64(b)), 'f', -1, 64)
		}
		return s
	default:
		return s
	}
}
