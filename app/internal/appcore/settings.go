package appcore

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"OmniPeek/internal/logx"
	"OmniPeek/internal/office"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Settings 落盘结构。新增字段一律选「零值 = 默认行为」的名字
// （例如 NoTopmost 而不是 Topmost），这样老配置文件缺字段也能正确升级。
type Settings struct {
	Autostart         bool   `json:"autostart"`
	Theme             string `json:"theme"` // light | dark | system
	OfficePasswordEnc string `json:"officePasswordEnc,omitempty"`

	Trigger         string `json:"trigger,omitempty"`    // hover | selection
	WindowSize      string `json:"windowSize,omitempty"` // remember | small | medium | large | fullscreen
	WindowW         int    `json:"windowW,omitempty"`
	WindowH         int    `json:"windowH,omitempty"`
	NoTopmost       bool   `json:"noTopmost,omitempty"`
	KeepOpenOutside *bool  `json:"keepOpenOutside,omitempty"` // nil = 默认「点外部不收起」
	NoWarmup        bool   `json:"noWarmup,omitempty"`
	LogLevel        string `json:"logLevel,omitempty"`     // info | debug
	LogFullPaths    bool   `json:"logFullPaths,omitempty"` // true = 日志记录完整路径（默认脱敏）
	CacheDays       int    `json:"cacheDays,omitempty"`    // 默认 7 天
	CacheNever      bool   `json:"cacheNever,omitempty"`
}

// 默认值集中在这里，新增字段只改这一处。
func defaultSettings() Settings {
	return Settings{
		Theme:      "system",
		Trigger:    "hover",
		WindowSize: "remember",
		LogLevel:   "info",
		CacheDays:  7,
	}
}

// SettingsView 返回给设置页，不把密码（或密文）带回前端。
type SettingsView struct {
	Autostart         bool   `json:"autostart"`
	Theme             string `json:"theme"`
	OfficePasswordSet bool   `json:"officePasswordSet"`

	Trigger         string `json:"trigger"`
	WindowSize      string `json:"windowSize"`
	WindowW         int    `json:"windowW"`
	WindowH         int    `json:"windowH"`
	Topmost         bool   `json:"topmost"`
	KeepOpenOutside bool   `json:"keepOpenOutside"`
	Warmup          bool   `json:"warmup"`
	LogLevel        string `json:"logLevel"`
	LogFullPaths    bool   `json:"logFullPaths"`
	CacheDays       int    `json:"cacheDays"`
	CacheNever      bool   `json:"cacheNever"`
	Version         string `json:"version"`
}

type SettingsService struct {
	app *application.App

	mu            sync.Mutex
	path          string
	s             Settings
	pendingUpdate *updateManifest // 最近一次 CheckUpdate 发现的新版本（InstallUpdate 用）
}

func NewSettingsService(app *application.App) *SettingsService {
	dir, _ := os.UserConfigDir()
	path := filepath.Join(dir, "OmniPeek", "settings.json")
	return newSettingsServiceAt(path, app)
}

// newSettingsServiceAt 指定配置文件路径（测试用，避免碰真实的 %APPDATA%）。
func newSettingsServiceAt(path string, app *application.App) *SettingsService {
	svc := &SettingsService{app: app, path: path, s: defaultSettings()}
	svc.load()
	return svc
}

func (s *SettingsService) load() {
	b, err := os.ReadFile(s.path)
	if err != nil {
		if !os.IsNotExist(err) {
			logx.Warnf("settings", "read %s failed: %v", s.path, err)
		}
		s.applyLogSettings()
		return
	}
	if err := json.Unmarshal(b, &s.s); err != nil {
		logx.Warnf("settings", "parse %s failed, using defaults: %v", s.path, err)
		s.s = defaultSettings()
	}
	s.normalize()
	s.applyLogSettings()
	if s.s.OfficePasswordEnc != "" {
		raw, err := base64.StdEncoding.DecodeString(s.s.OfficePasswordEnc)
		if err != nil {
			logx.Warnf("settings", "office password base64 invalid: %v", err)
			return
		}
		pw, err := unprotectString(raw)
		if err != nil {
			/* 以前这里静默吞掉：解密失败时设置页还显示「已设置」，
			   实际预览加密文档却一直要密码，排查时看不到任何线索。 */
			logx.Warnf("settings", "office password decrypt failed: %v", err)
			return
		}
		if pw != "" {
			office.SetPassword(pw)
		}
	}
}

