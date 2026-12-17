// Package logx 提供轻量、无依赖的文件日志：分级、轮转、关键节点计时。
//
// 设计目标：GUI 程序没有控制台，日志必须落盘；写的频率不高（每次预览几条），
// 所以不做异步队列，直接加锁写文件，保证崩溃前最后几条能留下。
package logx

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Level int

const (
	LevelError Level = iota
	LevelWarn
	LevelInfo
	LevelDebug
)

func (l Level) String() string {
	switch l {
	case LevelError:
		return "ERROR"
	case LevelWarn:
		return "WARN "
	case LevelInfo:
		return "INFO "
	case LevelDebug:
		return "DEBUG"
	}
	return "?????"
}

var (
	mu          sync.Mutex
	file        *os.File
	path        string
	level       = LevelInfo
	maxSize     = int64(1 << 20) // 单文件 1MB
	keep        = 3              // 除当前文件外保留 3 个历史文件
	redactPaths = false          // 打开后日志里只留文件名 + 路径短哈希
)

// SetLevel 运行时改级别（设置页切换「详细日志」）。
func SetLevel(l Level) {
	mu.Lock()
	level = l
	mu.Unlock()
}

// ParseLevel 把设置里的字符串转成级别，未知值按 info。
func ParseLevel(s string) Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	}
	return LevelInfo
}

// LevelName 把级别转回设置页用的字符串。
func LevelName(l Level) string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	}
	return "info"
}

// SetRedactPaths 打开后日志里只留文件名 + 路径短哈希（隐私）。
func SetRedactPaths(on bool) {
	mu.Lock()
	redactPaths = on
	mu.Unlock()
}

// Redact 按当前设置处理一个文件路径。
// 脱敏时输出 `<dir>/name.ext#a1b2c3d4`：既能定位是哪个文件，又不泄露目录结构。
func Redact(p string) string {
	if p == "" {
		return ""
	}
	mu.Lock()
	on := redactPaths
	mu.Unlock()
	if !on {
		return p
	}
	sum := sha1.Sum([]byte(p))
	return "<dir>/" + filepath.Base(p) + "#" + hex.EncodeToString(sum[:])[:8]
}

// Options 控制日志落盘位置与轮转策略。
type Options struct {
	Dir      string // 空则用 %LOCALAPPDATA%\OmniPeek\logs
	Level    Level
	MaxBytes int64
	Keep     int
}

// Init 打开（必要时轮转）日志文件，并把标准库 log 也接到同一份输出上，
// 这样历史代码里的 log.Printf 也能被记录。
func Init(opt Options) error {
	if opt.Level > LevelInfo || opt.Level < LevelError {
		opt.Level = LevelInfo
	}
	if opt.MaxBytes > 0 {
		maxSize = opt.MaxBytes
	}
	if opt.Keep > 0 {
		keep = opt.Keep
	}
	level = opt.Level

	dir := opt.Dir
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(base, "OmniPeek", "logs")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path = filepath.Join(dir, "omnipeek.log")
	rotate(path)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	file = f
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	log.SetFlags(0)
	log.SetPrefix("")
	Infof("app", "log file opened path=%s level=%s", path, level.String())
	return nil
}

// Path 返回当前日志文件路径（未初始化时为空）。
func Path() string {
	mu.Lock()
	defer mu.Unlock()
	return path
}

// Dir 返回日志目录（未初始化时为空）。
func Dir() string {
	p := Path()
	if p == "" {
		return ""
	}
	return filepath.Dir(p)
}

func rotate(p string) {
	st, err := os.Stat(p)
	if err != nil || st.Size() < maxSize {
		return
	}
	// omnipeek.3.log 丢弃，其余顺移
	_ = os.Remove(fmt.Sprintf("%s.%d", p, keep))
	for i := keep - 1; i >= 1; i-- {
		_ = os.Rename(fmt.Sprintf("%s.%d", p, i), fmt.Sprintf("%s.%d", p, i+1))
	}
	_ = os.Rename(p, p+".1")
}

// Close 关闭日志文件（退出时调用）。
func Close() {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		_ = file.Sync()
		_ = file.Close()
		file = nil
	}
}

func Enabled(l Level) bool { return l <= level }

func write(l Level, tag, msg string) {
	if !Enabled(l) {
		return
	}
	line := time.Now().Format("2006-01-02 15:04:05.000") + " " + l.String() + " [" + tag + "] " + msg + "\n"

	mu.Lock()
	defer mu.Unlock()
	if file == nil {
		// 没初始化（测试/早期启动）就退回 stderr
		_, _ = os.Stderr.WriteString(line)
		return
	}
	if _, err := file.WriteString(line); err != nil {
		return
	}
	if st, err := file.Stat(); err == nil && st.Size() > maxSize {
		// 轮转就地在锁内做：1MB 才触发一次，rename+open 不到 1ms，
		// 比派个 goroutine 更安全（并发写会重复轮转、丢历史文件）。
		_ = file.Close()
		file = nil
		rotate(path)
		if f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
			file = f
		}
	}
}

func Errorf(tag, format string, args ...any) { write(LevelError, tag, fmt.Sprintf(format, args...)) }
func Warnf(tag, format string, args ...any)  { write(LevelWarn, tag, fmt.Sprintf(format, args...)) }
func Infof(tag, format string, args ...any)  { write(LevelInfo, tag, fmt.Sprintf(format, args...)) }
func Debugf(tag, format string, args ...any) { write(LevelDebug, tag, fmt.Sprintf(format, args...)) }

// Span 记录一段耗时：t := time.Now(); defer logx.Span("preview", "render", t, "docx")(nil)
// 直接用 span := logx.Start("preview","render"); ... ; span.End("kind=docx") 更清楚。
type Span struct {
	tag   string
	name  string
	start time.Time
}

// Start 开始计时。
func Start(tag, name string) *Span {
	return &Span{tag: tag, name: name, start: time.Now()}
}

// End 结束计时并写日志；extra 是附加键值对（如 kind=docx cached=false）。
func (s *Span) End(extra ...string) time.Duration {
	if s == nil {
		return 0
	}
	d := time.Since(s.start)
	if !Enabled(LevelDebug) && !Enabled(LevelInfo) {
		return d
	}
	suffix := ""
	if len(extra) > 0 {
		suffix = " " + strings.Join(extra, " ")
	}
	Infof(s.tag, "%s took=%s%s", s.name, Ms(d), suffix)
	return d
}

// Ms 把时长格式化成便于 grep 的毫秒数。
func Ms(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%.2fms", float64(d)/float64(time.Millisecond))
	}
	if d < time.Second {
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	}
	return fmt.Sprintf("%.0fms", float64(d)/float64(time.Millisecond))
}

// Size 把字节数格式化成 1.2MB 这样的短字符串，日志里用。
func Size(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1fKB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}
