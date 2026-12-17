package appcore

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"

	"OmniPeek/internal/archives"
	"OmniPeek/internal/logx"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers"
	"OmniPeek/internal/sqlitepreview"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type PreviewService struct {
	svc *preview.Service
	app *application.App

	// paused：托盘菜单「暂停空格预览」的运行时开关（不持久化，重启即恢复）
	paused atomic.Bool
}

func NewPreviewService() *PreviewService {
	reg := preview.NewRegistry(previewers.All()...)
	return &PreviewService{svc: preview.NewService(reg)}
}

// SetApp 由入口在 application.New 之后回填应用句柄（服务先于 app 创建）。
func (p *PreviewService) SetApp(a *application.App) { p.app = a }

func (p *PreviewService) GetPreview(path string) preview.Result {
	res := p.svc.Render(context.Background(), path)
	// 记住当前标签的类型，全局钩子据此决定 Ctrl+滚轮要不要接管
	if daemon != nil {
		daemon.setActiveKind(string(res.Kind))
	}
	if res.Error != "" {
		logx.Warnf("preview", "result error path=%s err=%s", logx.Redact(path), res.Error)
	}
	return res
}

func (p *PreviewService) ReportLatency(ms float64, path string) {
	logx.Infof("paint", "space->paint %.1fms file=%s", ms, logx.Redact(path))
}

func (p *PreviewService) HideWindow() {
	// 走 daemon.hidePreview：全屏时先退全屏再藏，避免下次打开停在异常状态
	if daemon != nil {
		daemon.hidePreview()
		return
	}
	if p.app == nil {
		p.app = application.Get()
	}
	if w, ok := p.app.Window.GetByName("preview"); ok {
		w.Hide()
	}
}

// LogClient 让前端把关键错误/告警写进同一份日志（前端异常以前只留在 UI 上看不见）。
func (p *PreviewService) LogClient(level, msg string) {
	switch level {
	case "error":
		logx.Errorf("ui", "%s", msg)
	case "warn":
		logx.Warnf("ui", "%s", msg)
	case "debug":
		logx.Debugf("ui", "%s", msg)
	default:
		logx.Infof("ui", "%s", msg)
	}
}

// LogPath 返回当前日志文件路径，设置页用来显示/复制。
func (p *PreviewService) LogPath() string { return logx.Path() }

// Formats 返回支持格式表（分类 → 扩展名 → 实际预览器），设置页直接渲染。
func (p *PreviewService) Formats() []previewers.FormatGroup {
	return previewers.Formats(p.svc.Registry())
}

// ---- 托盘菜单窗（E 苹果风自定义菜单）的动作入口 ----

// IsPreviewPaused 返回空格预览是否处于暂停（菜单窗据此显示文案）。
func (p *PreviewService) IsPreviewPaused() bool { return p.paused.Load() }

// TogglePreviewPaused 切换暂停/恢复，返回切换后的状态。
func (p *PreviewService) TogglePreviewPaused() bool {
	now := !p.paused.Load()
	p.paused.Store(now)
	if now && daemon != nil {
		daemon.hideIfVisible() // 暂停时顺手收起当前预览
	}
	logx.Infof("app", "space preview paused=%v", now)
	return now
}

// TrayOpenSettings 打开设置窗口（托盘菜单项）。
func (p *PreviewService) TrayOpenSettings() {
	if daemon != nil {
		daemon.OpenSettings()
	}
}

// TrayOpenFormats 打开支持格式文档（托盘菜单项）。
func (p *PreviewService) TrayOpenFormats() { openURL(formatsDocURL()) }

// TrayQuit 退出应用（托盘菜单项）。
func (p *PreviewService) TrayQuit() {
	if daemon != nil {
		daemon.quit()
	}
}

// HideTrayMenu 收起托盘菜单小窗（点完任意项/失焦时由前端调用）。
func (p *PreviewService) HideTrayMenu() {
	if p.app == nil {
		p.app = application.Get()
	}
	if w, ok := p.app.Window.GetByName("traymenu"); ok {
		w.Hide()
	}
}

// OpenLogFolder 在资源管理器里打开日志目录（用户点按钮时才调用）。
func (p *PreviewService) OpenLogFolder() error {
	dir := logx.Dir()
	if dir == "" {
		logx.Warnf("ui", "open log folder: log dir not initialized")
		return fmt.Errorf("日志尚未初始化")
	}
	logx.Infof("ui", "open log folder path=%s", dir)

	if err := exec.Command("explorer.exe", dir).Start(); err == nil {
		return nil
	} else {
		logx.Warnf("ui", "explorer.exe failed: %v", err)
	}
	// explorer 起不来时退一步用 shell 打开
	if err := exec.Command("cmd", "/c", "start", "", dir).Start(); err != nil {
		logx.Warnf("ui", "open log folder failed: %v", err)
		return err
	}
	return nil
}

func (p *PreviewService) ToggleFullscreen() {
	if daemon != nil {
		daemon.toggleFullscreen()
	}
}

// ExtractArchiveEntry 解压压缩包里的一个条目，返回缓存文件的绝对路径。
func (p *PreviewService) ExtractArchiveEntry(archivePath, entry string) (string, error) {
	st, err := os.Stat(archivePath)
	if err != nil {
		return "", err
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", archivePath, st.Size(), st.ModTime().UnixNano())))
	key := hex.EncodeToString(sum[:])[:24]
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	root := filepath.Join(base, "OmniPeek", "archive", key)
	return archives.Extract(archivePath, entry, root)
}

// SQLiteRows 读取一页表格数据，返回 JSON（前端直接渲染）。
func (p *PreviewService) SQLiteRows(path, table string, offset int) string {
	page, err := sqlitepreview.Query(path, table, offset, 200)
	if err != nil {
		b, _ := json.Marshal(map[string]any{"error": err.Error()})
		return string(b)
	}
	b, _ := json.Marshal(page)
	return string(b)
}
