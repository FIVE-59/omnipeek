// Package appcore 是 OmniPeek 的 Go 应用层：把 Win32 事件编排成预览动作，
// 并承载 Wails 绑定的服务（PreviewService / SettingsService）。
//
// 文件按职责划分（都在本包内，互相是小写直调）：
//
//	daemon.go    编排核心：全局钩子事件 → 悬停/选区 → 开预览窗
//	service.go   Wails 服务：预览取数/托盘动作/压缩包/SQLite
//	settings.go  设置持久化 + 缓存统计/清理策略
//	window.go    预览窗生命周期（创建/隐藏/全屏/缩放/Esc）
//	traymenu.go  托盘菜单小窗（自管定位，绕 Wails 混算 bug）
//	cleanup.go   过期缓存清理
//	win32.go     Win32 API：钩子、焦点/IME、显示器工作区、圆角
//	hover.go     MSAA：鼠标下元素名
//	selection.go COM：Explorer 选中项/文件夹
//	links.go     外链/仓库地址
//	secure.go    DPAPI 字符串保护（Office 密码）
//	autostart.go 注册表开机自启
//
// 依赖方向：appcore → internal 基座包（logx/preview/previewers/…）+ Wails；
// 基座包绝不反向依赖本包。入口 main.go 在 app 根（Wails 要求 package main 在模块根）。
package appcore

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"OmniPeek/internal/logx"
	"OmniPeek/internal/office"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Daemon 负责把「全局钩子收到的事件」翻译成「预览窗的动作」。
// 窗口细节在 window.go，钩子/Win32 在 win32.go，COM 选择在 selection.go。
type Daemon struct {
	app      *application.App
	svc      *PreviewService
	settings *SettingsService

	cmdCh chan string

	mu         sync.Mutex
	win        application.Window
	activeKind string
}

var daemon *Daemon

func NewDaemon(app *application.App, svc *PreviewService, settings *SettingsService) *Daemon {
	d := &Daemon{
		app:      app,
		svc:      svc,
		settings: settings,
		cmdCh:    make(chan string, 8),
	}
	daemon = d
	return d
}

func (d *Daemon) Start() {
	startComService()
	go d.commandLoop()
	if !HasArg("--no-autostart") && d.settings != nil && d.settings.AutostartEnabled() {
		if err := setAutostart(true); err != nil {
			logx.Warnf("app", "autostart sync failed: %v", err)
		}
	}
	if HasArg("--selftest") {
		go d.selftest()
	}
	logx.Infof("hook", "daemon started, installing keyboard hook")
	go installHook()
}

func (d *Daemon) commandLoop() {
	for cmd := range d.cmdCh {
		switch cmd {
		case "toggle":
			d.toggle()
		case "quit":
			d.quit()
		}
	}
}

// enqueue 保证钩子回调立刻返回：任何阻塞都会被 Windows 摘掉钩子。
func (d *Daemon) enqueue(cmd string) {
	select {
	case d.cmdCh <- cmd:
	default:
	}
}

// explorerContext 判断「现在按空格该不该预览」：前台必须是资源管理器，
// 且焦点不在编辑框/输入法里，也没有文本光标。
func (d *Daemon) explorerContext() bool {
	if os.Getenv("OMNIPEEK_TEST_FORCE") == "1" {
		return true
	}
	fg, focus, caret := guiFocus()
	if fg == 0 || !isExplorerClass(className(fg)) {
		return false
	}
	if isEditing(focus) || imeComposing(focus) || caret != 0 {
		return false
	}
	return true
}

func (d *Daemon) onSpace() bool {
	if !d.explorerContext() {
		logx.Debugf("hook", "space ignored: not explorer context")
		return false
	}
	if !toggleDebounced() {
		logx.Debugf("hook", "space ignored: debounced")
		return true
	}
	logx.Debugf("hook", "space accepted")
	d.enqueue("toggle")
	return true
}

func (d *Daemon) quit() {
	logx.Infof("app", "quit requested")
	office.Shutdown()
	d.app.Quit()
}

