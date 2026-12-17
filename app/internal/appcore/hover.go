package appcore

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
)

// IAccessible 继承自 IDispatch，vtable 里 IUnknown 之后先有 4 个 IDispatch 方法，
// 再是 get_accParent / get_acc*；少写这 4 个槽位会把 GetAccName 错调成 Invoke。
type iaccessibleVtbl struct {
	QueryInterface    uintptr
	AddRef            uintptr
	Release           uintptr
	GetTypeInfoCount  uintptr
	GetTypeInfo       uintptr
	GetIDsOfNames     uintptr
	Invoke            uintptr
	GetAccParent      uintptr
	GetAccChildCount  uintptr
	GetAccChild       uintptr
	GetAccName        uintptr
	GetAccValue       uintptr
	GetAccDescription uintptr
	GetAccRole        uintptr
}

type iaccessible struct {
	lpVtbl *iaccessibleVtbl
}

func (a *iaccessible) release() {
	if a != nil && a.lpVtbl != nil {
		syscall.SyscallN(a.lpVtbl.Release, uintptr(unsafe.Pointer(a)))
	}
}

func (a *iaccessible) accName(child int32) string {
	var bstr *uint16
	v := ole.NewVariant(ole.VT_I4, int64(child))
	defer ole.VariantClear(&v)
	r, _, _ := syscall.SyscallN(a.lpVtbl.GetAccName,
		uintptr(unsafe.Pointer(a)),
		uintptr(unsafe.Pointer(&v)),
		uintptr(unsafe.Pointer(&bstr)))
	if r != 0 || bstr == nil {
		return ""
	}
	s := syscall.UTF16ToString((*[1 << 20]uint16)(unsafe.Pointer(bstr))[:])
	procSysFreeString.Call(uintptr(unsafe.Pointer(bstr)))
	return s
}

func (a *iaccessible) accRole(child int32) int32 {
	var out ole.VARIANT
	ole.VariantInit(&out)
	defer ole.VariantClear(&out)
	v := ole.NewVariant(ole.VT_I4, int64(child))
	defer ole.VariantClear(&v)
	r, _, _ := syscall.SyscallN(a.lpVtbl.GetAccRole,
		uintptr(unsafe.Pointer(a)),
		uintptr(unsafe.Pointer(&v)),
		uintptr(unsafe.Pointer(&out)))
	if r != 0 {
		return 0
	}
	if n, ok := out.Value().(int32); ok {
		return n
	}
	return 0
}

func accessibleAt(pt POINT) (string, int32) {
	var acc *iaccessible
	child := ole.NewVariant(ole.VT_I4, 0)
	defer ole.VariantClear(&child)
	r, _, _ := procAccessibleObjectFrom.Call(
		pointArg(pt),
		uintptr(unsafe.Pointer(&acc)),
		uintptr(unsafe.Pointer(&child)))
	if r != 0 || acc == nil {
		return "", 0
	}
	defer acc.release()
	cid := int32(0)
	if n, ok := child.Value().(int32); ok {
		cid = n
	}
	return acc.accName(cid), acc.accRole(cid)
}

func pointArg(pt POINT) uintptr {
	return uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32
}

func cursorPos() (POINT, bool) {
	var pt POINT
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt, r != 0
}

func pointInRoot(pt POINT, root uintptr) bool {
	h, _, _ := procWindowFromPoint.Call(pointArg(pt))
	if h == 0 {
		return false
	}
	return sameRoot(h, root)
}

// UI Automation（Win11 资源管理器详情列表）：
// IAccessible 在详情视图里对单元格只返回列头名（“名称”/“修改日期”），
// 拿不到文件名；UIA 的 ListItem 节点 CurrentName 才是真实条目名。
// 以下索引对应 IUIAutomation / IUIAutomationElement / IUIAutomationTreeWalker 的 vtable
// （前 3 项是 IUnknown）。
const (
	uiaMethodElementFromPoint   = 7
	uiaMethodControlViewWalker  = 14
	uiaMethodCurrentControlType = 21
	uiaMethodCurrentName        = 23
	uiaWalkerGetParentElement   = 3

	uiaControlTypeListItem = 50007
	uiaControlTypeDataItem = 50029
)

var (
	clsidCUIAutomation = ole.NewGUID("{FF48DBA4-60EF-4201-AA87-54103EEF594E}")
	iidIUIAutomation   = ole.NewGUID("{30CBE57D-D9D0-452A-AB13-7AC5AC4825EE}")
)

