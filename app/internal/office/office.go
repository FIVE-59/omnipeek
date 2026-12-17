// Package office 把 Word / Excel / PowerPoint 文档通过本机 Office COM 导出成 PDF，
// 复用现有的 PDF 查看器。没有 Office 时返回可读的错误，不影响其它格式。
//
// 转换在一条常驻的 STA 线程上执行，并复用同一个 Office 实例（空闲 60 秒后退出），
// 这样第二次打开 Word/Excel 文档不用再等冷启动。
package office

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"strings"
	"sync"
	"sync/atomic"
	"time"

	"OmniPeek/internal/logx"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// Kind 文档属于哪个 Office 应用。
type Kind string

const (
	Word  Kind = "word"
	Excel Kind = "excel"
	PPT   Kind = "ppt"
)

// KindOf 按扩展名判断；返回空表示不是 Office 文档。
func KindOf(ext string) Kind {
	switch strings.ToLower(ext) {
	case ".doc", ".docx", ".docm", ".dot", ".dotx", ".rtf":
		return Word
	case ".xls", ".xlsx", ".xlsm", ".xlt", ".xltx":
		return Excel
	case ".ppt", ".pptx", ".pptm", ".pps", ".ppsx":
		return PPT
	}
	return ""
}

const (
	wdExportFormatPDF = 17
	xlTypePDF         = 0
	ppSaveAsPDF       = 32

	// Office 实例闲置这么久就退出，别一直挂着隐藏进程
	idleQuit = 60 * time.Second
)

// Convert 返回文档对应的 PDF 路径（有缓存）。
func Convert(src string) (string, error) {
	kind := KindOf(filepath.Ext(src))
	if kind == "" {
		return "", errors.New("不是 Office 文档")
	}

	st, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}

	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", src, st.Size(), st.ModTime().UnixNano())))
	key := hex.EncodeToString(sum[:])[:32]
	pdfPath := filepath.Join(dir, key+".pdf")
	if fi, err := os.Stat(pdfPath); err == nil && fi.Size() > 0 {
		return pdfPath, nil
	}

	ext := strings.ToLower(filepath.Ext(src))
	encrypted := isOOXML(ext) && isCompound(src)
	if encrypted && Password() == "" {
		return "", errors.New("文档有密码保护，请在托盘「设置」里填写 Office 密码")
	}
	if encrypted && kind == PPT {
		return "", errors.New("带密码的演示文稿暂不支持预览")
	}

	convertMu.Lock()
	defer convertMu.Unlock()

	if fi, err := os.Stat(pdfPath); err == nil && fi.Size() > 0 {
		return pdfPath, nil
	}

	// 复制一份到缓存目录再打开：避开“来自 Internet”的受保护视图和文件占用
	workPath := filepath.Join(dir, key+strings.ToLower(filepath.Ext(src)))
	if err := copyFile(src, workPath); err != nil {
		return "", fmt.Errorf("无法读取文档: %w", err)
	}
	defer os.Remove(workPath)

	// 必须以 .pdf 结尾：Excel/PowerPoint 会自动给非 .pdf 输出补扩展名
	tmpPDF := strings.TrimSuffix(pdfPath, ".pdf") + ".tmp.pdf"
	_ = os.Remove(tmpPDF)

	// Office 偶尔会回 RPC_E_CALL_REJECTED（正在忙/弹了对话框就关掉），重试几次通常就过
	for attempt := 0; attempt < 3; attempt++ {
		err = submit(job{kind: kind, in: workPath, out: tmpPDF})
		if err == nil {
			break
		}
		if !isCOMBusy(err) {
			break
		}
		logx.Warnf("office", "convert busy (attempt %d): %v", attempt+1, err)
		time.Sleep(time.Duration(300*(attempt+1)) * time.Millisecond)
	}
	if err != nil {
		_ = os.Remove(tmpPDF)
		return "", err
	}
	if fi, err := os.Stat(tmpPDF); err != nil || fi.Size() == 0 {
		_ = os.Remove(tmpPDF)
		return "", errors.New("Office 没有生成 PDF")
	}
	if err := os.Rename(tmpPDF, pdfPath); err != nil {
		_ = os.Remove(tmpPDF)
		return "", err
	}
	return pdfPath, nil
}

// ---------------------------------------------------------------- COM 工作线程

var convertMu sync.Mutex

// errOfficeBusy 表示「本机 Office 正在被你使用」，不要接管用户的实例。
var errOfficeBusy = errors.New("本机 Word/Excel 正在使用中，稍后再试（避免影响你正在编辑的文档）")

type comApp struct {
	unknown *ole.IUnknown
	app     *ole.IDispatch
}

func (a *comApp) quit() {
	if a == nil || a.app == nil {
		return
	}
	_, _ = oleutil.CallMethod(a.app, "Quit")
	a.app.Release()
	a.app = nil
	if a.unknown != nil {
		a.unknown.Release()
		a.unknown = nil
	}
}