// normalize 把缺失/越界的字段拉回合法值。
func (s *SettingsService) normalize() {
	if s.s.Theme != "light" && s.s.Theme != "dark" {
		s.s.Theme = "system"
	}
	if s.s.Trigger != "selection" {
		s.s.Trigger = "hover"
	}
	switch s.s.WindowSize {
	case "small", "medium", "large", "fullscreen", "remember":
	default:
		s.s.WindowSize = "remember"
	}
	switch s.s.LogLevel {
	case "debug", "warn", "error", "info":
	default:
		s.s.LogLevel = "info"
	}
	if s.s.CacheDays <= 0 {
		s.s.CacheDays = 7
	}
}

func (s *SettingsService) applyLogSettings() {
	logx.SetLevel(logx.ParseLevel(s.s.LogLevel))
	logx.SetRedactPaths(!s.s.LogFullPaths)
}

func (s *SettingsService) saveLocked() {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		logx.Warnf("settings", "create dir failed: %v", err)
		return
	}
	b, err := json.MarshalIndent(s.s, "", "  ")
	if err != nil {
		logx.Warnf("settings", "encode failed: %v", err)
		return
	}
	if err := os.WriteFile(s.path, b, 0o644); err != nil {
		logx.Warnf("settings", "write %s failed: %v", s.path, err)
	}
}

func (s *SettingsService) Get() SettingsView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return SettingsView{
		Autostart:         s.s.Autostart,
		Theme:             s.s.Theme,
		OfficePasswordSet: s.s.OfficePasswordEnc != "",
		Trigger:           s.s.Trigger,
		WindowSize:        s.s.WindowSize,
		WindowW:           s.s.WindowW,
		WindowH:           s.s.WindowH,
		Topmost:           !s.s.NoTopmost,
		KeepOpenOutside:   s.keepOpenOutsideLocked(),
		Warmup:            !s.s.NoWarmup,
		LogLevel:          s.s.LogLevel,
		LogFullPaths:      s.s.LogFullPaths,
		CacheDays:         s.s.CacheDays,
		CacheNever:        s.s.CacheNever,
		Version:           AppVersion,
	}
}

// ---------------------------------------------------------------- 行为存取

// keepOpenOutsideLocked 供 Get 使用（调用方已持锁）。
func (s *SettingsService) keepOpenOutsideLocked() bool {
	if s.s.KeepOpenOutside == nil {
		return true
	}
	return *s.s.KeepOpenOutside
}

func (s *SettingsService) Trigger() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.s.Trigger
}

func (s *SettingsService) TopmostEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.s.NoTopmost
}

func (s *SettingsService) KeepOpenOutsideClick() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.s.KeepOpenOutside == nil {
		return true
	}
	return *s.s.KeepOpenOutside
}

func (s *SettingsService) WarmupEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.s.NoWarmup
}

// WindowPreset 返回预览窗应该用的初始尺寸。
func (s *SettingsService) WindowPreset() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch s.s.WindowSize {
	case "small":
		return 760, 560
	case "large":
		return 1100, 800
	case "fullscreen":
		// 打开后会立刻进全屏；这里只给创建窗口一个合理的初始尺寸
		return 1100, 800
	case "medium":
		return 900, 700
	}
	// remember：有记录就用记录，否则用默认
	if s.s.WindowW >= 520 && s.s.WindowH >= 380 {
		return s.s.WindowW, s.s.WindowH
	}
	return 900, 700
}

