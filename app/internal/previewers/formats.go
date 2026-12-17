package previewers

import (
	"sort"
	"strings"

	"OmniPeek/internal/preview"
)

// 支持的格式在这里声明一次，然后由它派生：
//   - 仓库根目录 FORMATS.md（TestExportFormats 生成，扩展名先经过真实预览器校验）
//   - formats_test.go 的一致性检查：每个扩展名都有人接、每个预览器都有归属、不重复声明
//
// 新增格式时：写 CanHandle → 在 all.go 登记 → 在下面 formatSpecs 加一行。

// FormatSpec 是一个预览器「对外宣称」的格式集合。
type FormatSpec struct {
	Previewer  string   // 对应的 Previewer.ID()
	Category   string   // 见 FormatCategories
	Exts       []string // 不带点：jpg、docx、tar.gz；空表示只按文件名/内容识别
	Names      []string // 精确文件名：makefile、.gitignore、go.mod
	Kind       string   // 返回的 preview.Kind（可能有两种，用 "/" 连接）
	Note       string   // 需要本机组件、降级行为等
	MagicGated bool     // 仅凭内容识别（空文件探测不到），文档不按扩展名解析归属
}

// FormatCategories 是分组顺序（文档用）。
var FormatCategories = []string{
	"图片",
	"文档办公",
	"文本代码",
	"结构化图表",
	"压缩归档",
	"数据邮件",
	"字体",
	"3D 模型",
	"媒体",
	"其他",
}

// FormatRow 是渲染给文档的一行。
type FormatRow struct {
	Exts      []string `json:"exts"`
	Names     []string `json:"names"`
	Kind      string   `json:"kind"`
	Previewer string   `json:"previewer"` // 实际接住它的预览器（= 真实解析结果）
	Note      string   `json:"note"`
}

// FormatGroup 是一个分类下的所有行。
type FormatGroup struct {
	Category string      `json:"category"`
	Rows     []FormatRow `json:"rows"`
}

