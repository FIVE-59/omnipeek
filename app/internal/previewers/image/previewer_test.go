package image

import (
	"testing"

	"OmniPeek/internal/preview"
)

func TestImagePreviewer(t *testing.T) {
	p := NewImagePreviewer()
	req := preview.Request{Ext: ".png"}
	if !p.CanHandle(req) {
		t.Fatal("png should be handled")
	}
}