type job struct {
	kind Kind
	in   string
	out  string
	done chan error
}

func (j job) runSafe(app *ole.IDispatch) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("Office 转换异常: %v", r)
		}
	}()
	return j.run(app)
}

func (j job) run(app *ole.IDispatch) error {
	switch j.kind {
	case Word:
		return exportWord(app, j.in, j.out)
	case Excel:
		return exportExcel(app, j.in, j.out)
	default:
		return exportPPT(app, j.in, j.out)
	}
}

var (
	startOnce     sync.Once
	workerStarted atomic.Bool
	jobs          = make(chan job, 16)
)

func submit(j job) error {
	startOnce.Do(startWorker)
	j.done = make(chan error, 1)
	jobs <- j
	return <-j.done
}

// Shutdown 让常驻的 Office 实例正常退出；退出程序前调用。
func Shutdown() {
	if !workerStarted.Load() {
		return
	}
	done := make(chan error, 1)
	select {
	case jobs <- job{kind: "", done: done}:
	case <-time.After(2 * time.Second):
		return
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}

func startWorker() {
	workerStarted.Store(true)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		_ = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
		defer ole.CoUninitialize()

		apps := map[Kind]*comApp{}
		quitAll := func() {
			for k, a := range apps {
				a.quit()
				delete(apps, k)
			}
		}
		defer quitAll()

		timer := time.NewTimer(idleQuit)
		defer timer.Stop()
		reset := func() {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(idleQuit)
		}

		for {
			select {
			case j := <-jobs:
				if j.kind == "" { // Shutdown
					quitAll()
					if j.done != nil {
						j.done <- nil
					}
					continue
				}
				reset()
				app := apps[j.kind]
				if app == nil {
					a, err := newApp(j.kind)
					if err != nil {
						j.done <- err
						continue
					}
					app = a
					apps[j.kind] = app
				}
				err := j.runSafe(app.app)
				// PowerPoint 保持可见窗口会打扰人，用完立刻退；Word/Excel 留着复用
				if err != nil || j.kind == PPT {
					app.quit()
					delete(apps, j.kind)
				}
				j.done <- err
			case <-timer.C:
				quitAll()
				// 计时器只发一次信号：清空实例后必须重新计时，否则后续实例永不退出
				timer.Reset(idleQuit)
			}
		}
	}()
}

func newApp(kind Kind) (*comApp, error) {
	var name string
	switch kind {
	case Word:
		name = "Word.Application"
	case Excel:
		name = "Excel.Application"
	case PPT:
		name = "PowerPoint.Application"
	default:
		return nil, errors.New("不支持的 Office 类型")
	}

	unknown, err := oleutil.CreateObject(name)
	if err != nil {
		return nil, fmt.Errorf("没有找到 %s（需要安装对应 Office）", strings.Split(name, ".")[0])
	}
	app, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		unknown.Release()
		return nil, err
	}

	// CreateObject 在 Word/Excel 已经开着时可能返回用户那个实例。
	// 一旦发现是「可见的实例」，立刻放手：既不能把用户窗口隐藏，更不能退出时关掉他的文档。
	// PowerPoint 的 Visible 恒为真（COM 不允许隐藏），不在这条护栏范围内。
	if kind != PPT {
		if v, err := oleutil.GetProperty(app, "Visible"); err == nil {
			visible := false
			if b, ok := v.Value().(bool); ok {
				visible = b
			} else if n, ok := v.Value().(int32); ok {
				visible = n != 0
			}
			v.Clear()
			if visible {
				app.Release()
				unknown.Release()
				return nil, errOfficeBusy
			}
		}
	}

	switch kind {
	case Word:
		_, _ = oleutil.PutProperty(app, "Visible", false)
		_, _ = oleutil.PutProperty(app, "DisplayAlerts", int32(0))
		// 禁用宏：1 启用 / 2 按默认禁用 / 3 强制禁用
		_, _ = oleutil.PutProperty(app, "AutomationSecurity", int32(3))
	case Excel:
		_, _ = oleutil.PutProperty(app, "Visible", false)
		_, _ = oleutil.PutProperty(app, "DisplayAlerts", false)
	}
	return &comApp{unknown: unknown, app: app}, nil
}

// ---------------------------------------------------------------- 各应用导出

