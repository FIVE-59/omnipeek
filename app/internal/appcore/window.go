package appcore

import (
	"time"
	"unsafe"

	"OmniPeek/internal/logx"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 本文件只管「预览窗」这一件事：创建、显示/隐藏、全屏、命中判断。
// 键盘/鼠标钩子那边怎么触发由 daemon.go + win32.go 负责。

func (d *Daemon) window() application.Window {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.win
}

func (d *Daemon) hideIfVisible() bool {
	win := d.window()
	if win != nil && win.IsVisible() {
		win.Hide()
		return true
	}
	return false
}

// setActiveKind 记住当前标签类型（图片/文本才接管 Ctrl+滚轮）。
func (d *Daemon) setActiveKind(kind string) {
	d.mu.Lock()
	d.activeKind = kind
	d.mu.Unlock()
}

func (d *Daemon) shouldZoomWheel(pt POINT) bool {
	d.mu.Lock()
	win, kind := d.win, d.activeKind
	d.mu.Unlock()
	if win == nil || (kind != "image" && kind != "text") {
		return false
	}
	h := uintptr(win.NativeWindow())
	if h == 0 {
		return false
	}
	// 只在自己的窗口上劫持：窗口不可见 / 光标下不是我们的窗口就放行
	if vis, _, _ := procIsWindowVisible.Call(h); vis == 0 {
		return false
	}
	return windowRootAt(pt) == h
}

func (d *Daemon) shouldHideOnClick(pt POINT) bool {
	if d.settings != nil && d.settings.KeepOpenOutsideClick() {
		return false
	}
	win := d.window()
	if win == nil {
		return false
	}
	h := uintptr(win.NativeWindow())
	if h == 0 {
		return false
	}
	if vis, _, _ := procIsWindowVisible.Call(h); vis == 0 {
		return false
	}
	under := windowRootAt(pt)
	if under == 0 {
		return true
	}
	return under != h
}

// windowRootAt 返回坐标下窗口的顶层句柄（0 表示没有窗口）。
func windowRootAt(pt POINT) uintptr {
	packed := uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32
	under, _, _ := procWindowFromPoint.Call(packed)
	if under == 0 {
		return 0
	}
	if root, _, _ := procGetAncestor.Call(under, 2); root != 0 { // GA_ROOT
		return root
	}
	return under
}

func (d *Daemon) hidePreview() {
	win := d.window()
	if win == nil || !win.IsVisible() {
		return
	}
	logx.Debugf("window", "hide preview")
	// 全屏时先退全屏，别让下次打开还停在没 UI 的全屏状态
	if win.IsFullscreen() {
		win.UnFullscreen()
		win.EmitEvent("fullscreen", false)
	}
	win.Hide()
}

func (d *Daemon) emitZoom(delta int) {
	if win := d.window(); win != nil {
		win.EmitEvent("zoom", delta)
	}
}

func (d *Daemon) handleEscape() bool {
	win := d.window()
	if win == nil || !win.IsVisible() {
		return false
	}
	if win.IsFullscreen() {
		win.UnFullscreen()
		win.EmitEvent("fullscreen", false)
		return true
	}
	win.EmitEvent("escape")
	return true
}

func (d *Daemon) toggleFullscreen() bool {
	win := d.window()
	if win == nil || !win.IsVisible() {
		return false
	}
	full := !win.IsFullscreen()
	if full {
		win.Fullscreen()
	} else {
		win.UnFullscreen()
	}
	win.EmitEvent("fullscreen", full)
	return true
}

// EnsureWindow 拿到（或第一次创建）预览窗。启动预热和按空格都走这里，
// 所以正常路径上永远是「已存在的窗口」，不会在按键时新建 WebView。
func (d *Daemon) EnsureWindow(fg uintptr) application.Window {
	d.mu.Lock()
	defer d.mu.Unlock()

	if w, ok := d.app.Window.GetByName("preview"); ok {
		d.win = w
		return w
	}
	created := time.Now()

	r := workAreaFor(fg)
	winW, winH := 900, 700
	if d.settings != nil {
		winW, winH = d.settings.WindowPreset()
	}
	if maxW := int(r.Right - r.Left - 32); winW > maxW {
		winW = maxW
	}
	if maxH := int(r.Bottom - r.Top - 32); winH > maxH {
		winH = maxH
	}
	x := int(r.Left) + (int(r.Right-r.Left)-winW)/2
	y := int(r.Top) + (int(r.Bottom-r.Top)-winH)/2
	if x < int(r.Left)+16 {
		x = int(r.Left) + 16
	}
	if y < int(r.Top)+16 {
		y = int(r.Top) + 16
	}

	win := d.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "preview",
		Title:            "OmniPeek",
		URL:              "/",
		Width:            winW,
		Height:           winH,
		X:                x,
		Y:                y,
		InitialPosition:  application.WindowXY,
		Frameless:        true,
		AlwaysOnTop:      true,
		Hidden:           true,
		BackgroundType:   application.BackgroundTypeTransparent, // 圆角由 CSS 画，窗口四角透明
		BackgroundColour: application.NewRGB(242, 242, 247),
		Windows: application.WindowsWindow{
			Theme:                             application.Light,
			HiddenOnTaskbar:                   true,
			ExStyle:                           0x00000080, // WS_EX_TOOLWINDOW
			DisableFramelessWindowDecorations: false,
		},
	})
	d.win = win
	logx.Infof("window", "preview window created size=%dx%d took=%s", winW, winH, logx.Ms(time.Since(created)))

	// 窗口句柄是异步出现的：等它出来再上圆角。Win11 走 DWM（平滑），
	// Win10 用区域裁剪兜底（SetWindowRgn，100% 生效）。窗口可缩放，
	// 区域按当前尺寸涂，监听到尺寸变化就重涂。
	go roundWindowWhileAlive(win, 18) // 与 CSS --radius-window: 18px 对齐

	return win
}

