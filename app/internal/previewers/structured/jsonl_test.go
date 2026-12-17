package structured

import (
	"strings"
	"testing"
)

func TestBuildJSONLHTML(t *testing.T) {
	page := buildJSONLHTML("a.jsonl", []byte("{\"a\":1}\n{\"b\":[true,null]}\n"))
	for _, want := range []string{"a.jsonl", "&#34;a&#34;", "true", "#1", "#2"} {
		if !strings.Contains(page, want) {
			t.Fatalf("jsonl html missing %q", want)
		}
	}
}
