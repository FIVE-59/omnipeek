package appcore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.6.21", "0.6.20", 1},
		{"0.6.20", "0.6.21", -1},
		{"0.6.21", "0.6.21", 0},
		{"0.7.0", "0.6.21", 1},
		{"1.0", "0.9.9", 1},
		{"v0.6.21", "0.6.21", 0}, // 容忍 v 前缀
		{"0.6.21", "0.6.21.0", 0},
	}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestPartVersion(t *testing.T) {
	if partVersion([]string{"0", "6", "x"}, 2) != 0 {
		t.Error("非数字段应按 0 处理")
	}
	if partVersion([]string{"0"}, 2) != 0 {
		t.Error("缺段应按 0 处理")
	}
}

func TestManifestDownloadURLs(t *testing.T) {
	cases := []struct {
		name string
		url  string
		urls []string
		want []string
	}{
		{"仅 url（旧格式）", "https://gitee.example/x.exe", nil, []string{"https://gitee.example/x.exe"}},
		{"urls 优先并按序去重", "https://gitee.example/x.exe", []string{"https://github.example/x.exe", "https://gitee.example/x.exe", "https://github.example/x.exe"}, []string{"https://github.example/x.exe", "https://gitee.example/x.exe"}},
		{"urls 缺失 url 兜底", "https://gitee.example/x.exe", []string{"https://github.example/x.exe"}, []string{"https://github.example/x.exe", "https://gitee.example/x.exe"}},
		{"忽略空白", "", []string{" ", "https://github.example/x.exe"}, []string{"https://github.example/x.exe"}},
	}
	for _, c := range cases {
		m := &updateManifest{URL: c.url, URLs: c.urls}
		if got := m.downloadURLs(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: downloadURLs() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFetchUpdateManifestFallback(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 带 BOM + urls 双源，模拟 Gitee 镜像内容
		_, _ = io.WriteString(w, "\ufeff"+`{"version":"1.2.3","notes":"n","url":"https://gitee.example/x.exe","urls":["https://gitee.example/x.exe","https://github.example/x.exe"],"sha256":"deadbeef"}`)
	}))
	defer good.Close()

	old := updateManifestURLs
	defer func() { updateManifestURLs = old }()

	updateManifestURLs = []string{bad.URL, good.URL}
	m, err := fetchUpdateManifest()
	if err != nil {
		t.Fatalf("首个源失败后应回退到备用源: %v", err)
	}
	if m.Version != "1.2.3" {
		t.Fatalf("version = %q, want 1.2.3", m.Version)
	}
	want := []string{"https://gitee.example/x.exe", "https://github.example/x.exe"}
	if got := m.downloadURLs(); !reflect.DeepEqual(got, want) {
		t.Errorf("downloadURLs() = %v, want %v", got, want)
	}

	updateManifestURLs = []string{bad.URL}
	if _, err := fetchUpdateManifest(); err == nil {
		t.Error("所有清单源都失败时应返回错误")
	}
}

func TestDownloadUpdateFallback(t *testing.T) {
	body := bytes.Repeat([]byte("installer-bytes-"), 4096)
	sum := sha256.Sum256(body)
	goodHash := hex.EncodeToString(sum[:])

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer down.Close()
	corrupt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 200 但内容不对：SHA256 校验失败也应触发换源
		_, _ = w.Write([]byte("corrupted"))
	}))
	defer corrupt.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer good.Close()

	m := &updateManifest{
		Version: fmt.Sprintf("0.0.0-test-%d", os.Getpid()),
		URL:     down.URL + "/setup.exe",
		URLs:    []string{down.URL + "/setup.exe", corrupt.URL + "/setup.exe", good.URL + "/setup.exe"},
		SHA256:  goodHash,
	}
	s := &SettingsService{}
	path, err := s.downloadUpdate(m)
	if err != nil {
		t.Fatalf("前两个源失败后应回退到可用源: %v", err)
	}
	defer os.Remove(path)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取下载结果失败: %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("下载内容与源不一致")
	}
	if _, err := os.Stat(path + ".part"); !os.IsNotExist(err) {
		t.Errorf("成功下载后不应残留 .part 临时文件: %v", err)
	}

	// 全部源失败：返回错误，且不留下正式文件或 .part 临时文件
	failM := &updateManifest{
		Version: fmt.Sprintf("0.0.0-test-fail-%d", os.Getpid()),
		URL:     down.URL + "/setup.exe",
		URLs:    []string{down.URL + "/setup.exe", corrupt.URL + "/setup.exe"},
		SHA256:  goodHash,
	}
	if _, err := s.downloadUpdate(failM); err == nil {
		t.Fatal("所有下载源失败时应返回错误")
	}
	failPath, err := downloadedSetupPath(failM)
	if err != nil {
		t.Fatalf("downloadedSetupPath 失败: %v", err)
	}
	for _, p := range []string{failPath, failPath + ".part"} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			_ = os.Remove(p)
			t.Errorf("全部失败后不应残留文件 %s: %v", p, err)
		}
	}
}
