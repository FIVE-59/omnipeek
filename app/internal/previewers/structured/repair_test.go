package structured

import (
	"errors"
	"strings"
	"testing"
)

// Windows 路径常见的「没转义反斜杠」JSON：严格解析会失败，但我们应能容错出树。
func TestJSONUnescapedBackslashes(t *testing.T) {
	raw := []byte(`{"Path": "D:\code\temp", "Protected": false}`)
	if _, err := jsonTree(raw); err == nil {
		t.Fatal("严格解析本该失败")
	}

	fixed, changed := repairJSONEscapes(raw)
	if !changed {
		t.Fatal("应该检测到需要修补")
	}
	root, err := jsonTree(fixed)
	if err != nil {
		t.Fatalf("修补后仍解析失败: %v\n%s", err, fixed)
	}
	page := buildStructuredHTML("a.json", "json", root, nil, "已自动修正", raw)
	if !strings.Contains(page, "已自动修正") {
		t.Fatal("缺少修正提示")
	}
	if strings.Contains(page, "解析失败") {
		t.Fatal("不该再出现红色「解析失败」")
	}
}

// 完全解析不了时：给中性提示 + 原文，不甩英文异常。
func TestJSONBrokenShowsFriendlyNote(t *testing.T) {
	page := buildStructuredHTML("b.json", "json", nil, errors.New("unexpected end of JSON input"), "", []byte("{"))
	if strings.Contains(page, "解析失败") {
		t.Fatal("不该出现「解析失败」红色条")
	}
	if !strings.Contains(page, "不是严格合法") {
		t.Fatal("缺少中性提示")
	}
	if !strings.Contains(page, "unexpected end of JSON input") {
		t.Fatal("技术原因应保留在 title 里，便于排查")
	}
}
