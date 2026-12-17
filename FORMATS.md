# 支持格式

OmniPeek 能预览的格式，按类别分组。按 **空格** 即可预览，不需要打开原程序。

> 本清单由 `app/internal/previewers/formats.go` 生成（`go test ./internal/previewers -run TestExportFormats` 更新），每行都经过测试校验：声明的扩展名必须真的能被某个预览器接住。**不要手改。**

共 **35** 个预览器、**451** 个扩展名。

## 图片

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.dcm` `.dicom` `.acr` | html | `dicom` | 首帧 + 患者/检查/设备元信息；压缩像素只显示元信息 |
| `.jpg` `.jpeg` `.png` `.gif` `.webp` `.bmp` `.ico` `.svg` `.svgz` `.avif` `.tif` `.tiff` | image | `image` | svgz 先解压；tif/tiff 服务端转 PNG；avif 依赖 WebView2 解码 |
| `.cr2` `.cr3` `.nef` `.nrw` `.arw` `.sr2` `.srf` `.srw` `.raf` `.orf` `.rw2` `.rwl` `.rwz` `.pef` `.ptx` `.3fr` `.fff` `.iiq` `.cap` `.eip` `.x3f` `.raw` `.dng` `.r3d` `.pxn` `.k25` `.kdc` `.psd` `.psb` `.pdd` `.psdt` `.ai` `.ait` | image | `rawimage` | 抽文件内嵌的 JPEG/PNG 预览，失败再试系统缩略图 |
| `.heic` `.heif` `.wmf` `.emf` `.jxr` `.wdp` `.jp2` `.j2k` `.dds` `.exr` `.hdr` `.tga` `.pcx` `.qoi` `.pnm` `.pbm` `.pgm` `.ppm` `.xbm` `.xpm` `.icns` `.mpo` `.clip` | image | `systemimage` | Windows Shell 缩略图，能否出图取决于系统解码器 |

## 文档办公

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.docx` `.docm` | docx/pdf | `docx` | 内置 docx-preview，毫秒级；加密走内置 ECMA-376 解密，失败回退 Word 转 PDF |
| `.epub` | epub | `epub` | epub.js 阅读器，左右方向键翻页 |
| `.html` `.htm` | html | `html` | 本地网页，按 sandbox 方式打开脚本/表单/弹窗 |
| `.odt` `.ott` `.fodt` `.ods` `.ots` `.fods` `.odp` `.otp` `.fodp` | html | `odf` | OpenDocument 正文 / 表格 / 幻灯片页 |
| `.ofd` | pdf | `ofd` | 纯 Go 转 PDF，不依赖 OFD 阅读器 |
| `.doc` `.dotx` `.rtf` `.xlt` `.xltx` `.ppt` `.pptx` `.pptm` `.pps` `.ppsx` | pdf | `office` | 需要本机 Office，首次 1–3 秒，之后走 PDF 缓存；.dot 归 graphviz（文本）/ 这里（二进制 Word 模板） |
| `.pdf` | pdf | `pdf` | WebView2 内置查看器（可翻页/缩放/搜索） |
| `.xlsx` `.xlsm` `.xls` `.xlsb` | sheet/pdf | `sheet` | 内置 SheetJS 读成网格；加密走内置解密，失败回退 Excel 转 PDF |

