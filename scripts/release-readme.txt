OmniPeek {{VERSION}}

怎么用
1. 双击「启动（不写自启）.bat」（推荐）。
   或者直接双击 OmniPeek.exe —— 首次运行不会写开机自启，可在托盘「设置」里打开。
2. 启动后没有主窗口，只有托盘图标（可能在 ^ 溢出区）。
3. 在资源管理器里把鼠标放到文件上 / 选中文件，按 空格 打开预览。
4. 再按 空格 关闭；Esc 关当前标签；Ctrl+Tab 切标签；F11 全屏；Ctrl+Alt+Shift+Q 退出。
5. 右键托盘图标：设置… / 退出 OmniPeek。
6. 点预览窗以外的任何地方，预览会自动收起。

当前支持
- 图片：jpg/jpeg/png/gif/webp/bmp/ico/svg/svgz/avif/tif/tiff
- RAW/PSD/AI：抽内嵌 JPEG/PNG 预览；heic/heif/wmf/emf/jxr/jp2 走系统缩略图
- 文本/源码/配置：按内容嗅探，UTF-8/UTF-16/GB18030 自动解码；覆盖常见语言、配置、字幕、vCard/ICS、.reg
- 源码语法高亮（Chroma，前 32KB；保证首帧 <100ms），深色模式独立配色
- Markdown：md/markdown/mdx… 内置渲染（标题/列表/表格/代码块），DOMPurify 清洗
- 结构化数据：JSON/XML/YAML 可折叠树 + 原始文本；JSONL/NDJSON 卡片
- DICOM：首帧 + 患者/检查/设备元信息（压缩像素暂只显示元信息）
- ODF：odt/ods/odp；XMind（新旧版）；Mermaid（mmd/mermaid）；Graphviz（.dot/.gv）；MBOX 邮件列表
- 动画：.lottie/.tgs（lottie-web）；种子：.torrent 文件清单；Outlook .msg
- 文件夹：列出子项，点文件/子文件夹开新标签
- 空文件：独立“空文件”状态（文件本身 0 字节）
- PDF：WebView2 内置查看器（可翻页/缩放/搜索）
- docx/docm：内置 docx-preview 直接排版，不需要装 Word
  · 实测窗口 29ms 出第一帧、约 96ms 渲染完正文；每次打开都是这个速度，不用等转 PDF
- xls/xlsx/xlsm/xlsb：内置 SheetJS 读成网格，可切工作表，不装 Excel 也能看
- CSV/TSV：网格显示，自动识别 UTF-8 / UTF-16 / GB18030（GBK）
- 带密码的 docx/xlsx：在托盘「设置」里填一次 Office 密码（DPAPI 加密保存）
  · 内置 ECMA-376 解密，纯 Go，约 70–120ms；解出来直接排版/表格显示，不需要 Word
  · 只有老式 Standard Encryption 才会退回本机 Word/Excel
- Office（其余）：doc/rtf、ppt/pptx
  · 调用本机 Office 导出 PDF 再显示，需要装对应的 Word / PowerPoint
  · 第一次打开要几秒（冷启动），之后走缓存，基本秒开
- OFD：内置纯 Go 转换（不需要装 OFD 阅读器），转 PDF 后显示
- 压缩包：zip/7z/rar/tar/gz/bz2/xz/zst 直接读；apk/jar/war/ear/nupkg/vsix/whl/egg/cbz/cbr/cb7/cbt 别名；deb（ar）、lzma；cab/iso/lzh/lha/cpio/xar/lz4 调本机 7-Zip
  · 列出条目，点条目解压到缓存再开新标签；压缩包里的压缩包也能继续点开
- SQLite：.db/.sqlite/.sqlite3，表列表 + 前 200 行，可切表；NULL 斜体、BLOB 显示大小
- DBF：dBASE/FoxPro 表按网格显示
- 邮件：eml/emlx（正文 + 附件列表）
- 证书/密钥：pem/crt/cer/der（p12 需密码暂不支持）
- 可执行文件：exe/dll/sys/so/a/o 的信息页（PE/ELF/Mach-O）
- EPUB：epub.js 阅读器，左右方向键翻页
- 字体：ttf/otf/ttc/woff/woff2，中英标点样张
- 3D：stl/obj/gltf/glb/ply/3ds/dae/3mf/amf/off/wrl，鼠标旋转/缩放
- 未知格式：文件大小 + 类型 + 前 4KB 十六进制，不再是空白页
- 视频/音频：mp4/mov/webm/mp3/flac/wav 等（取决于 WebView2 的编解码器）
- HTML：本地网页预览

