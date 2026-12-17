package system

import (
	"strings"
	"testing"
)

func TestTorrentHTML(t *testing.T) {
	// 最小单文件 torrent：name=test.bin, length=12345
	raw := []byte("d4:infod4:name8:test.bin6:lengthi12345eee")
	page, err := buildTorrentHTML(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"test.bin", "12.1 KB", "1"} {
		if !strings.Contains(page, want) {
			t.Fatalf("torrent html missing %q", want)
		}
	}
}
