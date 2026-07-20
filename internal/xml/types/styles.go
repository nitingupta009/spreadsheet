package types

import (
	"encoding/xml"
)

type StyleSheet struct {
	nameSpace    string
	attrs        []*xml.Attr
	numFmts      *StyleSheetNumFmts
	fonts        *StyleSheetFonts
	fills        *StyleSheetFills
	borders      *StyleSheetBorders
	cellStyleXfs *StyleSheetCellStyleXfs
	cellXfs      *StyleSheetCellXfs
	cellStyles   *StyleSheetCellStyles
	dxfs         *StyleSheetDxfs
	tableStyles  *StyleSheetTableStyles
	colors       *StyleSheetColors
	extLst       *ExtLst
}

type StyleSheetNumFmts struct {
	nameSpace string
	attrs     []*xml.Attr
	numFmts   []*NumFmt
}

type StyleSheetFonts struct {
	nameSpace string
	attrs     []*xml.Attr
	fonts     []*Font
}

type StyleSheetFills struct {
	nameSpace string
	attrs     []*xml.Attr
	fills     []*Fill
}

type StyleSheetBorders struct {
	nameSpace string
	attrs     []*xml.Attr
	borders   []*Border
}

type StyleSheetCellStyleXfs struct {
	nameSpace string
	attrs     []*xml.Attr
	xfs       []*Xf
}

type StyleSheetCellXfs struct {
	nameSpace string
	attrs     []*xml.Attr
	xfs       []*Xf
}

type StyleSheetCellStyles struct {
	nameSpace  string
	attrs      []*xml.Attr
	cellStyles []*StyleSheetCellStylesCellStyle
}

type StyleSheetCellStylesCellStyle struct {
	nameSpace string
	attrs     []*xml.Attr
	extLst    *ExtLst
}

type StyleSheetDxfs struct {
	nameSpace string
	attrs     []*xml.Attr
	dxfs      []*StyleSheetDxfsDxf
}

type StyleSheetDxfsDxf struct {
	nameSpace  string
	attrs      []*xml.Attr
	font       *Font
	numFmt     *NumFmt
	fill       *Fill
	alignment  *Alignment
	border     *Border
	protection *Protection
	extLst     *ExtLst
}

type StyleSheetTableStyles struct {
	nameSpace   string
	attrs       []*xml.Attr
	tableStyles []*StyleSheetTableStylesTableStyle
}

type StyleSheetTableStylesTableStyle struct {
	nameSpace          string
	attrs              []*xml.Attr
	tableStyleElements []*StyleSheetTableStylesTableStyleTableStyleElement
}

type StyleSheetTableStylesTableStyleTableStyleElement struct {
	nameSpace string
	attrs     []*xml.Attr
}

type StyleSheetColors struct {
	nameSpace     string
	attrs         []*xml.Attr
	indexedColors *StyleSheetColorsIndexedColors
	mruColors     *StyleSheetColorsMruColors
}

type StyleSheetColorsIndexedColors struct {
	nameSpace string
	attrs     []*xml.Attr
	rgbColors []*StyleSheetColorsIndexedColorsRgbColor
}

type StyleSheetColorsIndexedColorsRgbColor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type StyleSheetColorsMruColors struct {
	nameSpace string
	attrs     []*xml.Attr
	colors    []*Color
}

const (
	StyleSheetTagName                                             = "styleSheet"
	StyleSheetNumFmtsTagName                                      = "numFmts"
	StyleSheetNumFmtsCountAttrName                                = "count"
	StyleSheetFontsTagName                                        = "fonts"
	StyleSheetFontsCountAttrName                                  = "count"
	StyleSheetFillsTagName                                        = "fills"
	StyleSheetFillsCountAttrName                                  = "count"
	StyleSheetBordersTagName                                      = "borders"
	StyleSheetBordersCountAttrName                                = "count"
	StyleSheetCellStyleXfsTagName                                 = "cellStyleXfs"
	StyleSheetCellStyleXfsCountAttrName                           = "count"
	StyleSheetCellXfsTagName                                      = "cellXfs"
	StyleSheetCellXfsCountAttrName                                = "count"
	StyleSheetCellStylesTagName                                   = "cellStyles"
	StyleSheetCellStylesCountAttrName                             = "count"
	StyleSheetCellStylesCellStyleTagName                          = "cellStyle"
	StyleSheetCellStylesCellStyleNameAttrName                     = "name"
	StyleSheetCellStylesCellStyleXfIdAttrName                     = "xfId"
	StyleSheetCellStylesCellStyleBuiltinIdAttrName                = "builtinId"
	StyleSheetCellStylesCellStyleILevelAttrName                   = "iLevel"
	StyleSheetCellStylesCellStyleHiddenAttrName                   = "hidden"
	StyleSheetCellStylesCellStyleCustomBuiltinAttrName            = "customBuiltin"
	StyleSheetDxfsTagName                                         = "dxfs"
	StyleSheetDxfsCountAttrName                                   = "count"
	StyleSheetDxfsDxfTagName                                      = "dxf"
	StyleSheetTableStylesTagName                                  = "tableStyles"
	StyleSheetTableStylesCountAttrName                            = "count"
	StyleSheetTableStylesDefaultTableStyleAttrName                = "defaultTableStyle"
	StyleSheetTableStylesDefaultPivotStyleAttrName                = "defaultPivotStyle"
	StyleSheetTableStylesTableStyleTagName                        = "tableStyle"
	StyleSheetTableStylesTableStyleNameAttrName                   = "name"
	StyleSheetTableStylesTableStylePivotAttrName                  = "pivot"
	StyleSheetTableStylesTableStyleTableAttrName                  = "table"
	StyleSheetTableStylesTableStyleCountAttrName                  = "count"
	StyleSheetTableStylesTableStyleTableStyleElementTagName       = "tableStyleElement"
	StyleSheetTableStylesTableStyleTableStyleElementTypeAttrName  = "type"
	StyleSheetTableStylesTableStyleTableStyleElementSizeAttrName  = "size"
	StyleSheetTableStylesTableStyleTableStyleElementDxfIdAttrName = "dxfId"
	StyleSheetColorsTagName                                       = "colors"
	StyleSheetColorsIndexedColorsTagName                          = "indexedColors"
	StyleSheetColorsIndexedColorsRgbColorTagName                  = "rgbColor"
	StyleSheetColorsIndexedColorsRgbColorRgbAttrName              = "rgb"
	StyleSheetColorsMruColorsTagName                              = "mruColors"
)

