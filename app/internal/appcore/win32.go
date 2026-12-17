package appcore

import (
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"OmniPeek/internal/logx"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	imm32    = syscall.NewLazyDLL("imm32.dll")
	oleaut32 = syscall.NewLazyDLL("oleaut32.dll")
	oleacc   = syscall.NewLazyDLL("oleacc.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	procSetWindowsHookExW      = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx         = user32.NewProc("CallNextHookEx")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procGetForegroundWindow    = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcess = user32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW          = user32.NewProc("GetClassNameW")
	procGetGUIThreadInfo       = user32.NewProc("GetGUIThreadInfo")
	procGetAsyncKeyState       = user32.NewProc("GetAsyncKeyState")
	procSetWindowPos           = user32.NewProc("SetWindowPos")
	procDwmSetWindowAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	procMonitorFromWindow      = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	procGetAncestor            = user32.NewProc("GetAncestor")
	procEnumWindows            = user32.NewProc("EnumWindows")
	procIsWindowVisible        = user32.NewProc("IsWindowVisible")
	procImmGetContext          = imm32.NewProc("ImmGetContext")
	procImmGetComposition      = imm32.NewProc("ImmGetCompositionStringW")
	procImmReleaseContext      = imm32.NewProc("ImmReleaseContext")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procWindowFromPoint        = user32.NewProc("WindowFromPoint")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procSysFreeString          = oleaut32.NewProc("SysFreeString")
	procAccessibleObjectFrom   = oleacc.NewProc("AccessibleObjectFromPoint")
	procGetWindowRect          = user32.NewProc("GetWindowRect")
	procIsWindow               = user32.NewProc("IsWindow")
	procGetDpiForWindow        = user32.NewProc("GetDpiForWindow")
	procSetWindowRgn           = user32.NewProc("SetWindowRgn")
	procCreateRoundRectRgn     = gdi32.NewProc("CreateRoundRectRgn")
)

const (
	WH_KEYBOARD_LL = 13
	WH_MOUSE_LL    = 14
	HC_ACTION      = 0

	WM_KEYDOWN     = 0x0100
	WM_KEYUP       = 0x0101
	WM_SYSKEYDOWN  = 0x0104
	WM_SYSKEYUP    = 0x0105
	WM_LBUTTONDOWN = 0x0201
	WM_RBUTTONDOWN = 0x0204
	WM_MBUTTONDOWN = 0x0207
	WM_MOUSEWHEEL  = 0x020A

	VK_SPACE   = 0x20
	VK_ESCAPE  = 0x1B
	VK_CONTROL = 0x11
	VK_MENU    = 0x12
	VK_SHIFT   = 0x10
	VK_LWIN    = 0x5B
	VK_RWIN    = 0x5C
	VK_Q       = 0x51
	VK_F11     = 0x7A

	LLKHF_INJECTED = 0x10

	HWND_TOPMOST = ^uintptr(0) // -1

	SWP_NOSIZE     = 0x0001
	SWP_NOMOVE     = 0x0002
	SWP_NOACTIVATE = 0x0010
	SWP_SHOWWINDOW = 0x0040

	MONITOR_DEFAULTTONEAREST = 2
	GA_ROOT                  = 2

	GCS_COMPSTR = 0x0008
)

type POINT struct{ X, Y int32 }

type RECT struct{ Left, Top, Right, Bottom int32 }

type MSG struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       POINT
	LPrivate uint32
}

type GUITHREADINFO struct {
	CbSize        uint32
	Flags         uint32
	HwndActive    uintptr
	HwndFocus     uintptr
	HwndCapture   uintptr
	HwndMenuOwner uintptr
	HwndMoveSize  uintptr
	HwndCaret     uintptr
	RcCaret       RECT
}

type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type MSLLHOOKSTRUCT struct {
	Pt          POINT
	MouseData   uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type MONITORINFO struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
}

var (
	hookHandle      uintptr
	mouseHookHandle uintptr
	spaceDown       int32
	lastToggle      int64 // unix milli
)