// FullscreenOnOpen 表示每次打开预览窗都直接全屏。
func (s *SettingsService) FullscreenOnOpen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.s.WindowSize == "fullscreen"
}

// SaveWindowSize 记住用户拖出来的尺寸（仅 remember 模式生效）。
func (s *SettingsService) SaveWindowSize(w, h int) {
	if w < 520 || h < 380 || w > 4000 || h > 3000 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.s.WindowSize != "remember" {
		return
	}
	if s.s.WindowW == w && s.s.WindowH == h {
		return
	}
	s.s.WindowW, s.s.WindowH = w, h
	s.saveLocked()
}

// CachePolicy 返回自动清理天数（never=true 表示不清理）。
func (s *SettingsService) CachePolicy() (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.s.CacheDays, s.s.CacheNever
}

// ---------------------------------------------------------------- 设置写入

func (s *SettingsService) SetTrigger(v string) {
	if v != "selection" {
		v = "hover"
	}
	s.mu.Lock()
	s.s.Trigger = v
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "trigger=%s", v)
}

func (s *SettingsService) SetWindowSize(mode string) {
	switch mode {
	case "small", "medium", "large", "fullscreen", "remember":
	default:
		mode = "remember"
	}
	s.mu.Lock()
	s.s.WindowSize = mode
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "windowSize=%s", mode)
	if daemon != nil {
		daemon.applySettings()
	}
}

func (s *SettingsService) SetTopmost(enabled bool) {
	s.mu.Lock()
	s.s.NoTopmost = !enabled
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "topmost=%v", enabled)
	if daemon != nil {
		daemon.applySettings()
	}
}

func (s *SettingsService) SetKeepOpenOutside(enabled bool) {
	s.mu.Lock()
	s.s.KeepOpenOutside = &enabled
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "keepOpenOutside=%v", enabled)
}

func (s *SettingsService) SetWarmup(enabled bool) {
	s.mu.Lock()
	s.s.NoWarmup = !enabled
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "warmup=%v（下次启动生效）", enabled)
}

func (s *SettingsService) SetLogLevel(v string) {
	switch v {
	case "debug", "warn", "error":
	default:
		v = "info"
	}
	s.mu.Lock()
	s.s.LogLevel = v
	s.saveLocked()
	s.mu.Unlock()
	s.applyLogSettings()
	logx.Infof("settings", "logLevel=%s", v)
}

func (s *SettingsService) SetLogFullPaths(enabled bool) {
	s.mu.Lock()
	s.s.LogFullPaths = enabled
	s.saveLocked()
	s.mu.Unlock()
	s.applyLogSettings()
	logx.Infof("settings", "logFullPaths=%v", enabled)
}

func (s *SettingsService) SetCachePolicy(days int, never bool) {
	switch days {
	case 0, 7, 14, 30, 90:
	default:
		days = 7
	}
	s.mu.Lock()
	s.s.CacheDays = days
	s.s.CacheNever = never
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "cacheDays=%d never=%v", days, never)
}

// Reset 恢复默认设置（保留 Office 密码，避免用户还要重输一遍）。
func (s *SettingsService) Reset() error {
	s.mu.Lock()
	keepPW := s.s.OfficePasswordEnc
	s.s = defaultSettings()
	s.s.OfficePasswordEnc = keepPW
	s.saveLocked()
	s.mu.Unlock()

	s.applyLogSettings()
	if s.app != nil {
		s.app.Event.Emit("theme", "system")
	}
	if daemon != nil {
		daemon.applySettings()
	}
	logx.Infof("settings", "reset to defaults")
	return nil
}

// ---------------------------------------------------------------- 缓存

// CacheInfo 是缓存目录的占用统计。
type CacheInfo struct {
	Office  int64 `json:"office"`
	OFD     int64 `json:"ofd"`
	Archive int64 `json:"archive"`
	Preview int64 `json:"preview"`
	Total   int64 `json:"total"`
	Files   int   `json:"files"`
}