func (xo *StyleSheet) Name() string {
	return StyleSheetTagName
}

func (xo *StyleSheet) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheet) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.numFmts; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fonts; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fills; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.borders; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.cellStyleXfs; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.cellXfs; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.cellStyles; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.dxfs; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tableStyles; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.colors; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheet) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheet) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheet) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheet) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheet) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheet) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheet) HasCharData() bool {
	return false
}

func (xo *StyleSheet) CharData() string {
	return ""
}

func (xo *StyleSheet) SetCharData(charData string) {
}

func (xo *StyleSheet) HasChildren() bool {
	return true
}

func (xo *StyleSheet) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetNumFmtsTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.numFmts != nil {
			ch0 <- xo.numFmts
		}
	}()

	name1 := StyleSheetFontsTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.fonts != nil {
			ch1 <- xo.fonts
		}
	}()

	name2 := StyleSheetFillsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.fills != nil {
			ch2 <- xo.fills
		}
	}()

	name3 := StyleSheetBordersTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.borders != nil {
			ch3 <- xo.borders
		}
	}()

	name4 := StyleSheetCellStyleXfsTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.cellStyleXfs != nil {
			ch4 <- xo.cellStyleXfs
		}
	}()

	name5 := StyleSheetCellXfsTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.cellXfs != nil {
			ch5 <- xo.cellXfs
		}
	}()

	name6 := StyleSheetCellStylesTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.cellStyles != nil {
			ch6 <- xo.cellStyles
		}
	}()

	name7 := StyleSheetDxfsTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.dxfs != nil {
			ch7 <- xo.dxfs
		}
	}()

	name8 := StyleSheetTableStylesTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.tableStyles != nil {
			ch8 <- xo.tableStyles
		}
	}()

	name9 := StyleSheetColorsTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.colors != nil {
			ch9 <- xo.colors
		}
	}()

	name10 := ExtLstTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.extLst != nil {
			ch10 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
		&NamedChannel{Name: name6, Channel: ch6},
		&NamedChannel{Name: name7, Channel: ch7},
		&NamedChannel{Name: name8, Channel: ch8},
		&NamedChannel{Name: name9, Channel: ch9},
		&NamedChannel{Name: name10, Channel: ch10},
	}
}

func (xo *StyleSheet) Child(name string) Element {
	switch name {
	case StyleSheetNumFmtsTagName:
		return xo.numFmts
	case StyleSheetFontsTagName:
		return xo.fonts
	case StyleSheetFillsTagName:
		return xo.fills
	case StyleSheetBordersTagName:
		return xo.borders
	case StyleSheetCellStyleXfsTagName:
		return xo.cellStyleXfs
	case StyleSheetCellXfsTagName:
		return xo.cellXfs
	case StyleSheetCellStylesTagName:
		return xo.cellStyles
	case StyleSheetDxfsTagName:
		return xo.dxfs
	case StyleSheetTableStylesTagName:
		return xo.tableStyles
	case StyleSheetColorsTagName:
		return xo.colors
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *StyleSheet) NewChild(name string) Element {
	switch name {
	case StyleSheetNumFmtsTagName:
		xo.numFmts = &StyleSheetNumFmts{}
		return xo.numFmts
	case StyleSheetFontsTagName:
		xo.fonts = &StyleSheetFonts{}
		return xo.fonts
	case StyleSheetFillsTagName:
		xo.fills = &StyleSheetFills{}
		return xo.fills
	case StyleSheetBordersTagName:
		xo.borders = &StyleSheetBorders{}
		return xo.borders
	case StyleSheetCellStyleXfsTagName:
		xo.cellStyleXfs = &StyleSheetCellStyleXfs{}
		return xo.cellStyleXfs
	case StyleSheetCellXfsTagName:
		xo.cellXfs = &StyleSheetCellXfs{}
		return xo.cellXfs
	case StyleSheetCellStylesTagName:
		xo.cellStyles = &StyleSheetCellStyles{}
		return xo.cellStyles
	case StyleSheetDxfsTagName:
		xo.dxfs = &StyleSheetDxfs{}
		return xo.dxfs
	case StyleSheetTableStylesTagName:
		xo.tableStyles = &StyleSheetTableStyles{}
		return xo.tableStyles
	case StyleSheetColorsTagName:
		xo.colors = &StyleSheetColors{}
		return xo.colors
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *StyleSheet) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheet) NumFmts() *StyleSheetNumFmts {
	return xo.numFmts
}

func (xo *StyleSheet) NewNumFmts() *StyleSheetNumFmts {
	cxo := &StyleSheetNumFmts{nameSpace: xo.nameSpace}
	xo.numFmts = cxo
	return cxo
}

func (xo *StyleSheet) DeleteNumFmts() {
	xo.numFmts = nil
}

func (xo *StyleSheet) Fonts() *StyleSheetFonts {
	return xo.fonts
}

func (xo *StyleSheet) NewFonts() *StyleSheetFonts {
	cxo := &StyleSheetFonts{nameSpace: xo.nameSpace}
	xo.fonts = cxo
	return cxo
}

func (xo *StyleSheet) DeleteFonts() {
	xo.fonts = nil
}

func (xo *StyleSheet) Fills() *StyleSheetFills {
	return xo.fills
}

func (xo *StyleSheet) NewFills() *StyleSheetFills {
	cxo := &StyleSheetFills{nameSpace: xo.nameSpace}
	xo.fills = cxo
	return cxo
}

func (xo *StyleSheet) DeleteFills() {
	xo.fills = nil
}

func (xo *StyleSheet) Borders() *StyleSheetBorders {
	return xo.borders
}

func (xo *StyleSheet) NewBorders() *StyleSheetBorders {
	cxo := &StyleSheetBorders{nameSpace: xo.nameSpace}
	xo.borders = cxo
	return cxo
}

func (xo *StyleSheet) DeleteBorders() {
	xo.borders = nil
}

func (xo *StyleSheet) CellStyleXfs() *StyleSheetCellStyleXfs {
	return xo.cellStyleXfs
}

func (xo *StyleSheet) NewCellStyleXfs() *StyleSheetCellStyleXfs {
	cxo := &StyleSheetCellStyleXfs{nameSpace: xo.nameSpace}
	xo.cellStyleXfs = cxo
	return cxo
}

func (xo *StyleSheet) DeleteCellStyleXfs() {
	xo.cellStyleXfs = nil
}

func (xo *StyleSheet) CellXfs() *StyleSheetCellXfs {
	return xo.cellXfs
}

func (xo *StyleSheet) NewCellXfs() *StyleSheetCellXfs {
	cxo := &StyleSheetCellXfs{nameSpace: xo.nameSpace}
	xo.cellXfs = cxo
	return cxo
}

func (xo *StyleSheet) DeleteCellXfs() {
	xo.cellXfs = nil
}

func (xo *StyleSheet) CellStyles() *StyleSheetCellStyles {
	return xo.cellStyles
}

func (xo *StyleSheet) NewCellStyles() *StyleSheetCellStyles {
	cxo := &StyleSheetCellStyles{nameSpace: xo.nameSpace}
	xo.cellStyles = cxo
	return cxo
}

func (xo *StyleSheet) DeleteCellStyles() {
	xo.cellStyles = nil
}

func (xo *StyleSheet) Dxfs() *StyleSheetDxfs {
	return xo.dxfs
}

func (xo *StyleSheet) NewDxfs() *StyleSheetDxfs {
	cxo := &StyleSheetDxfs{nameSpace: xo.nameSpace}
	xo.dxfs = cxo
	return cxo
}

func (xo *StyleSheet) DeleteDxfs() {
	xo.dxfs = nil
}

func (xo *StyleSheet) TableStyles() *StyleSheetTableStyles {
	return xo.tableStyles
}

func (xo *StyleSheet) NewTableStyles() *StyleSheetTableStyles {
	cxo := &StyleSheetTableStyles{nameSpace: xo.nameSpace}
	xo.tableStyles = cxo
	return cxo
}

func (xo *StyleSheet) DeleteTableStyles() {
	xo.tableStyles = nil
}

func (xo *StyleSheet) Colors() *StyleSheetColors {
	return xo.colors
}

func (xo *StyleSheet) NewColors() *StyleSheetColors {
	cxo := &StyleSheetColors{nameSpace: xo.nameSpace}
	xo.colors = cxo
	return cxo
}

func (xo *StyleSheet) DeleteColors() {
	xo.colors = nil
}

func (xo *StyleSheet) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *StyleSheet) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *StyleSheet) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *StyleSheetNumFmts) Name() string {
	return StyleSheetNumFmtsTagName
}

