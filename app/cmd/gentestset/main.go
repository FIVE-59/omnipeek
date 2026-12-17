// Command gentestset 生成 OmniPeek 全格式测试集。
//
// 用法（在 app 目录）：
//
//	go run ./cmd/gentestset
//
// 输出默认写到 ../testSet（可用 -out 覆盖）。每次运行会先清空目标目录，
// 因此结果是幂等的；testSet 只用于本地测试，已在根目录 .gitignore 里忽略。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers"
)

// manifestItem 是 testSet/manifest.json 的一项。
type manifestItem struct {
	Path   string `json:"path"`
	Ext    string `json:"ext"`
	Kind   string `json:"kind"`
	Expect string `json:"expect"` // ok / skip / error
	Note   string `json:"note"`
}

var categoryDirs = map[string]string{
	"图片":    "01-图片",
	"文档办公":  "02-文档",
	"文本代码":  "03-文本代码",
	"结构化图表": "04-结构化图表",
	"压缩归档":  "05-压缩归档",
	"数据邮件":  "06-数据邮件",
	"字体":    "07-字体",
	"3D 模型": "08-三维",
	"媒体":    "09-媒体",
	"其他":    "10-其他",
}

func main() {
	out := flag.String("out", "", "输出目录（默认 ../testSet）")
	flag.Parse()

	root, err := resolveOut(*out)
	if err != nil {
		fatal(err)
	}
	if err := os.RemoveAll(root); err != nil {
		fatal(fmt.Errorf("清空 %s: %w", root, err))
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		fatal(err)
	}

	reg := preview.NewRegistry(previewers.All()...)
	groups := previewers.Formats(reg)

	var items []manifestItem
	declared := map[string]bool{}
	used := map[string]bool{} // "dir/file" 去重
	generatedNames := map[string]bool{}

	// 按 formatSpecs 的顺序生成，保证输出稳定。
	for _, g := range groups {
		dirName := categoryDirs[g.Category]
		if dirName == "" {
			dirName = "10-其他"
		}
		if err := os.MkdirAll(filepath.Join(root, dirName), 0o755); err != nil {
			fatal(err)
		}
		for _, row := range g.Rows {
			kind := firstKind(row.Kind)
			for _, ext := range row.Exts {
				ext = strings.ToLower(strings.TrimPrefix(ext, "."))
				name := uniqueName(used, dirName, "sample."+ext)
				path := filepath.Join(root, dirName, name)
				expect, note, err := generate(row.Previewer, ext, path)
				if err != nil {
					// 生成失败不要让整批失败：写占位文件并标 skip，README 里能看到原因。
					_ = writeFile(path, placeholder(ext, err.Error()))
					expect, note = "skip", "生成失败："+err.Error()
					fmt.Fprintf(os.Stderr, "warn: %s: %v\n", ext, err)
				}
				if !fileExists(path) {
					_ = writeFile(path, placeholder(ext, note))
				}
				items = append(items, manifestItem{
					Path:   relSlash(root, path),
					Ext:    ext,
					Kind:   kind,
					Expect: expect,
					Note:   note,
				})
				declared[ext] = true
			}
			for _, nm := range row.Names {
				name := uniqueName(used, dirName, nm)
				path := filepath.Join(root, dirName, name)
				expect, note, err := generateName(row.Previewer, nm, path)
				if err != nil {
					_ = writeFile(path, placeholder(nm, err.Error()))
					expect, note = "skip", "生成失败："+err.Error()
					fmt.Fprintf(os.Stderr, "warn: %s: %v\n", nm, err)
				}
				if !fileExists(path) {
					_ = writeFile(path, placeholder(nm, note))
				}
				items = append(items, manifestItem{
					Path:   relSlash(root, path),
					Ext:    "",
					Kind:   kind,
					Expect: expect,
					Note:   note,
				})
				generatedNames[nm] = true
			}
		}
	}

	// 所有声明的扩展名都必须出现；漏掉的补占位，避免以后新增格式时静默漏测。
	for _, ext := range previewers.AllExts() {
		if declared[ext] {
			continue
		}
		name := uniqueName(used, "10-其他", "sample."+ext)
		path := filepath.Join(root, "10-其他", name)
		_ = writeFile(path, placeholder(ext, "生成器没有为这个扩展名提供样本"))
		items = append(items, manifestItem{
			Path: relSlash(root, path), Ext: ext, Kind: "other", Expect: "skip",
			Note: "生成器缺少该扩展名的样本",
		})
	}

	// 未知格式：验证 fallback 预览器。
	{
		name := uniqueName(used, "10-其他", "sample.zzz")
		path := filepath.Join(root, "10-其他", name)
		data := make([]byte, 512)
		for i := range data {
			data[i] = byte(i*37 + 11)
		}
		if err := writeFile(path, data); err != nil {
			fatal(err)
		}
		items = append(items, manifestItem{
			Path: relSlash(root, path), Ext: "zzz", Kind: "other", Expect: "ok",
			Note: "未声明扩展名，验证 fallback 十六进制预览",
		})
	}

	sort.SliceStable(items, func(i, j int) bool { return items[i].Path < items[j].Path })
	items = borrowSamples(root, items)

	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		fatal(err)
	}
	raw = append(raw, '\n')
	if err := writeFile(filepath.Join(root, "manifest.json"), raw); err != nil {
		fatal(err)
	}
	if err := writeFile(filepath.Join(root, "README.md"), buildReadme(root, items)); err != nil {
		fatal(err)
	}

	var ok, skip, expectedErr int
	for _, it := range items {
		switch it.Expect {
		case "ok":
			ok++
		case "error":
			expectedErr++
		default:
			skip++
		}
	}
	fmt.Printf("testSet: %s\n", root)
	fmt.Printf("声明扩展名 %d 个，manifest %d 项：ok=%d skip=%d error=%d\n",
		len(previewers.AllExts()), len(items), ok, skip, expectedErr)
	fmt.Printf("下一步：$env:OMNIPEEK_TESTSET=\"%s\"; go test . -run TestTestSet -v -count=1\n", root)
}

