// Package ooxmlcrypto 解密受密码保护的 OOXML（docx/xlsx/pptx）文档，
// 实现 ECMA-376 Agile Encryption（Word/Excel 2010+ 默认）。
//
// 解密后拿到的是原始 zip，可以直接交给前端的 docx-preview / SheetJS，
// 不用启动 Word，所以从几秒降到百毫秒级。
package ooxmlcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/richardlehane/mscfb"
)

var (
	ErrWrongPassword = errors.New("Office 密码不对")
	ErrUnsupported   = errors.New("不支持的 Office 加密方式")
)

var (
	blockVerifierInput = []byte{0xFE, 0xA7, 0xD2, 0x76, 0x3B, 0x4B, 0x9E, 0x79}
	blockVerifierHash  = []byte{0xD7, 0xAA, 0x0F, 0x6D, 0x30, 0x61, 0x34, 0x4E}
	blockKeyValue      = []byte{0x14, 0x6E, 0x0B, 0xE7, 0xAB, 0xAC, 0xD0, 0xD6}
)

type keyDataXML struct {
	SaltValue       string `xml:"saltValue,attr"`
	HashAlgorithm   string `xml:"hashAlgorithm,attr"`
	KeyBits         int    `xml:"keyBits,attr"`
	BlockSize       int    `xml:"blockSize,attr"`
	CipherAlgorithm string `xml:"cipherAlgorithm,attr"`
}

type encryptedKeyXML struct {
	SpinCount                  int    `xml:"spinCount,attr"`
	SaltValue                  string `xml:"saltValue,attr"`
	HashAlgorithm              string `xml:"hashAlgorithm,attr"`
	KeyBits                    int    `xml:"keyBits,attr"`
	BlockSize                  int    `xml:"blockSize,attr"`
	EncryptedVerifierHashInput string `xml:"encryptedVerifierHashInput,attr"`
	EncryptedVerifierHashValue string `xml:"encryptedVerifierHashValue,attr"`
	EncryptedKeyValue          string `xml:"encryptedKeyValue,attr"`
}

type encryptionXML struct {
	KeyData       keyDataXML `xml:"keyData"`
	KeyEncryptors struct {
		KeyEncryptor []struct {
			EncryptedKey encryptedKeyXML `xml:"encryptedKey"`
		} `xml:"keyEncryptor"`
	} `xml:"keyEncryptors"`
}

// DecryptCached 解密并返回解出来的 docx/xlsx 路径（有缓存）。
func DecryptCached(src, password string) (string, error) {
	dest, err := cachePath(src, password)
	if err != nil {
		return "", err
	}
	if fi, err := os.Stat(dest); err == nil && fi.Size() > 0 {
		return dest, nil
	}

	plain, err := Decrypt(src, password)
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, plain, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, nil
}

func cachePath(src, password string) (string, error) {
	st, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%s", src, st.Size(), st.ModTime().UnixNano(), password)))
	name := fmt.Sprintf("%x%s", sum[:16], strings.ToLower(filepath.Ext(src)))
	return filepath.Join(base, "OmniPeek", "secret", name), nil
}

// Decrypt 返回解密后的 OOXML（zip）内容。
func Decrypt(path, password string) ([]byte, error) {
	info, pkg, err := readStreams(path)
	if err != nil {
		return nil, err
	}
	// 头部是 16 位版本号：4.4 表示 Agile；其他（Standard/Extensible）交给 Word 兜底
	if len(info) < 8 ||
		binary.LittleEndian.Uint16(info[0:2]) != 4 ||
		binary.LittleEndian.Uint16(info[2:4]) != 4 {
		return nil, ErrUnsupported
	}

	var desc encryptionXML
	if err := xml.Unmarshal(info[8:], &desc); err != nil {
		return nil, fmt.Errorf("加密信息解析失败: %w", err)
	}

	ek := pickPasswordKey(desc)
	if ek == nil || ek.KeyBits == 0 || ek.SpinCount <= 0 {
		return nil, ErrUnsupported
	}

	hashFn, err := newHash(ek.HashAlgorithm)
	if err != nil {
		return nil, err
	}
	salt, err := b64(ek.SaltValue)
	if err != nil {
		return nil, err
	}
	verifierInput, err := b64(ek.EncryptedVerifierHashInput)
	if err != nil {
		return nil, err
	}
	verifierHash, err := b64(ek.EncryptedVerifierHashValue)
	if err != nil {
		return nil, err
	}
	encKeyValue, err := b64(ek.EncryptedKeyValue)
	if err != nil {
		return nil, err
	}

	h := iteratedHash(password, salt, hashFn, ek.SpinCount)

	// 校验密码
	key1 := deriveKey(h, blockVerifierInput, hashFn, ek.KeyBits)
	plainVerifier, err := cbcDecrypt(key1, salt, verifierInput)
	if err != nil {
		return nil, err
	}
	actual := hashFn()
	actual.Write(plainVerifier)
	actualSum := actual.Sum(nil)

	key2 := deriveKey(h, blockVerifierHash, hashFn, ek.KeyBits)
	expected, err := cbcDecrypt(key2, salt, verifierHash)
	if err != nil {
		return nil, err
	}
	if len(expected) < len(actualSum) || !hmac.Equal(actualSum, expected[:len(actualSum)]) {
		return nil, ErrWrongPassword
	}

	// 解出包密钥
	key3 := deriveKey(h, blockKeyValue, hashFn, ek.KeyBits)
	secret, err := cbcDecrypt(key3, salt, encKeyValue)
	if err != nil {
		return nil, err
	}
	secret = normalizeKey(secret, ek.KeyBits/8)
	if len(secret) != 16 && len(secret) != 24 && len(secret) != 32 {
		return nil, ErrUnsupported
	}

	dataHash, err := newHash(desc.KeyData.HashAlgorithm)
	if err != nil {
		return nil, err
	}
	keySalt, err := b64(desc.KeyData.SaltValue)
	if err != nil {
		return nil, err
	}
	return decryptPackage(secret, keySalt, dataHash, pkg)
}