func exportWord(app *ole.IDispatch, in, out string) error {
	docsV, err := oleutil.GetProperty(app, "Documents")
	if err != nil {
		return fmt.Errorf("Word 不可用: %w", err)
	}
	defer docsV.Clear()
	docs := docsV.ToIDispatch()
	if docs == nil {
		return errors.New("Word 无法创建文档集合")
	}

	// Open(FileName, ConfirmConversions, ReadOnly, AddToRecentFiles, PasswordDocument)
	docV, err := oleutil.CallMethod(docs, "Open", in, false, true, false, Password())
	if err != nil {
		return fmt.Errorf("Word 打不开这个文档: %w", err)
	}
	defer docV.Clear()
	doc := docV.ToIDispatch()
	if doc == nil {
		return errors.New("Word 打开文档失败")
	}

	if _, err := oleutil.CallMethod(doc, "ExportAsFixedFormat", out, int32(wdExportFormatPDF)); err != nil {
		_, _ = oleutil.CallMethod(doc, "Close", int32(0))
		return fmt.Errorf("Word 导出 PDF 失败: %w", err)
	}
	_, _ = oleutil.CallMethod(doc, "Close", int32(0))
	return nil
}

func exportExcel(app *ole.IDispatch, in, out string) error {
	wbsV, err := oleutil.GetProperty(app, "Workbooks")
	if err != nil {
		return fmt.Errorf("Excel 不可用: %w", err)
	}
	defer wbsV.Clear()
	wbs := wbsV.ToIDispatch()
	if wbs == nil {
		return errors.New("Excel 无法创建工作簿集合")
	}

	var wbV *ole.VARIANT
	if pw := Password(); pw != "" {
		// Open(FileName, UpdateLinks, ReadOnly, Format, Password)
		wbV, err = oleutil.CallMethod(wbs, "Open", in, int32(0), true, int32(-4143), pw)
	} else {
		wbV, err = oleutil.CallMethod(wbs, "Open", in, int32(0), true)
	}
	if err != nil {
		return fmt.Errorf("Excel 打不开这个表格: %w", err)
	}
	defer wbV.Clear()
	wb := wbV.ToIDispatch()
	if wb == nil {
		return errors.New("Excel 打开表格失败")
	}

	if _, err := oleutil.CallMethod(wb, "ExportAsFixedFormat", int32(xlTypePDF), out); err != nil {
		_, _ = oleutil.CallMethod(wb, "Close", false)
		return fmt.Errorf("Excel 导出 PDF 失败: %w", err)
	}
	_, _ = oleutil.CallMethod(wb, "Close", false)
	return nil
}

func exportPPT(app *ole.IDispatch, in, out string) error {
	presV, err := oleutil.GetProperty(app, "Presentations")
	if err != nil {
		return fmt.Errorf("PowerPoint 不可用: %w", err)
	}
	defer presV.Clear()
	pres := presV.ToIDispatch()
	if pres == nil {
		return errors.New("PowerPoint 无法创建演示文稿集合")
	}

	// Open(FileName, ReadOnly, Untitled, WithWindow)
	docV, err := oleutil.CallMethod(pres, "Open", in, int32(-1), int32(0), int32(0))
	if err != nil {
		return fmt.Errorf("PowerPoint 打不开这个演示文稿: %w", err)
	}
	defer docV.Clear()
	doc := docV.ToIDispatch()
	if doc == nil {
		return errors.New("PowerPoint 打开演示文稿失败")
	}

	if _, err := oleutil.CallMethod(doc, "SaveAs", out, int32(ppSaveAsPDF)); err != nil {
		_, _ = oleutil.CallMethod(doc, "Close")
		return fmt.Errorf("PowerPoint 导出 PDF 失败: %w", err)
	}
	_, _ = oleutil.CallMethod(doc, "Close")
	return nil
}

// ---------------------------------------------------------------- 辅助

// ---------------------------------------------------------------- 密码

var officePassword atomic.Value // string

// SetPassword 设置打开加密 Office 文档用的密码。
func SetPassword(pw string) { officePassword.Store(pw) }

// Password 返回当前密码（没设置就是空串）。
func Password() string {
	if v, ok := officePassword.Load().(string); ok {
		return v
	}
	return ""
}

var oleMagic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}

// isCompound 看文件是不是 OLE 复合文档（加密的 OOXML 会变成这种）。
func isCompound(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, len(oleMagic))
	if _, err := io.ReadFull(f, buf); err != nil {
		return false
	}
	return bytes.Equal(buf, oleMagic)
}

// IsEncryptedOOXML 判断 OOXML 文档是不是加密的（CFB 容器）。
func IsEncryptedOOXML(path string) bool {
	return isOOXML(strings.ToLower(filepath.Ext(path))) && isCompound(path)
}

func isOOXML(ext string) bool {
	switch ext {
	case ".docx", ".docm", ".dotx", ".xlsx", ".xlsm", ".pptx", ".pptm":
		return true
	}
	return false
}

func cacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "OmniPeek", "office")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// isCOMBusy 判断是不是「Office 正忙」这类可以重试的 COM 错误。
func isCOMBusy(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	for _, k := range []string{
		"被呼叫方拒绝", "call was rejected", "rpc_e_call_rejected", "0x80010001",
		"rpc_e_servercall_retrylater", "0x8001010a", "server busy", "服务器忙",
	} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}
