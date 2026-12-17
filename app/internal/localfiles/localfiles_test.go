package localfiles

import (
	"fmt"
	"testing"
)

// 同一路径必须复用同一 token（图片重开要能命中浏览器缓存）。
func TestRegisterReusesToken(t *testing.T) {
	a := Register(`C:\data\photo.png`)
	b := Register(`C:\data\photo.png`)
	if a == "" || a != b {
		t.Fatalf("同路径 token 不一致：%q vs %q", a, b)
	}
	c := Register(`C:\data\other.png`)
	if c == a {
		t.Fatal("不同路径不该共用 token")
	}
}

// token 表要有上限，长期运行不能无限涨。
func TestRegisterBounded(t *testing.T) {
	for i := 0; i < maxTokens+50; i++ {
		Register(fmt.Sprintf(`C:\bulk\file-%d.bin`, i))
	}
	if n := Len(); n > maxTokens {
		t.Fatalf("token 数量 = %d，超过上限 %d", n, maxTokens)
	}
}
