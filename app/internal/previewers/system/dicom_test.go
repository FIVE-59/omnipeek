package system

import (
	"strings"
	"testing"
)

func TestDICOMPage(t *testing.T) {
	page, err := buildDICOMPage("testdata/sample.dcm")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page, "Test^Patient") {
		t.Fatalf("missing patient name")
	}
	if !strings.Contains(page, "CT") {
		t.Fatalf("missing modality")
	}
	if !strings.Contains(page, "<img") {
		t.Fatalf("missing image")
	}
	if !strings.Contains(page, "64 × 64") {
		t.Fatalf("missing size")
	}
}
