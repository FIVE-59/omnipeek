package appcore

import "testing"

// 窗口从隐藏态打开必须用 open，不能再复用 toggle：
// 否则前端残留的同文件标签会走「同文件再按一次 = 收起」，窗口刚被后端 Show 出来就被清空隐藏，
// 再叠加重启后的 HWND_TOPMOST 补置顶，最终留下一个空白预览窗。
func TestPreviewOpenEvent(t *testing.T) {
	if got := previewOpenEvent(false); got != "open" {
		t.Fatalf("hidden window should emit open, got %q", got)
	}
	if got := previewOpenEvent(true); got != "toggle" {
		t.Fatalf("visible window should emit toggle, got %q", got)
	}
}