func lowLevelKeyboardProc(nCode int, wParam uintptr, lParam uintptr) uintptr {
	if nCode == HC_ACTION && lParam != 0 {
		kb := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))
		down := wParam == WM_KEYDOWN || wParam == WM_SYSKEYDOWN
		up := wParam == WM_KEYUP || wParam == WM_SYSKEYUP
		injected := kb.Flags&LLKHF_INJECTED != 0
		allowInjected := os.Getenv("OMNIPEEK_TEST_INJECT") != ""

		if kb.VkCode == VK_SPACE {
			if up {
				atomic.StoreInt32(&spaceDown, 0)
				return callNext(nCode, wParam, lParam)
			}
			if down && atomic.CompareAndSwapInt32(&spaceDown, 0, 1) {
				if (!injected || allowInjected) && noModifiers() &&
					daemon != nil && daemon.onSpace() {
					return 1
				}
			}
			if down {
				// swallow auto-repeat only when we would own Space
				if daemon != nil && daemon.explorerContext() {
					return 1
				}
			}
			return callNext(nCode, wParam, lParam)
		}

		if kb.VkCode == VK_ESCAPE && down && (!injected || allowInjected) {
			if daemon != nil && daemon.handleEscape() {
				return 1
			}
		}

		if kb.VkCode == VK_F11 && down && (!injected || allowInjected) {
			if daemon != nil && daemon.toggleFullscreen() {
				return 1
			}
		}

		if kb.VkCode == VK_Q && down && (!injected || allowInjected) &&
			keyDown(VK_CONTROL) && keyDown(VK_MENU) && keyDown(VK_SHIFT) {
			if daemon != nil {
				daemon.quit()
			}
			return 1
		}
	}
	return callNext(nCode, wParam, lParam)
}

func callNext(nCode int, wParam, lParam uintptr) uintptr {
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func keyDown(vk int) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return int16(r) < 0
}

func noModifiers() bool {
	return !keyDown(VK_CONTROL) && !keyDown(VK_MENU) && !keyDown(VK_SHIFT) &&
		!keyDown(VK_LWIN) && !keyDown(VK_RWIN)
}

func lowLevelMouseProc(nCode int, wParam uintptr, lParam uintptr) uintptr {
	if nCode == HC_ACTION && lParam != 0 && daemon != nil {
		ms := (*MSLLHOOKSTRUCT)(unsafe.Pointer(lParam))

		// 点预览窗以外的地方：把预览收起来（不吞这个点击）
		switch wParam {
		case WM_LBUTTONDOWN, WM_RBUTTONDOWN, WM_MBUTTONDOWN:
			if daemon.shouldHideOnClick(ms.Pt) {
				go func(x, y int32) {
					logx.Debugf("window", "outside click (%d,%d) -> hide", x, y)
					daemon.hidePreview()
				}(ms.Pt.X, ms.Pt.Y)
			}
		}

		if wParam == WM_MOUSEWHEEL && keyDown(VK_CONTROL) && daemon.shouldZoomWheel(ms.Pt) {
			delta := int(int16(ms.MouseData >> 16))
			// 钩子回调必须马上返回：任何阻塞都会被 Windows 摘掉钩子
			go daemon.emitZoom(delta)
			return 1
		}
	}
	return callNext(nCode, wParam, lParam)
}

func installHook() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cb := syscall.NewCallback(lowLevelKeyboardProc)
	h, _, err := procSetWindowsHookExW.Call(WH_KEYBOARD_LL, cb, 0, 0)
	if h == 0 {
		logx.Errorf("hook", "SetWindowsHookEx(keyboard) failed: %v", err)
		return
	}
	hookHandle = h
	logx.Infof("hook", "keyboard hook installed")

	mcb := syscall.NewCallback(lowLevelMouseProc)
	mh, _, merr := procSetWindowsHookExW.Call(WH_MOUSE_LL, mcb, 0, 0)
	if mh != 0 {
		mouseHookHandle = mh
		logx.Infof("hook", "mouse hook installed")
	} else {
		logx.Warnf("hook", "SetWindowsHookEx(mouse) failed: %v", merr)
	}

	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func foregroundWindow() uintptr {
	h, _, _ := procGetForegroundWindow.Call()
	return h
}

