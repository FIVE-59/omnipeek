# 第三方组件与许可 / Third-Party Notices

本项目（OmniPeek）以 **Apache-2.0** 发布。下面列出打包进产物的第三方组件、版本与许可；
每个组件的原始许可/版权文件在 `licenses/` 下按 `生态/包@版本/` 存放，可随发行包一起分发。

> 由 `scripts/gen-licenses.ps1` 生成（读取 `app/go.mod` 与 `app/frontend/node_modules`），依赖变化后请重跑。

## Go

| 组件 | 版本 | 许可 | 许可文件 |
|---|---|---|---|
| `github.com/alecthomas/assert/v2` | v2.11.0 | MIT | licenses/go/github.com_alecthomas_assert_v2@v2.11.0/ |
| `github.com/alecthomas/chroma/v2` | v2.27.0 | MIT | licenses/go/github.com_alecthomas_chroma_v2@v2.27.0/ |
| `github.com/alecthomas/repr` | v0.5.2 | MIT | licenses/go/github.com_alecthomas_repr@v0.5.2/ |
| `github.com/andybalholm/brotli` | v1.3.0 | MIT | licenses/go/github.com_andybalholm_brotli@v1.3.0/ |
| `github.com/bodgit/plumbing` | v1.3.0 | BSD-3-Clause | licenses/go/github.com_bodgit_plumbing@v1.3.0/ |
| `github.com/bodgit/sevenzip` | v1.6.5 | BSD-3-Clause | licenses/go/github.com_bodgit_sevenzip@v1.6.5/ |
| `github.com/bodgit/windows` | v1.0.1 | BSD-3-Clause | licenses/go/github.com_bodgit_windows@v1.0.1/ |
| `github.com/coder/websocket` | v1.8.15 | see license files | licenses/go/github.com_coder_websocket@v1.8.15/ |
| `github.com/dlclark/regexp2/v2` | v2.13.2 | MIT | licenses/go/github.com_dlclark_regexp2_v2@v2.13.2/ |
| `github.com/dustin/go-humanize` | v1.1.0 | MIT | licenses/go/github.com_dustin_go-humanize@v1.1.0/ |
| `github.com/ebitengine/purego` | v0.11.3 | Apache-2.0 | licenses/go/github.com_ebitengine_purego@v0.11.3/ |
| `github.com/emmansun/gmsm` | v0.45.5 | MIT | licenses/go/github.com_emmansun_gmsm@v0.45.5/ |
| `github.com/godbus/dbus/v5` | v5.2.4 | BSD-2-Clause | licenses/go/github.com_godbus_dbus_v5@v5.2.4/ |
| `github.com/google/go-cmp` | v0.7.0 | BSD-3-Clause | licenses/go/github.com_google_go-cmp@v0.7.0/ |
| `github.com/google/pprof` | v0.0.0-20261016150608-1facf8f91b50 | Apache-2.0 | licenses/go/github.com_google_pprof@v0.0.0-20261016150608-1facf8f91b50/ |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause | licenses/go/github.com_google_uuid@v1.6.0/ |
| `github.com/go-ole/go-ole` | v1.3.0 | MIT | licenses/go/github.com_go-ole_go-ole@v1.3.0/ |
| `github.com/go-text/typesetting` | v0.3.6-0.20261130183003-cf5d8b724510 | Unlicense OR BSD-3-Clause | licenses/go/github.com_go-text_typesetting@v0.3.6-0.20261130183003-cf5d8b724510/ |
| `github.com/go-text/typesetting-utils` | v0.0.0-20261009215314-bb530f4842f3 | Unlicense OR BSD-3-Clause | licenses/go/github.com_go-text_typesetting-utils@v0.0.0-20261009215314-bb530f4842f3/ |
| `github.com/hashicorp/golang-lru/v2` | v2.0.7 | MPL-2.0 | licenses/go/github.com_hashicorp_golang-lru_v2@v2.0.7/ |
| `github.com/hexops/gotextdiff` | v1.0.3 | BSD-3-Clause | licenses/go/github.com_hexops_gotextdiff@v1.0.3/ |
| `github.com/klauspost/compress` | v1.20.5 | Apache-2.0 | licenses/go/github.com_klauspost_compress@v1.20.5/ |
| `github.com/mattn/go-isatty` | v0.0.24 | MIT | licenses/go/github.com_mattn_go-isatty@v0.0.24/ |
| `github.com/ncruces/go-strftime` | v1.1.0 | MIT | licenses/go/github.com_ncruces_go-strftime@v1.1.0/ |
| `github.com/nwaples/rardecode/v2` | v2.4.6 | BSD-2-Clause | licenses/go/github.com_nwaples_rardecode_v2@v2.4.6/ |
| `github.com/pierrec/lz4/v4` | v4.1.27 | BSD-3-Clause | licenses/go/github.com_pierrec_lz4_v4@v4.1.27/ |
| `github.com/remyoudompheng/bigfft` | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause | licenses/go/github.com_remyoudompheng_bigfft@v0.0.0-20230129092748-24d4a6f8daec/ |
| `github.com/richardlehane/mscfb` | v1.0.10 | Apache-2.0 | licenses/go/github.com_richardlehane_mscfb@v1.0.10/ |
| `github.com/richardlehane/msoleps` | v1.0.6 | Apache-2.0 | licenses/go/github.com_richardlehane_msoleps@v1.0.6/ |
| `github.com/spf13/afero` | v1.15.0 | Apache-2.0 | licenses/go/github.com_spf13_afero@v1.15.0/ |
| `github.com/stangelandcl/ppmd` | v0.1.1 | MIT | licenses/go/github.com_stangelandcl_ppmd@v0.1.1/ |
| `github.com/stretchr/objx` | v0.5.3 | MIT | licenses/go/github.com_stretchr_objx@v0.5.3/ |
| `github.com/stretchr/testify` | v1.12.1 | MIT | licenses/go/github.com_stretchr_testify@v1.12.1/ |
| `github.com/suyashkumar/dicom` | v1.1.0 | MIT | licenses/go/github.com_suyashkumar_dicom@v1.1.0/ |
| `github.com/ulikunitz/xz` | v0.5.18 | BSD-2-Clause | licenses/go/github.com_ulikunitz_xz@v0.5.18/ |
| `github.com/wailsapp/wails/v3` | v3.1.0 | MIT | licenses/go/github.com_wailsapp_wails_v3@v3.1.0/ |
| `github.com/xiaoqidun/gfxgo` | v1.0.8 | Apache-2.0 | licenses/go/github.com_xiaoqidun_gfxgo@v1.0.8/ |
| `github.com/xiaoqidun/j2kgo` | v1.0.12 | Apache-2.0 | licenses/go/github.com_xiaoqidun_j2kgo@v1.0.12/ |
| `github.com/xiaoqidun/jbig2` | v1.2.2 | Apache-2.0 | licenses/go/github.com_xiaoqidun_jbig2@v1.2.2/ |
| `github.com/xiaoqidun/jxlgo` | v1.0.2 | Apache-2.0 | licenses/go/github.com_xiaoqidun_jxlgo@v1.0.2/ |
| `github.com/xiaoqidun/jxrgo` | v1.0.5 | Apache-2.0 | licenses/go/github.com_xiaoqidun_jxrgo@v1.0.5/ |
| `github.com/xiaoqidun/ofdgo` | v1.3.11 | Apache-2.0 | licenses/go/github.com_xiaoqidun_ofdgo@v1.3.11/ |
| `github.com/xiaoqidun/pdfgo` | v1.1.8 | Apache-2.0 | licenses/go/github.com_xiaoqidun_pdfgo@v1.1.8/ |
| `github.com/xiaoqidun/xpsgo` | v1.0.7 | Apache-2.0 | licenses/go/github.com_xiaoqidun_xpsgo@v1.0.7/ |
| `github.com/xyproto/randomstring` | v1.0.5 | BSD-3-Clause | licenses/go/github.com_xyproto_randomstring@v1.0.5/ |
| `go.yaml.in/yaml/v3` | v3.0.6 | Apache-2.0 | licenses/go/go.yaml.in_yaml_v3@v3.0.6/ |
| `go4.org` | v0.0.0-20260112195520-a5071408f32f | Apache-2.0 | licenses/go/go4.org@v0.0.0-20260112195520-a5071408f32f/ |
| `golang.org/x/crypto` | v0.60.0 | BSD-3-Clause | licenses/go/golang.org_x_crypto@v0.60.0/ |
| `golang.org/x/exp` | v0.0.0-20260410095643-746e56fc9e2f | BSD-3-Clause | licenses/go/golang.org_x_exp@v0.0.0-20260410095643-746e56fc9e2f/ |
| `golang.org/x/image` | v0.49.0 | BSD-3-Clause | licenses/go/golang.org_x_image@v0.49.0/ |
| `golang.org/x/mod` | v0.43.0 | BSD-3-Clause | licenses/go/golang.org_x_mod@v0.43.0/ |
| `golang.org/x/sync` | v0.25.0 | BSD-3-Clause | licenses/go/golang.org_x_sync@v0.25.0/ |
| `golang.org/x/sys` | v0.51.0 | BSD-3-Clause | licenses/go/golang.org_x_sys@v0.51.0/ |
| `golang.org/x/term` | v0.48.0 | BSD-3-Clause | licenses/go/golang.org_x_term@v0.48.0/ |
| `golang.org/x/text` | v0.45.0 | BSD-3-Clause | licenses/go/golang.org_x_text@v0.45.0/ |
| `golang.org/x/tools` | v0.53.0 | BSD-3-Clause | licenses/go/golang.org_x_tools@v0.53.0/ |
| `gopkg.in/check.v1` | v0.0.0-20161208181325-20d25e280405 | BSD-2-Clause | licenses/go/gopkg.in_check.v1@v0.0.0-20161208181325-20d25e280405/ |
| `gopkg.in/yaml.v3` | v3.0.1 | Apache-2.0 | licenses/go/gopkg.in_yaml.v3@v3.0.1/ |
| `modernc.org/cc/v4` | v4.30.6-0.20261101114202-1b9d1a076f6b | BSD-3-Clause | licenses/go/modernc.org_cc_v4@v4.30.6-0.20261101114202-1b9d1a076f6b/ |
| `modernc.org/ccgo/v4` | v4.38.1 | BSD-3-Clause | licenses/go/modernc.org_ccgo_v4@v4.38.1/ |
| `modernc.org/fileutil` | v1.4.0 | BSD-3-Clause | licenses/go/modernc.org_fileutil@v1.4.0/ |
| `modernc.org/gc/v2` | v2.6.5 | BSD-3-Clause | licenses/go/modernc.org_gc_v2@v2.6.5/ |
| `modernc.org/gc/v3` | v3.2.0 | BSD-3-Clause | licenses/go/modernc.org_gc_v3@v3.2.0/ |
| `modernc.org/goabi0` | v0.2.0 | BSD-3-Clause | licenses/go/modernc.org_goabi0@v0.2.0/ |
| `modernc.org/libc` | v1.80.1 | BSD-3-Clause | licenses/go/modernc.org_libc@v1.80.1/ |
| `modernc.org/mathutil` | v1.7.1 | BSD-3-Clause | licenses/go/modernc.org_mathutil@v1.7.1/ |
| `modernc.org/memory` | v1.12.1 | BSD-3-Clause | licenses/go/modernc.org_memory@v1.12.1/ |
| `modernc.org/opt` | v0.2.0 | BSD-3-Clause | licenses/go/modernc.org_opt@v0.2.0/ |
| `modernc.org/sortutil` | v1.2.1 | BSD-3-Clause | licenses/go/modernc.org_sortutil@v1.2.1/ |
| `modernc.org/sqlite` | v1.64.0 | BSD-3-Clause | licenses/go/modernc.org_sqlite@v1.64.0/ |
| `modernc.org/strutil` | v1.2.1 | BSD-3-Clause | licenses/go/modernc.org_strutil@v1.2.1/ |
| `modernc.org/token` | v1.1.0 | BSD-3-Clause | licenses/go/modernc.org_token@v1.1.0/ |

