// Package embedded 从 RAW / PSD / AI 等文件里抽出内嵌的预览图（通常是 JPEG）。
// 不需要安装任何解码器，几十毫秒就能给出一张可用的图。
package embedded

import (
	"bytes"
	"image/jpeg"
	"image/png"
)

// LargestJPEG 返回文件里最大的、能正常解码的 JPEG。
func LargestJPEG(data []byte) []byte {
	var best []byte
	pos := 0
	for {
		start := bytes.Index(data[pos:], []byte{0xFF, 0xD8, 0xFF})
		if start < 0 {
			break
		}
		start += pos
		end := bytes.Index(data[start+2:], []byte{0xFF, 0xD9})
		if end < 0 {
			break
		}
		end = start + 2 + end + 2
		seg := data[start:end]
		if len(seg) > len(best) && isJPEG(seg) {
			best = seg
		}
		pos = start + 2
		if len(best) > 0 && len(best) > 16<<20 {
			break
		}
	}
	return best
}

// LargestPNG 返回文件里最大的、能正常解码的 PNG。
func LargestPNG(data []byte) []byte {
	sig := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
	var best []byte
	pos := 0
	for {
		start := bytes.Index(data[pos:], sig)
		if start < 0 {
			break
		}
		start += pos
		end := bytes.Index(data[start+8:], []byte("IEND"))
		if end < 0 {
			break
		}
		end = start + 8 + end + 8 // IEND + CRC
		if end <= len(data) {
			seg := data[start:end]
			if len(seg) > len(best) && isPNG(seg) {
				best = seg
			}
		}
		pos = start + 8
	}
	return best
}

func isJPEG(b []byte) bool {
	_, err := jpeg.DecodeConfig(bytes.NewReader(b))
	return err == nil
}

func isPNG(b []byte) bool {
	_, err := png.DecodeConfig(bytes.NewReader(b))
	return err == nil
}
