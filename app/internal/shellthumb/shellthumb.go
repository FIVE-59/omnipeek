// Package shellthumb 用 Windows Shell（WIC）取文件缩略图，输出 PNG。
// 用来兜底 WebView2/Go 解不了的图片（heic/wmf/emf/jxr/jp2…），
// 有系统解码器就能出图，没有就返回错误。
package shellthumb

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
)

var (
	shell32 = syscall.NewLazyDLL("shell32.dll")
	gdiplus = syscall.NewLazyDLL("gdiplus.dll")
	gdi32   = syscall.NewLazyDLL("gdi32.dll")

	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	procGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
	procGdipCreateBitmapFromHBITMAP = gdiplus.NewProc("GdipCreateBitmapFromHBITMAP")
	procGdipSaveImageToFile         = gdiplus.NewProc("GdipSaveImageToFile")
	procGdipDisposeImage            = gdiplus.NewProc("GdipDisposeImage")
	procDeleteObject                = gdi32.NewProc("DeleteObject")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	iidImageFactory = guid{0xBCC18B79, 0xBA16, 0x442F, [8]byte{0x80, 0xC4, 0x8A, 0x59, 0xC3, 0x0C, 0x46, 0x3B}}
	pngEncoder      = guid{0x557CF406, 0x1A04, 0x11D3, [8]byte{0x9A, 0x73, 0x00, 0x00, 0xF8, 0x1E, 0xF3, 0x2E}}
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

var (
	gdiplusOnce  sync.Once
	gdiplusToken uintptr
)

func startGdiplus() {
	gdiplusOnce.Do(func() {
		in := gdiplusStartupInput{GdiplusVersion: 1}
		_, _, _ = procGdiplusStartup.Call(
			uintptr(unsafe.Pointer(&gdiplusToken)),
			uintptr(unsafe.Pointer(&in)),
			0,
		)
	})
}

type size struct{ cx, cy int32 }

// Render 返回 path 的 PNG 缩略图（最长边约 px）。
func Render(path string, px int) ([]byte, error) {
	if px <= 0 {
		px = 512
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	_ = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	defer ole.CoUninitialize()
	startGdiplus()

	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}

	var item unsafe.Pointer
	hr, _, _ := procSHCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(p)), 0,
		uintptr(unsafe.Pointer(&iidImageFactory)),
		uintptr(unsafe.Pointer(&item)),
	)
	if int32(hr) < 0 || item == nil {
		return nil, errors.New("系统没有这种格式的缩略图")
	}
	defer release(item)

	sz := size{int32(px), int32(px)}
	var hbm uintptr
	vtbl := *(*uintptr)(item)
	fn := (*[24]uintptr)(unsafe.Pointer(vtbl))
	// GetImage(SIZE, SIIGBF_BIGGERSIZEOK, HBITMAP*)
	hr, _, _ = syscall.SyscallN(fn[3], uintptr(item),
		uintptr(unsafe.Pointer(&sz)), uintptr(0x01), uintptr(unsafe.Pointer(&hbm)))
	if int32(hr) < 0 || hbm == 0 {
		return nil, errors.New("系统解不了这个格式（可能缺解码器）")
	}
	defer procDeleteObject.Call(hbm)

	var bmp uintptr
	hr, _, _ = procGdipCreateBitmapFromHBITMAP.Call(hbm, 0, uintptr(unsafe.Pointer(&bmp)))
	if int32(hr) < 0 || bmp == 0 {
		return nil, errors.New("生成缩略图失败")
	}
	defer procGdipDisposeImage.Call(bmp)

	f, err := os.CreateTemp("", "omnipk-thumb-*.png")
	if err != nil {
		return nil, err
	}
	name := f.Name()
	_ = f.Close()
	defer os.Remove(name)

	wp, _ := syscall.UTF16PtrFromString(name)
	hr, _, _ = procGdipSaveImageToFile.Call(bmp,
		uintptr(unsafe.Pointer(wp)), uintptr(unsafe.Pointer(&pngEncoder)), 0)
	if int32(hr) < 0 {
		return nil, errors.New("保存缩略图失败")
	}
	return os.ReadFile(name)
}

func release(item unsafe.Pointer) {
	vtbl := *(*uintptr)(item)
	fn := (*[24]uintptr)(unsafe.Pointer(vtbl))
	_, _, _ = syscall.SyscallN(fn[2], uintptr(item))
}
