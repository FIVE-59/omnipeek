package previewers

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"OmniPeek/internal/preview"
)

// TestFormatsDeclared 把 formats.go 的声明和真实预览器对一遍：
//   - 每个声明的扩展名/文件名，registry 必须能接住（防止文档写了实际不支持）
//   - 每个声明的预览器 ID 必须真实存在（防止改名后漏改）
//   - 每个预览器都要有归属（防止新增预览器忘了写文档）
//   - 同一个扩展名不能被声明两次（防止文档里出现重复行）
func TestFormatsDeclared(t *testing.T) {
	reg := preview.NewRegistry(All()...)

	live := map[string]bool{}
	for _, p := range All() {
		live[p.ID()] = true
	}

	declared := map[string]bool{}
	for _, spec := range formatSpecs {
		if !live[spec.Previewer] {
			t.Errorf("formatSpecs 里的预览器 %q 不存在（ID 改名了？）", spec.Previewer)
		}
		declared[spec.Previewer] = true
		if spec.Category == "" {
			t.Errorf("%s: 缺少 Category", spec.Previewer)
		}
		ok := false
		for _, c := range FormatCategories {
			if c == spec.Category {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s: 未知分类 %q", spec.Previewer, spec.Category)
		}
	}

	seenExt := map[string]string{}
	for _, spec := range formatSpecs {
		for _, ext := range spec.Exts {
			e := strings.ToLower(strings.TrimPrefix(ext, "."))
			if prev, dup := seenExt[e]; dup {
				t.Errorf("扩展名 %q 被 %s 和 %s 重复声明", e, prev, spec.Previewer)
			}
			seenExt[e] = spec.Previewer
			req := preview.Request{Name: "sample." + e, Ext: "." + e}
			if p := reg.Resolve(req); p == nil {
				t.Errorf("%s 声明了 .%s，但没有预览器接得住", spec.Previewer, e)
			}
		}
		for _, name := range spec.Names {
			req := preview.Request{Name: name}
			if p := reg.Resolve(req); p == nil {
				t.Errorf("%s 声明了文件名 %q，但没有预览器接得住", spec.Previewer, name)
			}
		}
	}

	for id := range live {
		if !declared[id] {
			t.Errorf("预览器 %q 没有在 formatSpecs 里声明（文档会漏掉它）", id)
		}
	}
}

// TestExportFormats 生成根目录的 FORMATS.md（公开的支持格式清单）：
//
//	OMNIPEEK_FORMATS_MD=.. go test ./internal/previewers -run TestExportFormats -count=1
func TestExportFormats(t *testing.T) {
	dir := os.Getenv("OMNIPEEK_FORMATS_MD")
	if dir == "" {
		t.Skip("set OMNIPEEK_FORMATS_MD=<dir> to write the format table")
	}
	reg := preview.NewRegistry(All()...)

	var b strings.Builder
	b.WriteString("# 支持格式\n\n")
	b.WriteString("OmniPeek 能预览的格式，按类别分组。按 **空格** 即可预览，不需要打开原程序。\n\n")
	b.WriteString("> 本清单由 `app/internal/previewers/formats.go` 生成（`go test ./internal/previewers -run TestExportFormats` 更新），")
	b.WriteString("每行都经过测试校验：声明的扩展名必须真的能被某个预览器接住。**不要手改。**\n\n")

	groups := Formats(reg)
	total := 0
	for _, g := range groups {
		total += len(g.Rows)
	}
	fmt.Fprintf(&b, "共 **%d** 个预览器、**%d** 个扩展名。\n\n", total, len(AllExts()))

	for _, g := range groups {
		fmt.Fprintf(&b, "## %s\n\n", g.Category)
		b.WriteString("| 扩展名 / 文件名 | 类型 | 预览器 | 说明 |\n|---|---|---|---|\n")
		for _, row := range g.Rows {
			names := make([]string, 0, len(row.Exts)+len(row.Names))
			for _, e := range row.Exts {
				names = append(names, "`."+e+"`")
			}
			for _, n := range row.Names {
				names = append(names, "`"+n+"`")
			}
			label := strings.Join(names, " ")
			if label == "" {
				label = "（按内容识别）"
			}
			fmt.Fprintf(&b, "| %s | %s | `%s` | %s |\n", label, row.Kind, row.Previewer, row.Note)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 明确不支持\n\n")
	b.WriteString("PlantUML（需 Java/服务端）、Pages/Numbers/Key（iWork 私有格式）、MOBI/AZW3（DRM/专有）、\n")
	b.WriteString("DWG/STEP/IGES/IFC/3DM（专业几何内核）、CHM、vhd/vhdx/dmg、加密压缩包、加密 PPT、\n")
	b.WriteString("加密 PDF（由阅读器自行提示密码）。\n")

	path := dir + string(os.PathSeparator) + "FORMATS.md"
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", path)
}

// 保证 AllExts 是排序去重的，文档里顺序稳定。
func TestAllExtsSorted(t *testing.T) {
	exts := AllExts()
	if !sort.StringsAreSorted(exts) {
		t.Fatal("AllExts 没有排序")
	}
	for i := 1; i < len(exts); i++ {
		if exts[i] == exts[i-1] {
			t.Fatalf("AllExts 有重复项 %q", exts[i])
		}
	}
}
