package support

// textExts 用切片建 map：方便一次性列全，也不会因为重复键编译不过。
var textExts = []string{
	// 纯文本 / 日志 / 配置
	"txt", "text", "log", "ini", "cfg", "conf", "config", "properties", "hosts",
	"env", "diff", "patch", "rej", "man", "ms", "roff", "tmac", "me", "troff",
	"resource", "resources", "xshd", "reg", "lock", "service", "desktop", "pf",
	"hl7", "pdb", "fasta", "fa", "fastq", "fq", "srt", "ass", "ssa", "vtt", "ttml",
	"gitignore", "gitattributes", "gitmodules", "editorconfig", "npmrc", "yarnrc",
	"prettierrc", "eslintrc", "babelrc", "dockerignore", "htaccess", "gitkeep",
	// 标记 / 文档源
	"md", "markdown", "mdx", "mmd", "mkd", "mdwn", "mdown", "mdc", "qmd", "rmd",
	"rmarkdown", "apib", "mdtxt", "mdtext", "adoc", "asciidoc", "asc", "ad",
	"rst", "tex", "sty", "cls", "typ", "typst", "bib",
	// 数据 / 标记
	"json", "jsonl", "ndjson", "xml", "xbrl", "yaml", "yml", "toml", "ipynb",
	"ltsv", "psv", "sql", "graphql", "gql", "proto", "thrift",
	// 字幕 / 通讯录 / 日历
	"srt", "ass", "ssa", "vtt", "ttml", "sub", "lrc", "vcf", "ics", "ical",
	// 脚本 / 编程语言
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
	"sass", "styl", "cmake", "mk", "make", "ninja", "toml", "dockerfile",
}

// TextExt 是 text 预览器认领的扩展名集合（含点）。目录/压缩包分类也用它。
var TextExt = func() map[string]bool {
	m := make(map[string]bool, len(textExts))
	for _, e := range textExts {
		m["."+e] = true
	}
	return m
}()
