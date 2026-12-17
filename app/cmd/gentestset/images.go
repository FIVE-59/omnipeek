package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func makeTestImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := uint8(40 + 180*x/maxInt(w-1, 1))
			g := uint8(70 + 120*y/maxInt(h-1, 1))
			b := uint8(200 - 120*x/maxInt(w-1, 1))
			if x%32 == 0 || y%32 == 0 {
				r, g, b = 30, 30, 40
			}
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return img
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func genImage(ext, path string) (string, string, error) {
	img := makeTestImage(320, 200)
	var buf bytes.Buffer
	switch ext {
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return "", "", err
		}
		return "ok", "320×200 渐变 + 网格 PNG", writeFile(path, buf.Bytes())
	case "gif":
		if err := gif.Encode(&buf, img, nil); err != nil {
			return "", "", err
		}
		return "ok", "320×200 GIF", writeFile(path, buf.Bytes())
	case "jpg", "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
			return "", "", err
		}
		return "ok", "320×200 JPEG", writeFile(path, buf.Bytes())
	case "bmp":
		if err := bmp.Encode(&buf, img); err != nil {
			return "", "", err
		}
		return "ok", "320×200 BMP", writeFile(path, buf.Bytes())
	case "tif", "tiff":
		if err := tiff.Encode(&buf, img, nil); err != nil {
			return "", "", err
		}
		return "ok", "320×200 TIFF（预览器会转 PNG）", writeFile(path, buf.Bytes())
	case "ico":
		small := makeTestImage(32, 32)
		var pngBuf bytes.Buffer
		if err := png.Encode(&pngBuf, small); err != nil {
			return "", "", err
		}
		data, err := buildICO(pngBuf.Bytes())
		if err != nil {
			return "", "", err
		}
		return "ok", "32×32 PNG 封装的 ICO", writeFile(path, data)
	case "svg":
		return "ok", "手写 SVG（渐变 + 中文文字）", writeFile(path, svgSample())
	case "svgz":
		var gz bytes.Buffer
		zw := gzip.NewWriter(&gz)
		if _, err := zw.Write(svgSample()); err != nil {
			return "", "", err
		}
		if err := zw.Close(); err != nil {
			return "", "", err
		}
		return "ok", "gzip 压缩的 SVG", writeFile(path, gz.Bytes())
	}
	return skipWithPlaceholder(path, ext, "需要真实样本（该图片格式无法用 Go 标准库生成）")
}

func buildICO(pngData []byte) ([]byte, error) {
	var buf bytes.Buffer
	// ICONDIR
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // type=icon
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // count
	// ICONDIRENTRY
	buf.WriteByte(32)                                                 // width
	buf.WriteByte(32)                                                 // height
	buf.WriteByte(0)                                                  // color count
	buf.WriteByte(0)                                                  // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))            // planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))           // bit count
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(pngData))) // bytes in resource
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16))         // offset
	buf.Write(pngData)
	return buf.Bytes(), nil
}

func svgSample() []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="320" height="200" viewBox="0 0 320 200">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#1e64ff"/>
      <stop offset="100%" stop-color="#20c997"/>
    </linearGradient>
  </defs>
  <rect width="320" height="200" fill="url(#g)"/>
  <g stroke="#ffffff" stroke-opacity="0.35">
    <line x1="0" y1="50" x2="320" y2="50"/>
    <line x1="0" y1="100" x2="320" y2="100"/>
    <line x1="0" y1="150" x2="320" y2="150"/>
    <line x1="80" y1="0" x2="80" y2="200"/>
    <line x1="160" y1="0" x2="160" y2="200"/>
    <line x1="240" y1="0" x2="240" y2="200"/>
  </g>
  <text x="20" y="112" font-family="Microsoft YaHei, sans-serif" font-size="26" fill="#ffffff">OmniPeek SVG 样本</text>
</svg>
`)
}
