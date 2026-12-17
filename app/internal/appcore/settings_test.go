package appcore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"OmniPeek/internal/office"
)

// 新装默认值：7 天清理、点外部不收起、悬停优先、记住尺寸、置顶、预热。
func TestSettingsDefaults(t *testing.T) {
	dir := t.TempDir()
	svc := newSettingsServiceAt(filepath.Join(dir, "settings.json"), nil)

	v := svc.Get()
	if v.CacheDays != 7 || v.CacheNever {
		t.Fatalf("缓存默认 = %d/%v，期望 7 天且自动清理", v.CacheDays, v.CacheNever)
	}
	if !v.KeepOpenOutside {
		t.Fatal("点外部应收起=关（即 KeepOpenOutside=true）")
	}
	if v.Trigger != "hover" {
		t.Fatalf("触发方式默认 = %q，期望 hover", v.Trigger)
	}
	if v.WindowSize != "remember" {
		t.Fatalf("窗口尺寸默认 = %q，期望 remember", v.WindowSize)
	}
	if !v.Topmost || !v.Warmup {
		t.Fatalf("置顶/预热默认都应开启：topmost=%v warmup=%v", v.Topmost, v.Warmup)
	}
	if v.LogLevel != "info" || v.LogFullPaths {
		t.Fatalf("日志默认 = %q/%v，期望 info + 脱敏", v.LogLevel, v.LogFullPaths)
	}
	if v.Autostart {
		t.Fatal("开机自启默认应关闭")
	}
}

// 老配置文件缺新字段时按新默认补齐，已有字段保留。
func TestSettingsLegacyMigration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	legacy := `{"autostart":true,"theme":"dark","cacheDays":30,"trigger":"selection","logLevel":"debug"}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := newSettingsServiceAt(path, nil)
	v := svc.Get()
	if !v.Autostart || v.Theme != "dark" {
		t.Fatalf("已有字段被覆盖：autostart=%v theme=%q", v.Autostart, v.Theme)
	}
	if v.CacheDays != 30 || v.LogLevel != "debug" || v.Trigger != "selection" {
		t.Fatalf("已有新字段没保留：days=%d level=%q trigger=%q", v.CacheDays, v.LogLevel, v.Trigger)
	}
	// 缺失的 keepOpenOutside 应按新默认「不收起」
	if !v.KeepOpenOutside {
		t.Fatal("缺 keepOpenOutside 时应默认不收起")
	}
	if v.WindowSize != "remember" || !v.Topmost || !v.Warmup {
		t.Fatalf("缺失字段没套默认：size=%q topmost=%v warmup=%v", v.WindowSize, v.Topmost, v.Warmup)
	}
}

// 越界/非法值要被 normalize 拉回合法值，不能把空窗口或 0 天写进去。
func TestSettingsNormalize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":"blue","trigger":"both","windowSize":"huge","logLevel":"trace","cacheDays":-5}`), 0o644); err != nil {
		t.Fatal(err)
	}
	v := newSettingsServiceAt(path, nil).Get()
	if v.Theme != "system" || v.Trigger != "hover" || v.WindowSize != "remember" || v.LogLevel != "info" || v.CacheDays != 7 {
		t.Fatalf("normalize 失败：%+v", v)
	}
}

// 重置应保留 Office 密码，其余回默认。
func TestSettingsResetKeepsPassword(t *testing.T) {
	dir := t.TempDir()
	svc := newSettingsServiceAt(filepath.Join(dir, "settings.json"), nil)
	svc.s.OfficePasswordEnc = "ciphertext"
	svc.s.Theme = "dark"
	svc.s.CacheDays = 90
	svc.s.Trigger = "selection"

	if err := svc.Reset(); err != nil {
		t.Fatal(err)
	}
	v := svc.Get()
	if v.Theme != "system" || v.CacheDays != 7 || v.Trigger != "hover" {
		t.Fatalf("重置后仍有残留：%+v", v)
	}
	if v.OfficePasswordSet != true {
		t.Fatal("重置不该清掉 Office 密码")
	}
}

// 重启后 Office 密码要能解回来：落盘的是 DPAPI 密文，重启后新实例必须还原成明文。
func TestSettingsPasswordSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	first := newSettingsServiceAt(path, nil)
	if err := first.SetOfficePassword("p@ss-1234"); err != nil {
		t.Fatalf("保存密码失败: %v", err)
	}
	// 密文里不该出现明文
	if raw, err := os.ReadFile(path); err == nil && strings.Contains(string(raw), "p@ss-1234") {
		t.Fatal("密码被明文写进了 settings.json")
	}

	second := newSettingsServiceAt(path, nil) // 模拟重启
	if !second.Get().OfficePasswordSet {
		t.Fatal("重启后设置页显示密码未设置")
	}
	if got := office.Password(); got != "p@ss-1234" {
		t.Fatalf("重启后 office 密码 = %q，期望 p@ss-1234", got)
	}
	office.SetPassword("")
}

// 窗口尺寸：预设档位与「记住上次」的边界。
func TestWindowPreset(t *testing.T) {
	dir := t.TempDir()
	svc := newSettingsServiceAt(filepath.Join(dir, "settings.json"), nil)

	if w, h := svc.WindowPreset(); w != 900 || h != 700 {
		t.Fatalf("默认尺寸 = %dx%d，期望 900x700", w, h)
	}
	svc.SetWindowSize("large")
	if w, h := svc.WindowPreset(); w != 1100 || h != 800 {
		t.Fatalf("large = %dx%d", w, h)
	}
	svc.SetWindowSize("fullscreen")
	if !svc.FullscreenOnOpen() {
		t.Fatal("fullscreen 没有被识别")
	}
	svc.SaveWindowSize(820, 600)
	if w, h := svc.WindowPreset(); w != 1100 || h != 800 {
		t.Fatalf("fullscreen 预设 = %dx%d", w, h)
	}
	svc.SetWindowSize("remember")
	svc.SaveWindowSize(1000, 760)
	if w, h := svc.WindowPreset(); w != 1000 || h != 760 {
		t.Fatalf("remember = %dx%d，期望 1000x760", w, h)
	}
	// 过小的尺寸不该被记住
	svc.SaveWindowSize(10, 10)
	if w, h := svc.WindowPreset(); w != 1000 || h != 760 {
		t.Fatalf("非法尺寸被写入：%dx%d", w, h)
	}
}