// formatSpecs 与真实实现一一对应；冲突的扩展名只归「实际胜出」的预览器，
// 另一方的接管条件写进 Note（例如 .dot 归 graphviz，Office 只在二进制模板时接管）。
var formatSpecs = []FormatSpec{
	// ---------------------------------------------------------------- 图片
	{
		Previewer: "image", Category: "图片", Kind: "image",
		Exts: []string{"jpg", "jpeg", "png", "gif", "webp", "bmp", "ico", "svg", "svgz", "avif", "tif", "tiff"},
		Note: "svgz 先解压；tif/tiff 服务端转 PNG；avif 依赖 WebView2 解码",
	},
	{
		Previewer: "rawimage", Category: "图片", Kind: "image",
		Exts: []string{"cr2", "cr3", "nef", "nrw", "arw", "sr2", "srf", "srw", "raf", "orf", "rw2", "rwl", "rwz",
			"pef", "ptx", "3fr", "fff", "iiq", "cap", "eip", "x3f", "raw", "dng", "r3d", "pxn", "k25", "kdc",
			"psd", "psb", "pdd", "psdt", "ai", "ait"},
		Note: "抽文件内嵌的 JPEG/PNG 预览，失败再试系统缩略图",
	},
	{
		Previewer: "systemimage", Category: "图片", Kind: "image",
		Exts: []string{"heic", "heif", "wmf", "emf", "jxr", "wdp", "jp2", "j2k", "dds", "exr", "hdr", "tga",
			"pcx", "qoi", "pnm", "pbm", "pgm", "ppm", "xbm", "xpm", "icns", "mpo", "clip"},
		Note: "Windows Shell 缩略图，能否出图取决于系统解码器",
	},
	{
		Previewer: "dicom", Category: "图片", Kind: "html",
		Exts: []string{"dcm", "dicom", "acr"},
		Note: "首帧 + 患者/检查/设备元信息；压缩像素只显示元信息",
	},

	// ------------------------------------------------------------ 文档办公
	{
		Previewer: "docx", Category: "文档办公", Kind: "docx/pdf",
		Exts: []string{"docx", "docm"},
		Note: "内置 docx-preview，毫秒级；加密走内置 ECMA-376 解密，失败回退 Word 转 PDF",
	},
	{
		Previewer: "sheet", Category: "文档办公", Kind: "sheet/pdf",
		Exts: []string{"xlsx", "xlsm", "xls", "xlsb"},
		Note: "内置 SheetJS 读成网格；加密走内置解密，失败回退 Excel 转 PDF",
	},
	{
		Previewer: "pdf", Category: "文档办公", Kind: "pdf",
		Exts: []string{"pdf"},
		Note: "WebView2 内置查看器（可翻页/缩放/搜索）",
	},
	{
		Previewer: "ofd", Category: "文档办公", Kind: "pdf",
		Exts: []string{"ofd"},
		Note: "纯 Go 转 PDF，不依赖 OFD 阅读器",
	},
	{
		Previewer: "odf", Category: "文档办公", Kind: "html",
		Exts: []string{"odt", "ott", "fodt", "ods", "ots", "fods", "odp", "otp", "fodp"},
		Note: "OpenDocument 正文 / 表格 / 幻灯片页",
	},
	{
		Previewer: "epub", Category: "文档办公", Kind: "epub",
		Exts: []string{"epub"},
		Note: "epub.js 阅读器，左右方向键翻页",
	},
	{
		Previewer: "html", Category: "文档办公", Kind: "html",
		Exts: []string{"html", "htm"},
		Note: "本地网页，按 sandbox 方式打开脚本/表单/弹窗",
	},
	{
		Previewer: "office", Category: "文档办公", Kind: "pdf",
		Exts: []string{"doc", "dotx", "rtf", "xlt", "xltx", "ppt", "pptx", "pptm", "pps", "ppsx"},
		Note: "需要本机 Office，首次 1–3 秒，之后走 PDF 缓存；.dot 归 graphviz（文本）/ 这里（二进制 Word 模板）",
	},

	// ------------------------------------------------------------ 文本代码
	{
		Previewer: "text", Category: "文本代码", Kind: "text",
		Exts: []string{
			// 纯文本 / 日志 / 配置
			"txt", "text", "log", "ini", "cfg", "conf", "config", "properties", "hosts", "env", "diff", "patch",
			"rej", "man", "ms", "roff", "tmac", "me", "troff", "resource", "resources", "xshd", "reg", "lock",
			"service", "desktop", "pf",
			// 生信 / 医疗文本
			"hl7", "pdb", "fasta", "fa", "fastq", "fq",
			// 字幕
			"srt", "ass", "ssa", "vtt", "ttml", "sub", "lrc",
			// dotfile 风格
			"gitignore", "gitattributes", "gitmodules", "editorconfig", "npmrc", "yarnrc", "prettierrc",
			"eslintrc", "babelrc", "dockerignore", "htaccess", "gitkeep",
			// 文档源
			"adoc", "asciidoc", "asc", "ad", "rst", "tex", "sty", "cls", "typ", "typst", "bib",
			// 数据 / 查询
			"toml", "ipynb", "ltsv", "psv", "sql", "graphql", "gql", "proto", "thrift",
			// 通讯录 / 日历
			"vcf", "ics", "ical",
			// 编程语言
			"go", "java", "py", "pyw", "js", "jsx", "mjs", "cjs", "ts", "tsx", "uts",
			"vue", "svelte", "c", "h", "cc", "cpp", "cxx", "hpp", "hh", "hxx", "cs",
			"rs", "swift", "kt", "kts", "scala", "sc", "clj", "cljs", "cljc", "edn",
			"ex", "exs", "erl", "hrl", "hs", "lhs", "nim", "zig", "d", "jl", "dart",
			"r", "groovy", "gradle", "sol", "sh", "bash", "zsh", "fish", "bat", "cmd",
			"ps1", "psm1", "psd1", "ps1xml", "php", "lua", "rb", "rake", "pl", "pm",
			"ftl", "aspx", "asp", "jsp", "m", "mm", "bas", "prg", "boo", "ada", "adb",
			"ads", "antlr", "asm", "s", "ahk", "autohotkey", "ceylon", "chuck", "coffee",
			"cool", "delphi", "eiffel", "falcon", "fantom", "fs", "fsx", "fsi", "cocoa",
			"xsh", "hlsl", "glsl", "wgsl", "metal", "v", "vh", "sv", "svh", "vhd",
			"vhdl", "qml", "lean", "agda", "idr", "coq", "sml", "fun", "sig", "racket",
			"rkt", "scm", "ss", "lisp", "lsp", "el", "pas", "pp", "for", "f", "f90",
			"f95", "f03", "f08", "cob", "cbl", "tcl", "tk", "css", "scss", "less",
			"sass", "styl", "cmake", "mk", "make", "ninja", "dockerfile",
		},
		Names: []string{".gitignore", ".gitattributes", ".gitmodules", ".editorconfig", ".env", ".npmrc",
			".yarnrc", ".prettierrc", ".eslintrc", ".babelrc", ".dockerignore", "makefile", "dockerfile",
			"license", "readme", "changelog", "authors", "vagrantfile", "procfile", "cmakelists.txt",
			"cargo.toml", "go.mod", "go.sum", "requirements.txt", "gemfile", "rakefile", "jenkinsfile"},
		Note: "按内容嗅探 + UTF-8/UTF-16/GB18030 解码；前 32KB 有语法高亮；任意未知扩展名的文本也会落这里；.ts 在满足 MPEG-TS 同步字节时由 media 接管",
	},
	{
		Previewer: "markdown", Category: "文本代码", Kind: "markdown",
		Exts: []string{"md", "markdown", "mdx", "mkd", "mdwn", "mdown", "mdc", "qmd", "rmd", "rmarkdown",
			"apib", "mdtxt", "mdtext"},
		Note: "marked 渲染（标题/列表/表格/代码块）+ DOMPurify 清洗",
	},

	// -------------------------------------------------------- 结构化 / 图表
	{
		Previewer: "structured", Category: "结构化图表", Kind: "html",
		Exts: []string{"json", "xml", "xbrl", "yaml", "yml", "cda"},
		Note: "可折叠树 + 原始文本",
	},
	{
		Previewer: "jsonl", Category: "结构化图表", Kind: "html",
		Exts: []string{"jsonl", "ndjson"},
		Note: "每行一张卡片",
	},
	{
		Previewer: "xmind", Category: "结构化图表", Kind: "html",
		Exts: []string{"xmind"},
		Note: "新旧版都能读（content.json / content.xml）",
	},
	{
		Previewer: "diagram", Category: "结构化图表", Kind: "diagram",
		Exts: []string{"mmd", "mermaid"},
		Note: "前端 mermaid 渲染",
	},
	{
		Previewer: "graphviz", Category: "结构化图表", Kind: "graphviz",
		Exts: []string{"dot", "gv"},
		Note: "viz.js(WASM) 渲染；.dot 只在内容是文本时接管，二进制 Word 模板交给 office",
	},
	{
		Previewer: "lottie", Category: "结构化图表", Kind: "lottie",
		Exts: []string{"lottie", "tgs"},
		Note: "lottie-web 播放；.tgs 先 gzip 解压",
	},

	// ------------------------------------------------------------ 压缩归档
	{
		Previewer: "archive", Category: "压缩归档", Kind: "archive",
		Exts: []string{"zip", "7z", "rar", "tar", "gz", "gzip", "bz2", "xz", "zst", "lz4", "lzma",
			"cab", "iso", "lzh", "lha", "cpio", "xar", "wim", "deb",
			"apk", "jar", "war", "ear", "nupkg", "snupkg", "vsix", "whl", "egg", "xpi",
			"cbz", "cbr", "cb7", "cbt",
			"tar.gz", "tgz", "tar.bz2", "tbz2", "tbz", "tar.xz", "txz", "tar.zst", "tzst"},
		Note: "zip/7z/rar/tar 原生；cab/iso/lzh/cpio/xar/lz4/wim 调本机 7-Zip；条目可解压后再预览",
	},

	// ------------------------------------------------------------ 数据 / 邮件
	{
		Previewer: "sqlite", Category: "数据邮件", Kind: "sqlite",
		Exts: []string{"sqlite", "sqlite3", "db", "db3"},
		Note: "表列表 + 前 200 行；表行数有 250ms 总预算，查不完显示「?」",
	},
	{
		Previewer: "dbf", Category: "数据邮件", Kind: "csv",
		Exts: []string{"dbf"},
		Note: "dBASE/FoxPro 表按网格显示",
	},
	{
		Previewer: "csv", Category: "数据邮件", Kind: "csv",
		Exts: []string{"csv", "tsv", "tab"},
		Note: "网格显示，自动识别 UTF-8 / UTF-16 / GB18030",
	},
	{
		Previewer: "eml", Category: "数据邮件", Kind: "html",
		Exts: []string{"eml", "emlx"},
		Note: "正文 + 附件列表，HTML 正文会清洗",
	},
	{
		Previewer: "mbox", Category: "数据邮件", Kind: "html",
		Exts: []string{"mbox"},
		Note: "多封邮件列成可展开列表",
	},
	{
		Previewer: "msg", Category: "数据邮件", Kind: "html",
		Exts: []string{"msg"},
		Note: "Outlook OLE 属性流（主题/正文/发件人/附件）",
	},
	{
		Previewer: "torrent", Category: "数据邮件", Kind: "html",
		Exts: []string{"torrent"},
		Note: "bencode 解析：名称/总大小/tracker/文件清单",
	},

	// ---------------------------------------------------------------- 字体
	{
		Previewer: "font", Category: "字体", Kind: "font",
		Exts: []string{"ttf", "otf", "ttc", "woff", "woff2"},
		Note: "中文 / 拉丁 / 标点样张",
	},

	// ------------------------------------------------------------- 3D 模型
	{
		Previewer: "model", Category: "3D 模型", Kind: "model",
		Exts: []string{"stl", "obj", "gltf", "glb", "ply", "3ds", "dae", "3mf", "amf", "off", "wrl", "vrml"},
		Note: "three.js 可旋转缩放；gltf 的外链纹理/二进制需要同目录文件",
	},

	// ---------------------------------------------------------------- 媒体
	{
		Previewer: "media", Category: "媒体", Kind: "media",
		Exts: []string{"mp4", "m4v", "mov", "mkv", "webm", "avi", "flv", "m2ts", "wmv", "rmvb",
			"mp3", "flac", "wav", "aac", "m4a", "ogg", "opus", "wma"},
		Note: "能否播放取决于 WebView2 编解码器；.ts 仅在满足 MPEG-TS 同步字节时由这里接管",
		// .ts 同时被 text 认领：空文件探测会落到 text，所以这里不参与解析归属
		MagicGated: true,
	},

	// ---------------------------------------------------------------- 其他
	{
		Previewer: "cert", Category: "其他", Kind: "html",
		Exts:       []string{"pem", "crt", "cer", "der", "p12", "pfx", "key"},
		Note:       "证书字段与有效期；p12/pfx 需要密码暂只提示；.key 需内容含 -----BEGIN 才识别（Keynote 不是证书）",
		MagicGated: true,
	},
	{
		Previewer: "bininfo", Category: "其他", Kind: "html",
		Exts: []string{"exe", "dll", "sys", "drv", "ocx", "cpl", "scr", "so", "a", "o"},
		Note: "PE / ELF / Mach-O 信息页（机器、子系统、入口、节表）",
	},
	{
		Previewer: "folder", Category: "其他", Kind: "folder",
		Note: "目录：子项列表，点文件或子目录继续开标签",
	},
	{
		Previewer: "fallback", Category: "其他", Kind: "other",
		Note: "未识别格式：属性 + 4KB 十六进制；图片类会再试系统缩略图",
	},
}