func resolveOut(flagVal string) (string, error) {
	if flagVal != "" {
		return filepath.Abs(flagVal)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	// 约定从 app 目录运行；也兼容从仓库根目录运行。
	if strings.EqualFold(filepath.Base(cwd), "app") {
		return filepath.Abs(filepath.Join(cwd, "..", "testSet"))
	}
	if fileExists(filepath.Join(cwd, "app", "go.mod")) {
		return filepath.Join(cwd, "testSet"), nil
	}
	return filepath.Join(cwd, "testSet"), nil
}

func firstKind(k string) string {
	if i := strings.IndexByte(k, '/'); i >= 0 {
		return k[:i]
	}
	return k
}

func uniqueName(used map[string]bool, dir, name string) string {
	key := dir + "/" + strings.ToLower(name)
	if !used[key] {
		used[key] = true
		return name
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d%s", stem, i, ext)
		key = dir + "/" + strings.ToLower(cand)
		if !used[key] {
			used[key] = true
			return cand
		}
	}
}

// generate 按预览器分发；ext 不带点，tar.gz 这类多段扩展名原样传入。
func generate(previewerID, ext, path string) (expect, note string, err error) {
	// 能用系统工具现造的几种归档，优先走工具（比占位文件有意义）
	switch ext {
	case "cab":
		return makecabSample(path)
	case "iso":
		return tarFormatSample(path, "iso9660")
	case "cpio":
		return tarFormatSample(path, "cpio")
	}

	switch previewerID {
	case "image":
		return genImage(ext, path)
	case "rawimage", "systemimage":
		return skipWithPlaceholder(path, ext, "需要真实样本（RAW/PSD/AI/HEIC 等无法凭空生成）")
	case "dicom":
		return genDICOM(path)
	case "docx":
		return genDOCX(path, ext)
	case "sheet":
		return genSheet(path, ext)
	case "pdf":
		return genPDF(path)
	case "ofd":
		return genOFD(path)
	case "odf":
		return genODF(path, ext)
	case "epub":
		return genEPUB(path)
	case "html":
		return genHTML(path)
	case "office":
		return genOffice(path, ext)
	case "text":
		return genText(path, ext)
	case "markdown":
		return genMarkdown(path)
	case "structured":
		return genStructured(path, ext)
	case "jsonl":
		return genJSONL(path)
	case "xmind":
		return genXMind(path)
	case "diagram":
		return genMermaid(path)
	case "graphviz":
		return genGraphviz(path)
	case "lottie":
		return genLottie(path, ext)
	case "archive":
		return genArchive(ext, path)
	case "sqlite":
		return genSQLite(path)
	case "dbf":
		return genDBF(path)
	case "csv":
		return genCSV(path, ext)
	case "eml":
		return genEML(path, ext)
	case "mbox":
		return genMBox(path)
	case "msg":
		return skipWithPlaceholder(path, "msg", "需要 Outlook 样本（不能提交第三方二进制）")
	case "torrent":
		return genTorrent(path)
	case "font":
		return genFont(ext, path)
	case "model":
		return genModel(ext, path)
	case "media":
		return genMedia(ext, path)
	case "cert":
		return genCert(ext, path)
	case "bininfo":
		return genBin(ext, path)
	case "fallback":
		return "ok", "未识别格式，走 fallback", writeFile(path, placeholder("zzz", "unknown binary"))
	}
	return "skip", "没有对应生成器", nil
}

func generateName(previewerID, name, path string) (expect, note string, err error) {
	switch name {
	case "makefile", "rakefile", "gemfile":
		return "ok", "精确文件名（无扩展名）", writeFile(path, []byte(textOf("make", name)))
	case "dockerfile", "jenkinsfile", "vagrantfile", "procfile":
		return "ok", "精确文件名（无扩展名）", writeFile(path, []byte(textOf("sh", name)))
	default:
		return "ok", "精确文件名（无扩展名）", writeFile(path, []byte(textOf("", name)))
	}
}

func genHTML(path string) (string, string, error) {
	return "ok", "本地 HTML 页面", writeFile(path, []byte(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>OmniPeek HTML 测试页</title>
<style>
body{font:16px/1.7 "Microsoft YaHei",sans-serif;margin:40px;color:#222}
h1{color:#0a6cff}
table{border-collapse:collapse}
td,th{border:1px solid #ccc;padding:6px 10px}
</style>
</head>
<body>
<h1>你好，OmniPeek</h1>
<p>这是一个本地 HTML 样本，包含中文、列表与表格。</p>
<ul><li>第一项</li><li>第二项</li></ul>
<table><tr><th>格式</th><th>预览器</th></tr><tr><td>html</td><td>html</td></tr></table>
<script>document.title = "OmniPeek HTML 测试页";</script>
</body>
</html>
`))
}

func buildReadme(root string, items []manifestItem) []byte {
	var b strings.Builder
	ok, skip, expErr := 0, 0, 0
	var skips []manifestItem
	for _, it := range items {
		switch it.Expect {
		case "ok":
			ok++
		case "error":
			expErr++
			skips = append(skips, it)
		default:
			skip++
			skips = append(skips, it)
		}
	}

	b.WriteString("# OmniPeek 全格式测试集\n\n")
	b.WriteString("本目录由 `go run ./cmd/gentestset` 生成，**不纳入版本库**（根目录 `.gitignore` 已忽略 `/testSet/`）。\n")
	b.WriteString("重新生成会先清空目录，结果稳定；字体与本机 PE 文件只复制一份。\n\n")

	fmt.Fprintf(&b, "## 覆盖统计\n\n")
	fmt.Fprintf(&b, "- 声明的扩展名：**%d** 个\n", len(previewers.AllExts()))
	fmt.Fprintf(&b, "- manifest 条目：**%d** 个（含精确文件名样本）\n", len(items))
	fmt.Fprintf(&b, "- 可渲染（expect=ok）：**%d**\n", ok)
	fmt.Fprintf(&b, "- 跳过（expect=skip）：**%d**\n", skip)
	fmt.Fprintf(&b, "- 预期报错（expect=error）：**%d**\n\n", expErr)

	b.WriteString("## 目录分布\n\n")
	b.WriteString("| 目录 | 文件数 | 体积 |\n|---|---:|---:|\n")
	type ds struct {
		files int
		bytes int64
	}
	stats := map[string]*ds{}
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel := relSlash(root, p)
		dir := strings.SplitN(rel, "/", 2)[0]
		if dir == "manifest.json" || dir == "README.md" {
			return nil
		}
		if stats[dir] == nil {
			stats[dir] = &ds{}
		}
		stats[dir].files++
		if fi, e := d.Info(); e == nil {
			stats[dir].bytes += fi.Size()
		}
		return nil
	})
	dirs := make([]string, 0, len(stats))
	for k := range stats {
		dirs = append(dirs, k)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		fmt.Fprintf(&b, "| %s | %d | %s |\n", d, stats[d].files, humanBytes(stats[d].bytes))
	}

	b.WriteString("\n## 跳过 / 预期报错清单\n\n")
	b.WriteString("| 文件 | 类型 | expect | 原因 |\n|---|---|---|---|\n")
	for _, it := range skips {
		note := it.Note
		if note == "" {
			note = "—"
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s |\n", it.Path, it.Kind, it.Expect, note)
	}

	b.WriteString("\n## 已知情况\n\n")
	b.WriteString("- `02-文档/sample.fodt`、`sample.fods`、`sample.fodp` 是扁平 ODF（单文件 XML）；预览器已区分「zip 打包式」与「扁平式」，两者都能预览。\n")
	b.WriteString("- Office 转换（pptx/pptm/ppsx/dotx/xltx/rtf）依赖本机 Office，冷启动约 0.4–2.6 秒，是测试中慢于 100ms 的条目来源；属于环境成本，不是预览器回归。\n")
	b.WriteString("- `expect=skip` 都是生成器无法凭空造出的真实样本（RAW/HEIC/PSD/AI、音视频、部分字体、OLE Office、rar/lz4/cab/iso 等）。\n")
	b.WriteString("- 生成器保证字节级幂等：证书使用内置固定测试私钥；zip/tar/gzip 时间戳固定；7z 临时文件时间戳固定。\n")

	b.WriteString("\n## 如何重新生成\n\n")
	b.WriteString("```powershell\n")
	b.WriteString("$env:PATH = \"C:\\Users\\yangzhipeng.scmk\\go\\bin;D:\\software\\Git\\usr\\bin;$env:PATH\"\n")
	b.WriteString("cd D:\\code\\OmniPeek\\app\n")
	b.WriteString("go run ./cmd/gentestset\n")
	b.WriteString("$env:OMNIPEEK_TESTSET = \"D:\\code\\OmniPeek\\testSet\"\n")
	b.WriteString("go test . -run TestTestSet -v -count=1\n")
	b.WriteString("```\n\n")
	b.WriteString("测试只渲染 `expect=ok` 的条目；`skip` 只统计，`error` 是预览器按设计拒绝的格式（例如 PKCS#12 需要密码）。\n")
	b.WriteString("慢于 100ms 的条目会在测试输出里单独列出，作为性能回归线索。\n")
	return []byte(b.String())
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "gentestset:", err)
	os.Exit(1)
}
