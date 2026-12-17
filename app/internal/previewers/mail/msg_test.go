package mail

import (
	"os"
	"strings"
	"testing"
)

// TestMSGParse 需要一个真实的 Outlook .msg 样本。
//
// 仓库里不存放 .msg（它是 Outlook 生成的二进制，第三方样本的许可又各不相同），
// 所以默认跳过；本地想跑就把任意 .msg 放到 testdata/sample.msg，
// 或者用环境变量 OMNIPEEK_MSG_SAMPLE 指向文件。
func TestMSGParse(t *testing.T) {
	path := os.Getenv("OMNIPEEK_MSG_SAMPLE")
	if path == "" {
		path = "testdata/sample.msg"
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("没有 .msg 样本，跳过：把任意 .msg 放到 testdata/sample.msg，或设置 OMNIPEEK_MSG_SAMPLE")
	}

	msg, err := parseMSG(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("subject=%q from=%q to=%q attachments=%v", msg.Subject, msg.From, msg.To, msg.Attachments)
	if strings.TrimSpace(msg.Subject) == "" && strings.TrimSpace(msg.Text) == "" && strings.TrimSpace(msg.HTML) == "" {
		t.Fatal("no content parsed")
	}
	page := buildEmailHTML(msg)
	if !strings.Contains(page, "发件人") {
		t.Fatal("html page malformed")
	}
}