// roundWindowWhileAlive 等窗口句柄出现后上圆角：Win11 走 DWM，Win10 用
// SetWindowRgn 区域裁剪兜底；尺寸变化（拖拽/DPI 切换）时重涂。
// 窗口销毁后循环自动退出（IsWindow 检查），不留悬挂 goroutine。
func roundWindowWhileAlive(w application.Window, radius int32) {
	var h uintptr
	for i := 0; i < 100; i++ {
		h = uintptr(w.NativeWindow())
		if h != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if h == 0 {
		return
	}
	roundWindowCorners(h)
	var lastW, lastH int32 = -1, -1
	for {
		if r1, _, _ := procIsWindow.Call(h); r1 == 0 {
			return
		}
		var rc RECT
		if r, _, _ := procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&rc))); r != 0 {
			cw, ch := rc.Right-rc.Left, rc.Bottom-rc.Top
			if cw != lastW || ch != lastH {
				if applyWindowRegion(h, radius) {
					logx.Debugf("window", "window region %dx%d applied", cw, ch)
				}
				lastW, lastH = cw, ch
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// applyWindowPreset 把设置里的窗口尺寸预设作用到已存在的预览窗并居中。
// 预设尺寸超过当前显示器工作区时按工作区收窄（与首次创建时的钳制一致）。
func (d *Daemon) applyWindowPreset(win application.Window, fg uintptr) {
	if win == nil || d.settings == nil {
		return
	}
	winW, winH := d.settings.WindowPreset()
	if winW <= 0 || winH <= 0 {
		return
	}
	r := workAreaFor(fg)
	if maxW := int(r.Right - r.Left - 32); winW > maxW && maxW > 0 {
		winW = maxW
	}
	if maxH := int(r.Bottom - r.Top - 32); winH > maxH && maxH > 0 {
		winH = maxH
	}
	win.SetSize(winW, winH)
	win.Center()
}

// applySettings 把「窗口相关设置」立刻作用到当前窗口（改完设置不用重启）。
func (d *Daemon) applySettings() {
	win := d.window()
	if win == nil || d.settings == nil {
		return
	}
	win.SetAlwaysOnTop(d.settings.TopmostEnabled())
}

func (d *Daemon) OpenSettings() {
	// 设置窗口不是置顶的；预览是，所以先收起，免得挡住设置
	d.hideIfVisible()
	if w, ok := d.app.Window.GetByName("settings"); ok {
		w.Show()
		w.Focus()
		return
	}
	// 无边框窗 + CSS 圆角 + 自绘关闭按钮，与预览窗同一套机制。
	// 之前试过「原生边框 + SetWindowRgn 裁圆角」：DWM 不按区域重画边框，
	// 角上外框方、内容圆，标题栏按钮也不对——原生框架窗口不走这条路。
	w := d.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "settings",
		Title:            "OmniPeek 设置",
		URL:              "/settings.html",
		Width:            560,
		Height:           600,
		MinWidth:         460,
		MinHeight:        420,
		InitialPosition:  application.WindowCentered,
		Frameless:        true,
		BackgroundType:   application.BackgroundTypeTransparent, // 圆角由 CSS 画，四角透明
		BackgroundColour: application.NewRGB(242, 242, 247),
		Windows: application.WindowsWindow{
			Theme:                             application.Light,
			DisableFramelessWindowDecorations: false, // 保留无边框窗的边缘缩放
		},
	})
	w.Show()
	w.Focus()
	go roundWindowWhileAlive(w, 18) // 与 CSS --radius: 18px 对齐
}