func comMethod(obj unsafe.Pointer, index uintptr) uintptr {
	vtbl := *(*uintptr)(obj)
	return *(*uintptr)(unsafe.Add(unsafe.Pointer(vtbl), index*unsafe.Sizeof(uintptr(0))))
}

func uiaRelease(obj unsafe.Pointer) {
	if obj != nil {
		syscall.SyscallN(comMethod(obj, 2), uintptr(obj))
	}
}

func utf16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	n := 0
	for q := unsafe.Pointer(p); n < 1<<16; q = unsafe.Add(q, 2) {
		if *(*uint16)(q) == 0 {
			break
		}
		n++
	}
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

func uiaCurrentName(el unsafe.Pointer) string {
	var bstr *uint16
	hr, _, _ := syscall.SyscallN(comMethod(el, uiaMethodCurrentName),
		uintptr(el), uintptr(unsafe.Pointer(&bstr)))
	if hr != 0 || bstr == nil {
		return ""
	}
	s := utf16PtrToString(bstr)
	procSysFreeString.Call(uintptr(unsafe.Pointer(bstr)))
	return s
}

// uiaItemNameAt 取屏幕坐标下资源管理器列表项（ListItem/DataItem）的名称。
// 点到的是单元格子元素（名称是列头）时沿父链上溯到列表项。
func uiaItemNameAt(pt POINT) string {
	if clsidCUIAutomation == nil || iidIUIAutomation == nil {
		return ""
	}
	unk, err := ole.CreateInstance(clsidCUIAutomation, iidIUIAutomation)
	if err != nil || unk == nil {
		return ""
	}
	automation := unsafe.Pointer(unk)
	defer uiaRelease(automation)

	var walker unsafe.Pointer
	hr, _, _ := syscall.SyscallN(comMethod(automation, uiaMethodControlViewWalker),
		uintptr(automation), uintptr(unsafe.Pointer(&walker)))
	if hr != 0 || walker == nil {
		return ""
	}
	defer uiaRelease(walker)

	var el unsafe.Pointer
	hr, _, _ = syscall.SyscallN(comMethod(automation, uiaMethodElementFromPoint),
		uintptr(automation), uintptr(pointArg(pt)), uintptr(unsafe.Pointer(&el)))
	if hr != 0 || el == nil {
		return ""
	}
	for depth := 0; depth < 8 && el != nil; depth++ {
		var ctype int32
		hrType, _, _ := syscall.SyscallN(comMethod(el, uiaMethodCurrentControlType),
			uintptr(el), uintptr(unsafe.Pointer(&ctype)))
		if hrType == 0 && (ctype == uiaControlTypeListItem || ctype == uiaControlTypeDataItem) {
			if name := uiaCurrentName(el); name != "" {
				uiaRelease(el)
				return name
			}
		}
		var parent unsafe.Pointer
		hrParent, _, _ := syscall.SyscallN(comMethod(walker, uiaWalkerGetParentElement),
			uintptr(walker), uintptr(el), uintptr(unsafe.Pointer(&parent)))
		uiaRelease(el)
		if hrParent != 0 {
			el = nil
			break
		}
		el = parent
	}
	uiaRelease(el)
	return ""
}

// currentHover 在 COM 线程执行：取鼠标下条目名 + 当前文件夹，拼出文件路径。
func currentHover(fg uintptr) string {
	pt, ok := cursorPos()
	if !ok || !pointInRoot(pt, fg) {
		return ""
	}
	folder := currentFolder(fg)
	if folder == "" {
		return ""
	}
	// Win11 资源管理器：UIA 列表项名字最可靠
	if name := uiaItemNameAt(pt); name != "" {
		if p := resolveDirEntry(folder, cleanAccName(name)); p != "" {
			return p
		}
	}
	// 兜底：老系统 / 其它外壳的 MSAA 名称
	name, _ := accessibleAt(pt)
	name = cleanAccName(name)
	if name == "" {
		return ""
	}
	return resolveDirEntry(folder, name)
}

func cleanAccName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, " - 快捷方式")
	return s
}

func resolveDirEntry(folder, name string) string {
	if name == "" {
		return ""
	}
	direct := filepath.Join(folder, name)
	// 文件和文件夹都算：文件夹也要能按空格预览
	if st, err := os.Stat(direct); err == nil && st != nil {
		return direct
	}
	// Explorer 可能隐藏扩展名：按文件名（去扩展名）匹配
	want := strings.ToLower(name)
	wantBase := strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
	entries, err := os.ReadDir(folder)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		n := strings.ToLower(e.Name())
		if n == want || strings.ToLower(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))) == wantBase {
			return filepath.Join(folder, e.Name())
		}
	}
	return ""
}
