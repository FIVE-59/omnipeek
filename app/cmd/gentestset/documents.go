package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/xiaoqidun/ofdgo"
)

// ---------------------------------------------------------------- OOXML

const relsNS = `xmlns="http://schemas.openxmlformats.org/package/2006/relationships"`

func officeRels(targets ...[3]string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	b.WriteString(`<Relationships ` + relsNS + `>`)
	for _, t := range targets {
		fmt.Fprintf(&b, `<Relationship Id="%s" Type="%s" Target="%s"/>`, t[0], t[1], t[2])
	}
	b.WriteString(`</Relationships>`)
	return []byte(b.String())
}

// ---------------------------------------------------------------- DOCX

func genDOCX(path, ext string) (string, string, error) {
	mainType := "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
	switch ext {
	case "docm":
		mainType = "application/vnd.ms-word.document.macroEnabled.main+xml"
	case "dotx":
		mainType = "application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml"
	}
	ct := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="` + mainType + `"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`

	rootRels := officeRels([3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument", "word/document.xml"})
	docRels := officeRels([3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles", "styles.xml"})

	styles := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>
<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/>
<w:pPr><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="36"/></w:rPr></w:style>
</w:styles>`

	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>OmniPeek 测试文档标题</w:t></w:r></w:p>
<w:p><w:r><w:t>这是第一段正文，包含中文、英文 mixed text 和缩进。</w:t></w:r></w:p>
<w:p><w:pPr><w:ind w:firstLineChars="200"/></w:pPr><w:r><w:t>这是第二段正文，用来验证 docx-preview 的段落排版。</w:t></w:r></w:p>
<w:tbl>
<w:tblPr><w:tblW w:w="0" w:type="auto"/><w:tblBorders>
<w:top w:val="single" w:sz="4" w:space="0" w:color="999999"/>
<w:left w:val="single" w:sz="4" w:space="0" w:color="999999"/>
<w:bottom w:val="single" w:sz="4" w:space="0" w:color="999999"/>
<w:right w:val="single" w:sz="4" w:space="0" w:color="999999"/>
<w:insideH w:val="single" w:sz="4" w:space="0" w:color="999999"/>
<w:insideV w:val="single" w:sz="4" w:space="0" w:color="999999"/>
</w:tblBorders></w:tblPr>
<w:tblGrid><w:gridCol w:w="2400"/><w:gridCol w:w="2400"/><w:gridCol w:w="2400"/></w:tblGrid>
<w:tr><w:tc><w:p><w:r><w:t>格式</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>预览器</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>状态</w:t></w:r></w:p></w:tc></w:tr>
<w:tr><w:tc><w:p><w:r><w:t>docx</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>docx</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>正常</w:t></w:r></w:p></w:tc></w:tr>
<w:tr><w:tc><w:p><w:r><w:t>表格</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>行 3</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>含中文</w:t></w:r></w:p></w:tc></w:tr>
</w:tbl>
<w:p><w:r><w:t>—— 文档结束 ——</w:t></w:r></w:p>
<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="851" w:footer="992" w:gutter="0"/></w:sectPr>
</w:body>
</w:document>`

	return "ok", "最小 OOXML 文档（标题/两段/表格）", createZip(path, []zipEntry{
		{Name: "[Content_Types].xml", Data: []byte(ct)},
		{Name: "_rels/.rels", Data: rootRels},
		{Name: "word/document.xml", Data: []byte(document)},
		{Name: "word/styles.xml", Data: []byte(styles)},
		{Name: "word/_rels/document.xml.rels", Data: docRels},
	})
}

// ---------------------------------------------------------------- XLSX

func genSheet(path, ext string) (string, string, error) {
	switch ext {
	case "xls", "xlsb":
		return skipWithPlaceholder(path, ext, "需要真实 Excel 二进制样本（.xls/.xlsb 是 OLE 复合文档，无法生成）")
	}
	mainType := "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	switch ext {
	case "xlsm":
		mainType = "application/vnd.ms-excel.sheet.macroEnabled.main+xml"
	case "xltx":
		mainType = "application/vnd.openxmlformats-officedocument.spreadsheetml.template.main+xml"
	}

	ct := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="` + mainType + `"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>
</Types>`

	rootRels := officeRels([3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument", "xl/workbook.xml"})
	wbRels := officeRels(
		[3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet", "worksheets/sheet1.xml"},
		[3]string{"rId2", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles", "styles.xml"},
	)

	workbook := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="示例" sheetId="1" r:id="rId1"/></sheets>
</workbook>`

	sheet := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData>
<row r="1"><c r="A1" t="inlineStr"><is><t>名称</t></is></c><c r="B1" t="inlineStr"><is><t>数量</t></is></c><c r="C1" t="inlineStr"><is><t>单价</t></is></c></row>
<row r="2"><c r="A2" t="inlineStr"><is><t>苹果</t></is></c><c r="B2"><v>12</v></c><c r="C2"><v>5.5</v></c></row>
<row r="3"><c r="A3" t="inlineStr"><is><t>香蕉</t></is></c><c r="B3"><v>8</v></c><c r="C3"><v>3.2</v></c></row>
<row r="4"><c r="A4" t="inlineStr"><is><t>橙子</t></is></c><c r="B4"><v>20</v></c><c r="C4"><v>4.8</v></c></row>
<row r="5"><c r="A5" t="inlineStr"><is><t>合计</t></is></c><c r="B5"><v>40</v></c><c r="C5"><v>13.5</v></c></row>
</sheetData>
</worksheet>`

	styles := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<fonts count="1"><font><sz val="11"/><name val="Calibri"/></font></fonts>
<fills count="1"><fill><patternFill patternType="none"/></fill></fills>
<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>
<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
<cellXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/></cellXfs>
</styleSheet>`

	return "ok", "最小 OOXML 工作簿（5 行 × 3 列）", createZip(path, []zipEntry{
		{Name: "[Content_Types].xml", Data: []byte(ct)},
		{Name: "_rels/.rels", Data: rootRels},
		{Name: "xl/workbook.xml", Data: []byte(workbook)},
		{Name: "xl/_rels/workbook.xml.rels", Data: wbRels},
		{Name: "xl/worksheets/sheet1.xml", Data: []byte(sheet)},
		{Name: "xl/styles.xml", Data: []byte(styles)},
	})
}

// ---------------------------------------------------------------- PPTX

func genPPTX(path, ext string) (string, string, error) {
	mainType := "application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"
	switch ext {
	case "pptm":
		mainType = "application/vnd.ms-powerpoint.presentation.macroEnabled.main+xml"
	case "ppsx":
		mainType = "application/vnd.openxmlformats-officedocument.presentationml.slideshow.main+xml"
	}

	ct := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/ppt/presentation.xml" ContentType="` + mainType + `"/>
<Override PartName="/ppt/slides/slide1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>
<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/>
<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/>
<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>
</Types>`

	rootRels := officeRels([3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument", "ppt/presentation.xml"})
	presRels := officeRels(
		[3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster", "slideMasters/slideMaster1.xml"},
		[3]string{"rId2", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide", "slides/slide1.xml"},
		[3]string{"rId3", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme", "theme/theme1.xml"},
	)

	presentation := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:presentation xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" saveSubsetFonts="1">
<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>
<p:sldIdLst><p:sldId id="256" r:id="rId2"/></p:sldIdLst>
<p:sldSz cx="12192000" cy="6858000"/><p:notesSz cx="6858000" cy="9144000"/>
</p:presentation>`

	slide := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
<p:cSld><p:spTree>
<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>
<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>
<p:sp>
<p:nvSpPr><p:cNvPr id="2" name="文本框 1"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr>
<p:spPr><a:xfrm><a:off x="914400" y="1524000"/><a:ext cx="10058400" cy="2286000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>
<p:txBody><a:bodyPr wrap="square"/><a:lstStyle/>
<a:p><a:r><a:rPr lang="zh-CN" sz="4000"/><a:t>OmniPeek 演示文稿</a:t></a:r></a:p>
<a:p><a:r><a:rPr lang="zh-CN" sz="2000"/><a:t>一张幻灯片 · 一个文本框</a:t></a:r></a:p>
</p:txBody>
</p:sp>
</p:spTree></p:cSld>
<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr>
</p:sld>`

	slideRels := officeRels([3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout", "../slideLayouts/slideLayout1.xml"})

	layout := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldLayout xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" type="blank" preserve="1">
<p:cSld name="空白"><p:spTree>
<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>
<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>
</p:spTree></p:cSld>
<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr>
</p:sldLayout>`

	layoutRels := officeRels([3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster", "../slideMasters/slideMaster1.xml"})

	master := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldMaster xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
<p:cSld><p:spTree>
<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>
<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>
</p:spTree></p:cSld>
<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>
<p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst>
<p:txStyles><p:titleStyle><a:lvl1pPr><a:defRPr sz="4400"/></a:lvl1pPr></p:titleStyle><p:bodyStyle><a:lvl1pPr><a:defRPr sz="2000"/></a:lvl1pPr></p:bodyStyle><p:otherStyle><a:lvl1pPr><a:defRPr/></a:lvl1pPr></p:otherStyle></p:txStyles>
</p:sldMaster>`

	masterRels := officeRels(
		[3]string{"rId1", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout", "../slideLayouts/slideLayout1.xml"},
		[3]string{"rId2", "http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme", "../theme/theme1.xml"},
	)

	theme := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="Office 主题">
<a:themeElements>
<a:clrScheme name="Office">
<a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1>
<a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>
<a:dk2><a:srgbClr val="44546A"/></a:dk2>
<a:lt2><a:srgbClr val="E7E6E6"/></a:lt2>
<a:accent1><a:srgbClr val="4472C4"/></a:accent1>
<a:accent2><a:srgbClr val="ED7D31"/></a:accent2>
<a:accent3><a:srgbClr val="A5A5A5"/></a:accent3>
<a:accent4><a:srgbClr val="FFC000"/></a:accent4>
<a:accent5><a:srgbClr val="5B9BD5"/></a:accent5>
<a:accent6><a:srgbClr val="70AD47"/></a:accent6>
<a:hlink><a:srgbClr val="0563C1"/></a:hlink>
<a:folHlink><a:srgbClr val="954F72"/></a:folHlink>
</a:clrScheme>
<a:fontScheme name="Office">
<a:majorFont><a:latin typeface="Calibri Light"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>
<a:minorFont><a:latin typeface="Calibri"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont>
</a:fontScheme>
<a:fmtScheme name="Office">
<a:fillStyleLst>
<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
<a:solidFill><a:schemeClr val="phClr"><a:tint val="50000"/></a:schemeClr></a:solidFill>
<a:solidFill><a:schemeClr val="phClr"><a:shade val="50000"/></a:schemeClr></a:solidFill>
</a:fillStyleLst>
<a:lnStyleLst>
<a:ln w="6350" cap="flat" cmpd="sng" algn="ctr"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
<a:ln w="12700" cap="flat" cmpd="sng" algn="ctr"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
<a:ln w="19050" cap="flat" cmpd="sng" algn="ctr"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>
</a:lnStyleLst>
<a:effectStyleLst>
<a:effectStyle><a:effectLst/></a:effectStyle>
<a:effectStyle><a:effectLst/></a:effectStyle>
<a:effectStyle><a:effectLst/></a:effectStyle>
</a:effectStyleLst>
<a:bgFillStyleLst>
<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>
<a:solidFill><a:schemeClr val="phClr"><a:tint val="95000"/></a:schemeClr></a:solidFill>
<a:solidFill><a:schemeClr val="phClr"><a:shade val="95000"/></a:schemeClr></a:solidFill>
</a:bgFillStyleLst>
</a:fmtScheme>
</a:themeElements>
<a:objectDefaults/><a:extraClrSchemeLst/>
</a:theme>`

	return "ok", "最小 OOXML 演示文稿（1 张幻灯片）", createZip(path, []zipEntry{
		{Name: "[Content_Types].xml", Data: []byte(ct)},
		{Name: "_rels/.rels", Data: rootRels},
		{Name: "ppt/presentation.xml", Data: []byte(presentation)},
		{Name: "ppt/_rels/presentation.xml.rels", Data: presRels},
		{Name: "ppt/slides/slide1.xml", Data: []byte(slide)},
		{Name: "ppt/slides/_rels/slide1.xml.rels", Data: slideRels},
		{Name: "ppt/slideLayouts/slideLayout1.xml", Data: []byte(layout)},
		{Name: "ppt/slideLayouts/_rels/slideLayout1.xml.rels", Data: layoutRels},
		{Name: "ppt/slideMasters/slideMaster1.xml", Data: []byte(master)},
		{Name: "ppt/slideMasters/_rels/slideMaster1.xml.rels", Data: masterRels},
		{Name: "ppt/theme/theme1.xml", Data: []byte(theme)},
	})
}

// ---------------------------------------------------------------- Office 二进制

func genOffice(path, ext string) (string, string, error) {
	switch ext {
	case "dotx":
		return genDOCX(path, ext)
	case "xltx":
		return genSheet(path, ext)
	case "pptx", "pptm", "ppsx":
		return genPPTX(path, ext)
	case "rtf":
		return "ok", "合法 RTF（由本机 Word 转 PDF）", writeFile(path, []byte(rtfSample()))
	case "doc", "xls":
		return officeSample(path, ext)
	}
	return skipWithPlaceholder(path, ext, "需要真实 Office 二进制样本（.ppt/.pps/.xlt 是 OLE 复合文档）")
}

func rtfSample() string {
	return `{\rtf1\ansi\ansicpg936\deff0{\fonttbl{\f0 Arial;}}{\colortbl;\red0\green0\blue0;}
\viewkind4\uc1\pard\f0\fs24 OmniPeek RTF sample\par
\u27979?\u35797? RTF \u25991?\u26723?\par
}
`
}

// ---------------------------------------------------------------- PDF

func genPDF(path string) (string, string, error) {
	content := "BT /F1 24 Tf 72 760 Td (OmniPeek Test PDF) Tj ET\n" +
		"BT /F1 14 Tf 72 720 Td (One page, embedded Helvetica font.) Tj ET\n" +
		"BT /F1 14 Tf 72 696 Td (Generated deterministically by gentestset.) Tj ET\n"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s endstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objs)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return "ok", "手写最小合法 PDF（一页文字）", writeFile(path, buf.Bytes())
}

// ---------------------------------------------------------------- EPUB

func genEPUB(path string) (string, string, error) {
	container := `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`
	opf := `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="bookid">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:identifier id="bookid">urn:uuid:6f5b9f6e-4f1e-4d54-9d35-omnipetest</dc:identifier>
<dc:title>OmniPeek EPUB 测试书</dc:title>
<dc:language>zh-CN</dc:language>
<dc:creator>gentestset</dc:creator>
</metadata>
<manifest>
<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
<item id="chapter1" href="chapter1.xhtml" media-type="application/xhtml+xml"/>
</manifest>
<spine><itemref idref="chapter1"/></spine>
</package>`
	nav := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="zh-CN">
<head><title>目录</title></head>
<body><nav epub:type="toc"><h1>目录</h1><ol><li><a href="chapter1.xhtml">第一章</a></li></ol></nav></body>
</html>`
	chapter := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" lang="zh-CN">
<head><title>第一章</title></head>
<body>
<h1>第一章 OmniPeek 测试</h1>
<p>这是一本最小但合法的 EPUB，包含中文正文与一个标题。</p>
<p>epub.js 会把它渲染成可翻页的阅读器。</p>
</body>
</html>`
	return "ok", "zip + mimetype(stored) + container + xhtml", createZip(path, []zipEntry{
		{Name: "mimetype", Data: []byte("application/epub+zip"), Store: true},
		{Name: "META-INF/container.xml", Data: []byte(container)},
		{Name: "OEBPS/content.opf", Data: []byte(opf)},
		{Name: "OEBPS/nav.xhtml", Data: []byte(nav)},
		{Name: "OEBPS/chapter1.xhtml", Data: []byte(chapter)},
	})
}

// ---------------------------------------------------------------- ODF

func genODF(path, ext string) (string, string, error) {
	if strings.HasPrefix(ext, "fod") {
		return genFlatODF(path, ext)
	}
	mime := map[string]string{
		"odt": "application/vnd.oasis.opendocument.text",
		"ott": "application/vnd.oasis.opendocument.text-template",
		"ods": "application/vnd.oasis.opendocument.spreadsheet",
		"ots": "application/vnd.oasis.opendocument.spreadsheet-template",
		"odp": "application/vnd.oasis.opendocument.presentation",
		"otp": "application/vnd.oasis.opendocument.presentation-template",
	}[ext]
	if mime == "" {
		return skipWithPlaceholder(path, ext, "未知 ODF 类型")
	}
	manifest := `<?xml version="1.0" encoding="UTF-8"?>
<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0" manifest:version="1.3">
<manifest:file-entry manifest:full-path="/" manifest:media-type="` + mime + `"/>
<manifest:file-entry manifest:full-path="content.xml" manifest:media-type="text/xml"/>
</manifest:manifest>`
	content := odfContentXML(ext)
	return "ok", "zip + mimetype + content.xml", createZip(path, []zipEntry{
		{Name: "mimetype", Data: []byte(mime), Store: true},
		{Name: "META-INF/manifest.xml", Data: []byte(manifest)},
		{Name: "content.xml", Data: []byte(content)},
	})
}

func odfContentXML(ext string) string {
	head := `<?xml version="1.0" encoding="UTF-8"?>
<office:document-content
 xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
 xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
 xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"
 xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"
 xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"
 office:version="1.3">
<office:body>`
	tail := `</office:body></office:document-content>`
	switch ext {
	case "ods", "ots":
		body := `<office:spreadsheet>
<table:table table:name="示例表">
<table:table-row><table:table-cell office:value-type="string"><text:p>名称</text:p></table:table-cell><table:table-cell office:value-type="string"><text:p>数量</text:p></table:table-cell><table:table-cell office:value-type="string"><text:p>单价</text:p></table:table-cell></table:table-row>
<table:table-row><table:table-cell office:value-type="string"><text:p>苹果</text:p></table:table-cell><table:table-cell office:value-type="float" office:value="12"><text:p>12</text:p></table:table-cell><table:table-cell office:value-type="float" office:value="5.5"><text:p>5.5</text:p></table:table-cell></table:table-row>
<table:table-row><table:table-cell office:value-type="string"><text:p>香蕉</text:p></table:table-cell><table:table-cell office:value-type="float" office:value="8"><text:p>8</text:p></table:table-cell><table:table-cell office:value-type="float" office:value="3.2"><text:p>3.2</text:p></table:table-cell></table:table-row>
</table:table>
</office:spreadsheet>`
		return head + body + tail
	case "odp", "otp":
		body := `<office:presentation>
<draw:page draw:name="第 1 页">
<draw:frame draw:name="标题" svg:width="20cm" svg:height="3cm" svg:x="2cm" svg:y="2cm"><draw:text-box><text:p>OmniPeek 演示页</text:p></draw:text-box></draw:frame>
<draw:frame draw:name="正文" svg:width="20cm" svg:height="6cm" svg:x="2cm" svg:y="6cm"><draw:text-box><text:p>一页 ODF 幻灯片</text:p></draw:text-box></draw:frame>
</draw:page>
</office:presentation>`
		return head + body + tail
	default:
		body := `<office:text>
<text:h text:outline-level="1">OmniPeek ODF 测试文档</text:h>
<text:p>这是第一段正文，包含中文与 UTF-8 字符。</text:p>
<text:p>这是第二段正文，用于验证段落排版。</text:p>
<table:table table:name="数据">
<table:table-row><table:table-cell><text:p>列 1</text:p></table:table-cell><table:table-cell><text:p>列 2</text:p></table:table-cell><table:table-cell><text:p>列 3</text:p></table:table-cell></table:table-row>
<table:table-row><table:table-cell><text:p>甲</text:p></table:table-cell><table:table-cell><text:p>乙</text:p></table:table-cell><table:table-cell><text:p>丙</text:p></table:table-cell></table:table-row>
</table:table>
</office:text>`
		return head + body + tail
	}
}

func genFlatODF(path, ext string) (string, string, error) {
	body := odfContentXML(ext)
	// flat ODF 的根元素是 office:document，预览器只扫描正文标签，结构合法即可。
	body = strings.Replace(body, "<office:document-content", `<office:document`, 1)
	body = strings.Replace(body, "</office:document-content>", "</office:document>", 1)
	err := writeFile(path, []byte(body))
	return "ok", "扁平 ODF（单文件 XML，不是 zip）", err
}

// genOFD 用 ofdgo 的编辑器造一份真实 OFD（一页 + 一段文字），供预览器回归。
func genOFD(path string) (string, string, error) {
	editor := ofdgo.NewEditor()
	defer editor.Close()
	editor.Info.Title = "OmniPeek OFD 测试"

	page, err := editor.AddPage(210, 297)
	if err != nil {
		return "", "", err
	}
	for _, fp := range []string{
		`C:\Windows\Fonts\arial.ttf`,
		`C:\Windows\Fonts\segoeui.ttf`,
	} {
		if data, err := os.ReadFile(fp); err == nil {
			if fontID, err := editor.AddFont(ofdgo.FontFile{Data: data}, 0); err == nil {
				_, _ = editor.AddText(page, ofdgo.Box{X: 20, Y: 20, W: 170, H: 15}, "OmniPeek OFD sample", fontID, 6)
			}
			break
		}
	}

	out, err := ofdgo.NewFileOutput(path)
	if err != nil {
		return "", "", err
	}
	if _, err := editor.SaveAs(context.Background(), out, ofdgo.WriteOptions{}); err != nil {
		return "", "", err
	}
	return "ok", "ofdgo 生成的真实 OFD（一页文字）", nil
}