func (xo *StyleSheetNumFmts) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetNumFmts) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.numFmts {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetNumFmts) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetNumFmts) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetNumFmts) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetNumFmts) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetNumFmts) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetNumFmts) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetNumFmts) GetCount() string {
	name := xml.Name{Local: StyleSheetNumFmtsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetNumFmts) SetCount(value string) {
	name := xml.Name{Local: StyleSheetNumFmtsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetNumFmts) RemoveCount() {
	name := xml.Name{Local: StyleSheetNumFmtsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetNumFmts) HasCharData() bool {
	return false
}

func (xo *StyleSheetNumFmts) CharData() string {
	return ""
}

func (xo *StyleSheetNumFmts) SetCharData(charData string) {
}

func (xo *StyleSheetNumFmts) HasChildren() bool {
	return true
}

func (xo *StyleSheetNumFmts) ReadNamedChildren() []*NamedChannel {
	name0 := NumFmtTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.numFmts {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetNumFmts) Child(name string) Element {
	switch name {
	case NumFmtTagName:
		if len(xo.numFmts) > 0 {
			return xo.numFmts[0]
		}
	}

	return nil
}

func (xo *StyleSheetNumFmts) NewChild(name string) Element {
	switch name {
	case NumFmtTagName:
		cxo := &NumFmt{}
		xo.numFmts = append(xo.numFmts, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetNumFmts) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetNumFmts) NumFmts() []*NumFmt {
	return xo.numFmts
}

func (xo *StyleSheetNumFmts) NewNumFmt() *NumFmt {
	cxo := &NumFmt{nameSpace: xo.nameSpace}
	xo.numFmts = append(xo.numFmts, cxo)
	return cxo
}

func (xo *StyleSheetNumFmts) UpdateNumFmts(cxos []*NumFmt) {
	xo.numFmts = cxos
}

func (xo *StyleSheetFonts) Name() string {
	return StyleSheetFontsTagName
}

func (xo *StyleSheetFonts) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetFonts) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.fonts {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetFonts) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetFonts) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetFonts) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetFonts) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetFonts) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetFonts) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetFonts) GetCount() string {
	name := xml.Name{Local: StyleSheetFontsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetFonts) SetCount(value string) {
	name := xml.Name{Local: StyleSheetFontsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetFonts) RemoveCount() {
	name := xml.Name{Local: StyleSheetFontsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetFonts) HasCharData() bool {
	return false
}

func (xo *StyleSheetFonts) CharData() string {
	return ""
}

func (xo *StyleSheetFonts) SetCharData(charData string) {
}

func (xo *StyleSheetFonts) HasChildren() bool {
	return true
}

func (xo *StyleSheetFonts) ReadNamedChildren() []*NamedChannel {
	name0 := FontTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.fonts {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetFonts) Child(name string) Element {
	switch name {
	case FontTagName:
		if len(xo.fonts) > 0 {
			return xo.fonts[0]
		}
	}

	return nil
}

func (xo *StyleSheetFonts) NewChild(name string) Element {
	switch name {
	case FontTagName:
		cxo := &Font{}
		xo.fonts = append(xo.fonts, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetFonts) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetFonts) Fonts() []*Font {
	return xo.fonts
}

func (xo *StyleSheetFonts) NewFont() *Font {
	cxo := &Font{nameSpace: xo.nameSpace}
	xo.fonts = append(xo.fonts, cxo)
	return cxo
}

func (xo *StyleSheetFonts) UpdateFonts(cxos []*Font) {
	xo.fonts = cxos
}

func (xo *StyleSheetFills) Name() string {
	return StyleSheetFillsTagName
}

func (xo *StyleSheetFills) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetFills) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.fills {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetFills) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetFills) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetFills) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetFills) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetFills) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetFills) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetFills) GetCount() string {
	name := xml.Name{Local: StyleSheetFillsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetFills) SetCount(value string) {
	name := xml.Name{Local: StyleSheetFillsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetFills) RemoveCount() {
	name := xml.Name{Local: StyleSheetFillsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetFills) HasCharData() bool {
	return false
}

func (xo *StyleSheetFills) CharData() string {
	return ""
}

func (xo *StyleSheetFills) SetCharData(charData string) {
}

func (xo *StyleSheetFills) HasChildren() bool {
	return true
}

func (xo *StyleSheetFills) ReadNamedChildren() []*NamedChannel {
	name0 := FillTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.fills {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetFills) Child(name string) Element {
	switch name {
	case FillTagName:
		if len(xo.fills) > 0 {
			return xo.fills[0]
		}
	}

	return nil
}

func (xo *StyleSheetFills) NewChild(name string) Element {
	switch name {
	case FillTagName:
		cxo := &Fill{}
		xo.fills = append(xo.fills, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetFills) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetFills) Fills() []*Fill {
	return xo.fills
}

func (xo *StyleSheetFills) NewFill() *Fill {
	cxo := &Fill{nameSpace: xo.nameSpace}
	xo.fills = append(xo.fills, cxo)
	return cxo
}

func (xo *StyleSheetFills) UpdateFills(cxos []*Fill) {
	xo.fills = cxos
}

func (xo *StyleSheetBorders) Name() string {
	return StyleSheetBordersTagName
}

func (xo *StyleSheetBorders) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetBorders) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.borders {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetBorders) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetBorders) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetBorders) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetBorders) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetBorders) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetBorders) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetBorders) GetCount() string {
	name := xml.Name{Local: StyleSheetBordersCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetBorders) SetCount(value string) {
	name := xml.Name{Local: StyleSheetBordersCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetBorders) RemoveCount() {
	name := xml.Name{Local: StyleSheetBordersCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetBorders) HasCharData() bool {
	return false
}

func (xo *StyleSheetBorders) CharData() string {
	return ""
}

func (xo *StyleSheetBorders) SetCharData(charData string) {
}

func (xo *StyleSheetBorders) HasChildren() bool {
	return true
}

func (xo *StyleSheetBorders) ReadNamedChildren() []*NamedChannel {
	name0 := BorderTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.borders {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetBorders) Child(name string) Element {
	switch name {
	case BorderTagName:
		if len(xo.borders) > 0 {
			return xo.borders[0]
		}
	}

	return nil
}

func (xo *StyleSheetBorders) NewChild(name string) Element {
	switch name {
	case BorderTagName:
		cxo := &Border{}
		xo.borders = append(xo.borders, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetBorders) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetBorders) Borders() []*Border {
	return xo.borders
}

func (xo *StyleSheetBorders) NewBorder() *Border {
	cxo := &Border{nameSpace: xo.nameSpace}
	xo.borders = append(xo.borders, cxo)
	return cxo
}

func (xo *StyleSheetBorders) UpdateBorders(cxos []*Border) {
	xo.borders = cxos
}

func (xo *StyleSheetCellStyleXfs) Name() string {
	return StyleSheetCellStyleXfsTagName
}

func (xo *StyleSheetCellStyleXfs) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetCellStyleXfs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.xfs {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetCellStyleXfs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetCellStyleXfs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetCellStyleXfs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetCellStyleXfs) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetCellStyleXfs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetCellStyleXfs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetCellStyleXfs) GetCount() string {
	name := xml.Name{Local: StyleSheetCellStyleXfsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStyleXfs) SetCount(value string) {
	name := xml.Name{Local: StyleSheetCellStyleXfsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStyleXfs) RemoveCount() {
	name := xml.Name{Local: StyleSheetCellStyleXfsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStyleXfs) HasCharData() bool {
	return false
}

func (xo *StyleSheetCellStyleXfs) CharData() string {
	return ""
}

func (xo *StyleSheetCellStyleXfs) SetCharData(charData string) {
}

func (xo *StyleSheetCellStyleXfs) HasChildren() bool {
	return true
}

func (xo *StyleSheetCellStyleXfs) ReadNamedChildren() []*NamedChannel {
	name0 := XfTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.xfs {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetCellStyleXfs) Child(name string) Element {
	switch name {
	case XfTagName:
		if len(xo.xfs) > 0 {
			return xo.xfs[0]
		}
	}

	return nil
}

func (xo *StyleSheetCellStyleXfs) NewChild(name string) Element {
	switch name {
	case XfTagName:
		cxo := &Xf{}
		xo.xfs = append(xo.xfs, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetCellStyleXfs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetCellStyleXfs) Xfs() []*Xf {
	return xo.xfs
}

func (xo *StyleSheetCellStyleXfs) NewXf() *Xf {
	cxo := &Xf{nameSpace: xo.nameSpace}
	xo.xfs = append(xo.xfs, cxo)
	return cxo
}

func (xo *StyleSheetCellStyleXfs) UpdateXfs(cxos []*Xf) {
	xo.xfs = cxos
}

func (xo *StyleSheetCellXfs) Name() string {
	return StyleSheetCellXfsTagName
}

func (xo *StyleSheetCellXfs) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetCellXfs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.xfs {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetCellXfs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetCellXfs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetCellXfs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetCellXfs) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetCellXfs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetCellXfs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetCellXfs) GetCount() string {
	name := xml.Name{Local: StyleSheetCellXfsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellXfs) SetCount(value string) {
	name := xml.Name{Local: StyleSheetCellXfsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellXfs) RemoveCount() {
	name := xml.Name{Local: StyleSheetCellXfsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellXfs) HasCharData() bool {
	return false
}

func (xo *StyleSheetCellXfs) CharData() string {
	return ""
}

func (xo *StyleSheetCellXfs) SetCharData(charData string) {
}

func (xo *StyleSheetCellXfs) HasChildren() bool {
	return true
}

func (xo *StyleSheetCellXfs) ReadNamedChildren() []*NamedChannel {
	name0 := XfTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.xfs {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetCellXfs) Child(name string) Element {
	switch name {
	case XfTagName:
		if len(xo.xfs) > 0 {
			return xo.xfs[0]
		}
	}

	return nil
}

func (xo *StyleSheetCellXfs) NewChild(name string) Element {
	switch name {
	case XfTagName:
		cxo := &Xf{}
		xo.xfs = append(xo.xfs, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetCellXfs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetCellXfs) Xfs() []*Xf {
	return xo.xfs
}

func (xo *StyleSheetCellXfs) NewXf() *Xf {
	cxo := &Xf{nameSpace: xo.nameSpace}
	xo.xfs = append(xo.xfs, cxo)
	return cxo
}

func (xo *StyleSheetCellXfs) UpdateXfs(cxos []*Xf) {
	xo.xfs = cxos
}

func (xo *StyleSheetCellStyles) Name() string {
	return StyleSheetCellStylesTagName
}

func (xo *StyleSheetCellStyles) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetCellStyles) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.cellStyles {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetCellStyles) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetCellStyles) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetCellStyles) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetCellStyles) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetCellStyles) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetCellStyles) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetCellStyles) GetCount() string {
	name := xml.Name{Local: StyleSheetCellStylesCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStyles) SetCount(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStyles) RemoveCount() {
	name := xml.Name{Local: StyleSheetCellStylesCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStyles) HasCharData() bool {
	return false
}

func (xo *StyleSheetCellStyles) CharData() string {
	return ""
}

func (xo *StyleSheetCellStyles) SetCharData(charData string) {
}

func (xo *StyleSheetCellStyles) HasChildren() bool {
	return true
}

func (xo *StyleSheetCellStyles) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetCellStylesCellStyleTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.cellStyles {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetCellStyles) Child(name string) Element {
	switch name {
	case StyleSheetCellStylesCellStyleTagName:
		if len(xo.cellStyles) > 0 {
			return xo.cellStyles[0]
		}
	}

	return nil
}

func (xo *StyleSheetCellStyles) NewChild(name string) Element {
	switch name {
	case StyleSheetCellStylesCellStyleTagName:
		cxo := &StyleSheetCellStylesCellStyle{}
		xo.cellStyles = append(xo.cellStyles, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetCellStyles) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetCellStyles) CellStyles() []*StyleSheetCellStylesCellStyle {
	return xo.cellStyles
}

func (xo *StyleSheetCellStyles) NewCellStyle() *StyleSheetCellStylesCellStyle {
	cxo := &StyleSheetCellStylesCellStyle{nameSpace: xo.nameSpace}
	xo.cellStyles = append(xo.cellStyles, cxo)
	return cxo
}

func (xo *StyleSheetCellStyles) UpdateCellStyles(cxos []*StyleSheetCellStylesCellStyle) {
	xo.cellStyles = cxos
}

func (xo *StyleSheetCellStylesCellStyle) Name() string {
	return StyleSheetCellStylesCellStyleTagName
}

func (xo *StyleSheetCellStylesCellStyle) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetCellStylesCellStyle) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetCellStylesCellStyle) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetCellStylesCellStyle) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetCellStylesCellStyle) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetCellStylesCellStyle) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetCellStylesCellStyle) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetCellStylesCellStyle) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetCellStylesCellStyle) GetName() string {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) SetName(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStylesCellStyle) RemoveName() {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) GetXfId() string {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleXfIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) SetXfId(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleXfIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStylesCellStyle) RemoveXfId() {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleXfIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) GetBuiltinId() string {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleBuiltinIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) SetBuiltinId(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleBuiltinIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStylesCellStyle) RemoveBuiltinId() {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleBuiltinIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) GetILevel() string {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleILevelAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) SetILevel(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleILevelAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStylesCellStyle) RemoveILevel() {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleILevelAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) GetHidden() string {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) SetHidden(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStylesCellStyle) RemoveHidden() {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleHiddenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) GetCustomBuiltin() string {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleCustomBuiltinAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) SetCustomBuiltin(value string) {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleCustomBuiltinAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetCellStylesCellStyle) RemoveCustomBuiltin() {
	name := xml.Name{Local: StyleSheetCellStylesCellStyleCustomBuiltinAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetCellStylesCellStyle) HasCharData() bool {
	return false
}

func (xo *StyleSheetCellStylesCellStyle) CharData() string {
	return ""
}

func (xo *StyleSheetCellStylesCellStyle) SetCharData(charData string) {
}

func (xo *StyleSheetCellStylesCellStyle) HasChildren() bool {
	return true
}

func (xo *StyleSheetCellStylesCellStyle) ReadNamedChildren() []*NamedChannel {
	name0 := ExtLstTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.extLst != nil {
			ch0 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetCellStylesCellStyle) Child(name string) Element {
	switch name {
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *StyleSheetCellStylesCellStyle) NewChild(name string) Element {
	switch name {
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *StyleSheetCellStylesCellStyle) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetCellStylesCellStyle) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *StyleSheetCellStylesCellStyle) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *StyleSheetCellStylesCellStyle) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *StyleSheetDxfs) Name() string {
	return StyleSheetDxfsTagName
}

func (xo *StyleSheetDxfs) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetDxfs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.dxfs {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetDxfs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetDxfs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetDxfs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetDxfs) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetDxfs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetDxfs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetDxfs) GetCount() string {
	name := xml.Name{Local: StyleSheetDxfsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetDxfs) SetCount(value string) {
	name := xml.Name{Local: StyleSheetDxfsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetDxfs) RemoveCount() {
	name := xml.Name{Local: StyleSheetDxfsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetDxfs) HasCharData() bool {
	return false
}

func (xo *StyleSheetDxfs) CharData() string {
	return ""
}

func (xo *StyleSheetDxfs) SetCharData(charData string) {
}

func (xo *StyleSheetDxfs) HasChildren() bool {
	return true
}

func (xo *StyleSheetDxfs) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetDxfsDxfTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.dxfs {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetDxfs) Child(name string) Element {
	switch name {
	case StyleSheetDxfsDxfTagName:
		if len(xo.dxfs) > 0 {
			return xo.dxfs[0]
		}
	}

	return nil
}

func (xo *StyleSheetDxfs) NewChild(name string) Element {
	switch name {
	case StyleSheetDxfsDxfTagName:
		cxo := &StyleSheetDxfsDxf{}
		xo.dxfs = append(xo.dxfs, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetDxfs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetDxfs) Dxfs() []*StyleSheetDxfsDxf {
	return xo.dxfs
}

func (xo *StyleSheetDxfs) NewDxf() *StyleSheetDxfsDxf {
	cxo := &StyleSheetDxfsDxf{nameSpace: xo.nameSpace}
	xo.dxfs = append(xo.dxfs, cxo)
	return cxo
}

func (xo *StyleSheetDxfs) UpdateDxfs(cxos []*StyleSheetDxfsDxf) {
	xo.dxfs = cxos
}

func (xo *StyleSheetDxfsDxf) Name() string {
	return StyleSheetDxfsDxfTagName
}

func (xo *StyleSheetDxfsDxf) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetDxfsDxf) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.font; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.numFmt; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alignment; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.border; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.protection; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetDxfsDxf) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetDxfsDxf) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetDxfsDxf) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetDxfsDxf) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetDxfsDxf) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetDxfsDxf) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetDxfsDxf) HasCharData() bool {
	return false
}

