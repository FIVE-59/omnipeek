package preview

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"OmniPeek/internal/logx"
)

// 缓存上限：条数和总字节都要限。单个结果可能带 512KB 文本或 1MB+ 高亮 HTML，
// 只按条数限制时 128 条能耗掉一两百 MB。
const (
	maxCacheEntries = 128
	maxCacheBytes   = 64 << 20
)

// Service 负责「路径 → Result」：查缓存、挑预览器、超时、单飞合并。
type Service struct {
	reg *Registry

	mu    sync.Mutex
	cache map[string]Result
	order []string             // LRU：最近命中的放到末尾
	bytes int64                // 当前缓存占用（粗略估算）
	doing map[string]*inflight // 同一文件并发预览时只渲染一次
}

// inflight 是一次正在进行的渲染，其他请求等同一个结果。
type inflight struct {
	done chan struct{}
	res  Result
}

func NewService(reg *Registry) *Service {
	return &Service{
		reg:   reg,
		cache: make(map[string]Result),
		doing: make(map[string]*inflight),
	}
}

// resultSize 粗估一条结果占多少内存（字符串长度 + 条目数）。
func resultSize(r Result) int64 {
	n := int64(len(r.Text) + len(r.HTML) + len(r.DataURL) + len(r.URL) + len(r.MIME))
	n += int64(len(r.Entries)) * 96
	n += int64(len(r.Meta)) * 48
	return n + 128
}

// store 写入缓存，超条数或超字节时淘汰最久没被用到的。
func (s *Service) store(key string, res Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, exists := s.cache[key]; exists {
		s.bytes -= resultSize(old)
		s.touchLocked(key)
		s.cache[key] = res
		s.bytes += resultSize(res)
	} else {
		s.order = append(s.order, key)
		s.cache[key] = res
		s.bytes += resultSize(res)
	}
	for len(s.order) > maxCacheEntries || (s.bytes > maxCacheBytes && len(s.order) > 1) {
		old := s.order[0]
		s.order = s.order[1:]
		if r, ok := s.cache[old]; ok {
			s.bytes -= resultSize(r)
			delete(s.cache, old)
		}
	}
	if s.bytes < 0 {
		s.bytes = 0
	}
}

func (s *Service) touchLocked(key string) {
	for i, k := range s.order {
		if k == key {
			s.order = append(s.order[:i], s.order[i+1:]...)
			s.order = append(s.order, key)
			return
		}
	}
}

func (s *Service) lookupLocked(key string) (Result, bool) {
	r, ok := s.cache[key]
	if ok {
		s.touchLocked(key)
	}
	return r, ok
}

// CacheLen 返回当前结果缓存条数（诊断用）。
func (s *Service) CacheLen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.cache)
}

// Clear 清空内存里的结果缓存（设置页「清理缓存」时调用）。
func (s *Service) Clear() {
	s.mu.Lock()
	s.cache = make(map[string]Result)
	s.order = nil
	s.bytes = 0
	s.mu.Unlock()
}

// Registry 供只读清单使用（例如测试/工具枚举预览器）。
func (s *Service) Registry() *Registry { return s.reg }

func (s *Service) Render(ctx context.Context, path string) Result {
	span := logx.Start("preview", "render")
	st, err := os.Stat(path)
	if err != nil {
		logx.Warnf("preview", "stat failed path=%s err=%v", logx.Redact(path), err)
		return Result{Path: path, Name: filepath.Base(path), Error: "无法读取文件"}
	}
	name := filepath.Base(path)
	key := fmt.Sprintf("%s|%d|%d", path, st.Size(), st.ModTime().UnixNano())

	// 0 字节：不管什么扩展名都当「空文件」，前端显示空态而不是抛 zip 错误。
	if !st.IsDir() && st.Size() == 0 {
		res := Result{Path: path, Name: name, Size: 0, Kind: KindText, Text: "", Meta: map[string]string{"empty": "1"}}
		s.store(key, res)
		span.End("kind=text empty=1")
		return res
	}

	s.mu.Lock()
	if r, ok := s.lookupLocked(key); ok {
		s.mu.Unlock()
		span.End("kind=" + string(r.Kind) + " cache=hit")
		return r
	}
	// 同一文件正在渲染：等它的结果，别重复干活（大源码高亮一次几十毫秒）
	if f, ok := s.doing[key]; ok {
		s.mu.Unlock()
		select {
		case <-f.done:
			span.End("kind=" + string(f.res.Kind) + " cache=join")
			return f.res
		case <-ctx.Done():
			span.End("kind=none cache=join-timeout")
			return Result{Path: path, Name: name, Error: "读取超时"}
		}
	}
	f := &inflight{done: make(chan struct{})}
	s.doing[key] = f
	s.mu.Unlock()

	res := s.render(ctx, path, name, st)
	f.res = res
	close(f.done)

	s.mu.Lock()
	delete(s.doing, key)
	s.mu.Unlock()

	return res
}

func (s *Service) render(ctx context.Context, path, name string, st os.FileInfo) Result {
	req := Request{
		Path:  path,
		Name:  name,
		Size:  st.Size(),
		Ext:   strings.ToLower(filepath.Ext(path)),
		IsDir: st.IsDir(),
	}
	if !st.IsDir() {
		if f, err := os.Open(path); err == nil {
			buf := make([]byte, 4096)
			n, _ := f.Read(buf)
			req.Magic = buf[:n]
			f.Close()
		}
	}

	p := s.reg.Resolve(req)
	if p == nil {
		logx.Warnf("preview", "no previewer ext=%s name=%s", req.Ext, name)
		return Result{Path: path, Name: name, Size: st.Size(), Kind: KindOther, Error: "暂不支持该格式"}
	}

	timeout := 10 * time.Second
	if tp, ok := p.(interface{ Timeout() time.Duration }); ok {
		if d := tp.Timeout(); d > 0 {
			timeout = d
		}
	}
	renderCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	span := logx.Start("preview", "renderer")
	res, err := safeRender(renderCtx, p, req)
	if err != nil {
		span.End("previewer=" + p.ID() + " failed")
		logx.Warnf("preview", "render failed previewer=%s ext=%s err=%v", p.ID(), req.Ext, err)
		return Result{Path: path, Name: name, Size: st.Size(), Kind: KindOther, Error: err.Error()}
	}
	res.Path, res.Name = path, name
	if res.Size == 0 {
		res.Size = st.Size()
	}

	key := fmt.Sprintf("%s|%d|%d", path, st.Size(), st.ModTime().UnixNano())
	s.store(key, res)
	span.End("previewer=" + p.ID() + " kind=" + string(res.Kind) + " size=" + logx.Size(res.Size))
	return res
}

func safeRender(ctx context.Context, p Previewer, req Request) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("预览器 %s 异常: %v", p.ID(), r)
		}
	}()
	return p.Render(ctx, req)
}

// MaxCacheBytesForTest 给测试用：缓存字节上限。
func MaxCacheBytesForTest() int64 { return maxCacheBytes }

// CacheBytesForTest 返回当前缓存占用的粗估字节数与条目数（测试/诊断用）。
func (s *Service) CacheBytesForTest() (int64, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bytes, len(s.order)
}
