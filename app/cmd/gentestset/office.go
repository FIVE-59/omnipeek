package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// 老式 Office（.doc/.xls）是 OLE 二进制，只能借本机 Office 生成。
// 脚本自己会检查「本机 Word/Excel 是否正在使用」，忙就直接跳过，绝不碰用户文档。
// PowerPoint 不参与：它的 COM 不能隐藏，容易留窗口或卡住。

var officeOnce sync.Map // dir -> *sync.Once

func officeSample(path, ext string) (string, string, error) {
	dir := filepath.Dir(path)
	onceAny, _ := officeOnce.LoadOrStore(dir, &sync.Once{})
	once := onceAny.(*sync.Once)

	var runErr error
	once.Do(func() {
		script := findOfficeScript()
		if script == "" {
			runErr = fmt.Errorf("找不到 scripts/make-office-samples.ps1")
			return
		}
		out, err := exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-File", script, "-OutDir", dir).CombinedOutput()
		if err != nil {
			runErr = fmt.Errorf("Office 样本生成失败: %v %s", err, string(out))
		}
	})
	if runErr != nil {
		return "", "", runErr
	}
	if !fileExists(path) {
		// 脚本因「本机 Office 正在使用」跳过、或该版本 Office 不可用
		return "", "", fmt.Errorf("本机 Word/Excel 正在使用或不可用，未生成 %s（不影响其它格式测试）", filepath.Base(path))
	}
	return "ok", "本机 Office 生成的真实样本（非幂等）", nil
}

// findOfficeScript 从当前目录向上找 scripts/make-office-samples.ps1。
func findOfficeScript() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for i := 0; i < 6; i++ {
		p := filepath.Join(dir, "scripts", "make-office-samples.ps1")
		if fileExists(p) {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}