## 文本代码

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.md` `.markdown` `.mdx` `.mkd` `.mdwn` `.mdown` `.mdc` `.qmd` `.rmd` `.rmarkdown` `.apib` `.mdtxt` `.mdtext` | markdown | `markdown` | marked 渲染（标题/列表/表格/代码块）+ DOMPurify 清洗 |
| `.txt` `.text` `.log` `.ini` `.cfg` `.conf` `.config` `.properties` `.hosts` `.env` `.diff` `.patch` `.rej` `.man` `.ms` `.roff` `.tmac` `.me` `.troff` `.resource` `.resources` `.xshd` `.reg` `.lock` `.service` `.desktop` `.pf` `.hl7` `.pdb` `.fasta` `.fa` `.fastq` `.fq` `.srt` `.ass` `.ssa` `.vtt` `.ttml` `.sub` `.lrc` `.gitignore` `.gitattributes` `.gitmodules` `.editorconfig` `.npmrc` `.yarnrc` `.prettierrc` `.eslintrc` `.babelrc` `.dockerignore` `.htaccess` `.gitkeep` `.adoc` `.asciidoc` `.asc` `.ad` `.rst` `.tex` `.sty` `.cls` `.typ` `.typst` `.bib` `.toml` `.ipynb` `.ltsv` `.psv` `.sql` `.graphql` `.gql` `.proto` `.thrift` `.vcf` `.ics` `.ical` `.go` `.java` `.py` `.pyw` `.js` `.jsx` `.mjs` `.cjs` `.ts` `.tsx` `.uts` `.vue` `.svelte` `.c` `.h` `.cc` `.cpp` `.cxx` `.hpp` `.hh` `.hxx` `.cs` `.rs` `.swift` `.kt` `.kts` `.scala` `.sc` `.clj` `.cljs` `.cljc` `.edn` `.ex` `.exs` `.erl` `.hrl` `.hs` `.lhs` `.nim` `.zig` `.d` `.jl` `.dart` `.r` `.groovy` `.gradle` `.sol` `.sh` `.bash` `.zsh` `.fish` `.bat` `.cmd` `.ps1` `.psm1` `.psd1` `.ps1xml` `.php` `.lua` `.rb` `.rake` `.pl` `.pm` `.ftl` `.aspx` `.asp` `.jsp` `.m` `.mm` `.bas` `.prg` `.boo` `.ada` `.adb` `.ads` `.antlr` `.asm` `.s` `.ahk` `.autohotkey` `.ceylon` `.chuck` `.coffee` `.cool` `.delphi` `.eiffel` `.falcon` `.fantom` `.fs` `.fsx` `.fsi` `.cocoa` `.xsh` `.hlsl` `.glsl` `.wgsl` `.metal` `.v` `.vh` `.sv` `.svh` `.vhd` `.vhdl` `.qml` `.lean` `.agda` `.idr` `.coq` `.sml` `.fun` `.sig` `.racket` `.rkt` `.scm` `.ss` `.lisp` `.lsp` `.el` `.pas` `.pp` `.for` `.f` `.f90` `.f95` `.f03` `.f08` `.cob` `.cbl` `.tcl` `.tk` `.css` `.scss` `.less` `.sass` `.styl` `.cmake` `.mk` `.make` `.ninja` `.dockerfile` `.gitignore` `.gitattributes` `.gitmodules` `.editorconfig` `.env` `.npmrc` `.yarnrc` `.prettierrc` `.eslintrc` `.babelrc` `.dockerignore` `makefile` `dockerfile` `license` `readme` `changelog` `authors` `vagrantfile` `procfile` `cmakelists.txt` `cargo.toml` `go.mod` `go.sum` `requirements.txt` `gemfile` `rakefile` `jenkinsfile` | text | `text` | 按内容嗅探 + UTF-8/UTF-16/GB18030 解码；前 32KB 有语法高亮；任意未知扩展名的文本也会落这里；.ts 在满足 MPEG-TS 同步字节时由 media 接管 |

## 结构化图表

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.mmd` `.mermaid` | diagram | `diagram` | 前端 mermaid 渲染 |
| `.dot` `.gv` | graphviz | `graphviz` | viz.js(WASM) 渲染；.dot 只在内容是文本时接管，二进制 Word 模板交给 office |
| `.jsonl` `.ndjson` | html | `jsonl` | 每行一张卡片 |
| `.lottie` `.tgs` | lottie | `lottie` | lottie-web 播放；.tgs 先 gzip 解压 |
| `.json` `.xml` `.xbrl` `.yaml` `.yml` `.cda` | html | `structured` | 可折叠树 + 原始文本 |
| `.xmind` | html | `xmind` | 新旧版都能读（content.json / content.xml） |

