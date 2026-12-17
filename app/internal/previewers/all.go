package previewers

import (
	"OmniPeek/internal/preview"
	"OmniPeek/internal/previewers/anim"
	"OmniPeek/internal/previewers/archive"
	"OmniPeek/internal/previewers/diagram"
	"OmniPeek/internal/previewers/doc"
	"OmniPeek/internal/previewers/font"
	"OmniPeek/internal/previewers/image"
	"OmniPeek/internal/previewers/mail"
	"OmniPeek/internal/previewers/media"
	"OmniPeek/internal/previewers/model"
	"OmniPeek/internal/previewers/structured"
	"OmniPeek/internal/previewers/system"
	"OmniPeek/internal/previewers/table"
	"OmniPeek/internal/previewers/text"
)

// All 返回全部预览器（顺序无关：Registry 会按 Priority 稳定排序）。
//
// 集中在这里的好处：新增格式只改一处；测试可以直接拿同一份清单跑真实
// Render 计时，不会出现「应用里注册了、测试里漏了」的偏差。
func All() []preview.Previewer {
	return []preview.Previewer{
		system.NewFolderPreviewer(),
		image.NewImagePreviewer(),
		doc.NewPDFPreviewer(),
		doc.NewDOCXPreviewer(),
		doc.NewSheetPreviewer(),
		table.NewCSVPreviewer(),
		text.NewMarkdownPreviewer(),
		image.NewRawImagePreviewer(),
		image.NewSystemImagePreviewer(),
		table.NewDBFPreviewer(),
		mail.NewEMLPreviewer(),
		mail.NewMBOXPreviewer(),
		doc.NewODFPreviewer(),
		structured.NewXMindPreviewer(),
		structured.NewStructuredPreviewer(),
		structured.NewJSONLPreviewer(),
		diagram.NewDiagramPreviewer(),
		diagram.NewGraphvizPreviewer(),
		system.NewDICOMPreviewer(),
		system.NewTorrentPreviewer(),
		anim.NewLottiePreviewer(),
		mail.NewMSGPreviewer(),
		system.NewCertPreviewer(),
		system.NewBinPreviewer(),
		doc.NewOfficePreviewer(),
		doc.NewOFDPreviewer(),
		archive.NewArchivePreviewer(),
		table.NewSQLitePreviewer(),
		font.NewFontPreviewer(),
		model.NewModelPreviewer(),
		doc.NewEPUBPreviewer(),
		media.NewMediaPreviewer(),
		media.NewHTMLPreviewer(),
		text.NewTextPreviewer(),
		system.NewFallbackPreviewer(),
	}
}
