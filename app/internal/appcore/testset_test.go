package appcore

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"OmniPeek/internal/office"
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers"
)

// manifestEntry 对应 testSet/manifest.json 的一项。
type manifestEntry struct {
	Path   string `json:"path"`
	Ext    string `json:"ext"`
	Kind   string `json:"kind"`
	Expect string `json:"expect"`
	Note   string `json:"note"`
}

// TestTestSet 用真实预览器跑一遍全格式测试集。
//
//	$env:OMNIPEEK_TESTSET = "D:\code\OmniPeek\testSet"
//	go test . -run TestTestSet -v -count=1
//
// 只渲染 expect=ok 的条目；skip 只统计；error 是预览器按设计拒绝的格式。
func TestTestSet(t *testing.T) {
	root := os.Getenv("OMNIPEEK_TESTSET")
	if root == "" {
		t.Skip("设置 OMNIPEEK_TESTSET=<testSet 目录> 后才跑全格式测试")
	}
	manifestPath := filepath.Join(root, "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("读取 %s 失败：%v（先运行 go run ./cmd/gentestset）", manifestPath, err)
	}
	var items []manifestEntry
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("解析 manifest.json 失败：%v", err)
	}

	svc := preview.NewService(preview.NewRegistry(previewers.All()...))
	// Office 类格式会拉起 COM 实例：测试结束必须退出，否则每跑一次就残留 WINWORD/EXCEL 进程
	defer office.Shutdown()
	startAll := time.Now()

	total, pass, fail, skip, expectedErr, envSkip := 0, 0, 0, 0, 0, 0
	var failures []string
	var slow []string
	var envNotes []string

	for _, it := range items {
		total++
		switch it.Expect {
		case "ok":
			path := filepath.Join(root, filepath.FromSlash(it.Path))
			start := time.Now()
			res := svc.Render(context.Background(), path)
			elapsed := time.Since(start)

			if elapsed > 100*time.Millisecond {
				slow = append(slow, fmt.Sprintf("%s (%s)", it.Path, elapsed.Round(time.Millisecond)))
			}
			if res.Error != "" {
				fail++
				failures = append(failures, fmt.Sprintf("%s: 预览报错 %q", it.Path, res.Error))
				continue
			}
			if it.Kind != "" && !strings.HasPrefix(string(res.Kind), it.Kind) {
				fail++
				failures = append(failures, fmt.Sprintf("%s: kind=%q，期望前缀 %q", it.Path, res.Kind, it.Kind))
				continue
			}
			if res.Name != filepath.Base(path) {
				fail++
				failures = append(failures, fmt.Sprintf("%s: name=%q，期望 %q", it.Path, res.Name, filepath.Base(path)))
				continue
			}
			// 非报错结果必须真的带内容：空 Text/HTML/URL/Entries 都是「静默失败」
			if !hasPayload(res) {
				fail++
				failures = append(failures, fmt.Sprintf("%s: kind=%q 但没有内容（Text/HTML/URL/DataURL/Entries 全空）", it.Path, res.Kind))
				continue
			}
			if res.Kind == preview.KindFolder && len(res.Entries) == 0 {
				fail++
				failures = append(failures, fmt.Sprintf("%s: 文件夹预览没有条目", it.Path))
				continue
			}
			pass++
		case "env":
			path := filepath.Join(root, filepath.FromSlash(it.Path))
			res := svc.Render(context.Background(), path)
			if res.Error != "" {
				envSkip++
				envNotes = append(envNotes, fmt.Sprintf("%s: %s", it.Path, res.Error))
			} else {
				pass++
			}
		case "skip":
			skip++
		case "error":
			expectedErr++
		default:
			fail++
			failures = append(failures, fmt.Sprintf("%s: 未知 expect=%q", it.Path, it.Expect))
		}
	}

	t.Logf("testSet 目录：%s", root)
	t.Logf("总数 %d，通过 %d，失败 %d，跳过 %d，环境跳过 %d，预期报错 %d，耗时 %s",
		total, pass, fail, skip, envSkip, expectedErr, time.Since(startAll).Round(time.Millisecond))
	for _, n := range envNotes {
		t.Logf("环境跳过：%s", n)
	}

	if len(slow) > 0 {
		sort.SliceStable(slow, func(i, j int) bool { return slow[i] < slow[j] })
		t.Logf("慢于 100ms 的条目（性能回归线索，共 %d 条）：", len(slow))
		for _, s := range slow {
			t.Logf("  - %s", s)
		}
	}

	if fail > 0 {
		shown := failures
		if len(shown) > 20 {
			shown = shown[:20]
			t.Logf("失败前 20 条（共 %d 条）：", len(failures))
		}
		for _, f := range shown {
			t.Errorf("%s", f)
		}
	}

	status := "PASS"
	if fail > 0 {
		status = "FAIL"
	}
	fmt.Printf("[testset] %s total=%d pass=%d fail=%d skip=%d env_skip=%d expected_error=%d slow=%d elapsed=%s\n",
		status, total, pass, fail, skip, envSkip, expectedErr, len(slow), time.Since(startAll).Round(time.Millisecond))
}

// hasPayload 判断预览结果是否真的带了内容（防止「不报错但什么也没有」）。
func hasPayload(res preview.Result) bool {
	if res.Text != "" || res.HTML != "" || res.URL != "" || res.DataURL != "" {
		return true
	}
	if len(res.Entries) > 0 {
		return true
	}
	// 0 字节文件走空态，本身就没有内容，属于预期
	return res.Meta["empty"] == "1"
}
