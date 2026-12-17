package doc

import (
	"strings"
	"testing"
)

func TestODFBodyHTML(t *testing.T) {
	content := []byte(`<?xml version="1.0"?>
<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0">
<office:body><office:text>
<text:h text:outline-level="1">标题一</text:h>
<text:p>正文 <text:span>内联</text:span></text:p>
<text:list><text:list-item><text:p>项目</text:p></text:list-item></text:list>
<table:table table:name="Sheet1"><table:table-row><table:table-cell><text:p>A1</text:p></table:table-cell></table:table-row></table:table>
</office:text></office:body></office:document-content>`)

	body, err := odfBodyHTML(content)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"标题一", "正文", "内联", "<li>", "A1", "<table", "Sheet1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("odf html missing %q\n%s", want, body)
		}
	}
}
