package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 有些格式生成器造不出来，但本机 Go module cache 里正好有真实样本（本地测试用，不入库）。
// key = 扩展名（不带点），value = 候选文件名，按顺序找第一个存在的。
var borrowableSamples = map[string][]string{
	"7z":    {"arm.7z"},
	"heic":  {"park.heic"},
	"msg":   {"test.msg"},
	"mp3":   {"music.mp3"},
	"mp4":   {"sample.mp4"},
	"webp":  {"sample.webp"},
	"otf":   {"weasyprint.otf"},
	"woff2": {"Novecentosanswide-Normal-webfont.woff2"},
	"woff":  {"open-sans-v15-latin-regular.woff"},
	"lz4":   {"e.txt.lz4"},
	"tif":   {"blue-purple-pink.lzwcompressed.tiff"},
	"tiff":  {"blue-purple-pink.lzwcompressed.tiff"},
}

// borrowExpect 指定借用样本的期望：env = 取决于系统组件（例如 HEIF 解码扩展）。
var borrowExpect = map[string]string{
	"heic": "env",
}

func moduleCacheDir() string {
	if v := os.Getenv("GOMODCACHE"); v != "" {
		return v
	}
	if gp := os.Getenv("GOPATH"); gp != "" {
		return filepath.Join(gp, "pkg", "mod")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "go", "pkg", "mod")
}

// findModuleSample 在 module cache 里找一个文件名匹配的样本（取路径字典序第一个，保证幂等）。
func findModuleSample(name string) string {
	root := moduleCacheDir()
	if root == "" {
		return ""
	}
	var hits []string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if strings.EqualFold(d.Name(), name) {
			hits = append(hits, p)
		}
		return nil
	})
	if len(hits) == 0 {
		return ""
	}
	sort.Strings(hits)
	return hits[0]
}

// borrowSamples 把可借用的真实样本复制进 testSet，并把对应条目从 skip 改成 ok。
func borrowSamples(root string, items []manifestItem) []manifestItem {
	for i := range items {
		if items[i].Expect != "skip" {
			continue
		}
		candidates, ok := borrowableSamples[strings.TrimPrefix(items[i].Ext, ".")]
		if !ok {
			continue
		}
		var src string
		for _, name := range candidates {
			if src = findModuleSample(name); src != "" {
				break
			}
		}
		if src == "" {
			continue
		}
		dst := filepath.Join(root, filepath.FromSlash(items[i].Path))
		if err := copyFile(src, dst); err != nil {
			continue
		}
		if v, ok := borrowExpect[strings.TrimPrefix(items[i].Ext, ".")]; ok {
			items[i].Expect = v
			items[i].Note = "借用的真实样本；能否渲染取决于本机系统组件"
		} else {
			items[i].Expect = "ok"
			items[i].Note = "从 Go module cache 借用的真实样本（仅本地测试，不入库）"
		}
	}
	return items
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFile(dst, b)
}