已知限制
- .doc/.rtf/ppt/pptx 仍走 Office COM，首次要几秒（docx/xlsx/csv 已改为内置渲染）
- docx 里嵌入的图表/SmartArt 可能显示不全，复杂排版以 Word 为准
- 带密码的 ppt 暂不支持；docx/xlsx 的内置解密不依赖 Office（老式加密例外）
- HEIC/HEIF/RAW（cr2/nef/arw/dng）需要系统装 HEIF / RAW 扩展，当前未内置解码
- mkv/avi/wmv/rmvb、HEVC/AV1 能不能播取决于 WebView2 的编解码器
- 加密压缩包、CHM、Pages/Numbers/Key、DWG/STEP/IFC 不打算支持
- glTF 的外链纹理/二进制需要外部文件，只有自包含的 glb 一定能显示

设置
- 开机自启：默认关闭，在托盘「设置…」里打开
- 主题：跟随系统 / 浅色 / 深色
- 行为：触发方式（悬停优先 / 仅选中）、窗口尺寸（记住上次 / 小中大）、打开时置顶、点击窗口外收起、启动时预热窗口
- 隐私与日志：日志级别（普通 / 详细）、是否在日志里记录完整路径（默认脱敏）、打开日志目录
- 缓存：显示占用、一键清理、自动清理天数（7/14/30/90 / 不清理）
- 关于：检查更新（发现新版本可直接下载升级，设置保留）、版本、项目主页、许可与第三方声明、恢复默认设置（不影响 Office 密码）
- 退出：设置页或托盘菜单

快捷键
空格      打开 / 关闭预览
Esc       关当前标签（全屏时先退全屏）
Ctrl+Tab  切标签
Ctrl+W    关当前标签
F11       全屏 / 退出全屏
Ctrl+滚轮  缩放图片 / 调整文本字号
↑/↓       文件夹列表选择
Enter     打开选中项
Ctrl+Alt+Shift+Q  退出程序

0.5.0 变更
- 新图标：掀角纸页（exe + 托盘单色版）
- 修复：鼠标停在「文件夹」上按空格没有反应（悬停解析只认文件）
- 修复：0 字节文件不再报 “Corrupted zip”，统一显示空文件状态
- 修复：损坏的 docx/xlsx/epub/odf/xmind 给出中文提示，不再抛出底层库报错
- 修复：JSON 里 Windows 路径没转义时（D:\code\temp）自动容错解析，并提示以原文为准
- 修复：Excel/表格预览补卡片描边、表头加深，滚动时表头不再透出斑马纹
- 设置页按「行为 / 隐私与日志 / 缓存 / 关于」分组重排；操作提示改为底部浮条

注意
- 未签名，Windows 可能提示“未知发布者”，点“更多信息 → 仍要运行”。
- 托盘图标在溢出区（^）里，可拖到任务栏。
- 预览窗口默认居中、置顶、不抢键盘焦点；点一下才会激活，用于拖拽。
- 图片/文本：Ctrl+滚轮缩放（鼠标悬在预览窗上即可，不用先点窗口）。
- Office 预览用的是你本机装的 Office（只读打开临时副本，不会改原文件）。
- 压缩包里的 cab/iso/lzh 等需要本机安装 7-Zip；zip/7z/rar/tar 不需要。
- 配置：%APPDATA%\OmniPeek\settings.json
- 转换缓存：%LOCALAPPDATA%\OmniPeek\{office,ofd,archive,cache}（可在设置里清理）
- WebView2 数据：%APPDATA%\OmniPeek.exe\EBWebView
性能与日志
- 空格 → 首帧目标 ≤100ms：窗口启动时预热，图片/docx/xlsx/pdf/压缩包/邮件后端 0–3ms，源码高亮 20–60ms
- 结果缓存 LRU 128 条；同一文件并发预览只渲染一次；/local 按路径复用 URL，图片重开命中浏览器缓存
- 日志：%LOCALAPPDATA%\OmniPeek\logs\omnipeek.log（1MB 轮转，保留 3 个）
- 排查问题加参数 --verbose（或 --log-level=debug），日志里能看到：空格是否被忽略及原因、取目标耗时、
  每次渲染的格式/预览器/缓存命中/耗时、前端首帧、前端异常
