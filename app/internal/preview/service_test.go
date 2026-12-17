package preview_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/system"
	"OmniPeek/internal/previewers/text"
)

func newService() *preview.Service {
	return preview.NewService(preview.NewRegistry(
		text.NewTextPreviewer(),
		system.NewFallbackPreviewer(),
	))
}

func TestServiceRendersText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := newService()
	res := svc.Render(context.Background(), path)
	if res.Kind != preview.KindText || res.Text != "hello" {
		t.Fatalf("unexpected: %#v", res)
	}
}

func TestServiceFallsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.bin")
	if err := os.WriteFile(path, []byte{0, 1, 2, 3}, 0o644); err != nil {
		t.Fatal(err)
	}
	res := newService().Render(context.Background(), path)
	if res.Kind != preview.KindOther || res.Text == "" {
		t.Fatalf("expected hex fallback with text, got %#v", res)
	}
}

func TestServiceMissingFile(t *testing.T) {
	res := newService().Render(context.Background(), filepath.Join(t.TempDir(), "nope.txt"))
	if res.Error == "" {
		t.Fatal("expected error for missing file")
	}
}

// 同一文件并发预览只该渲染一次（singleflight），否则大源码会被高亮两遍。
func TestServiceSingleflight(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "slow.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := &countingPreviewer{delay: 120 * time.Millisecond}
	svc := preview.NewService(preview.NewRegistry(p))

	const n = 8
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			res := svc.Render(context.Background(), path)
			if res.Error != "" {
				t.Errorf("render error: %s", res.Error)
			}
		}()
	}
	wg.Wait()

	if got := p.count.Load(); got != 1 {
		t.Fatalf("并发渲染次数 = %d，期望 1（singleflight 失效）", got)
	}
}

// 结果缓存命中后不再调用预览器。
func TestServiceCacheHit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &countingPreviewer{}
	svc := preview.NewService(preview.NewRegistry(p))
	svc.Render(context.Background(), path)
	svc.Render(context.Background(), path)
	if got := p.count.Load(); got != 1 {
		t.Fatalf("缓存未命中：渲染次数 = %d", got)
	}
	if svc.CacheLen() == 0 {
		t.Fatal("缓存长度应为 1")
	}
	svc.Clear()
	if svc.CacheLen() != 0 {
		t.Fatal("Clear 后缓存应为空")
	}
}

type countingPreviewer struct {
	count atomic.Int32
	delay time.Duration
	text  string
}

func (p *countingPreviewer) ID() string                         { return "counting" }
func (p *countingPreviewer) Priority() int                      { return 1000 }
func (p *countingPreviewer) CanHandle(req preview.Request) bool { return true }
func (p *countingPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	p.count.Add(1)
	if p.delay > 0 {
		time.Sleep(p.delay)
	}
	out := p.text
	if out == "" {
		out = "ok"
	}
	return preview.Result{Kind: preview.KindText, Text: out}, nil
}

// 缓存不能只按条数限制：单条大文本/高亮 HTML 会让 128 条吃出上百 MB。
func TestServiceCacheByteBudget(t *testing.T) {
	p := &countingPreviewer{text: strings.Repeat("x", 20<<20)} // 每条约 20MB
	svc := preview.NewService(preview.NewRegistry(p))

	for i := 0; i < 8; i++ {
		dir := t.TempDir()
		path := filepath.Join(dir, "big.txt")
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		// 同一个文件会被缓存命中，换 key 才有意义：不同路径
		path2 := filepath.Join(dir, "big2.txt")
		_ = os.WriteFile(path2, []byte("x"), 0o644)
		svc.Render(context.Background(), path2)
	}

	bytes, entries := svc.CacheBytesForTest()
	if entries > 8 {
		t.Fatalf("条目数 = %d", entries)
	}
	if bytes > preview.MaxCacheBytesForTest() && entries > 1 {
		t.Fatalf("缓存字节 = %d，超过上限", bytes)
	}
}
