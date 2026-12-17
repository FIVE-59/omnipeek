package mail

import (
	"context"
	"encoding/binary"
	"io"
	"os"
	"strings"
	"time"

	"OmniPeek/internal/preview"

	"OmniPeek/internal/previewers/support"
	"github.com/richardlehane/mscfb"
)

var msgExt = map[string]bool{".msg": true}

// MSGPreviewer 解析 Outlook .msg（OLE 复合文档），复用邮件页。
type MSGPreviewer struct{}

func NewMSGPreviewer() *MSGPreviewer { return &MSGPreviewer{} }

func (p *MSGPreviewer) ID() string    { return "msg" }
func (p *MSGPreviewer) Priority() int { return 100 }

func (p *MSGPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && msgExt[req.Ext]
}

func (p *MSGPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	msg, err := parseMSG(req.Path)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache([]byte(buildEmailHTML(msg)), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成邮件预览失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func parseMSG(path string) (*emailMsg, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, support.ErrRead("无法读取 MSG")
	}
	defer f.Close()

	cf, err := mscfb.New(f)
	if err != nil {
		return nil, support.ErrRead("MSG 解析失败（不是 OLE 复合文档）")
	}

	m := &emailMsg{}
	senderEmail := ""
	var date time.Time
	var longNames, shortNames []string

	for {
		e, err := cf.Next()
		if err != nil {
			break
		}
		name := strings.ToLower(e.Name)
		switch name {
		case "__substg1.0_0037001f":
			m.Subject = readUTF16(e)
		case "__substg1.0_0037001e":
			m.Subject = support.DecodeText(readAllStream(e))
		case "__substg1.0_1000001f":
			m.Text = readUTF16(e)
		case "__substg1.0_1000001e":
			m.Text = support.DecodeText(readAllStream(e))
		case "__substg1.0_1013001f":
			m.HTML = readUTF16(e)
		case "__substg1.0_1013001e":
			m.HTML = support.DecodeText(readAllStream(e))
		case "__substg1.0_0c1a001f":
			m.From = readUTF16(e)
		case "__substg1.0_0c1a001e":
			m.From = support.DecodeText(readAllStream(e))
		case "__substg1.0_0c1f001f":
			senderEmail = readUTF16(e)
		case "__substg1.0_0e04001f":
			m.To = readUTF16(e)
		case "__substg1.0_00390040":
			date = readFiletime(e)
		case "__substg1.0_3707001f", "__substg1.0_3707001e":
			if n := readUTF16(e); n != "" {
				longNames = append(longNames, n)
			} else if n := support.DecodeText(readAllStream(e)); n != "" {
				longNames = append(longNames, n)
			}
		case "__substg1.0_3704001f", "__substg1.0_3704001e":
			if n := readUTF16(e); n != "" {
				shortNames = append(shortNames, n)
			}
		}
	}

	if len(longNames) > 0 {
		m.Attachments = longNames
	} else {
		m.Attachments = shortNames
	}
	if senderEmail != "" {
		if m.From == "" {
			m.From = senderEmail
		} else if !strings.Contains(m.From, senderEmail) {
			m.From = m.From + " <" + senderEmail + ">"
		}
	}
	if !date.IsZero() {
		m.Date = date.Format("2006-01-02 15:04")
	}
	if m.Subject == "" && m.Text == "" && m.HTML == "" {
		return nil, support.ErrRead("MSG 里没有可显示的正文")
	}
	return m, nil
}

func readAllStream(e *mscfb.File) []byte {
	b, _ := io.ReadAll(io.LimitReader(e, 16<<20))
	return b
}

func readUTF16(e *mscfb.File) string {
	b := readAllStream(e)
	// 去掉末尾 NUL
	for len(b) >= 2 && b[len(b)-1] == 0 && b[len(b)-2] == 0 {
		b = b[:len(b)-2]
	}
	if len(b) == 0 {
		return ""
	}
	return support.DecodeUTF16(b, true)
}

func readFiletime(e *mscfb.File) time.Time {
	b := readAllStream(e)
	if len(b) < 8 {
		return time.Time{}
	}
	ft := binary.LittleEndian.Uint64(b)
	if ft == 0 {
		return time.Time{}
	}
	const epoch = 116444736000000000
	if ft < epoch {
		return time.Time{}
	}
	return time.Unix(0, int64(ft-epoch)*100)
}
