package appcore

import (
	"math"
	"sync/atomic"
	"time"
	"unsafe"

	"OmniPeek/internal/logx"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 托盘菜单窗尺寸（DIP）；弹窗定位在 trayPopupPos 里按 DPI 换算成物理像素
const (
	trayMenuW = 292
	trayMenuH = 268
)

// EnsureTrayMenuWindow 创建/复用托盘菜单小窗（E 苹果风自定义菜单）。
// 托盘左键 = Wails AttachWindow 自动定位并显示/隐藏；右键同样弹本菜单。
func EnsureTrayMenuWindow(app *application.App) application.Window {
	if w, ok := app.Window.GetByName("traymenu"); ok {
		return w
	}
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "traymenu",
		Title:            "OmniPeek 菜单",
		URL:              "/traymenu.html",
		Width:            trayMenuW,
		Height:           trayMenuH,
		InitialPosition:  application.WindowCentered, // AttachWindow 显示时会重新定位到托盘旁
		Frameless:        true,
		AlwaysOnTop:      true,
		Hidden:           true,
		DisableResize:    true,
		BackgroundType:   application.BackgroundTypeTransparent, // 圆角由 CSS 画，窗口四角透明
		BackgroundColour: application.NewRGB(245, 245, 247),
		Windows: application.WindowsWindow{
			// 不固定 Theme：跟随系统深浅，深色用户才能拿到深色菜单（HTML 内联脚本同步配色）
			HiddenOnTaskbar: true,
			ExStyle:         0x00000080, // WS_EX_TOOLWINDOW：不进任务栏和 Alt+Tab
		},
	})
	logx.Infof("window", "tray menu window created")
	// 圆角：DWM（Win11）+ 区域裁剪兜底（Win10）。菜单窗固定尺寸，涂一次即可。
	go func(w application.Window) {
		var h uintptr
		for i := 0; i < 100; i++ {
			h = uintptr(w.NativeWindow())
			if h != 0 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if h != 0 {
			roundWindowCorners(h)
			applyWindowRegion(h, 14) // 与 CSS .card border-radius: 14px 对齐
		}
	}(win)
	return win
}

// ToggleTrayMenuWindow 托盘左/右键统一入口：光标定位（物理像素 + 工作区钳制，
// 绝不压任务栏）→ 换算 DIP 显示 → 强制置顶 → 抢前台。250ms 自防抖防单击连发。
var lastTrayToggle atomic.Int64

func ToggleTrayMenuWindow(app *application.App) {
	now := time.Now().UnixMilli()
	if now-lastTrayToggle.Load() < 250 {
		return
	}
	lastTrayToggle.Store(now)
	w, ok := app.Window.GetByName("traymenu")
	if !ok {
		w = EnsureTrayMenuWindow(app)
	}
	if w.IsVisible() {
		w.Hide()
		return
	}
	h := uintptr(w.NativeWindow())
	if h != 0 {
		var pt POINT
		if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r != 0 {
			dpi, _, _ := procGetDpiForWindow.Call(h)
			scale := 1.0
			if dpi > 0 {
				scale = float64(dpi) / 96
			}
			pw := int32(float64(trayMenuW) * scale)
			ph := int32(float64(trayMenuH) * scale)
			x, y := trayPopupPos(pt.X, pt.Y, pw, ph, 8)
			// Wails SetPosition 吃 DIP；光标/工作区是物理像素，换算后再给
			w.SetPosition(int(math.Round(float64(x)/scale)), int(math.Round(float64(y)/scale)))
		}
	}
	w.Show().Focus()
	if h != 0 {
		// 任务栏同为 topmost：弹窗若没被激活会被它压住，强制重回最顶层
		procSetWindowPos.Call(h, ^uintptr(0), 0, 0, 0, 0, 0x13) // HWND_TOPMOST | SWP_NOMOVE|NOSIZE|NOACTIVATE
	}
}
