package support

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"

	"OmniPeek/internal/localfiles"
)

// ServeCache 把生成的内容（图片/HTML）落盘成缓存文件，返回 /local/<token>。
// 相同内容只写一次，避免大图反复写盘。
func ServeCache(data []byte, ext string) (string, error) {
	sum := sha1.Sum(data)
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "OmniPeek", "cache")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, hex.EncodeToString(sum[:])+ext)
	if fi, err := os.Stat(p); err != nil || fi.Size() == 0 {
		tmp := p + ".tmp"
		if err := os.WriteFile(tmp, data, 0o644); err != nil {
			return "", err
		}
		if err := os.Rename(tmp, p); err != nil {
			_ = os.Remove(tmp)
			return "", err
		}
	}
	return localfiles.Register(p), nil
}