// Formats 返回按分类分组、按真实解析结果填充 Previewer 的格式表。
func Formats(reg *preview.Registry) []FormatGroup {
	byCategory := map[string][]FormatRow{}
	for _, spec := range formatSpecs {
		row := FormatRow{
			Exts:  append([]string(nil), spec.Exts...),
			Names: spec.Names,
			Kind:  spec.Kind,
			Note:  spec.Note,
		}
		switch {
		case spec.MagicGated:
			// 靠内容识别，空文件探测不准：直接信声明
			row.Previewer = spec.Previewer
		case len(row.Exts) > 0:
			req := preview.Request{Name: "sample." + row.Exts[0], Ext: "." + row.Exts[0]}
			if p := reg.Resolve(req); p != nil {
				row.Previewer = p.ID()
			}
		case len(row.Names) > 0:
			req := preview.Request{Name: row.Names[0]}
			if p := reg.Resolve(req); p != nil {
				row.Previewer = p.ID()
			}
		}
		if row.Previewer == "" {
			row.Previewer = spec.Previewer
		}
		byCategory[spec.Category] = append(byCategory[spec.Category], row)
	}

	out := make([]FormatGroup, 0, len(FormatCategories))
	for _, cat := range FormatCategories {
		rows := byCategory[cat]
		if len(rows) == 0 {
			continue
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Previewer < rows[j].Previewer })
		out = append(out, FormatGroup{Category: cat, Rows: rows})
	}
	return out
}

// AllExts 返回声明过的扩展名（去点、去重、排序），供测试与文档统计。
func AllExts() []string {
	seen := map[string]bool{}
	var out []string
	for _, spec := range formatSpecs {
		for _, ext := range spec.Exts {
			e := strings.ToLower(strings.TrimPrefix(ext, "."))
			if e == "" || seen[e] {
				continue
			}
			seen[e] = true
			out = append(out, e)
		}
	}
	sort.Strings(out)
	return out
}
