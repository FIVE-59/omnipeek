package system

import (
	"context"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"fmt"
	"html"
	"os"
	"strings"

	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/support"
)

var binExt = map[string]bool{
	".exe": true, ".dll": true, ".sys": true, ".drv": true, ".ocx": true,
	".cpl": true, ".scr": true, ".so": true, ".a": true, ".o": true,
}

// BinPreviewer 显示 PE / ELF / Mach-O 的基本信息与节表。
type BinPreviewer struct{}

func NewBinPreviewer() *BinPreviewer { return &BinPreviewer{} }

func (p *BinPreviewer) ID() string    { return "bininfo" }
func (p *BinPreviewer) Priority() int { return 100 }

func (p *BinPreviewer) CanHandle(req preview.Request) bool {
	return !req.IsDir && binExt[req.Ext]
}

func (p *BinPreviewer) Render(ctx context.Context, req preview.Request) (preview.Result, error) {
	page, err := buildBinHTML(req.Path)
	if err != nil {
		return preview.Result{}, err
	}
	u, err := support.ServeCache([]byte(page), ".html")
	if err != nil {
		return preview.Result{}, support.ErrRead("生成信息页失败")
	}
	return preview.Result{Kind: preview.KindHTML, MIME: "text/html", URL: u}, nil
}

func machineName(m uint16) string {
	switch m {
	case 0x8664:
		return "x64 (0x8664)"
	case 0x14c:
		return "x86 (0x14C)"
	case 0xaa64:
		return "ARM64 (0xAA64)"
	case 0x1c4:
		return "ARM (0x1C4)"
	}
	return fmt.Sprintf("0x%X", m)
}

func subsystemName(v uint16) string {
	switch v {
	case 1:
		return "Native"
	case 2:
		return "Windows GUI"
	case 3:
		return "Windows Console"
	case 9:
		return "Windows CE GUI"
	case 10:
		return "EFI Application"
	case 14:
		return "Xbox"
	}
	return fmt.Sprintf("%d", v)
}

func buildBinHTML(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", support.ErrRead("无法读取文件")
	}
	defer f.Close()
	st, _ := f.Stat()

	var rows [][2]string
	var sections [][3]string
	kind := ""

	if pf, err := pe.NewFile(f); err == nil {
		defer pf.Close()
		kind = "PE"
		rows = append(rows, [2]string{"格式", "PE（Windows）"})
		rows = append(rows, [2]string{"机器", machineName(pf.Machine)})
		if opt, ok := pf.OptionalHeader.(*pe.OptionalHeader64); ok {
			rows = append(rows, [2]string{"入口点", fmt.Sprintf("0x%X", opt.AddressOfEntryPoint)})
			rows = append(rows, [2]string{"子系统", subsystemName(opt.Subsystem)})
			rows = append(rows, [2]string{"镜像基址", fmt.Sprintf("0x%X", opt.ImageBase)})
		} else if opt, ok := pf.OptionalHeader.(*pe.OptionalHeader32); ok {
			rows = append(rows, [2]string{"入口点", fmt.Sprintf("0x%X", opt.AddressOfEntryPoint)})
			rows = append(rows, [2]string{"子系统", subsystemName(opt.Subsystem)})
			rows = append(rows, [2]string{"镜像基址", fmt.Sprintf("0x%X", opt.ImageBase)})
		}
		for _, s := range pf.Sections {
			sections = append(sections, [3]string{
				s.Name,
				fmt.Sprintf("0x%X", s.VirtualAddress),
				support.HumanBytes(int64(s.Size)),
			})
		}
	} else if ef, err := elf.NewFile(f); err == nil {
		defer ef.Close()
		kind = "ELF"
		rows = append(rows, [2]string{"格式", "ELF"})
		rows = append(rows, [2]string{"类型", ef.Type.String()})
		rows = append(rows, [2]string{"架构", ef.Machine.String()})
		rows = append(rows, [2]string{"入口点", fmt.Sprintf("0x%X", ef.Entry)})
		for _, s := range ef.Sections {
			sections = append(sections, [3]string{
				s.Name,
				fmt.Sprintf("0x%X", s.Addr),
				support.HumanBytes(int64(s.Size)),
			})
		}
	} else if mf, err := macho.NewFile(f); err == nil {
		defer mf.Close()
		kind = "Mach-O"
		rows = append(rows, [2]string{"格式", "Mach-O"})
		rows = append(rows, [2]string{"CPU", mf.Cpu.String()})
		rows = append(rows, [2]string{"类型", mf.Type.String()})
		for _, s := range mf.Sections {
			sections = append(sections, [3]string{
				s.Name,
				fmt.Sprintf("0x%X", s.Addr),
				support.HumanBytes(int64(s.Size)),
			})
		}
	} else {
		return "", support.ErrRead("无法识别这个二进制格式")
	}

	if st != nil {
		rows = append(rows, [2]string{"文件大小", support.HumanBytes(st.Size())})
	}

	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="color-scheme" content="light dark">
<style>
:root{--bg:#f2f2f7;--card:#fff;--text:#1c1c1e;--sub:#636366;--line:rgba(60,60,67,.12);}
@media (prefers-color-scheme: dark){:root{--bg:#1c1c1e;--card:#2c2c2e;--text:#f2f2f7;--sub:#aeaeb2;--line:rgba(255,255,255,.12);}}
html,body{margin:0;height:100%;background:var(--bg);color:var(--text);font:13px/1.6 -apple-system,"Segoe UI","Microsoft YaHei UI",sans-serif;}
#wrap{position:absolute;inset:0;overflow:auto;padding:18px;}
.card{max-width:900px;margin:0 auto;background:var(--card);border-radius:14px;box-shadow:0 8px 30px rgba(0,0,0,.06);padding:16px 20px;}
.t{font-size:16px;font-weight:600;margin:0 0 10px;}
.row{display:flex;gap:12px;padding:4px 0;border-top:1px solid var(--line);}
.row:first-of-type{border-top:0;}
.row span:first-child{width:96px;flex:none;color:var(--sub);}
.row span:last-child{overflow-wrap:anywhere;font-variant-numeric:tabular-nums;}
table{border-collapse:collapse;width:100%;margin-top:10px;font-size:12px;}
th,td{border-bottom:1px solid var(--line);padding:6px 8px;text-align:left;white-space:nowrap;}
th{font-weight:600;color:var(--sub);}
td:last-child,th:last-child{text-align:right;font-variant-numeric:tabular-nums;}
</style></head><body><div id="wrap"><div class="card">
<div class="t">` + html.EscapeString(kind) + `</div>`)

	for _, r := range rows {
		b.WriteString(`<div class="row"><span>` + html.EscapeString(r[0]) + `</span><span>` + html.EscapeString(r[1]) + `</span></div>`)
	}

	if len(sections) > 0 {
		b.WriteString(`<table><thead><tr><th>节</th><th>地址</th><th>大小</th></tr></thead><tbody>`)
		for _, s := range sections {
			b.WriteString(`<tr><td>` + html.EscapeString(s[0]) + `</td><td>` + html.EscapeString(s[1]) + `</td><td>` + html.EscapeString(s[2]) + `</td></tr>`)
		}
		b.WriteString(`</tbody></table>`)
	}

	b.WriteString(`</div></div></body></html>`)
	return b.String(), nil
}
