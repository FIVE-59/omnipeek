package appcore

import "testing"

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
