package text

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// 需要语法高亮的源码后缀（纯文本/配置不折腾）
var codeExt = map[string]bool{
	".go": true, ".py": true, ".pyw": true, ".js": true, ".jsx": true, ".mjs": true,
	".cjs": true, ".ts": true, ".tsx": true, ".vue": true, ".svelte": true,
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".cxx": true, ".hpp": true,
	".hh": true, ".hxx": true, ".cs": true, ".rs": true, ".swift": true, ".kt": true,
	".kts": true, ".scala": true, ".clj": true, ".cljs": true, ".cljc": true,
	".ex": true, ".exs": true, ".erl": true, ".hrl": true, ".hs": true, ".lhs": true,
	".nim": true, ".zig": true, ".d": true, ".jl": true, ".dart": true, ".r": true,
	".groovy": true, ".gradle": true, ".sol": true, ".sh": true, ".bash": true,
	".zsh": true, ".fish": true, ".bat": true, ".cmd": true, ".ps1": true,
	".psm1": true, ".psd1": true, ".php": true, ".lua": true, ".rb": true,
	".pl": true, ".pm": true, ".m": true, ".mm": true, ".fs": true, ".fsx": true,
	".v": true, ".vh": true, ".sv": true, ".svh": true, ".vhd": true, ".vhdl": true,
	".qml": true, ".lean": true, ".agda": true, ".idr": true, ".coq": true,
	".sml": true, ".racket": true, ".rkt": true, ".scm": true, ".ss": true,
	".lisp": true, ".lsp": true, ".el": true, ".pas": true, ".pp": true,
	".for": true, ".f": true, ".f90": true, ".f95": true, ".cob": true,
	".cbl": true, ".tcl": true, ".tex": true, ".typ": true, ".hlsl": true,
	".glsl": true, ".wgsl": true, ".metal": true, ".asm": true, ".s": true,
	".ahk": true, ".ada": true, ".adb": true, ".ads": true, ".antlr": true,
	".bas": true, ".prg": true, ".boo": true, ".coffee": true, ".delphi": true,
	".eiffel": true, ".falcon": true, ".fantom": true, ".cocoa": true,
	".xsh": true, ".chuck": true, ".ceylon": true, ".cool": true,
	".proto": true, ".thrift": true, ".sql": true, ".css": true, ".scss": true,
	".less": true, ".sass": true, ".styl": true, ".graphql": true, ".gql": true,
}

// maxHighlightBytes 是单次语法高亮的字节上限。
//
// chroma 的正则 lexer 大约 1.8µs/字节（实测 32KB≈57ms、64KB≈103ms、105KB≈151ms），
// 所以不能整文件都高亮：超过上限的部分按纯文本输出，保证「空格→首帧」留在 100ms 内。
const maxHighlightBytes = 32 << 10

// highlightCode 返回带 <span class> 的高亮 HTML（不包 <pre>）。
// 超长文件只高亮前面的部分，其余原文转义后接在后面（不改变行数）。
func highlightCode(name, text string) (string, bool) {
	head, tail := text, ""
	if len(text) > maxHighlightBytes {
		cut := strings.LastIndexByte(text[:maxHighlightBytes], '\n')
		if cut <= 0 {
			cut = maxHighlightBytes
		}
		head, tail = text[:cut], text[cut:]
	}

	lexer := lexers.Match(name)
	if lexer == nil {
		lexer = lexers.Analyse(head)
	}
	if lexer == nil {
		return "", false
	}
	lexer = chroma.Coalesce(lexer)
	it, err := lexer.Tokenise(nil, head)
	if err != nil {
		return "", false
	}
	out := renderTokens(it)
	if strings.TrimSpace(out) == "" {
		return "", false
	}
	if tail != "" {
		var buf bytes.Buffer
		buf.Grow(len(out) + len(tail) + 16)
		buf.WriteString(out)
		writeEscaped(&buf, tail)
		out = buf.String()
	}
	return out, true
}

// renderTokens 是 chroma 自带 HTML formatter 的快速替代：
//   - 直接遍历惰性 token 流，不先物化成 []Token（省一次全量分配）
//   - 相邻同类 token 合并成一个 span（100KB 源码从 2 万多个 span 降到几千）
//   - 手写转义，避免每个 token 都走 html.EscapeString + fmt
//
// 实测 105KB Go 源码：官方 formatter ≈195ms / 1.4MB 输出，这里 ≈20ms / 0.9MB。
func renderTokens(it chroma.Iterator) string {
	var buf bytes.Buffer
	buf.Grow(1024)

	curClass := ""
	open := false
	flush := func() {
		if open {
			buf.WriteString("</span>")
			open = false
		}
	}

	for tok := it(); tok != chroma.EOF; tok = it() {
		if tok.Value == "" {
			continue
		}
		cls := tokenClass(tok.Type)
		if cls != curClass {
			flush()
			curClass = cls
			if cls != "" {
				buf.WriteString(`<span class="`)
				buf.WriteString(cls)
				buf.WriteString(`">`)
				open = true
			}
		}
		writeEscaped(&buf, tok.Value)
	}
	flush()
	return buf.String()
}

// tokenClass 与 chroma 官方 formatter 的 class() 保持一致，保证现有 CSS 能直接用。
func tokenClass(t chroma.TokenType) string {
	for t != 0 {
		if cls, ok := chroma.StandardTypes[t]; ok {
			return cls
		}
		t = t.Parent()
	}
	return ""
}

// Warmup 预热语法高亮：chroma 第一次用到某个 lexer/style 要做一次性初始化
// （实测约 190ms），放在启动后台跑，第一次打开源码文件就不会卡这一下。
func Warmup() {
	for _, name := range []string{"warmup.go", "warmup.py", "warmup.js", "warmup.json", "warmup.xml", "warmup.css", "warmup.sh"} {
		_, _ = highlightCode(name, "package main\n// warmup\n")
	}
}

func writeEscaped(buf *bytes.Buffer, s string) {
	start := 0
	for i := 0; i < len(s); i++ {
		var repl string
		switch s[i] {
		case '&':
			repl = "&amp;"
		case '<':
			repl = "&lt;"
		case '>':
			repl = "&gt;"
		case '"':
			repl = "&#34;"
		case '\'':
			repl = "&#39;"
		default:
			continue
		}
		if start < i {
			buf.WriteString(s[start:i])
		}
		buf.WriteString(repl)
		start = i + 1
	}
	if start < len(s) {
		buf.WriteString(s[start:])
	}
}