## 压缩归档

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.zip` `.7z` `.rar` `.tar` `.gz` `.gzip` `.bz2` `.xz` `.zst` `.lz4` `.lzma` `.cab` `.iso` `.lzh` `.lha` `.cpio` `.xar` `.wim` `.deb` `.apk` `.jar` `.war` `.ear` `.nupkg` `.snupkg` `.vsix` `.whl` `.egg` `.xpi` `.cbz` `.cbr` `.cb7` `.cbt` `.tar.gz` `.tgz` `.tar.bz2` `.tbz2` `.tbz` `.tar.xz` `.txz` `.tar.zst` `.tzst` | archive | `archive` | zip/7z/rar/tar 原生；cab/iso/lzh/cpio/xar/lz4/wim 调本机 7-Zip；条目可解压后再预览 |

## 数据邮件

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.csv` `.tsv` `.tab` | csv | `csv` | 网格显示，自动识别 UTF-8 / UTF-16 / GB18030 |
| `.dbf` | csv | `dbf` | dBASE/FoxPro 表按网格显示 |
| `.eml` `.emlx` | html | `eml` | 正文 + 附件列表，HTML 正文会清洗 |
| `.mbox` | html | `mbox` | 多封邮件列成可展开列表 |
| `.msg` | html | `msg` | Outlook OLE 属性流（主题/正文/发件人/附件） |
| `.sqlite` `.sqlite3` `.db` `.db3` | sqlite | `sqlite` | 表列表 + 前 200 行；表行数有 250ms 总预算，查不完显示「?」 |
| `.torrent` | html | `torrent` | bencode 解析：名称/总大小/tracker/文件清单 |

## 字体

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.ttf` `.otf` `.ttc` `.woff` `.woff2` | font | `font` | 中文 / 拉丁 / 标点样张 |

## 3D 模型

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.stl` `.obj` `.gltf` `.glb` `.ply` `.3ds` `.dae` `.3mf` `.amf` `.off` `.wrl` `.vrml` | model | `model` | three.js 可旋转缩放；gltf 的外链纹理/二进制需要同目录文件 |

## 媒体

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.mp4` `.m4v` `.mov` `.mkv` `.webm` `.avi` `.flv` `.m2ts` `.wmv` `.rmvb` `.mp3` `.flac` `.wav` `.aac` `.m4a` `.ogg` `.opus` `.wma` | media | `media` | 能否播放取决于 WebView2 编解码器；.ts 仅在满足 MPEG-TS 同步字节时由这里接管 |

## 其他

| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |
|---|---|---|---|
| `.exe` `.dll` `.sys` `.drv` `.ocx` `.cpl` `.scr` `.so` `.a` `.o` | html | `bininfo` | PE / ELF / Mach-O 信息页（机器、子系统、入口、节表） |
| `.pem` `.crt` `.cer` `.der` `.p12` `.pfx` `.key` | html | `cert` | 证书字段与有效期；p12/pfx 需要密码暂只提示；.key 需内容含 -----BEGIN 才识别（Keynote 不是证书） |
| （按内容识别） | other | `fallback` | 未识别格式：属性 + 4KB 十六进制；图片类会再试系统缩略图 |
| （按内容识别） | folder | `folder` | 目录：子项列表，点文件或子目录继续开标签 |

## 明确不支持

PlantUML（需 Java/服务端）、Pages/Numbers/Key（iWork 私有格式）、MOBI/AZW3（DRM/专有）、
DWG/STEP/IGES/IFC/3DM（专业几何内核）、CHM、vhd/vhdx/dmg、加密压缩包、加密 PPT、
加密 PDF（由阅读器自行提示密码）。
