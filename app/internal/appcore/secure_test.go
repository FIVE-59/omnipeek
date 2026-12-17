package appcore

import "testing"

// DPAPI 往返：加密后的密文必须能原样解回来。
// 之前 CryptUnprotectData 少传了 dwFlags，参数整体错位，解密永远失败——
// 表现就是「设置里密码显示已保存，重启后预览加密文档又要密码」。
func TestProtectStringRoundTrip(t *testing.T) {
	const want = "P@ssw0rd-中文-123456"
	enc, err := protectString(want)
	if err != nil {
		t.Fatalf("protect: %v", err)
	}
	if len(enc) == 0 {
		t.Fatal("密文为空")
	}
	got, err := unprotectString(enc)
	if err != nil {
		t.Fatalf("unprotect: %v", err)
	}
	if got != want {
		t.Fatalf("往返结果 = %q，期望 %q", got, want)
	}
}

// 空字符串走空路径，不需要碰 DPAPI。
func TestProtectStringEmpty(t *testing.T) {
	enc, err := protectString("")
	if err != nil || len(enc) != 0 {
		t.Fatalf("protect(\"\") = %q, %v", enc, err)
	}
	s, err := unprotectString(nil)
	if err != nil || s != "" {
		t.Fatalf("unprotect(nil) = %q, %v", s, err)
	}
}