func className(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func rootWindow(hwnd uintptr) uintptr {
	r, _, _ := procGetAncestor.Call(hwnd, GA_ROOT)
	if r == 0 {
		return hwnd
	}
	return r
}

func isExplorerClass(cls string) bool {
	switch cls {
	case "CabinetWClass", "ExploreWClass", "Progman", "WorkerW":
		return true
	}
	return false
}

func isEditing(hwndFocus uintptr) bool {
	if hwndFocus == 0 {
		return false
	}
	switch className(hwndFocus) {
	case "Edit", "RichEdit", "RichEdit20W", "RichEdit50W", "Scintilla",
		"TTntEdit.UnicodeClass", "TEdit":
		return true
	}
	// 有些输入框是 DirectUIHWND 容器，M0 先按类名粗判
	return false
}

func imeComposing(hwndFocus uintptr) bool {
	if hwndFocus == 0 {
		return false
	}
	himc, _, _ := procImmGetContext.Call(hwndFocus)
	if himc == 0 {
		return false
	}
	defer procImmReleaseContext.Call(hwndFocus, himc)
	n, _, _ := procImmGetComposition.Call(himc, GCS_COMPSTR, 0, 0)
	return int32(n) > 0
}

func guiFocus() (uintptr, uintptr, uintptr) {
	fg := foregroundWindow()
	if fg == 0 {
		return 0, 0, 0
	}
	tid, _, _ := procGetWindowThreadProcess.Call(fg, 0)
	var gti GUITHREADINFO
	gti.CbSize = uint32(unsafe.Sizeof(gti))
	ok, _, _ := procGetGUIThreadInfo.Call(tid, uintptr(unsafe.Pointer(&gti)))
	if ok == 0 {
		return fg, 0, 0
	}
	return fg, gti.HwndFocus, gti.HwndCaret
}

func workAreaFor(hwnd uintptr) RECT {
	mon, _, _ := procMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	ok, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return RECT{0, 0, 1920, 1080}
	}
	return mi.RcWork
}

func sameRoot(a, b uintptr) bool {
	if a == 0 || b == 0 {
		return false
	}
	return rootWindow(a) == rootWindow(b)
}

func toggleDebounced() bool {
	now := time.Now().UnixMilli()
	last := atomic.LoadInt64(&lastToggle)
	if now-last < 250 {
		return false
	}
	atomic.StoreInt64(&lastToggle, now)
	return true
}

func firstExplorerWindow() uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(h uintptr, l uintptr) uintptr {
		if isExplorerClass(className(h)) {
			found = h
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

// Win11 起无边框窗口也能用 DWM 的圆角；Win10 上调用会失败，忽略即可。
const (
	dwmwaWindowCornerPreference = 33
	dwmcpRound                  = 2
)

func roundWindowCorners(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	pref := int32(dwmcpRound)
	r, _, _ := procDwmSetWindowAttribute.Call(
		hwnd,
		dwmwaWindowCornerPreference,
		uintptr(unsafe.Pointer(&pref)),
		unsafe.Sizeof(pref),
	)
	return r == 0
}

// trayPopupPos 根据光标位置算托盘弹窗坐标（全部物理像素）：菜单出现在光标
// 左侧、底边抬到光标上方 gap 处，并钳制在显示器工作区内——工作区不含任务栏，
// 所以结果绝不会压到任务栏。绕开 Wails AttachWindow 定位（物理/DIP 混算 bug）。
func trayPopupPos(cx, cy, winW, winH, gap int32) (int32, int32) {
	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	hm, _, _ := procMonitorFromWindow.Call(
		uintptr(uint64(uint32(cx))|(uint64(uint32(cy))<<32)), // POINT 按值传参
		2, // MONITOR_DEFAULTTONEAREST
	)
	if hm != 0 {
		procGetMonitorInfoW.Call(hm, uintptr(unsafe.Pointer(&mi)))
	}
	left, top := mi.RcWork.Left, mi.RcWork.Top
	right, bottom := mi.RcWork.Right, mi.RcWork.Bottom
	if hm == 0 || right <= left || bottom <= top { // 取不到工作区时兜底主屏
		left, top, right, bottom = 0, 0, 1920, 1040
	}
	x := cx - winW + 16
	y := cy - winH - gap
	if x < left {
		x = left
	}
	if x+winW > right {
		x = right - winW
	}
	if y < top {
		y = top
	}
	if y+winH > bottom {
		y = bottom - winH
	}
	return x, y
}

// applyWindowRegion 给窗口套一个圆角矩形区域（SetWindowRgn）。
// 这是 Win10 上的圆角兜底：DWM 圆角 API 在 Win10 不存在，窗口透明若 WebView2
// 不配合也会失效，区域裁剪则 100% 生效且不影响鼠标键盘命中。
// radius 为 96dpi 下的逻辑像素，随窗口 DPI 缩放。
func applyWindowRegion(hwnd uintptr, radius int32) bool {
	if hwnd == 0 || radius <= 0 {
		return false
	}
	var rc RECT
	if r, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc))); r == 0 {
		return false
	}
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 || h <= 0 {
		return false
	}
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	rad := uintptr(uint32(radius) * uint32(dpi) / 96)
	rgn, _, _ := procCreateRoundRectRgn.Call(
		0, 0,
		uintptr(w), uintptr(h),
		rad, rad,
	)
	if rgn == 0 {
		return false
	}
	// 成功后区域所有权归系统，不需要 DeleteObject
	r, _, _ := procSetWindowRgn.Call(hwnd, rgn, 1)
	return r != 0
}
