package appcore

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
)

type iaccessibleVtbl struct {
	QueryInterface    uintptr
	AddRef            uintptr
	Release           uintptr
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

// currentHover 在 STA COM 线程执行：取鼠标下 MSAA 名称 + 当前文件夹，拼出文件路径。
func currentHover(fg uintptr) string {
	pt, ok := cursorPos()
	if !ok || !pointInRoot(pt, fg) {
		return ""
	}
	name, _ := accessibleAt(pt)
	name = cleanAccName(name)
	if name == "" {
		return ""
	}
	folder := currentFolder(fg)
	if folder == "" {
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
