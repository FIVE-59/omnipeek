package appcore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"OmniPeek/internal/logx"
)

// 应用内检查更新：从仓库根的 update.json 读最新版本信息，
// 有新版本就下载 setup 包（边下边算 SHA256 校验），完成后拉起安装器覆盖升级。
//
// 发布流程（每次发版）：
//  1. package.ps1 会生成 release\update.json（版本/下载地址/SHA256 一次算好）
//  2. 把 setup.exe 同时传到 Gitee / GitHub Releases，update.json 提交到两个仓库根
//
// update.json 格式（url 给旧版客户端兼容，urls 是新版多源回退列表，按序尝试）：
//
//	{
//	  "version": "0.6.21",
//	  "notes": "更新说明（一行）",
//	  "url": "https://gitee.com/FIVE59/omnipeek/releases/download/v0.6.21/OmniPeek-0.6.21-setup.exe",
//	  "urls": [
//	    "https://gitee.com/FIVE59/omnipeek/releases/download/v0.6.21/OmniPeek-0.6.21-setup.exe",
//	    "https://github.com/FIVE-59/omnipeek/releases/download/v0.6.21/OmniPeek-0.6.21-setup.exe"
//	  ],
//	  "sha256": "<setup.exe 的 SHA256>"
//	}

// 更新清单源：Gitee 为主，GitHub 镜像为备用；拉取失败自动换下一个。
var updateManifestURLs = []string{
	"https://gitee.com/FIVE59/omnipeek/raw/master/update.json",
	"https://raw.githubusercontent.com/FIVE-59/omnipeek/master/update.json",
	"https://raw.githubusercontent.com/FIVE-59/omnipeek/main/update.json",
}

// UpdateInfo 给前端的更新检查结果。
type UpdateInfo struct {
	HasUpdate bool   `json:"hasUpdate"`
	Version   string `json:"version"` // 最新版本号
	Notes     string `json:"notes"`   // 更新说明
	Error     string `json:"error"`   // 非空 = 检查失败（网络等），前端展示原因
}

// updateManifest 是 update.json 的结构。
type updateManifest struct {
	Version string   `json:"version"`
	Notes   string   `json:"notes"`
	URL     string   `json:"url"`  // 旧版客户端只认这个字段（主地址，通常 Gitee）
	URLs    []string `json:"urls"` // 多源下载地址，新版按顺序回退
	SHA256  string   `json:"sha256"`
}

// downloadURLs 返回去重后的候选下载地址：urls 优先，url 兜底。
func (m *updateManifest) downloadURLs() []string {
	var out []string
	seen := make(map[string]bool)
	add := func(u string) {
		u = strings.TrimSpace(u)
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		out = append(out, u)
	}
	for _, u := range m.URLs {
		add(u)
	}
	add(m.URL)
	return out
}

// CheckUpdate 拉取 update.json 并和当前版本比较（同步，5s 超时）。
func (s *SettingsService) CheckUpdate() UpdateInfo {
	m, err := fetchUpdateManifest()
	if err != nil {
		logx.Warnf("update", "check failed: %v", err)
		return UpdateInfo{Error: friendlyUpdateErr(err)}
	}
	res := UpdateInfo{Version: m.Version, Notes: m.Notes}
	if compareVersions(m.Version, AppVersion) > 0 {
		res.HasUpdate = true
		// 记住这次检查的结果，InstallUpdate 直接用（避免并发再拉一次）
		s.mu.Lock()
		s.pendingUpdate = m
		s.mu.Unlock()
	}
	logx.Infof("update", "checked: latest=%s current=%s hasUpdate=%v", m.Version, AppVersion, res.HasUpdate)
	return res
}

// InstallUpdate 下载新版本 setup 并校验，完成后发 update:ready 事件（前端换「立即安装」按钮）。
// 下载进度通过 update:progress 事件报百分比；失败发 update:error。
func (s *SettingsService) InstallUpdate() {
	s.mu.Lock()
	m := s.pendingUpdate
	s.mu.Unlock()
	if m == nil || len(m.downloadURLs()) == 0 {
		s.emitUpdate("update:error", "请先检查更新")
		return
	}
	go func() {
		path, err := s.downloadUpdate(m)
		if err != nil {
			logx.Errorf("update", "download failed: %v", err)
			s.emitUpdate("update:error", friendlyUpdateErr(err))
			return
		}
		logx.Infof("update", "downloaded and verified: %s", path)
		s.emitUpdate("update:ready", path)
	}()
}

// RunUpdateInstaller 拉起下载好的安装器（静默 + 关闭运行中的实例 + 装完重启），然后退出本应用。
func (s *SettingsService) RunUpdateInstaller() {
	s.mu.Lock()
	m := s.pendingUpdate
	s.mu.Unlock()
	if m == nil {
		return
	}
	path, err := downloadedSetupPath(m)
	if err != nil {
		logx.Warnf("update", "run installer: %v", err)
		return
	}
	if _, err := os.Stat(path); err != nil {
		logx.Warnf("update", "installer missing: %v", err)
		s.emitUpdate("update:error", "安装包不存在，请重新下载")
		return
	}
	logx.Infof("update", "launching installer: %s", path)
	// /SILENT 不弹向导直接覆盖安装；/CLOSEAPPLICATIONS 让安装器关掉运行中的实例；装完自动重启应用
	if err := execDetached(path, "/SILENT", "/CLOSEAPPLICATIONS", "/RESTARTAPPLICATIONS"); err != nil {
		logx.Errorf("update", "launch installer failed: %v", err)
		s.emitUpdate("update:error", "无法启动安装程序")
		return
	}
	time.Sleep(300 * time.Millisecond)
	s.Quit()
}