func (xo *StyleSheetDxfsDxf) CharData() string {
	return ""
}

func (xo *StyleSheetDxfsDxf) SetCharData(charData string) {
}

func (xo *StyleSheetDxfsDxf) HasChildren() bool {
	return true
}

func (xo *StyleSheetDxfsDxf) ReadNamedChildren() []*NamedChannel {
	name0 := FontTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.font != nil {
			ch0 <- xo.font
		}
	}()

	name1 := NumFmtTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.numFmt != nil {
			ch1 <- xo.numFmt
		}
	}()

	name2 := FillTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.fill != nil {
			ch2 <- xo.fill
		}
	}()

	name3 := AlignmentTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.alignment != nil {
			ch3 <- xo.alignment
		}
	}()

	name4 := BorderTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.border != nil {
			ch4 <- xo.border
		}
	}()

	name5 := ProtectionTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.protection != nil {
			ch5 <- xo.protection
		}
	}()

	name6 := ExtLstTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.extLst != nil {
			ch6 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
		&NamedChannel{Name: name6, Channel: ch6},
	}
}

func (xo *StyleSheetDxfsDxf) Child(name string) Element {
	switch name {
	case FontTagName:
		return xo.font
	case NumFmtTagName:
		return xo.numFmt
	case FillTagName:
		return xo.fill
	case AlignmentTagName:
		return xo.alignment
	case BorderTagName:
		return xo.border
	case ProtectionTagName:
		return xo.protection
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *StyleSheetDxfsDxf) NewChild(name string) Element {
	switch name {
	case FontTagName:
		xo.font = &Font{}
		return xo.font
	case NumFmtTagName:
		xo.numFmt = &NumFmt{}
		return xo.numFmt
	case FillTagName:
		xo.fill = &Fill{}
		return xo.fill
	case AlignmentTagName:
		xo.alignment = &Alignment{}
		return xo.alignment
	case BorderTagName:
		xo.border = &Border{}
		return xo.border
	case ProtectionTagName:
		xo.protection = &Protection{}
		return xo.protection
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *StyleSheetDxfsDxf) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetDxfsDxf) Font() *Font {
	return xo.font
}

func (xo *StyleSheetDxfsDxf) NewFont() *Font {
	cxo := &Font{nameSpace: xo.nameSpace}
	xo.font = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteFont() {
	xo.font = nil
}

func (xo *StyleSheetDxfsDxf) NumFmt() *NumFmt {
	return xo.numFmt
}

func (xo *StyleSheetDxfsDxf) NewNumFmt() *NumFmt {
	cxo := &NumFmt{nameSpace: xo.nameSpace}
	xo.numFmt = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteNumFmt() {
	xo.numFmt = nil
}

func (xo *StyleSheetDxfsDxf) Fill() *Fill {
	return xo.fill
}

func (xo *StyleSheetDxfsDxf) NewFill() *Fill {
	cxo := &Fill{nameSpace: xo.nameSpace}
	xo.fill = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteFill() {
	xo.fill = nil
}

func (xo *StyleSheetDxfsDxf) Alignment() *Alignment {
	return xo.alignment
}

func (xo *StyleSheetDxfsDxf) NewAlignment() *Alignment {
	cxo := &Alignment{nameSpace: xo.nameSpace}
	xo.alignment = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteAlignment() {
	xo.alignment = nil
}

func (xo *StyleSheetDxfsDxf) Border() *Border {
	return xo.border
}

func (xo *StyleSheetDxfsDxf) NewBorder() *Border {
	cxo := &Border{nameSpace: xo.nameSpace}
	xo.border = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteBorder() {
	xo.border = nil
}

func (xo *StyleSheetDxfsDxf) Protection() *Protection {
	return xo.protection
}

func (xo *StyleSheetDxfsDxf) NewProtection() *Protection {
	cxo := &Protection{nameSpace: xo.nameSpace}
	xo.protection = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteProtection() {
	xo.protection = nil
}

func (xo *StyleSheetDxfsDxf) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *StyleSheetDxfsDxf) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *StyleSheetDxfsDxf) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *StyleSheetTableStyles) Name() string {
	return StyleSheetTableStylesTagName
}

func (xo *StyleSheetTableStyles) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetTableStyles) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.tableStyles {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetTableStyles) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetTableStyles) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetTableStyles) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetTableStyles) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetTableStyles) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetTableStyles) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetTableStyles) GetCount() string {
	name := xml.Name{Local: StyleSheetTableStylesCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStyles) SetCount(value string) {
	name := xml.Name{Local: StyleSheetTableStylesCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStyles) RemoveCount() {
	name := xml.Name{Local: StyleSheetTableStylesCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStyles) GetDefaultTableStyle() string {
	name := xml.Name{Local: StyleSheetTableStylesDefaultTableStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStyles) SetDefaultTableStyle(value string) {
	name := xml.Name{Local: StyleSheetTableStylesDefaultTableStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStyles) RemoveDefaultTableStyle() {
	name := xml.Name{Local: StyleSheetTableStylesDefaultTableStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStyles) GetDefaultPivotStyle() string {
	name := xml.Name{Local: StyleSheetTableStylesDefaultPivotStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStyles) SetDefaultPivotStyle(value string) {
	name := xml.Name{Local: StyleSheetTableStylesDefaultPivotStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStyles) RemoveDefaultPivotStyle() {
	name := xml.Name{Local: StyleSheetTableStylesDefaultPivotStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStyles) HasCharData() bool {
	return false
}

func (xo *StyleSheetTableStyles) CharData() string {
	return ""
}

func (xo *StyleSheetTableStyles) SetCharData(charData string) {
}

func (xo *StyleSheetTableStyles) HasChildren() bool {
	return true
}

func (xo *StyleSheetTableStyles) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetTableStylesTableStyleTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.tableStyles {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetTableStyles) Child(name string) Element {
	switch name {
	case StyleSheetTableStylesTableStyleTagName:
		if len(xo.tableStyles) > 0 {
			return xo.tableStyles[0]
		}
	}

	return nil
}

func (xo *StyleSheetTableStyles) NewChild(name string) Element {
	switch name {
	case StyleSheetTableStylesTableStyleTagName:
		cxo := &StyleSheetTableStylesTableStyle{}
		xo.tableStyles = append(xo.tableStyles, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetTableStyles) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetTableStyles) TableStyles() []*StyleSheetTableStylesTableStyle {
	return xo.tableStyles
}

func (xo *StyleSheetTableStyles) NewTableStyle() *StyleSheetTableStylesTableStyle {
	cxo := &StyleSheetTableStylesTableStyle{nameSpace: xo.nameSpace}
	xo.tableStyles = append(xo.tableStyles, cxo)
	return cxo
}

func (xo *StyleSheetTableStyles) UpdateTableStyles(cxos []*StyleSheetTableStylesTableStyle) {
	xo.tableStyles = cxos
}

func (xo *StyleSheetTableStylesTableStyle) Name() string {
	return StyleSheetTableStylesTableStyleTagName
}

func (xo *StyleSheetTableStylesTableStyle) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetTableStylesTableStyle) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.tableStyleElements {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetTableStylesTableStyle) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetTableStylesTableStyle) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetTableStylesTableStyle) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetTableStylesTableStyle) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetTableStylesTableStyle) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetTableStylesTableStyle) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetTableStylesTableStyle) GetName() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) SetName(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyle) RemoveName() {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) GetPivot() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStylePivotAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) SetPivot(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStylePivotAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyle) RemovePivot() {
	name := xml.Name{Local: StyleSheetTableStylesTableStylePivotAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) GetTable() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) SetTable(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyle) RemoveTable() {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) GetCount() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) SetCount(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyle) RemoveCount() {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyle) HasCharData() bool {
	return false
}