## npm

| 组件 | 版本 | 许可 | 许可文件 |
|---|---|---|---|
| `@antfu/install-pkg` | 2.1.0 | MIT | licenses/npm/_antfu_install-pkg@2.1.0/ |
| `@braintree/sanitize-url` | 7.1.2 | MIT | licenses/npm/_braintree_sanitize-url@7.1.2/ |
| `@chevrotain/cst-dts-gen` | 13.2.0 | Apache-2.0 | licenses/npm/_chevrotain_cst-dts-gen@13.2.0/ |
| `@chevrotain/gast` | 13.2.0 | Apache-2.0 | licenses/npm/_chevrotain_gast@13.2.0/ |
| `@chevrotain/regexp-to-ast` | 13.2.0 | Apache-2.0 | licenses/npm/_chevrotain_regexp-to-ast@13.2.0/ |
| `@chevrotain/types` | 13.2.0 | Apache-2.0 | licenses/npm/_chevrotain_types@13.2.0/ |
| `@chevrotain/utils` | 13.2.0 | Apache-2.0 | licenses/npm/_chevrotain_utils@13.2.0/ |
| `@iconify/types` | 2.0.0 | MIT | licenses/npm/_iconify_types@2.0.0/ |
| `@iconify/utils` | 3.1.8 | MIT | licenses/npm/_iconify_utils@3.1.8/ |
| `@mermaid-js/parser` | 2.0.1 | MIT | licenses/npm/_mermaid-js_parser@2.0.1/ |
| `@oxc-project/types` | 0.161.0 | MIT | licenses/npm/_oxc-project_types@0.161.0/ |
| `@rolldown/binding-win32-x64-msvc` | 1.4.0 | MIT |  |
| `@rolldown/pluginutils` | 1.1.2 | MIT | licenses/npm/_rolldown_pluginutils@1.1.2/ |
| `@types/d3` | 7.4.3 | MIT | licenses/npm/_types_d3@7.4.3/ |
| `@types/d3-array` | 3.2.2 | MIT | licenses/npm/_types_d3-array@3.2.2/ |
| `@types/d3-axis` | 3.0.6 | MIT | licenses/npm/_types_d3-axis@3.0.6/ |
| `@types/d3-brush` | 3.0.6 | MIT | licenses/npm/_types_d3-brush@3.0.6/ |
| `@types/d3-chord` | 3.0.6 | MIT | licenses/npm/_types_d3-chord@3.0.6/ |
| `@types/d3-color` | 3.1.3 | MIT | licenses/npm/_types_d3-color@3.1.3/ |
| `@types/d3-contour` | 3.0.6 | MIT | licenses/npm/_types_d3-contour@3.0.6/ |
| `@types/d3-delaunay` | 6.0.4 | MIT | licenses/npm/_types_d3-delaunay@6.0.4/ |
| `@types/d3-dispatch` | 3.0.7 | MIT | licenses/npm/_types_d3-dispatch@3.0.7/ |
| `@types/d3-drag` | 3.0.7 | MIT | licenses/npm/_types_d3-drag@3.0.7/ |
| `@types/d3-dsv` | 3.0.7 | MIT | licenses/npm/_types_d3-dsv@3.0.7/ |
| `@types/d3-ease` | 3.0.2 | MIT | licenses/npm/_types_d3-ease@3.0.2/ |
| `@types/d3-fetch` | 3.0.7 | MIT | licenses/npm/_types_d3-fetch@3.0.7/ |
| `@types/d3-force` | 3.0.10 | MIT | licenses/npm/_types_d3-force@3.0.10/ |
| `@types/d3-format` | 3.0.4 | MIT | licenses/npm/_types_d3-format@3.0.4/ |
| `@types/d3-geo` | 3.1.1 | MIT | licenses/npm/_types_d3-geo@3.1.1/ |
| `@types/d3-hierarchy` | 3.1.7 | MIT | licenses/npm/_types_d3-hierarchy@3.1.7/ |
| `@types/d3-interpolate` | 3.0.4 | MIT | licenses/npm/_types_d3-interpolate@3.0.4/ |
| `@types/d3-path` | 3.1.1 | MIT | licenses/npm/_types_d3-path@3.1.1/ |
| `@types/d3-polygon` | 3.0.2 | MIT | licenses/npm/_types_d3-polygon@3.0.2/ |
| `@types/d3-quadtree` | 3.0.6 | MIT | licenses/npm/_types_d3-quadtree@3.0.6/ |
| `@types/d3-random` | 3.0.4 | MIT | licenses/npm/_types_d3-random@3.0.4/ |
| `@types/d3-scale` | 4.0.9 | MIT | licenses/npm/_types_d3-scale@4.0.9/ |
| `@types/d3-scale-chromatic` | 3.1.0 | MIT | licenses/npm/_types_d3-scale-chromatic@3.1.0/ |
| `@types/d3-selection` | 3.0.14 | MIT | licenses/npm/_types_d3-selection@3.0.14/ |
| `@types/d3-shape` | 3.2.0 | MIT | licenses/npm/_types_d3-shape@3.2.0/ |
| `@types/d3-time` | 3.0.4 | MIT | licenses/npm/_types_d3-time@3.0.4/ |
| `@types/d3-time-format` | 4.0.3 | MIT | licenses/npm/_types_d3-time-format@4.0.3/ |
| `@types/d3-timer` | 3.0.2 | MIT | licenses/npm/_types_d3-timer@3.0.2/ |
| `@types/d3-transition` | 3.0.9 | MIT | licenses/npm/_types_d3-transition@3.0.9/ |
| `@types/d3-zoom` | 3.0.9 | MIT | licenses/npm/_types_d3-zoom@3.0.9/ |
| `@types/geojson` | 7946.0.16 | MIT | licenses/npm/_types_geojson@7946.0.16/ |
| `@types/localforage` | 0.0.34 | MIT |  |
| `@types/trusted-types` | 2.0.7 | MIT | licenses/npm/_types_trusted-types@2.0.7/ |
| `@upsetjs/venn.js` | 2.0.0 | MIT | licenses/npm/_upsetjs_venn.js@2.0.0/ |
| `@viz-js/viz` | 3.32.0 | MIT |  |
| `@wailsio/runtime` | 3.1.0 | MIT |  |
| `@xmldom/xmldom` | 0.7.13 | MIT | licenses/npm/_xmldom_xmldom@0.7.13/ |
| `adler-32` | 1.3.1 | Apache-2.0 | licenses/npm/adler-32@1.3.1/ |
| `cfb` | 1.2.2 | Apache-2.0 | licenses/npm/cfb@1.2.2/ |
| `chevrotain` | 13.2.0 | Apache-2.0 | licenses/npm/chevrotain@13.2.0/ |
| `codepage` | 1.15.0 | Apache-2.0 | licenses/npm/codepage@1.15.0/ |
| `commander` | 7.2.0 | MIT | licenses/npm/commander@7.2.0/ |
| `core-js` | 3.51.0 | MIT | licenses/npm/core-js@3.51.0/ |
| `core-util-is` | 1.0.3 | MIT | licenses/npm/core-util-is@1.0.3/ |
| `cose-base` | 1.0.3 | MIT | licenses/npm/cose-base@1.0.3/ |
| `crc-32` | 1.2.2 | Apache-2.0 | licenses/npm/crc-32@1.2.2/ |
| `cytoscape` | 3.35.1 | MIT | licenses/npm/cytoscape@3.35.1/ |
| `cytoscape-cose-bilkent` | 4.1.0 | MIT | licenses/npm/cytoscape-cose-bilkent@4.1.0/ |
| `cytoscape-fcose` | 2.2.0 | MIT | licenses/npm/cytoscape-fcose@2.2.0/ |
| `d` | 1.0.2 | ISC | licenses/npm/d@1.0.2/ |
| `d3` | 7.9.2 | ISC | licenses/npm/d3@7.9.2/ |
| `d3-array` | 3.2.5 | ISC | licenses/npm/d3-array@3.2.5/ |
| `d3-axis` | 3.0.1 | ISC | licenses/npm/d3-axis@3.0.1/ |
| `d3-brush` | 3.0.1 | ISC | licenses/npm/d3-brush@3.0.1/ |
| `d3-chord` | 3.0.2 | ISC | licenses/npm/d3-chord@3.0.2/ |
| `d3-color` | 3.1.1 | ISC | licenses/npm/d3-color@3.1.1/ |
| `d3-contour` | 4.0.3 | ISC | licenses/npm/d3-contour@4.0.3/ |
| `d3-delaunay` | 6.0.6 | ISC | licenses/npm/d3-delaunay@6.0.6/ |
| `d3-dispatch` | 3.0.2 | ISC | licenses/npm/d3-dispatch@3.0.2/ |
| `d3-drag` | 3.0.1 | ISC | licenses/npm/d3-drag@3.0.1/ |
| `d3-dsv` | 3.0.2 | ISC | licenses/npm/d3-dsv@3.0.2/ |
| `d3-ease` | 3.0.2 | BSD-3-Clause | licenses/npm/d3-ease@3.0.2/ |
| `d3-fetch` | 3.0.2 | ISC | licenses/npm/d3-fetch@3.0.2/ |
| `d3-force` | 3.0.1 | ISC | licenses/npm/d3-force@3.0.1/ |
| `d3-format` | 3.1.3 | ISC | licenses/npm/d3-format@3.1.3/ |
| `d3-geo` | 3.1.2 | ISC | licenses/npm/d3-geo@3.1.2/ |
| `d3-hierarchy` | 3.1.3 | ISC | licenses/npm/d3-hierarchy@3.1.3/ |
| `d3-interpolate` | 3.0.2 | ISC | licenses/npm/d3-interpolate@3.0.2/ |
| `d3-path` | 3.1.1 | ISC | licenses/npm/d3-path@3.1.1/ |
| `d3-polygon` | 3.0.2 | ISC | licenses/npm/d3-polygon@3.0.2/ |
| `d3-quadtree` | 3.0.2 | ISC | licenses/npm/d3-quadtree@3.0.2/ |
| `d3-random` | 3.0.2 | ISC | licenses/npm/d3-random@3.0.2/ |
| `d3-sankey` | 0.12.3 | BSD-3-Clause | licenses/npm/d3-sankey@0.12.3/ |
| `d3-scale` | 4.0.3 | ISC | licenses/npm/d3-scale@4.0.3/ |
| `d3-scale-chromatic` | 3.1.1 | ISC | licenses/npm/d3-scale-chromatic@3.1.1/ |
| `d3-selection` | 3.0.1 | ISC | licenses/npm/d3-selection@3.0.1/ |
| `d3-shape` | 3.2.1 | ISC | licenses/npm/d3-shape@3.2.1/ |
| `d3-time` | 3.1.1 | ISC | licenses/npm/d3-time@3.1.1/ |
| `d3-time-format` | 4.1.1 | ISC | licenses/npm/d3-time-format@4.1.1/ |
| `d3-timer` | 3.0.2 | ISC | licenses/npm/d3-timer@3.0.2/ |
| `d3-transition` | 3.0.2 | ISC | licenses/npm/d3-transition@3.0.2/ |
| `d3-zoom` | 3.0.1 | ISC | licenses/npm/d3-zoom@3.0.1/ |
| `dagre-d3-es` | 7.0.14 | MIT | licenses/npm/dagre-d3-es@7.0.14/ |
| `dayjs` | 1.11.23 | MIT | licenses/npm/dayjs@1.11.23/ |
| `delaunator` | 5.1.0 | ISC | licenses/npm/delaunator@5.1.0/ |
| `detect-libc` | 2.1.2 | Apache-2.0 | licenses/npm/detect-libc@2.1.2/ |
| `docx-preview` | 0.4.1 | Apache-2.0 | licenses/npm/docx-preview@0.4.1/ |
| `dompurify` | 3.5.1 | (MPL-2.0 OR Apache-2.0) | licenses/npm/dompurify@3.5.1/ |
| `elkjs` | 0.12.2 | EPL-2.0 OR GPL-3.0-or-later | licenses/npm/elkjs@0.12.2/ |
| `epubjs` | 0.3.93 | BSD-2-Clause | licenses/npm/epubjs@0.3.93/ |
| `es5-ext` | 0.10.64 | ISC | licenses/npm/es5-ext@0.10.64/ |
| `es6-iterator` | 2.0.3 | MIT | licenses/npm/es6-iterator@2.0.3/ |
| `es6-symbol` | 3.1.4 | ISC | licenses/npm/es6-symbol@3.1.4/ |
| `esniff` | 2.0.1 | ISC | licenses/npm/esniff@2.0.1/ |
| `es-toolkit` | 1.54.0 | MIT | licenses/npm/es-toolkit@1.54.0/ |
| `event-emitter` | 0.3.7 | ISC | licenses/npm/event-emitter@0.3.7/ |
| `ext` | 1.7.0 | ISC | licenses/npm/ext@1.7.0/ |
| `fdir` | 6.5.0 | MIT | licenses/npm/fdir@6.5.0/ |
| `frac` | 1.1.2 | Apache-2.0 | licenses/npm/frac@1.1.2/ |
| `hachure-fill` | 0.5.2 | MIT | licenses/npm/hachure-fill@0.5.2/ |
| `iconv-lite` | 0.6.3 | MIT | licenses/npm/iconv-lite@0.6.3/ |
| `immediate` | 3.0.6 | MIT | licenses/npm/immediate@3.0.6/ |
| `import-meta-resolve` | 4.2.0 | MIT | licenses/npm/import-meta-resolve@4.2.0/ |
| `inherits` | 2.0.4 | ISC | licenses/npm/inherits@2.0.4/ |
| `internmap` | 2.0.3 | ISC | licenses/npm/internmap@2.0.3/ |
| `isarray` | 1.0.0 | MIT |  |
| `jszip` | 3.10.2 | (MIT OR GPL-3.0-or-later) | licenses/npm/jszip@3.10.2/ |
| `katex` | 0.18.10 | MIT | licenses/npm/katex@0.18.10/ |
| `khroma` | 2.1.0 | MIT | licenses/npm/khroma@2.1.0/ |
| `layout-base` | 1.0.2 | MIT | licenses/npm/layout-base@1.0.2/ |
| `lie` | 3.3.0 | MIT | licenses/npm/lie@3.3.0/ |
| `lightningcss` | 1.33.0 | MPL-2.0 | licenses/npm/lightningcss@1.33.0/ |
| `lightningcss-win32-x64-msvc` | 1.33.0 | MPL-2.0 | licenses/npm/lightningcss-win32-x64-msvc@1.33.0/ |
| `localforage` | 1.10.0 | Apache-2.0 | licenses/npm/localforage@1.10.0/ |
| `lodash` | 4.18.1 | MIT | licenses/npm/lodash@4.18.1/ |
| `lodash-es` | 4.18.1 | MIT | licenses/npm/lodash-es@4.18.1/ |
| `lottie-web` | 5.13.0 | MIT | licenses/npm/lottie-web@5.13.0/ |
| `marked` | 18.4.1 | MIT | licenses/npm/marked@18.4.1/ |
| `marks-pane` | 1.0.9 | MIT |  |
| `mermaid` | 12.4.1 | MIT | licenses/npm/mermaid@12.4.1/ |
| `nanoid` | 3.3.20 | MIT | licenses/npm/nanoid@3.3.20/ |
| `napi-windows-process-start-time` | 0.1.0 | MIT | licenses/npm/napi-windows-process-start-time@0.1.0/ |
| `next-tick` | 1.1.0 | ISC | licenses/npm/next-tick@1.1.0/ |
| `package-manager-detector` | 1.10.0 | MIT | licenses/npm/package-manager-detector@1.10.0/ |
| `pako` | 1.0.11 | (MIT AND Zlib) | licenses/npm/pako@1.0.11/ |
| `path-data-parser` | 0.1.0 | MIT | licenses/npm/path-data-parser@0.1.0/ |
| `path-webpack` | 0.0.3 | MIT |  |
| `picocolors` | 1.1.1 | ISC | licenses/npm/picocolors@1.1.1/ |
| `picomatch` | 4.0.7 | MIT | licenses/npm/picomatch@4.0.7/ |
| `points-on-curve` | 0.2.0 | MIT | licenses/npm/points-on-curve@0.2.0/ |
| `points-on-path` | 0.2.1 | MIT | licenses/npm/points-on-path@0.2.1/ |
| `postcss` | 8.5.34 | MIT | licenses/npm/postcss@8.5.34/ |
| `process-nextick-args` | 2.0.1 | MIT | licenses/npm/process-nextick-args@2.0.1/ |
| `readable-stream` | 2.3.8 | MIT | licenses/npm/readable-stream@2.3.8/ |
| `robust-predicates` | 3.0.3 | Unlicense | licenses/npm/robust-predicates@3.0.3/ |
| `rolldown` | 1.4.0 | MIT | licenses/npm/rolldown@1.4.0/ |
| `roughjs` | 4.6.6 | MIT | licenses/npm/roughjs@4.6.6/ |
| `rw` | 1.3.3 | BSD-3-Clause | licenses/npm/rw@1.3.3/ |
| `safe-buffer` | 5.1.2 | MIT | licenses/npm/safe-buffer@5.1.2/ |
| `safer-buffer` | 2.1.2 | MIT | licenses/npm/safer-buffer@2.1.2/ |
| `setimmediate` | 1.0.5 | MIT | licenses/npm/setimmediate@1.0.5/ |
| `source-map-js` | 1.3.0 | BSD-3-Clause | licenses/npm/source-map-js@1.3.0/ |
| `ssf` | 0.11.2 | Apache-2.0 | licenses/npm/ssf@0.11.2/ |
| `string_decoder` | 1.1.1 | MIT | licenses/npm/string_decoder@1.1.1/ |
| `stylis` | 4.4.0 | MIT | licenses/npm/stylis@4.4.0/ |
| `three` | 0.187.0 | MIT | licenses/npm/three@0.187.0/ |
| `tinyexec` | 1.5.1 | MIT | licenses/npm/tinyexec@1.5.1/ |
| `tinyglobby` | 0.2.17 | MIT | licenses/npm/tinyglobby@0.2.17/ |
| `ts-dedent` | 2.3.0 | MIT | licenses/npm/ts-dedent@2.3.0/ |
| `type` | 2.7.3 | ISC | licenses/npm/type@2.7.3/ |
| `typescript` | 4.9.5 | Apache-2.0 | licenses/npm/typescript@4.9.5/ |
| `util-deprecate` | 1.0.2 | MIT | licenses/npm/util-deprecate@1.0.2/ |
| `vite` | 8.4.2 | MIT | licenses/npm/vite@8.4.2/ |
| `wmf` | 1.0.2 | Apache-2.0 | licenses/npm/wmf@1.0.2/ |
| `word` | 0.3.0 | Apache-2.0 | licenses/npm/word@0.3.0/ |
| `xlsx` | 0.18.5 | Apache-2.0 | licenses/npm/xlsx@0.18.5/ |