// ---- 内部实现 ----

func fetchUpdateManifest() (*updateManifest, error) {
	var lastErr error
	for _, u := range updateManifestURLs {
		m, err := fetchUpdateManifestFrom(u)
		if err == nil {
			return m, nil
		}
		lastErr = err
		logx.Warnf("update", "fetch manifest failed url=%s err=%v", u, err)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no update source")
	}
	return nil, lastErr
}

func fetchUpdateManifestFrom(url string) (*updateManifest, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest http %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	// Gitee raw / Windows 工具链可能带 BOM，json 解码不认，去掉
	raw = []byte(strings.TrimPrefix(string(raw), "\ufeff"))
	var m updateManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if m.Version == "" || len(m.downloadURLs()) == 0 {
		return nil, fmt.Errorf("manifest missing version/url")
	}
	return &m, nil
}

// emitUpdate 给设置窗发更新相关事件（进度/就绪/失败）。事件按窗口投递，
// 设置页用 Events.On 接收。
func (s *SettingsService) emitUpdate(name string, data any) {
	if s.app == nil {
		return
	}
	if w, ok := s.app.Window.GetByName("settings"); ok {
		w.EmitEvent(name, data)
	}
}

// downloadUpdate 依次尝试每个下载源，把 setup 下到本地缓存目录并校验 SHA256。
// 任一源失败（网络错误 / 非 200 / 校验不通过）自动换下一个，进度按 10% 粒度上报。
func (s *SettingsService) downloadUpdate(m *updateManifest) (string, error) {
	want := strings.ToLower(strings.TrimSpace(m.SHA256))
	if len(want) != 64 {
		return "", fmt.Errorf("manifest sha256 无效")
	}
	urls := m.downloadURLs()
	if len(urls) == 0 {
		return "", fmt.Errorf("manifest missing url")
	}
	var lastErr error
	for i, u := range urls {
		path, err := s.downloadUpdateFrom(m, u, want)
		if err == nil {
			return path, nil
		}
		lastErr = err
		logx.Warnf("update", "download failed (%d/%d) url=%s err=%v", i+1, len(urls), u, err)
	}
	if len(urls) > 1 {
		return "", fmt.Errorf("所有下载源均失败: %w", lastErr)
	}
	return "", lastErr
}

// downloadUpdateFrom 从单个地址下载到临时文件 .part，校验通过后再改名正式文件
// （避免半截/被篡改的文件留在缓存里被 RunUpdateInstaller 当成已就绪）。
func (s *SettingsService) downloadUpdateFrom(m *updateManifest, url, want string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download http %d", resp.StatusCode)
	}

	path, err := downloadedSetupPath(m)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	tmp := path + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(tmp)
		}
	}()

	total := resp.ContentLength
	hash := sha256.New()
	buf := make([]byte, 256<<10)
	var done int64
	lastPct := -10
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			done += int64(n)
			hash.Write(buf[:n])
			if _, werr := out.Write(buf[:n]); werr != nil {
				_ = out.Close()
				return "", werr
			}
			if total > 0 {
				pct := int(done * 100 / total)
				if pct >= lastPct+10 && pct < 100 {
					lastPct = pct
					s.emitUpdate("update:progress", pct)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = out.Close()
			return "", rerr
		}
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	got := hex.EncodeToString(hash.Sum(nil))
	if got != want {
		return "", fmt.Errorf("校验失败：下载不完整或被篡改")
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	keep = true
	s.emitUpdate("update:progress", 100)
	return path, nil
}

// execDetached 启动一个独立进程（父进程退出后它继续运行）。
func execDetached(path string, args ...string) error {
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	return cmd.Start()
}

// downloadedSetupPath 返回 setup 包的本地缓存路径：%LOCALAPPDATA%\OmniPeek\update\
func downloadedSetupPath(m *updateManifest) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "OmniPeek", "update", "OmniPeek-"+m.Version+"-setup.exe"), nil
}

// compareVersions 比较 a.b.c 形式的版本号：a<b 返回 -1，a>b 返回 1，相等返回 0。
func compareVersions(a, b string) int {
	as, bs := strings.Split(strings.TrimPrefix(a, "v"), "."), strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		x, y := partVersion(as, i), partVersion(bs, i)
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func partVersion(parts []string, i int) int {
	if i >= len(parts) {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(parts[i]))
	return n
}

func friendlyUpdateErr(err error) string {
	msg := err.Error()
	if strings.Contains(msg, "context deadline exceeded") || strings.Contains(msg, "timeout") {
		return "网络超时，请稍后再试"
	}
	if strings.Contains(msg, "proxyconnect") || strings.Contains(msg, "dial tcp") || strings.Contains(msg, "no such host") {
		return "网络连接失败，请检查网络"
	}
	return msg
}
