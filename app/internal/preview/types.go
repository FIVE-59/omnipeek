package preview

import (
	"context"
)

type Kind string

const (
	KindImage    Kind = "image"
	KindText     Kind = "text"
	KindPDF      Kind = "pdf"
	KindMedia    Kind = "media"
	KindHTML     Kind = "html"
	KindFolder   Kind = "folder"
	KindArchive  Kind = "archive"
	KindSQLite   Kind = "sqlite"
	KindFont     Kind = "font"
	KindModel    Kind = "model"
	KindEPUB     Kind = "epub"
	KindDocx     Kind = "docx"
	KindCSV      Kind = "csv"
	KindSheet    Kind = "sheet"
	KindMarkdown Kind = "markdown"
	KindDiagram  Kind = "diagram"
	KindGraphviz Kind = "graphviz"
	KindLottie   Kind = "lottie"
	KindOther    Kind = "other"
)

type Request struct {
	Path   string
	Name   string
	Size   int64
	Ext    string
	Magic  []byte
	IsDir  bool
	Width  int
	Height int
}

type Entry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
	Ext     string `json:"ext"`
	Kind    string `json:"kind"` // folder/image/video/audio/doc/archive/text/other
}

type Result struct {
	Path    string            `json:"path"`
	Name    string            `json:"name"`
	Size    int64             `json:"size"`
	Kind    Kind              `json:"kind"`
	MIME    string            `json:"mime"`
	DataURL string            `json:"dataUrl"`
	URL     string            `json:"url"`
	Text    string            `json:"text"`
	HTML    string            `json:"html,omitempty"`
	Error   string            `json:"error"`
	Meta    map[string]string `json:"meta,omitempty"`
	Entries []Entry           `json:"entries,omitempty"`
}

// Previewer 是格式策略：新增格式 = 新增一个实现 + 注册，不改核心。
type Previewer interface {
	ID() string
	Priority() int
	CanHandle(Request) bool
	Render(context.Context, Request) (Result, error)
}
