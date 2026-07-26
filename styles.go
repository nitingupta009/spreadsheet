// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import "github.com/nitingupta009/spreadsheet/internal/xml/types"

type styles struct {
	xo *types.StyleSheet
}

const (
	stylesPath        = "xl/styles.xml"
	stylesContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"
	stylesRelType     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles"
)

func (wb *Workbook) newStyles() {
	styles := &styles{xo: &types.StyleSheet{}}
	styles.xo.SetNameSpace(wb.xo.NameSpace(), false)
	styles.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	fonts := styles.xo.NewFonts()
	fills := styles.xo.NewFills()
	borders := styles.xo.NewBorders()
	cellStyleXfs := styles.xo.NewCellStyleXfs()
	cellXfs := styles.xo.NewCellXfs()
	cellStyles := styles.xo.NewCellStyles()
	styles.xo.NewDxfs().SetCount("0")
	tableStyles := styles.xo.NewTableStyles()

	fonts.SetCount("1")
	font := fonts.NewFont()
	font.NewFontName().SetVal("Arial")
	font.NewColor().SetRgb("FF000000")
	font.NewSz().SetVal("10.0")
	font.NewScheme().SetVal("minor")

	fills.SetCount("2")
	fills.NewFill().NewPatternFill().SetPatternType("none")
	fills.NewFill().NewPatternFill().SetPatternType("lightGray")

	borders.SetCount("1")
	border := borders.NewBorder()
	border.NewLeft()
	border.NewRight()
	border.NewTop()
	border.NewBottom()
	border.NewDiagonal()

	cellStyleXfs.SetCount("1")
	cellStyleXf := cellStyleXfs.NewXf()
	cellStyleXf.SetNumFmtId("0")
	cellStyleXf.SetFontId("0")
	cellStyleXf.SetFillId("0")
	cellStyleXf.SetBorderId("0")

	cellXfs.SetCount("1")
	cellXf := cellXfs.NewXf()
	cellXf.SetNumFmtId("0")
	cellXf.SetFontId("0")
	cellXf.SetFillId("0")
	cellXf.SetBorderId("0")
	cellXf.SetXfId("0")
	alignment := cellXf.NewAlignment()
	alignment.SetVertical("bottom")
	alignment.SetWrapText("0")
	alignment.SetShrinkToFit("0")
	alignment.SetReadingOrder("0")

	cellStyles.SetCount("1")
	cellStyle := cellStyles.NewCellStyle()
	cellStyle.SetName("normal")
	cellStyle.SetXfId("0")
	cellStyle.SetBuiltinId("0")

	tableStyles.SetCount("0")
	tableStyles.SetDefaultTableStyle("TableStyleMedium2")
	tableStyles.SetDefaultPivotStyle("PivotStyleLight16")

	wb.rels.add(stylesRelType, stylesPath, false)
	wb.spr.cTypes.setOverride(stylesPath, stylesContentType, false)
	wb.spr.addZipItem(stylesPath, styles.xo)
}
