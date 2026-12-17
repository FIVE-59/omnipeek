package text

import (
	"strings"
	"testing"
)

func TestHighlightCode(t *testing.T) {
	src := "package main\n\nfunc main() {\n\tprintln(\"<hi>\")\n}\n"
	h, ok := highlightCode("x.go", src)
	if !ok {
		t.Fatal("no highlight")
	}
	if !strings.Contains(h, "class=") {
		t.Fatalf("no token classes: %s", h)
	}
	if strings.Contains(h, "<hi>") {
		t.Fatal("html must be escaped")
	}
	if !strings.Contains(h, "package") {
		t.Fatal("text missing")
	}
}
