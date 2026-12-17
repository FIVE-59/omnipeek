package previewers

import "OmniPeek/internal/previewers/text"

// Warmup 预热语法高亮：chroma 第一次用到某个 lexer/style 要做一次性初始化
// （实测约 190ms），放在启动后台跑，第一次打开源码文件就不会卡这一下。
func Warmup() {
	text.Warmup()
}
