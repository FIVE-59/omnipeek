package support

import "testing"

func TestLooksText(t *testing.T) {
	plain := []byte("hello\nworld\n")
	if !LooksText(plain, int64(len(plain))) {
		t.Fatal("plain text should match")
	}
	bin := []byte{0x00, 0x01, 0x02, 0x03}
	if LooksText(bin, int64(len(bin))) {
		t.Fatal("binary should not match")
	}
	if !LooksText(nil, 0) {
		t.Fatal("empty file should be treated as text")
	}
}