func (xo *StyleSheetTableStylesTableStyle) CharData() string {
	return ""
}

func (xo *StyleSheetTableStylesTableStyle) SetCharData(charData string) {
}

func (xo *StyleSheetTableStylesTableStyle) HasChildren() bool {
	return true
}

func (xo *StyleSheetTableStylesTableStyle) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetTableStylesTableStyleTableStyleElementTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.tableStyleElements {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetTableStylesTableStyle) Child(name string) Element {
	switch name {
	case StyleSheetTableStylesTableStyleTableStyleElementTagName:
		if len(xo.tableStyleElements) > 0 {
			return xo.tableStyleElements[0]
		}
	}

	return nil
}

func (xo *StyleSheetTableStylesTableStyle) NewChild(name string) Element {
	switch name {
	case StyleSheetTableStylesTableStyleTableStyleElementTagName:
		cxo := &StyleSheetTableStylesTableStyleTableStyleElement{}
		xo.tableStyleElements = append(xo.tableStyleElements, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetTableStylesTableStyle) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetTableStylesTableStyle) TableStyleElements() []*StyleSheetTableStylesTableStyleTableStyleElement {
	return xo.tableStyleElements
}

func (xo *StyleSheetTableStylesTableStyle) NewTableStyleElement() *StyleSheetTableStylesTableStyleTableStyleElement {
	cxo := &StyleSheetTableStylesTableStyleTableStyleElement{nameSpace: xo.nameSpace}
	xo.tableStyleElements = append(xo.tableStyleElements, cxo)
	return cxo
}

func (xo *StyleSheetTableStylesTableStyle) UpdateTableStyleElements(cxos []*StyleSheetTableStylesTableStyleTableStyleElement) {
	xo.tableStyleElements = cxos
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) Name() string {
	return StyleSheetTableStylesTableStyleTableStyleElementTagName
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) GetType() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetType(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) RemoveType() {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) GetSize() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementSizeAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetSize(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementSizeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) RemoveSize() {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementSizeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) GetDxfId() string {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementDxfIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetDxfId(value string) {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementDxfIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) RemoveDxfId() {
	name := xml.Name{Local: StyleSheetTableStylesTableStyleTableStyleElementDxfIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) HasCharData() bool {
	return false
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) CharData() string {
	return ""
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) SetCharData(charData string) {
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) HasChildren() bool {
	return false
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) Child(name string) Element {
	return nil
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) NewChild(name string) Element {
	return nil
}

func (xo *StyleSheetTableStylesTableStyleTableStyleElement) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetColors) Name() string {
	return StyleSheetColorsTagName
}

func (xo *StyleSheetColors) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetColors) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.indexedColors; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.mruColors; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetColors) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetColors) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetColors) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetColors) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetColors) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetColors) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetColors) HasCharData() bool {
	return false
}