// toggle 是空格键的主流程：先看悬停，再看选中，最后开窗。
// 触发方式在设置里可选「悬停优先」或「仅选中」。
func (d *Daemon) toggle() {
	// 托盘菜单「暂停空格预览」时不响应空格
	if d.svc != nil && d.svc.IsPreviewPaused() {
		logx.Debugf("space", "preview paused, ignore toggle")
		return
	}
	span := logx.Start("space", "resolve-target")
	fg := foregroundWindow()
	if os.Getenv("OMNIPEEK_TEST_FORCE") == "1" && !isExplorerClass(className(fg)) {
		if ex := firstExplorerWindow(); ex != 0 {
			fg = ex
		}
	}

	mode := "hover"
	if d.settings != nil {
		mode = d.settings.Trigger()
	}

	var paths []string
	source := "hover"
	if mode != "selection" {
		if p := getHovered(fg); p != "" {
			paths = []string{p}
		}
	}
	if len(paths) == 0 {
		source = "selection"
		paths = getSelections(fg)
	}
	span.End("mode="+mode, "source="+source, "count="+strconv.Itoa(len(paths)))
	if len(paths) == 0 {
		logx.Debugf("space", "no target under cursor or selection")
		return
	}
	d.OpenPaths(paths, fg)
}

func (d *Daemon) OpenPaths(paths []string, fg uintptr) {
	win := d.EnsureWindow(fg)
	if win == nil {
		logx.Errorf("window", "EnsureWindow returned nil, cannot show preview")
		return
	}
	logx.Infof("window", "show preview paths=%d first=%s", len(paths), logx.Redact(paths[0]))
	wasVisible := win.IsVisible()
	topmost := true
	if d.settings != nil {
		topmost = d.settings.TopmostEnabled()
	}
	if !wasVisible {
		// 从隐藏态打开：先按「窗口尺寸」预设定好尺寸并居中，再显示窗口。
		d.applyWindowPreset(win, fg)
		win.Show()
		win.SetAlwaysOnTop(topmost)
		for _, p := range paths {
			// open 而不是 toggle：刚显示出来的窗口里旧标签可能还没收到 WindowHide 清理，
			// 用 open 保证这次一定是打开文件，不会被误判成「同文件再按一次 = 收起」。
			win.EmitEvent(previewOpenEvent(false), p)
		}
		// 「窗口尺寸」选了全屏：每次从隐藏打开都铺满屏幕（已在窗口内切标签不重复触发）
		if d.settings != nil && d.settings.FullscreenOnOpen() && !win.IsFullscreen() {
			win.Fullscreen()
			win.EmitEvent("fullscreen", true)
		}
		// Show() 是异步的：等窗口真出来后补一次 HWND_TOPMOST，避免被前台窗口盖住。
		// 不带 SWP_SHOWWINDOW：补置顶期间如果窗口已被收起，绝不能把它重新显示出来。
		if topmost {
			go func() {
				for i := 0; i < 120; i++ {
					h := uintptr(win.NativeWindow())
					if h != 0 {
						for k := 0; k < 2; k++ {
							if vis, _, _ := procIsWindowVisible.Call(h); vis != 0 {
								procSetWindowPos.Call(h, HWND_TOPMOST, 0, 0, 0, 0,
									SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
							}
							time.Sleep(120 * time.Millisecond)
						}
						return
					}
					time.Sleep(10 * time.Millisecond)
				}
			}()
		}
	} else {
		// 窗口本来就开着：按 toggle 语义交给前端——同一个文件再按一次收起，别的文件开新标签。
		// 这里不能再 Show/补置顶，否则前端收起窗口后又被后端拉回来，留下空白白窗。
		win.SetAlwaysOnTop(topmost)
		for _, p := range paths {
			win.EmitEvent(previewOpenEvent(true), p)
		}
	}
	if fg != 0 {
		procSetForegroundWindow.Call(fg)
	}
}

// previewOpenEvent 决定空格打开文件时发给前端的事件：
// 窗口从隐藏态打开用 open（旧标签可能还没清理，不能被当成再次按空格而收起）；
// 窗口本来就开着用 toggle（同一文件再按一次收起标签，另一个文件开新标签）。
func previewOpenEvent(wasVisible bool) string {
	if wasVisible {
		return "toggle"
	}
	return "open"
}

func (d *Daemon) selftest() {
	time.Sleep(800 * time.Millisecond)
	fg, focus, caret := guiFocus()
	ex := firstExplorerWindow()
	logx.Debugf("selftest", "fg=%x class=%s focus=%x focusClass=%s caret=%x explorer=%x hover=%q selections(ex)=%v",
		fg, className(fg), focus, className(focus), caret, ex,
		getHovered(fg), getSelections(ex))
}

func HasArg(name string) bool {
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, name) {
			return true
		}
	}
	return false
}
