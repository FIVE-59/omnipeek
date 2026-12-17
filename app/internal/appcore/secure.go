package appcore

import (
	"errors"
	"unsafe"

	"syscall"
)

// 用 Windows DPAPI（当前用户）加密设置里的明文密码，别把密码直接写进 json。

var (
	crypt32                = syscall.NewLazyDLL("crypt32.dll")
	procCryptProtectData   = crypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
	procLocalFree          = kernel32.NewProc("LocalFree") // kernel32 在 win32.go
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

func blobOf(b []byte) dataBlob {
	if len(b) == 0 {
		return dataBlob{}
	}
	return dataBlob{cbData: uint32(len(b)), pbData: &b[0]}
}

// protectString 返回 DPAPI 密文。
func protectString(s string) ([]byte, error) {
	if s == "" {
		return nil, nil
	}
	in := blobOf([]byte(s))
	var out dataBlob
	r, _, err := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		if err == nil || err == syscall.Errno(0) {
			err = errors.New("CryptProtectData failed")
		}
		return nil, err
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	if out.cbData == 0 || out.pbData == nil {
		return nil, errors.New("CryptProtectData returned empty")
	}
	return append([]byte(nil), unsafe.Slice(out.pbData, out.cbData)...), nil
}

// unprotectString 解开 DPAPI 密文。
func unprotectString(b []byte) (string, error) {
	if len(b) == 0 {
		return "", nil
	}
	in := blobOf(b)
	var out dataBlob
	/* CryptUnprotectData 有 7 个参数：pDataIn、ppszDataDescr、pOptionalEntropy、
	   pvReserved、pPromptStruct、dwFlags、pDataOut。少传 dwFlags 会让 &out 落进
	   dwFlags、pDataOut 变成栈上的垃圾值，调用必然失败——密码存得进去却解不出来。 */
	r, _, err := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0,
		0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		if err == nil || err == syscall.Errno(0) {
			err = errors.New("CryptUnprotectData failed")
		}
		return "", err
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	if out.cbData == 0 || out.pbData == nil {
		return "", nil
	}
	return string(unsafe.Slice(out.pbData, out.cbData)), nil
}