func (xo *StyleSheetColors) CharData() string {
	return ""
}

func (xo *StyleSheetColors) SetCharData(charData string) {
}

func (xo *StyleSheetColors) HasChildren() bool {
	return true
}

func (xo *StyleSheetColors) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetColorsIndexedColorsTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.indexedColors != nil {
			ch0 <- xo.indexedColors
		}
	}()

	name1 := StyleSheetColorsMruColorsTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.mruColors != nil {
			ch1 <- xo.mruColors
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *StyleSheetColors) Child(name string) Element {
	switch name {
	case StyleSheetColorsIndexedColorsTagName:
		return xo.indexedColors
	case StyleSheetColorsMruColorsTagName:
		return xo.mruColors
	}

	return nil
}

func (xo *StyleSheetColors) NewChild(name string) Element {
	switch name {
	case StyleSheetColorsIndexedColorsTagName:
		xo.indexedColors = &StyleSheetColorsIndexedColors{}
		return xo.indexedColors
	case StyleSheetColorsMruColorsTagName:
		xo.mruColors = &StyleSheetColorsMruColors{}
		return xo.mruColors
	}

	return nil
}

func (xo *StyleSheetColors) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetColors) IndexedColors() *StyleSheetColorsIndexedColors {
	return xo.indexedColors
}

