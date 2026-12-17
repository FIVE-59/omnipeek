package main

import (
	"embed"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"OmniPeek/internal/appcore"
	"OmniPeek/internal/localfiles"
	"OmniPeek/internal/logx"
	"OmniPeek/internal/previewers"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

//go:embed build/tray-light-32.png
var trayLight []byte

//go:embed build/tray-dark-32.png
var trayDark []byte

func main() {
	started := time.Now()
	if err := logx.Init(logx.Options{Level: logLevel()}); err != nil {
		log.Printf("log init: %v", err)
	}
	defer logx.Close()
	logx.Infof("app", "start version=%s os=%s arch=%s pid=%d args=%q",
		appcore.AppVersion, runtime.GOOS, runtime.GOARCH, os.Getpid(), redactArgs(os.Args[1:]))

	svc := appcore.NewPreviewService()

	app := application.New(application.Options{
		Name:        "OmniPeek",
		Description: "Space preview for Windows",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: localfiles.Handler(application.AssetFileServerFS(assets)),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.omnipk.overlay",
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
	})
	svc.SetApp(app)

	settings := appcore.NewSettingsService(app)
	app.RegisterService(application.NewService(settings))

	// 应急入口：命令行设置/覆盖 Office 密码（设置页也能改）
	if pw := argValue("--office-password"); pw != "" {
		if err := settings.SetOfficePassword(pw); err != nil {
			log.Printf("office password: %v", err)
		}
	}

	d := appcore.NewDaemon(app, svc, settings)
	d.Start()

	// 预热预览窗 + 清理过期缓存 + 预热语法高亮（都是后台，不挡启动）
	if settings.WarmupEnabled() {
		go func() {
			time.Sleep(600 * time.Millisecond)
			d.EnsureWindow(0)
		}()
	} else {
		logx.Infof("window", "warmup disabled, first preview creates the window")
	}
	go appcore.CleanCaches(settings)
	go previewers.Warmup()

	tray := app.SystemTray.New()
	tray.SetIcon(trayLight)
	tray.SetDarkModeIcon(trayDark)
	tray.SetTooltip("OmniPeek · 空格预览")

	// 托盘左/右键都弹 E 苹果风自定义菜单窗，定位自己算：Wails AttachWindow
	// 的默认定位把屏幕 WorkArea（物理像素）和窗口 Bounds（DIP）混算，缩放屏上
	// 会把菜单底部推进任务栏后面（0.6.13 及之前「菜单被任务栏挡住」的根因）。
	// 单击连发（闪退）由 250ms 自防抖 + WindowDebounce 双保险。
	appcore.EnsureTrayMenuWindow(app)
	tray.OnClick(func() { appcore.ToggleTrayMenuWindow(app) })
	tray.OnRightClick(func() { appcore.ToggleTrayMenuWindow(app) })
	tray.WindowDebounce(200 * time.Millisecond)

	tray.OnDoubleClick(func() { d.OpenSettings() })

	if path := argValue("--preview"); path != "" {
		go func() {
			time.Sleep(500 * time.Millisecond)
			d.OpenPaths(strings.Split(path, "|"), 0)
		}()
	}
	if appcore.HasArg("--settings") {
		go func() {
			time.Sleep(600 * time.Millisecond)
			d.OpenSettings()
		}()
	}

	if err := app.Run(); err != nil {
		logx.Errorf("app", "run failed: %v", err)
		log.Fatal(err)
	}
	logx.Infof("app", "exit uptime=%s", logx.Ms(time.Since(started)))
}

// logLevel 解析 --verbose / --log-level=debug|info|warn|error。
func logLevel() logx.Level {
	if appcore.HasArg("--verbose") {
		return logx.LevelDebug
	}
	switch strings.ToLower(argValue("--log-level")) {
	case "debug":
		return logx.LevelDebug
	case "warn":
		return logx.LevelWarn
	case "error":
		return logx.LevelError
	}
	return logx.LevelInfo
}

func argValue(name string) string {
	for i := 1; i < len(os.Args); i++ {
		a := os.Args[i]
		// --name=value
		if len(a) > len(name) && strings.EqualFold(a[:len(name)], name) && a[len(name)] == '=' {
			return a[len(name)+1:]
		}
		// --name value
		if strings.EqualFold(a, name) && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return ""
}

// redactArgs 只把像路径的参数打码，其余开关原样保留（便于排查）。
func redactArgs(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if strings.ContainsAny(a, `\/`) {
			out[i] = logx.Redact(a)
			continue
		}
		out[i] = a
	}
	return out
}