## 系统组件（不随包分发）

| 组件 | 用途 | 说明 |
|---|---|---|
| Microsoft Edge WebView2 Runtime | 渲染界面 | Windows 10/11 预装；免费商用 |
| Microsoft Office（可选） | doc/xls/ppt/rtf 转换 | 仅调用本机已安装的 Office，不随包分发 |
| 7-Zip（可选） | cab/iso/lzh 等解包 | 仅调用本机已安装的 7z.exe/GPL 版本由用户自行安装 |
| Windows Shell / WIC | 缩略图、字体枚举 | 操作系统组件 |

## 需要留意的许可（copyleft / 双许可）

下列组件不是纯 MIT/BSD/Apache，分发二进制时请注意：

- `dompurify` 3.5.1 — **(MPL-2.0 OR Apache-2.0)**
- `elkjs` 0.12.2 — **EPL-2.0 OR GPL-3.0-or-later**
- `github.com/hashicorp/golang-lru/v2` v2.0.7 — **MPL-2.0**
- `jszip` 3.10.2 — **(MIT OR GPL-3.0-or-later)**
- `lightningcss` 1.33.0 — **MPL-2.0**
- `lightningcss-win32-x64-msvc` 1.33.0 — **MPL-2.0**

说明：

- **MPL-2.0 / EPL-2.0**（`golang-lru/v2`、`lightningcss`、`elkjs`）：文件级 copyleft，本项目未修改其源码；
  `lightningcss` 只是构建期依赖，不进入产物。
- **双许可**（`dompurify`、`jszip`、`elkjs`）：分别选用 Apache-2.0 / MIT / EPL-2.0 分支，均为允许商用的许可。
