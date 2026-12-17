package appcore

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"OmniPeek/internal/logx"
)

// CleanCaches 清掉过期缓存（office / ofd / archive / cache 四个目录）。
// 天数与「不自动清理」都来自设置；默认 30 天。
func CleanCaches(settings *SettingsService) {
	days, never := 30, false
	if settings != nil {
		days, never = settings.CachePolicy()
	}
	if never {
		logx.Infof("cache", "auto cleanup disabled by settings")
		return
	}

	base, err := os.UserCacheDir()
	if err != nil {
		logx.Warnf("cache", "cache dir unavailable: %v", err)
		return
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	removed := 0
	for _, sub := range []string{"office", "ofd", "archive", "cache"} {
		dir := filepath.Join(base, "OmniPeek", sub)
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			if info.ModTime().Before(cutoff) {
				if os.Remove(path) == nil {
					removed++
				}
			}
			return nil
		})
	}
	logx.Infof("cache", "cleanup finished removed=%d days=%d cutoff=%s", removed, days, cutoff.Format("2006-01-02"))
}