func pickPasswordKey(desc encryptionXML) *encryptedKeyXML {
	for i := range desc.KeyEncryptors.KeyEncryptor {
		k := &desc.KeyEncryptors.KeyEncryptor[i].EncryptedKey
		if k.EncryptedKeyValue != "" && k.EncryptedVerifierHashInput != "" {
			return k
		}
	}
	return nil
}

func readStreams(path string) ([]byte, []byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	cf, err := mscfb.New(f)
	if err != nil {
		return nil, nil, ErrUnsupported
	}

	var info, pkg []byte
	for {
		entry, err := cf.Next()
		if err != nil {
			break
		}
		switch strings.ToLower(entry.Name) {
		case "encryptioninfo":
			info, _ = io.ReadAll(io.LimitReader(entry, 1<<20))
		case "encryptedpackage":
			pkg, _ = io.ReadAll(entry)
		}
	}
	if len(info) == 0 || len(pkg) == 0 {
		return nil, nil, ErrUnsupported
	}
	return info, pkg, nil
}

func newHash(name string) (func() hash.Hash, error) {
	switch strings.ToUpper(name) {
	case "SHA1":
		return sha1.New, nil
	case "SHA256":
		return sha256.New, nil
	case "SHA384":
		return sha512.New384, nil
	case "SHA512":
		return sha512.New, nil
	}
	return nil, fmt.Errorf("不支持的哈希算法 %q", name)
}

// iteratedHash: SHA(salt + password)，再迭代 spin 次 SHA(LE32(i) + H)。
func iteratedHash(password string, salt []byte, hashFn func() hash.Hash, spin int) []byte {
	h := hashFn()
	h.Write(salt)
	h.Write(utf16le(password))
	sum := h.Sum(nil)

	var idx [4]byte
	for i := 0; i < spin; i++ {
		binary.LittleEndian.PutUint32(idx[:], uint32(i))
		h = hashFn()
		h.Write(idx[:])
		h.Write(sum)
		sum = h.Sum(nil)
	}
	return sum
}

func deriveKey(h, blockKey []byte, hashFn func() hash.Hash, bits int) []byte {
	hh := hashFn()
	hh.Write(h)
	hh.Write(blockKey)
	sum := hh.Sum(nil)
	n := bits / 8
	if n > len(sum) {
		n = len(sum)
	}
	return sum[:n]
}

func cbcDecrypt(key, iv, data []byte) ([]byte, error) {
	if len(data) == 0 || len(data)%aes.BlockSize != 0 || len(iv) != aes.BlockSize {
		return nil, errors.New("加密数据长度不对")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, data)
	return out, nil
}

func decryptPackage(secret, keySalt []byte, hashFn func() hash.Hash, pkg []byte) ([]byte, error) {
	if len(pkg) < 8 {
		return nil, errors.New("加密包数据不完整")
	}
	total := int(binary.LittleEndian.Uint64(pkg[:8]))
	if total < 0 || total > 2<<30 {
		return nil, errors.New("加密包大小异常")
	}

	out := make([]byte, 0, total)
	pos := 8
	for i := 0; pos < len(pkg) && len(out) < total; i++ {
		end := pos + 4096
		if end > len(pkg) {
			end = len(pkg)
		}
		seg := pkg[pos:end]
		pos = end

		var idx [4]byte
		binary.LittleEndian.PutUint32(idx[:], uint32(i))
		hh := hashFn()
		hh.Write(keySalt)
		hh.Write(idx[:])
		iv := hh.Sum(nil)[:aes.BlockSize]

		dec, err := cbcDecrypt(secret, iv, seg)
		if err != nil {
			return nil, err
		}
		if len(out)+len(dec) > total {
			dec = dec[:total-len(out)]
		}
		out = append(out, dec...)
	}

	if len(out) != total {
		return nil, errors.New("解密后长度不一致")
	}
	return out, nil
}

func normalizeKey(b []byte, n int) []byte {
	if n <= 0 {
		return b
	}
	if len(b) >= n {
		return b[:n]
	}
	out := make([]byte, n)
	copy(out, b)
	for i := len(b); i < n; i++ {
		out[i] = 0x36
	}
	return out
}

func utf16le(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	return b
}

func b64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}
