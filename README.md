# OmniPeek

Windows 文件空格键快速预览工具。

> v0.6.25 · Go + Wails v3 + WebView2 · Apache-2.0 · 目前仅支持 Windows

## 特性

- **快速响应**：预览窗口常驻预热，按空格键立即显示；多数格式后端渲染 <10ms，缓存命中 30–60ms
- **格式广泛**：支持图片、Office 文档、PDF、压缩包、邮件、源码、结构化数据、3D 模型、字体、医学影像等 **451 个扩展名**
- **智能触发**：只在资源管理器前台、且不在编辑框 / 输入法组合中时响应；不抢键盘焦点
- **多标签页**：一个窗口支持多标签页，全屏时保留标题栏与工具栏
- **可缩放**：Ctrl+滚轮缩放图片 / 调整文本字号，图片支持拖拽
- **离线可用**：不联网、无遥测；需要 Office / 7-Zip 的功能只调用本机已安装的程序
- **可诊断**：文件日志 + 关键节点耗时，默认对路径脱敏

> 完整格式清单见 [`FORMATS.md`](FORMATS.md)（由代码生成，不会过期）。

## 快速开始

### 构建并运行

需要 Windows 10/11、Go 1.27+、Node.js 20+、[Wails CLI v3](https://v3.wails.io/) 和 Git for Windows。

```powershell
$env:PATH = "$env:USERPROFILE\go\bin;C:\Program Files\Git\usr\bin;$env:PATH"
cd app
wails3 build
```

产物：`app/bin/omnipeek.exe`。启动后没有主窗口，只有托盘图标（可能在 ^ 溢出区）。

打成可分发的压缩包：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\package.ps1
```

### 首次运行

默认不写开机自启；需要的话在托盘「设置…」里打开。

## 使用说明

| 按键 | 行为 |
|---|---|
| 空格 | 打开 / 关闭预览 |
| Esc | 关闭当前标签（全屏时先退全屏） |
| Ctrl+Tab / Ctrl+W | 切换标签 / 关闭标签 |
| F11 | 全屏 |
| Ctrl+滚轮 | 缩放图片 / Word 文档、调整文本字号 |
| Ctrl+F | 在文本/代码里查找（Enter 下一个，Shift+Enter 上一个） |
| ↑ / ↓ / Enter | 文件夹列表选择与打开 |
| Ctrl+Alt+Shift+Q | 退出 |

托盘菜单：设置、支持格式、退出。

## 已知限制

- doc / rtf / ppt / pptx 依赖本机 Office 转 PDF，首次打开需要 1–3 秒
- HEIC/HEIF、RAW 需要系统装对应解码扩展；mkv/avi 等能否播放取决于 WebView2 编解码器
- docx 里的 Chart / SmartArt 可能显示不全，复杂排版以 Word 为准
- 加密压缩包、CHM、iWork、DWG/STEP/IFC 等不打算支持

## 技术架构

- **后端**：Go 1.27 + Wails v3 + WebView2
- **前端**：原生 HTML/CSS/JS（Vite）
- **预览器**：每个格式一个预览器（`preview.Previewer` + Registry 模式）

## 项目结构

```
app/
├── cmd/gentestset/          # 测试集生成工具
├── frontend/                # 前端资源（HTML/CSS/JS）
│   ├── src/                 # 源代码
│   │   ├── main.js          # 主入口
│   │   ├── settings.js      # 设置页面
│   │   ├── style.css        # 主题样式
│   │   └── views.css        # 视图样式
│   └── bindings/            # Wails 绑定
├── internal/
│   ├── appcore/             # 核心应用逻辑
│   │   ├── daemon.go        # 后台服务
│   │   ├── settings.go      # 设置管理
│   │   └── win32.go         # Windows API 调用
│   ├── preview/             # 预览核心
│   │   ├── registry.go      # 预览器注册表
│   │   ├── service.go       # 预览服务
│   │   └── types.go         # 类型定义
│   ├── previewers/          # 各格式预览器
│   │   ├── image/           # 图片预览
│   │   ├── text/            # 文本预览
│   │   ├── doc/             # 文档预览（Office/PDF）
│   │   ├── archive/         # 压缩包预览
│   │   ├── media/           # 音视频预览
│   │   ├── font/            # 字体预览
│   │   ├── model/           # 3D 模型预览
│   │   └── ...
│   ├── office/              # Office 文档转换
│   ├── ofdconv/             # OFD 转换
│   └── archives/            # 压缩包处理
├── build/                   # 构建配置
└── main.go                  # 程序入口
```

## 参与开发

见 [`CONTRIBUTING.md`](CONTRIBUTING.md)。支持格式见 [`FORMATS.md`](FORMATS.md)，版本变化见 [`CHANGELOG.md`](CHANGELOG.md)。

## 许可

[Apache License 2.0](LICENSE)。第三方组件与许可见 [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md) 与 [`licenses/`](licenses/)。

WebView2 / Microsoft Office / 7-Zip 属于用户本机的系统或第三方软件，不随本项目分发。