package appcore

import (
	"os/exec"

	"OmniPeek/internal/logx"
)

// repoBase 是公开仓库地址（开源后托盘里的「支持格式」「项目主页」都用它）。
const repoBase = "https://gitee.com/FIVE59/omnipeek"

// formatsDocURL 指向代码生成的格式总表（仓库根目录 FORMATS.md）。
func formatsDocURL() string {
	return repoBase + "/blob/master/FORMATS.md"
}

// openURL 用系统默认浏览器打开链接（只由用户点菜单/按钮触发）。
func openURL(u string) {
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start(); err != nil {
		logx.Warnf("app", "open url failed url=%s err=%v", u, err)
		return
	}
	logx.Infof("app", "open url=%s", u)
}