func (xo *StyleSheetColors) NewIndexedColors() *StyleSheetColorsIndexedColors {
	cxo := &StyleSheetColorsIndexedColors{nameSpace: xo.nameSpace}
	xo.indexedColors = cxo
	return cxo
}

func (xo *StyleSheetColors) DeleteIndexedColors() {
	xo.indexedColors = nil
}

func (xo *StyleSheetColors) MruColors() *StyleSheetColorsMruColors {
	return xo.mruColors
}

func (xo *StyleSheetColors) NewMruColors() *StyleSheetColorsMruColors {
	cxo := &StyleSheetColorsMruColors{nameSpace: xo.nameSpace}
	xo.mruColors = cxo
	return cxo
}

func (xo *StyleSheetColors) DeleteMruColors() {
	xo.mruColors = nil
}

func (xo *StyleSheetColorsIndexedColors) Name() string {
	return StyleSheetColorsIndexedColorsTagName
}

func (xo *StyleSheetColorsIndexedColors) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetColorsIndexedColors) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.rgbColors {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetColorsIndexedColors) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetColorsIndexedColors) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetColorsIndexedColors) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetColorsIndexedColors) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetColorsIndexedColors) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetColorsIndexedColors) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetColorsIndexedColors) HasCharData() bool {
	return false
}

