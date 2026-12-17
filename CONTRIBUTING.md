# 参与开发

欢迎提 Issue 和 PR。改动前请先跑通构建与测试；新增格式请附带能复现的样本说明（二进制样本不要直接提交进仓库）。

## 环境

| 需要 | 版本 | 说明 |
|---|---|---|
| Windows | 10 22H2 / 11 | WebView2 运行时已预装 |
| Go | 1.27+ | |
| Node.js | 20+ | 前端构建（Vite） |
| Wails CLI | v3 | `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` |
| Git for Windows | 任意 | Taskfile 依赖 `uname` / `tail`，需要 `Git\usr\bin` 在 PATH 里 |

## 构建与测试

```powershell
cd app
wails3 build                                  # 生成绑定 + 构建前端 + 编译 exe
go test ./...                                 # 全部测试
go test ./internal/previewers -run TestRenderLatency -v   # 后端渲染耗时基线
```

一条命令跑完所有检查（gofmt / vet / build / test / 前端构建）：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\check.ps1
powershell -ExecutionPolicy Bypass -File scripts\check.ps1 -WithTestSet   # 额外跑全格式测试集
```

### 全格式测试集

`app/cmd/gentestset` 会按 `internal/previewers/formats.go` 的声明生成 451 个扩展名的样本到 `..\testSet`（本地目录，不入库）：

```powershell
go run ./cmd/gentestset
$env:OMNIPEEK_TESTSET = "..\testSet"
go test . -run TestTestSet -v
```

- 能凭空生成的都是真文件（图片/OOXML/PDF/EPUB/ODF/归档/SQLite/EML/证书/3D/WAV…），造不出来的标 `skip` 并写明原因；
- 少数归档用系统工具生成：cab（makecab）、iso/cpio（系统 bsdtar）；
- `expect=env` 表示取决于系统组件（如 HEIF 解码扩展），渲染不了只记「环境跳过」，不算失败。

打包：`powershell -ExecutionPolicy Bypass -File scripts\package.ps1`（版本号需与 `build/windows/info.json`、`settings.go`、`frontend/package.json` 一致）。

## 加一个格式

1. 在 `app/internal/previewers/` 对应模块的子包（如 `doc/`、`image/`、`table/`）里新增文件，实现 `preview.Previewer`：`ID` / `Priority` / `CanHandle` / `Render`。
2. 在 `app/internal/previewers/all.go` 的 `All()` 里登记。
3. 在 `app/internal/previewers/formats.go` 的声明表里加一行（分类、扩展名、备注），然后重新生成格式清单：
   ```powershell
   $env:OMNIPEEK_FORMATS_MD=".."; go test ./internal/previewers -run TestExportFormats
   ```
   `formats_test.go` 会校验「声明的扩展名真的能被某个预览器接住」。
4. 需要独立渲染页时：加 `frontend/xxx.html` + `src/xxx.js`，并在 `vite.config.ts` 的 input 与 `src/main.js` 的 embed 分支各加一行。

## 约定

- 注释、界面文案、文档用中文；标识符用英文。
- 预览器不要阻塞：转码 / 解压 / COM 要么走缓存，要么给出确定性提示。
- 新增依赖必须允许免费商用（MIT/BSD/Apache 等）；依赖变化后跑 `scripts/gen-licenses.ps1` 更新许可清单。
- 提交前至少跑 `go build ./...`、`go test ./...`、`npm run build`。

## 许可

本项目以 Apache-2.0 发布，提交的代码默认按同一许可授权。
