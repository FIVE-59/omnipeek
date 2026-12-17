// Package sqlitepreview 只读打开 SQLite，列出表并读取前几行。
package sqlitepreview

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

// Table 表名与行数（行数未知时为 -1）。
type Table struct {
	Name string `json:"name"`
	Rows int64  `json:"rows"`
}

// Page 一页数据。
type Page struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
	Offset  int        `json:"offset"`
	Total   int64      `json:"total"`
}

func open(path string) (*sql.DB, error) {
	// Windows 下必须是 file:///D:/...，否则 SQLite 会把盘符当 authority
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := &url.URL{Scheme: "file", Path: p}
	q := u.Query()
	q.Set("mode", "ro")
	u.RawQuery = q.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Tables 列出用户表/视图并尽量统计行数。
func Tables(path string) ([]Table, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type IN ('table','view') AND name NOT LIKE 'sqlite_%' ORDER BY name LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 行数只是辅助信息：整体只给 250ms，查不完的表先显示「?」，
	// 避免大库/多表时把首帧拖到几秒（前端点开某张表会拿到真实行数）。
	deadline := time.Now().Add(250 * time.Millisecond)
	out := make([]Table, 0, len(names))
	for _, name := range names {
		left := time.Until(deadline)
		if left <= 0 {
			out = append(out, Table{Name: name, Rows: -1})
			continue
		}
		out = append(out, Table{Name: name, Rows: countRows(db, name, left)})
	}
	return out, nil
}

func countRows(db *sql.DB, table string, budget time.Duration) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	var n int64
	q := fmt.Sprintf(`SELECT COUNT(*) FROM %s`, quote(table))
	if err := db.QueryRowContext(ctx, q).Scan(&n); err != nil {
		return -1
	}
	return n
}

// Query 读取一页数据。
func Query(path, table string, offset, limit int) (Page, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	db, err := open(path)
	if err != nil {
		return Page{}, err
	}
	defer db.Close()

	q := fmt.Sprintf(`SELECT * FROM %s LIMIT %d OFFSET %d`, quote(table), limit, offset)
	rows, err := db.Query(q)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return Page{}, err
	}

	page := Page{Columns: cols, Offset: offset, Rows: make([][]string, 0, limit)}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}

	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return Page{}, err
		}
		line := make([]string, len(cols))
		for i, v := range vals {
			line[i] = cell(v)
		}
		page.Rows = append(page.Rows, line)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}

	// 这里是用户主动点开某张表，行数给足 1.5s（单表 COUNT 一般很快）
	page.Total = countRows(db, table, 1500*time.Millisecond)
	return page, nil
}

func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func cell(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		if isText(x) {
			return truncate(string(x), 200)
		}
		return fmt.Sprintf("BLOB (%d B)", len(x))
	case string:
		return truncate(x, 200)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	default:
		return truncate(fmt.Sprint(x), 200)
	}
}

func isText(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	if !utf8.Valid(b) {
		return false
	}
	for _, c := range b {
		if c < 32 && c != '\n' && c != '\r' && c != '\t' {
			return false
		}
	}
	return true
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
