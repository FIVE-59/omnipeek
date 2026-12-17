package system

import (
	"context"
	"fmt"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

// FallbackPreviewer 未知格式：给一段十六进制 + 属性，别只留一句"不支持"。
type FallbackPreviewer struct{}

func NewFallbackPreviewer() *FallbackPreviewer { return &FallbackPreviewer{} }

func (p *FallbackPreviewer) ID() string    { return "fallback" }
func (p *FallbackPreviewer) Priority() int { return -1000 }

func (p *FallbackPreviewer) CanHandle(preview.Request) bool { return true }

func (p *FallbackPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	header := fmt.Sprintf("未知格式 · %s · %s", humanSize(req.Size), strings.ToUpper(strings.TrimPrefix(req.Ext, ".")))
	if req.Ext == "" {
		header = fmt.Sprintf("未知格式 · %s（无扩展名）", humanSize(req.Size))
	}

	const max = 4096
	f, err := os.Open(req.Path)
	if err != nil {
		return preview.Result{}, support.ErrRead("无法读取文件")
	}
	defer f.Close()

	buf := make([]byte, max)
	n, _ := f.Read(buf)
	buf = buf[:n]

	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n\n")
	if n == 0 {
		b.WriteString("（空文件）")
	} else {
		b.WriteString(hexDump(buf))
		if req.Size > int64(n) {
			fmt.Fprintf(&b, "\n… 只显示前 %d 字节，共 %s", n, humanSize(req.Size))
		}
	}

	return preview.Result{
		Kind: preview.KindOther,
		Text: b.String(),
		Meta: map[string]string{"hex": "1", "name": req.Name},
	}, nil
}

func hexDump(data []byte) string {
	var b strings.Builder
	for off := 0; off < len(data); off += 16 {
		end := off + 16
		if end > len(data) {
			end = len(data)
		}
		chunk := data[off:end]

		fmt.Fprintf(&b, "%08X  ", off)
		for i := 0; i < 16; i++ {
			if i < len(chunk) {
				fmt.Fprintf(&b, "%02X ", chunk[i])
			} else {
				b.WriteString("   ")
			}
			if i == 7 {
				b.WriteByte(' ')
			}
		}
		b.WriteString(" |")
		for _, c := range chunk {
			if c >= 32 && c < 127 {
				b.WriteByte(c)
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteString("|\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func humanSize(n int64) string {
	if n < 0 {
		return "未知大小"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