func cacheDirs() map[string]string {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil
	}
	root := filepath.Join(base, "OmniPeek")
	return map[string]string{
		"office":  filepath.Join(root, "office"),
		"ofd":     filepath.Join(root, "ofd"),
		"archive": filepath.Join(root, "archive"),
		"preview": filepath.Join(root, "cache"),
	}
}

// CacheStats 统计各缓存目录占用（设置页显示）。
func (s *SettingsService) CacheStats() CacheInfo {
	out := CacheInfo{}
	// 缓存目录可能被压缩包解压塞进成千上万个小文件：给统计一个总预算，
	// 超时就返回已统计的部分（设置页只用来展示占用，不值得卡住 UI）。
	deadline := time.Now().Add(800 * time.Millisecond)
	for key, dir := range cacheDirs() {
		size, files := dirSizeBudget(dir, deadline)
		out.Total += size
		out.Files += files
		switch key {
		case "office":
			out.Office = size
		case "ofd":
			out.OFD = size
		case "archive":
			out.Archive = size
		case "preview":
			out.Preview = size
		}
		if time.Now().After(deadline) {
			break
		}
	}
	return out
}

func dirSizeBudget(dir string, deadline time.Time) (int64, int) {
	var size int64
	files := 0
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if time.Now().After(deadline) {
			return filepath.SkipAll
		}
		if info, err := d.Info(); err == nil {
			size += info.Size()
			files++
		}
		return nil
	})
	return size, files
}

// ClearCaches 删掉所有缓存文件（保留目录），并顺带清掉内存里的结果缓存。
func (s *SettingsService) ClearCaches() CacheInfo {
	removed := 0
	for _, dir := range cacheDirs() {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			if os.Remove(p) == nil {
				removed++
			}
			return nil
		})
	}
	if daemon != nil && daemon.svc != nil {
		daemon.svc.svc.Clear()
	}
	logx.Infof("cache", "manual clear removed=%d", removed)
	return s.CacheStats()
}

// SetOfficePassword 保存 Office 打开密码（DPAPI 加密后落盘）；传空字符串表示清除。
func (s *SettingsService) SetOfficePassword(pw string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if pw == "" {
		s.s.OfficePasswordEnc = ""
		office.SetPassword("")
		s.saveLocked()
		logx.Infof("settings", "office password cleared")
		return nil
	}

	enc, err := protectString(pw)
	if err != nil {
		return err
	}
	s.s.OfficePasswordEnc = base64.StdEncoding.EncodeToString(enc)
	office.SetPassword(pw)
	s.saveLocked()
	logx.Infof("settings", "office password updated len=%d", len(pw))
	return nil
}

func (s *SettingsService) AutostartEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.s.Autostart
}

func (s *SettingsService) SetAutostart(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := setAutostart(enabled); err != nil {
		return err
	}
	s.s.Autostart = enabled
	s.saveLocked()
	logx.Infof("settings", "autostart=%v", enabled)
	return nil
}

func (s *SettingsService) SetTheme(theme string) {
	switch theme {
	case "light", "dark", "system":
	default:
		theme = "system"
	}
	s.mu.Lock()
	s.s.Theme = theme
	s.saveLocked()
	s.mu.Unlock()
	logx.Infof("settings", "theme=%s", theme)
	if s.app != nil {
		s.app.Event.Emit("theme", theme)
	}
}

// Version 给设置页显示用。
const AppVersion = "0.6.26"

func (s *SettingsService) Version() string {
	return AppVersion
}

// OpenProjectPage 用默认浏览器打开项目主页（设置页「关于」）。
func (s *SettingsService) OpenProjectPage() { openURL(repoBase) }

// OpenLicensePage 打开第三方许可与声明。
func (s *SettingsService) OpenLicensePage() {
	openURL(repoBase + "/blob/master/THIRD-PARTY-NOTICES.md")
}

func (s *SettingsService) Quit() {
	if daemon != nil {
		daemon.quit()
		return
	}
	if s.app != nil {
		s.app.Quit()
	}
}
