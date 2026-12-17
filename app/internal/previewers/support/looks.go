package support

// LooksText 按内容判断是不是文本（含 UTF-16 BOM）。
func LooksText(b []byte, size int64) bool {
	if size == 0 {
		return true // 空文件按文本处理，给“空文件”状态
	}
	if len(b) == 0 {
		return false
	}
	// UTF-16 带 BOM 的文本（.reg 等）也是文本
	if len(b) >= 2 {
		if (b[0] == 0xFF && b[1] == 0xFE) || (b[0] == 0xFE && b[1] == 0xFF) {
			return true
		}
	}
	text, nul := 0, 0
	for _, c := range b {
		if c == 0 {
			nul++
			continue
		}
		if c == '\n' || c == '\r' || c == '\t' || c >= 0x20 {
			text++
		}
	}
	return nul == 0 && text*10 >= len(b)*9
}

// LooksMPEGTS 按同步字节判断是不是 MPEG-TS 流（.ts 扩展名也可能是纯文本）。
func LooksMPEGTS(b []byte) bool {
	return len(b) >= 377 && b[0] == 0x47 && b[188] == 0x47 && b[376] == 0x47
}
