package anim

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func TestLottieTGS(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write([]byte(`{"v":"5.7.4","layers":[]}`))
	_ = zw.Close()

	out, err := extractLottieJSON("a.tgs", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"layers"`) {
		t.Fatalf("tgs json=%s", out)
	}
}

func TestLottieDotLottie(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("animations/main.json")
	_, _ = w.Write([]byte(`{"v":"5.7.4","layers":[1]}`))
	_ = zw.Close()

	out, err := extractLottieJSON("a.lottie", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"layers"`) {
		t.Fatalf("dotlottie json=%s", out)
	}
}