许可
- 本项目以 Apache License 2.0 开源：见压缩包内 LICENSE；版权声明见 NOTICE。
- 第三方组件清单见 THIRD-PARTY-NOTICES.md，各组件原始许可文件在 licenses/ 目录。
- WebView2 Runtime / Microsoft Office / 7-Zip 是你机器上的系统或第三方软件，不随本包分发。
- 源码与最新版本：https://gitee.com/FIVE59/omnipeek
0.6.0 变更
- OFD 引擎换成 ofdgo（Apache-2.0、纯 Go）：不再依赖 LGPL-2.1 的 textprocessing 与无许可的 scanx，
  第三方组件从 283 个降到 242 个；OFD 现在支持文本/矢量渲染
- 包体积从约 50MB 增到约 87MB（OFD 引擎自带 JPEG2000/JBIG2/JXR 解码器）
- 日志轮转改成就地执行，避免并发时重复轮转
- /local 文件地址改为 LRU 淘汰，正在看的预览不会被挤掉
- 缓存占用统计加 800ms 预算，条目再多也不会卡设置页
0.6.1 变更
- Word / Excel 预览复用同一个内嵌页：同类文件第二次打开不再重新加载页面和解析库
- 修复：视频/音频预览没设置播放地址，打开是空白
0.6.2 变更
- .lz4 改为原生解压（之前借 7-Zip 列目录会得到空列表，界面上是一片空白）
- 测试集补 GLB（真实二进制 glTF）、WOFF、LZ4 样本
0.6.3 变更
- 文本/代码预览支持 Ctrl+F 查找：实时高亮全部匹配、显示 n/总数、Enter/Shift+Enter 上下跳转、Esc 关闭
- 查找条在输入时不会触发全局快捷键（Ctrl+W/F11 等仍然可用）
0.6.4 变更
- 查找条视觉细化：右侧内缩 12px、焦点环 2px、阴影分层、输入过长省略号；0 命中时计数变色
- 查找条不与窗口拖拽冲突（--wails-draggable:no-drag）
0.6.5 变更
- Word 预览支持缩放：右下角胶囊（− / 比例 / ＋ / 适应宽度），Ctrl+滚轮同样有效
- 默认「适应宽度」，窗口变大不会放大超过 100%；手动缩放后在窗口变化时保持不变；换文件回到适应
0.6.6 变更
- 视觉提级：空态品牌构图（纸页层叠 + 键帽 + 光晕）、标签按类型着色、标题栏层级、文件夹行图标底块与悬浮条、
  键位条胶囊化、设置页分区标题、开关与分段的立体感、骨架柔光；内嵌查看器卡片层与主窗对齐
- 修复 Office COM 实例泄漏：空闲计时器只触发一次导致隐藏的 WINWORD/EXCEL 永不退出（曾累积 20+ 进程）
- 测试结束会主动退出 Office 实例；预览时若检测到"可见的 Word/Excel 实例"会放手并提示，不干扰你正在编辑的文档
0.6.7 变更
- 安全：HTML 预览的 sandbox 去掉 allow-same-origin，不可信的本地网页拿不到本应用的 origin 与绑定
- 内存：结果缓存增加 64MB 总字节上限（原来只限 128 条，大文本/高亮 HTML 可能吃掉一两百 MB）
- 修复：Office 忙碌护栏误伤 PowerPoint（PPT 的 Visible 恒为真），现在只对 Word/Excel 生效
0.6.8 变更
- 内存：预览窗收起时释放常驻的 docx/sheet 内嵌页（各自带一份解析库），空闲不再占用
- 安全：3D 模型页加 CSP，模型里夹带的外链纹理/远程请求会被拦下
- 测试：老式 .doc 样本改为「本机 Office 空闲时才生成」，避免干扰正在编辑的文档
0.6.21 变更
- 新增安装包（setup.exe，双击安装、免管理员；新版覆盖升级且设置保留）
- 设置页新增「检查更新」：从项目仓库检查新版本，下载校验 SHA256 后一键升级
- Word 预览左侧栏按文档标题生成大纲树（可拖拽调宽，点击直接跳转）
- 设置窗四角圆角
