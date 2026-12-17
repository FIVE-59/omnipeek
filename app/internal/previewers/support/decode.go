package support

import (
	"bytes"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// DecodeText 把常见编码的文本转成 UTF-8：UTF-8 / UTF-16(BOM) / GB18030。
func DecodeText(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return string(b[3:])
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		return DecodeUTF16(b[2:], true)
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return DecodeUTF16(b[2:], false)
	}
	if utf8.Valid(b) {
		return string(b)
	}
	// 中文 Windows 上很多配置/文本是 GBK/GB18030
	if out, _, err := transform.Bytes(simplifiedchinese.GB18030.NewDecoder(), b); err == nil {
		return string(out)
	}
	return string(b)
}

func DecodeUTF16(b []byte, little bool) string {
	n := len(b) / 2
	u := make([]uint16, n)
	for i := 0; i < n; i++ {
		if little {
			u[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
		} else {
			u[i] = uint16(b[i*2])<<8 | uint16(b[i*2+1])
		}
	}
	if n%2 == 1 {
		// 奇数字节忽略最后一个
	}
	return string(utf16.Decode(u))
}
