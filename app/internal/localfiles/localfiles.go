package localfiles

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// token 表上限：一个进程里预览过的文件数可能上万，不设上限会一直涨。
const maxTokens = 512

var (
	mu       sync.Mutex
	tokens   = map[string]string{}    // token -> path
	byPath   = map[string]string{}    // path -> token（同一文件复用 URL，让 WebView2 能吃缓存）
	lastUsed = map[string]time.Time{} // token 最近被用到的时刻（LRU 淘汰依据）
)

// Register 把一个本地文件映射成 /local/<token> URL。
//
// 同一路径复用同一个 token：图片重开时 WebView2 可以直接命中内存/磁盘缓存，
// 不会因为 URL 每次都变而重新读盘 + 重新解码。
func Register(path string) string {
	mu.Lock()
	defer mu.Unlock()

	if token, ok := byPath[path]; ok {
		lastUsed[token] = time.Now()
		return "/local/" + token
	}

	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	token := hex.EncodeToString(b[:])
	tokens[token] = path
	byPath[path] = token
	lastUsed[token] = time.Now()

	// 超上限时淘汰「最久没被访问」的那个，避免把正开着的预览页挤掉
	for len(tokens) > maxTokens {
		var oldest string
		var oldestAt time.Time
		for tk, at := range lastUsed {
			if oldest == "" || at.Before(oldestAt) {
				oldest, oldestAt = tk, at
			}
		}
		if oldest == "" {
			break
		}
		if p, ok := tokens[oldest]; ok {
			delete(byPath, p)
		}
		delete(tokens, oldest)
		delete(lastUsed, oldest)
	}
	return "/local/" + token
}

func serve(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.URL.Path, "/local/")

	mu.Lock()
	path, ok := tokens[token]
	if ok {
		lastUsed[token] = time.Now()
	}
	mu.Unlock()

	if !ok {
		http.NotFound(w, r)
		return
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", "inline")
	// 同 token 复用 → 允许浏览器短暂缓存；文件变了路径的 mtime 会变，
	// 上层缓存 key 也会变，所以 60 秒的窗口是安全的。
	w.Header().Set("Cache-Control", "private, max-age=60")
	http.ServeFile(w, r, path)
}

// Len 返回当前登记的本地文件数（日志/诊断用）。
func Len() int {
	mu.Lock()
	defer mu.Unlock()
	return len(tokens)
}

// Handler 先处理 /local/，其余交给 Wails 静态资源。
func Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/local/") {
			serve(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
