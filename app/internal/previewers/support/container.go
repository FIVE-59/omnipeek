package support

import (
	"os"

	"OmniPeek/internal/preview"
)

// 二进制容器格式（docx/xlsx/epub/odf/xmind…）在交给前端或解包器之前先验证一下
// 文件头。否则 0 字节、下载中断、只是改了扩展名的文件会把底层库的原始报错
// （"End of data reached ... Corrupted zip ?"）直接抛到界面上。

const (
	zipMagicLocal   = "PK\x03\x04" // 普通 zip
	zipMagicEmpty   = "PK\x05\x06" // 空 zip（0 条目）
	zipMagicSpanned = "PK\x07\x08" // 分卷 zip
	oleMagic        = "\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1"
)

func ReadMagic(path string, n int) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	buf := make([]byte, n)
	got, _ := f.Read(buf)
	return buf[:got]
}

// LooksZip 判断文件是不是 zip 容器（docx/xlsx/epub/odf/xmind 都是）。
func LooksZip(path string) bool {
	b := ReadMagic(path, 4)
	if len(b) < 4 {
		return false
	}
	s := string(b)
	return s == zipMagicLocal || s == zipMagicEmpty || s == zipMagicSpanned
}

// LooksOLE 判断是不是 OLE 复合文档（.doc/.xls/.msg/加密 OOXML）。
func LooksOLE(path string) bool {
	b := ReadMagic(path, 8)
	return len(b) >= 8 && string(b) == oleMagic
}

// EmptyFile 返回「0 字节」的统一结果：前端会显示「空文件」状态，而不是报错。
func EmptyFile(req preview.Request) preview.Result {
	return preview.Result{
		Path: req.Path,
		Name: req.Name,
		Size: 0,
		Kind: preview.KindText,
		Text: "",
		Meta: map[string]string{"empty": "1"},
	}
}