func (xo *StyleSheetColorsIndexedColors) CharData() string {
	return ""
}

func (xo *StyleSheetColorsIndexedColors) SetCharData(charData string) {
}

func (xo *StyleSheetColorsIndexedColors) HasChildren() bool {
	return true
}

func (xo *StyleSheetColorsIndexedColors) ReadNamedChildren() []*NamedChannel {
	name0 := StyleSheetColorsIndexedColorsRgbColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.rgbColors {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetColorsIndexedColors) Child(name string) Element {
	switch name {
	case StyleSheetColorsIndexedColorsRgbColorTagName:
		if len(xo.rgbColors) > 0 {
			return xo.rgbColors[0]
		}
	}

	return nil
}

func (xo *StyleSheetColorsIndexedColors) NewChild(name string) Element {
	switch name {
	case StyleSheetColorsIndexedColorsRgbColorTagName:
		cxo := &StyleSheetColorsIndexedColorsRgbColor{}
		xo.rgbColors = append(xo.rgbColors, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetColorsIndexedColors) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetColorsIndexedColors) RgbColors() []*StyleSheetColorsIndexedColorsRgbColor {
	return xo.rgbColors
}

func (xo *StyleSheetColorsIndexedColors) NewRgbColor() *StyleSheetColorsIndexedColorsRgbColor {
	cxo := &StyleSheetColorsIndexedColorsRgbColor{nameSpace: xo.nameSpace}
	xo.rgbColors = append(xo.rgbColors, cxo)
	return cxo
}

func (xo *StyleSheetColorsIndexedColors) UpdateRgbColors(cxos []*StyleSheetColorsIndexedColorsRgbColor) {
	xo.rgbColors = cxos
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) Name() string {
	return StyleSheetColorsIndexedColorsRgbColorTagName
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) GetRgb() string {
	name := xml.Name{Local: StyleSheetColorsIndexedColorsRgbColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) SetRgb(value string) {
	name := xml.Name{Local: StyleSheetColorsIndexedColorsRgbColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) RemoveRgb() {
	name := xml.Name{Local: StyleSheetColorsIndexedColorsRgbColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) HasCharData() bool {
	return false
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) CharData() string {
	return ""
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) SetCharData(charData string) {
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) HasChildren() bool {
	return false
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) Child(name string) Element {
	return nil
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) NewChild(name string) Element {
	return nil
}

func (xo *StyleSheetColorsIndexedColorsRgbColor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetColorsMruColors) Name() string {
	return StyleSheetColorsMruColorsTagName
}

func (xo *StyleSheetColorsMruColors) NameSpace() string {
	return xo.nameSpace
}

func (xo *StyleSheetColorsMruColors) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.colors {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *StyleSheetColorsMruColors) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *StyleSheetColorsMruColors) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *StyleSheetColorsMruColors) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *StyleSheetColorsMruColors) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *StyleSheetColorsMruColors) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *StyleSheetColorsMruColors) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *StyleSheetColorsMruColors) HasCharData() bool {
	return false
}

func (xo *StyleSheetColorsMruColors) CharData() string {
	return ""
}

func (xo *StyleSheetColorsMruColors) SetCharData(charData string) {
}

func (xo *StyleSheetColorsMruColors) HasChildren() bool {
	return true
}

func (xo *StyleSheetColorsMruColors) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.colors {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *StyleSheetColorsMruColors) Child(name string) Element {
	switch name {
	case ColorTagName:
		if len(xo.colors) > 0 {
			return xo.colors[0]
		}
	}

	return nil
}

func (xo *StyleSheetColorsMruColors) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		cxo := &Color{}
		xo.colors = append(xo.colors, cxo)
		return cxo
	}

	return nil
}

func (xo *StyleSheetColorsMruColors) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *StyleSheetColorsMruColors) Colors() []*Color {
	return xo.colors
}

func (xo *StyleSheetColorsMruColors) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.colors = append(xo.colors, cxo)
	return cxo
}

func (xo *StyleSheetColorsMruColors) UpdateColors(cxos []*Color) {
	xo.colors = cxos
}
