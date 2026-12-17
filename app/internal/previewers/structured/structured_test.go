package structured

import (
	"strings"
	"testing"
)

func TestStructuredJSON(t *testing.T) {
	raw := []byte(`{"a":1,"b":[true,null,"x"]}`)
	root, err := jsonTree(raw)
	if err != nil {
		t.Fatal(err)
	}
	page := buildStructuredHTML("t.json", "json", root, nil, "", raw)
	for _, want := range []string{"a", "b", "x", "true"} {
		if !strings.Contains(page, want) {
			t.Fatalf("json html missing %q", want)
		}
	}
}

func TestStructuredXML(t *testing.T) {
	raw := []byte(`<root><item id="1">hello</item></root>`)
	root, err := xmlTree(raw)
	if err != nil {
		t.Fatal(err)
	}
	page := buildStructuredHTML("t.xml", "xml", root, nil, "", raw)
	for _, want := range []string{"root", "item", "id", "hello"} {
		if !strings.Contains(page, want) {
			t.Fatalf("xml html missing %q", want)
		}
	}
}

func TestStructuredYAML(t *testing.T) {
	raw := []byte("a: 1\nb:\n  - x\n")
	root, err := yamlTree(raw)
	if err != nil {
		t.Fatal(err)
	}
	page := buildStructuredHTML("t.yaml", "yaml", root, nil, "", raw)
	for _, want := range []string{"a", "b", "x"} {
		if !strings.Contains(page, want) {
			t.Fatalf("yaml html missing %q", want)
		}
	}
}
