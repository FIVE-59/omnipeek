package text

import (
	"bytes"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

func bigGoSource(n int) string {
	var b bytes.Buffer
	b.WriteString("package demo\n\n")
	for i := 0; i < n; i++ {
		b.WriteString("func f")
		b.WriteString(itoa(i))
		b.WriteString(`(a int) int { return a*`)
		b.WriteString(itoa(i))
		b.WriteString(" + len(\"text\") }\n")
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d [12]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	return string(d[i:])
}

// TestHighlightSplit 对比官方 formatter 与新实现的分词/格式化耗时。
func TestHighlightSplit(t *testing.T) {
	src := bigGoSource(2000)
	for _, size := range []int{8 << 10, 32 << 10, 64 << 10, 128 << 10} {
		text := src
		if len(text) > size {
			text = text[:size]
		}
		l := chroma.Coalesce(lexers.Match("demo.go"))
		it, err := l.Tokenise(nil, text)
		if err != nil {
			t.Fatal(err)
		}
		f := chromahtml.New(chromahtml.WithClasses(true), chromahtml.PreventSurroundingPre(true))
		var buf bytes.Buffer
		start := time.Now()
		if err := f.Format(&buf, styles.Get("github"), it); err != nil {
			t.Fatal(err)
		}
		old := time.Since(start)

		it2, err := chroma.Coalesce(lexers.Match("demo.go")).Tokenise(nil, text)
		if err != nil {
			t.Fatal(err)
		}
		start = time.Now()
		out := renderTokens(it2)
		now := time.Since(start)

		t.Logf("size=%-6d official=%-9s fast=%-9s outOfficial=%dKB outFast=%dKB",
			len(text), old.Round(time.Microsecond), now.Round(time.Microsecond), buf.Len()/1024, len(out)/1024)
	}
}

func BenchmarkHighlightFast(b *testing.B) {
	src := bigGoSource(2000)[:64<<10]
	for i := 0; i < b.N; i++ {
		if _, ok := highlightCode("demo.go", src); !ok {
			b.Fatal("no highlight")
		}
	}
}
