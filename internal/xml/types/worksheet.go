package types

import (
	"encoding/xml"
)

type Worksheet struct {
	nameSpace  string
	attrs      []*xml.Attr
	dimension  *WorksheetDimension
	sheetData  *WorksheetSheetData
	tableParts *WorksheetTableParts
}

type WorksheetDimension struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetData struct {
	nameSpace  string
	attrs      []*xml.Attr
	rowReadCh  chan *WorksheetSheetDataRow
	rowWriteCh chan Element
}

type WorksheetSheetDataRow struct {
	nameSpace string
	attrs     []*xml.Attr
	cs        []*WorksheetSheetDataRowC
	extLst    *ExtLst
}

type WorksheetSheetDataRowC struct {
	nameSpace string
	attrs     []*xml.Attr
	f         *WorksheetSheetDataRowCF
	v         *WorksheetSheetDataRowCV
	is        *WorksheetSheetDataRowCIs
	extLst    *ExtLst
}

type WorksheetSheetDataRowCF struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type WorksheetSheetDataRowCV struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type WorksheetSheetDataRowCIs struct {
	nameSpace    string
	attrs        []*xml.Attr
	plainText    *PlainText
	richTextRuns []*RichTextRun
	rPhs         []*RPh
	phoneticPr   *PhoneticPr
}

type WorksheetTableParts struct {
	nameSpace  string
	attrs      []*xml.Attr
	tableParts []*WorksheetTablePartsTablePart
}

type WorksheetTablePartsTablePart struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	WorksheetTagName                          = "worksheet"
	WorksheetDimensionTagName                 = "dimension"
	WorksheetDimensionRefAttrName             = "ref"
	WorksheetSheetDataTagName                 = "sheetData"
	WorksheetSheetDataRowTagName              = "row"
	WorksheetSheetDataRowRAttrName            = "r"
	WorksheetSheetDataRowSpansAttrName        = "spans"
	WorksheetSheetDataRowSAttrName            = "s"
	WorksheetSheetDataRowCustomFormatAttrName = "customFormat"
	WorksheetSheetDataRowHtAttrName           = "ht"
	WorksheetSheetDataRowHiddenAttrName       = "hidden"
	WorksheetSheetDataRowCustomHeightAttrName = "customHeight"
	WorksheetSheetDataRowOutlineLevelAttrName = "outlineLevel"
	WorksheetSheetDataRowCollapsedAttrName    = "collapsed"
	WorksheetSheetDataRowThickTopAttrName     = "thickTop"
	WorksheetSheetDataRowThickBotAttrName     = "thickBot"
	WorksheetSheetDataRowPhAttrName           = "ph"
	WorksheetSheetDataRowCTagName             = "c"
	WorksheetSheetDataRowCRAttrName           = "r"
	WorksheetSheetDataRowCSAttrName           = "s"
	WorksheetSheetDataRowCTAttrName           = "t"
	WorksheetSheetDataRowCCmAttrName          = "cm"
	WorksheetSheetDataRowCVmAttrName          = "vm"
	WorksheetSheetDataRowCPhAttrName          = "ph"
	WorksheetSheetDataRowCFTagName            = "f"
	WorksheetSheetDataRowCFTAttrName          = "t"
	WorksheetSheetDataRowCFAcaAttrName        = "aca"
	WorksheetSheetDataRowCFRefAttrName        = "ref"
	WorksheetSheetDataRowCFDt2DAttrName       = "dt2D"
	WorksheetSheetDataRowCFDtrAttrName        = "dtr"
	WorksheetSheetDataRowCFDel1AttrName       = "del1"
	WorksheetSheetDataRowCFDel2AttrName       = "del2"
	WorksheetSheetDataRowCFR1AttrName         = "r1"
	WorksheetSheetDataRowCFR2AttrName         = "r2"
	WorksheetSheetDataRowCFCaAttrName         = "ca"
	WorksheetSheetDataRowCFSiAttrName         = "si"
	WorksheetSheetDataRowCFBxAttrName         = "bx"
	WorksheetSheetDataRowCVTagName            = "v"
	WorksheetSheetDataRowCIsTagName           = "is"
	WorksheetTablePartsTagName                = "tableParts"
	WorksheetTablePartsCountAttrName          = "count"
	WorksheetTablePartsTablePartTagName       = "tablePart"
	WorksheetTablePartsTablePartIdAttrName    = "id"
)

func (xo *Worksheet) Name() string {
	return WorksheetTagName
}

func (xo *Worksheet) NameSpace() string {
	return xo.nameSpace
}

func (xo *Worksheet) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.dimension; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sheetData; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tableParts; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Worksheet) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Worksheet) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Worksheet) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Worksheet) RemoveAttribute(name xml.Name) {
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

func (xo *Worksheet) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Worksheet) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Worksheet) HasCharData() bool {
	return false
}

func (xo *Worksheet) CharData() string {
	return ""
}

func (xo *Worksheet) SetCharData(charData string) {
}

func (xo *Worksheet) HasChildren() bool {
	return true
}

func (xo *Worksheet) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetDimensionTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.dimension != nil {
			ch0 <- xo.dimension
		}
	}()

	name1 := WorksheetSheetDataTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.sheetData != nil {
			ch1 <- xo.sheetData
		}
	}()

	name2 := WorksheetTablePartsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.tableParts != nil {
			ch2 <- xo.tableParts
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
	}
}

func (xo *Worksheet) Child(name string) Element {
	switch name {
	case WorksheetDimensionTagName:
		return xo.dimension
	case WorksheetSheetDataTagName:
		return xo.sheetData
	case WorksheetTablePartsTagName:
		return xo.tableParts
	}

	return nil
}

func (xo *Worksheet) NewChild(name string) Element {
	switch name {
	case WorksheetDimensionTagName:
		xo.dimension = &WorksheetDimension{}
		return xo.dimension
	case WorksheetSheetDataTagName:
		xo.sheetData = &WorksheetSheetData{}
		return xo.sheetData
	case WorksheetTablePartsTagName:
		xo.tableParts = &WorksheetTableParts{}
		return xo.tableParts
	}

	return nil
}

func (xo *Worksheet) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Worksheet) Dimension() *WorksheetDimension {
	return xo.dimension
}

func (xo *Worksheet) NewDimension() *WorksheetDimension {
	cxo := &WorksheetDimension{nameSpace: xo.nameSpace}
	xo.dimension = cxo
	return cxo
}

func (xo *Worksheet) DeleteDimension() {
	xo.dimension = nil
}

func (xo *Worksheet) SheetData() *WorksheetSheetData {
	return xo.sheetData
}

func (xo *Worksheet) NewSheetData() *WorksheetSheetData {
	cxo := &WorksheetSheetData{nameSpace: xo.nameSpace}
	xo.sheetData = cxo
	return cxo
}

func (xo *Worksheet) DeleteSheetData() {
	xo.sheetData = nil
}

func (xo *Worksheet) TableParts() *WorksheetTableParts {
	return xo.tableParts
}

func (xo *Worksheet) NewTableParts() *WorksheetTableParts {
	cxo := &WorksheetTableParts{nameSpace: xo.nameSpace}
	xo.tableParts = cxo
	return cxo
}

func (xo *Worksheet) DeleteTableParts() {
	xo.tableParts = nil
}

func (xo *WorksheetDimension) Name() string {
	return WorksheetDimensionTagName
}

func (xo *WorksheetDimension) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetDimension) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetDimension) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetDimension) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetDimension) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetDimension) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetDimension) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetDimension) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetDimension) GetRef() string {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetDimension) SetRef(value string) {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetDimension) RemoveRef() {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetDimension) HasCharData() bool {
	return false
}

func (xo *WorksheetDimension) CharData() string {
	return ""
}

func (xo *WorksheetDimension) SetCharData(charData string) {
}

func (xo *WorksheetDimension) HasChildren() bool {
	return false
}

func (xo *WorksheetDimension) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetDimension) Child(name string) Element {
	return nil
}

func (xo *WorksheetDimension) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetDimension) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetData) Name() string {
	return WorksheetSheetDataTagName
}

func (xo *WorksheetSheetData) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetData) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetData) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetData) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetData) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetData) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetData) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetData) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetData) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetData) CharData() string {
	return ""
}

func (xo *WorksheetSheetData) SetCharData(charData string) {
}

func (xo *WorksheetSheetData) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetData) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetDataRowTagName
	ch0 := xo.rowWriteCh
	if ch0 == nil {
		ch0 = make(chan Element)
		close(ch0)
	}

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetSheetData) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetData) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetData) NewAsyncChild(name string) (Element, func()) {
	switch name {
	case WorksheetSheetDataRowTagName:
		if xo.rowReadCh != nil {
			cxo := &WorksheetSheetDataRow{}
			return cxo, func() { xo.rowReadCh <- cxo }
		}
	}

	return nil, nil
}

func (xo *WorksheetSheetData) SetRowReadCh(ch chan *WorksheetSheetDataRow) {
	xo.rowReadCh = ch
}

func (xo *WorksheetSheetData) SetRowWriteCh(ch chan Element) {
	xo.rowWriteCh = ch
}

func (xo *WorksheetSheetDataRow) Name() string {
	return WorksheetSheetDataRowTagName
}

func (xo *WorksheetSheetDataRow) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRow) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.cs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetDataRow) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRow) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRow) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRow) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRow) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRow) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRow) GetR() string {
	name := xml.Name{Local: WorksheetSheetDataRowRAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetR(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveR() {
	name := xml.Name{Local: WorksheetSheetDataRowRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetSpans() string {
	name := xml.Name{Local: WorksheetSheetDataRowSpansAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetSpans(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowSpansAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveSpans() {
	name := xml.Name{Local: WorksheetSheetDataRowSpansAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetS() string {
	name := xml.Name{Local: WorksheetSheetDataRowSAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetS(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveS() {
	name := xml.Name{Local: WorksheetSheetDataRowSAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetCustomFormat() string {
	name := xml.Name{Local: WorksheetSheetDataRowCustomFormatAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetCustomFormat(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCustomFormatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveCustomFormat() {
	name := xml.Name{Local: WorksheetSheetDataRowCustomFormatAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetHt() string {
	name := xml.Name{Local: WorksheetSheetDataRowHtAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetHt(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowHtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveHt() {
	name := xml.Name{Local: WorksheetSheetDataRowHtAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetHidden() string {
	name := xml.Name{Local: WorksheetSheetDataRowHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetHidden(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveHidden() {
	name := xml.Name{Local: WorksheetSheetDataRowHiddenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetCustomHeight() string {
	name := xml.Name{Local: WorksheetSheetDataRowCustomHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetCustomHeight(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCustomHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveCustomHeight() {
	name := xml.Name{Local: WorksheetSheetDataRowCustomHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetOutlineLevel() string {
	name := xml.Name{Local: WorksheetSheetDataRowOutlineLevelAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetOutlineLevel(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowOutlineLevelAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveOutlineLevel() {
	name := xml.Name{Local: WorksheetSheetDataRowOutlineLevelAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetCollapsed() string {
	name := xml.Name{Local: WorksheetSheetDataRowCollapsedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetCollapsed(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCollapsedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveCollapsed() {
	name := xml.Name{Local: WorksheetSheetDataRowCollapsedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetThickTop() string {
	name := xml.Name{Local: WorksheetSheetDataRowThickTopAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetThickTop(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowThickTopAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveThickTop() {
	name := xml.Name{Local: WorksheetSheetDataRowThickTopAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetThickBot() string {
	name := xml.Name{Local: WorksheetSheetDataRowThickBotAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetThickBot(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowThickBotAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveThickBot() {
	name := xml.Name{Local: WorksheetSheetDataRowThickBotAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetPh() string {
	name := xml.Name{Local: WorksheetSheetDataRowPhAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetPh(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowPhAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemovePh() {
	name := xml.Name{Local: WorksheetSheetDataRowPhAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetDataRow) CharData() string {
	return ""
}

func (xo *WorksheetSheetDataRow) SetCharData(charData string) {
}

func (xo *WorksheetSheetDataRow) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetDataRow) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetDataRowCTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.cs {
			ch0 <- cxo
		}
	}()

	name1 := ExtLstTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.extLst != nil {
			ch1 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *WorksheetSheetDataRow) Child(name string) Element {
	switch name {
	case WorksheetSheetDataRowCTagName:
		if len(xo.cs) > 0 {
			return xo.cs[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRow) NewChild(name string) Element {
	switch name {
	case WorksheetSheetDataRowCTagName:
		cxo := &WorksheetSheetDataRowC{}
		xo.cs = append(xo.cs, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRow) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRow) Cs() []*WorksheetSheetDataRowC {
	return xo.cs
}

func (xo *WorksheetSheetDataRow) NewC() *WorksheetSheetDataRowC {
	cxo := &WorksheetSheetDataRowC{nameSpace: xo.nameSpace}
	xo.cs = append(xo.cs, cxo)
	return cxo
}

func (xo *WorksheetSheetDataRow) UpdateCs(cxos []*WorksheetSheetDataRowC) {
	xo.cs = cxos
}

func (xo *WorksheetSheetDataRow) DeleteC(i int) {
	xo.cs = append(xo.cs[:i], xo.cs[i+1:]...)
}

func (xo *WorksheetSheetDataRow) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetDataRow) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetDataRow) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetDataRowC) Name() string {
	return WorksheetSheetDataRowCTagName
}

func (xo *WorksheetSheetDataRowC) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowC) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.f; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.v; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.is; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetDataRowC) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowC) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowC) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowC) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowC) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowC) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowC) GetR() string {
	name := xml.Name{Local: WorksheetSheetDataRowCRAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetR(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveR() {
	name := xml.Name{Local: WorksheetSheetDataRowCRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetS() string {
	name := xml.Name{Local: WorksheetSheetDataRowCSAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetS(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveS() {
	name := xml.Name{Local: WorksheetSheetDataRowCSAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetT() string {
	name := xml.Name{Local: WorksheetSheetDataRowCTAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetT(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveT() {
	name := xml.Name{Local: WorksheetSheetDataRowCTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetCm() string {
	name := xml.Name{Local: WorksheetSheetDataRowCCmAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetCm(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCCmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveCm() {
	name := xml.Name{Local: WorksheetSheetDataRowCCmAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetVm() string {
	name := xml.Name{Local: WorksheetSheetDataRowCVmAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetVm(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCVmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveVm() {
	name := xml.Name{Local: WorksheetSheetDataRowCVmAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetPh() string {
	name := xml.Name{Local: WorksheetSheetDataRowCPhAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetPh(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCPhAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemovePh() {
	name := xml.Name{Local: WorksheetSheetDataRowCPhAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetDataRowC) CharData() string {
	return ""
}

func (xo *WorksheetSheetDataRowC) SetCharData(charData string) {
}

func (xo *WorksheetSheetDataRowC) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetDataRowC) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetDataRowCFTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.f != nil {
			ch0 <- xo.f
		}
	}()

	name1 := WorksheetSheetDataRowCVTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.v != nil {
			ch1 <- xo.v
		}
	}()

	name2 := WorksheetSheetDataRowCIsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.is != nil {
			ch2 <- xo.is
		}
	}()

	name3 := ExtLstTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.extLst != nil {
			ch3 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *WorksheetSheetDataRowC) Child(name string) Element {
	switch name {
	case WorksheetSheetDataRowCFTagName:
		return xo.f
	case WorksheetSheetDataRowCVTagName:
		return xo.v
	case WorksheetSheetDataRowCIsTagName:
		return xo.is
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRowC) NewChild(name string) Element {
	switch name {
	case WorksheetSheetDataRowCFTagName:
		xo.f = &WorksheetSheetDataRowCF{}
		return xo.f
	case WorksheetSheetDataRowCVTagName:
		xo.v = &WorksheetSheetDataRowCV{}
		return xo.v
	case WorksheetSheetDataRowCIsTagName:
		xo.is = &WorksheetSheetDataRowCIs{}
		return xo.is
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRowC) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowC) F() *WorksheetSheetDataRowCF {
	return xo.f
}

func (xo *WorksheetSheetDataRowC) NewF() *WorksheetSheetDataRowCF {
	cxo := &WorksheetSheetDataRowCF{nameSpace: xo.nameSpace}
	xo.f = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteF() {
	xo.f = nil
}

func (xo *WorksheetSheetDataRowC) V() *WorksheetSheetDataRowCV {
	return xo.v
}

func (xo *WorksheetSheetDataRowC) NewV() *WorksheetSheetDataRowCV {
	cxo := &WorksheetSheetDataRowCV{nameSpace: xo.nameSpace}
	xo.v = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteV() {
	xo.v = nil
}

func (xo *WorksheetSheetDataRowC) Is() *WorksheetSheetDataRowCIs {
	return xo.is
}

func (xo *WorksheetSheetDataRowC) NewIs() *WorksheetSheetDataRowCIs {
	cxo := &WorksheetSheetDataRowCIs{nameSpace: xo.nameSpace}
	xo.is = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteIs() {
	xo.is = nil
}

func (xo *WorksheetSheetDataRowC) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetDataRowC) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetDataRowCF) Name() string {
	return WorksheetSheetDataRowCFTagName
}

func (xo *WorksheetSheetDataRowCF) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowCF) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetDataRowCF) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowCF) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowCF) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowCF) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowCF) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowCF) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowCF) GetT() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFTAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetT(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveT() {
	name := xml.Name{Local: WorksheetSheetDataRowCFTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetAca() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFAcaAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetAca(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFAcaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveAca() {
	name := xml.Name{Local: WorksheetSheetDataRowCFAcaAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetRef() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetRef(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveRef() {
	name := xml.Name{Local: WorksheetSheetDataRowCFRefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDt2D() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDt2DAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDt2D(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDt2DAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDt2D() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDt2DAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDtr() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDtrAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDtr(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDtrAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDtr() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDtrAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDel1() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel1AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDel1(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDel1() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel1AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDel2() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel2AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDel2(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDel2() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel2AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetR1() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFR1AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetR1(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFR1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveR1() {
	name := xml.Name{Local: WorksheetSheetDataRowCFR1AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetR2() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFR2AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetR2(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFR2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveR2() {
	name := xml.Name{Local: WorksheetSheetDataRowCFR2AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetCa() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFCaAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetCa(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFCaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveCa() {
	name := xml.Name{Local: WorksheetSheetDataRowCFCaAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetSi() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFSiAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetSi(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFSiAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveSi() {
	name := xml.Name{Local: WorksheetSheetDataRowCFSiAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetBx() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFBxAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetBx(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFBxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveBx() {
	name := xml.Name{Local: WorksheetSheetDataRowCFBxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) HasCharData() bool {
	return true
}

func (xo *WorksheetSheetDataRowCF) CharData() string {
	return xo.charData
}

func (xo *WorksheetSheetDataRowCF) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *WorksheetSheetDataRowCF) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetDataRowCF) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetDataRowCF) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCF) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCF) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowCV) Name() string {
	return WorksheetSheetDataRowCVTagName
}

func (xo *WorksheetSheetDataRowCV) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowCV) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetDataRowCV) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowCV) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowCV) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowCV) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowCV) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowCV) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowCV) HasCharData() bool {
	return true
}

func (xo *WorksheetSheetDataRowCV) CharData() string {
	return xo.charData
}

func (xo *WorksheetSheetDataRowCV) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *WorksheetSheetDataRowCV) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetDataRowCV) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetDataRowCV) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCV) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCV) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowCIs) Name() string {
	return WorksheetSheetDataRowCIsTagName
}

func (xo *WorksheetSheetDataRowCIs) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowCIs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.plainText; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.richTextRuns {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.rPhs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.phoneticPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetDataRowCIs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowCIs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowCIs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowCIs) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowCIs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowCIs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowCIs) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetDataRowCIs) CharData() string {
	return ""
}

func (xo *WorksheetSheetDataRowCIs) SetCharData(charData string) {
}

func (xo *WorksheetSheetDataRowCIs) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetDataRowCIs) ReadNamedChildren() []*NamedChannel {
	name0 := PlainTextTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.plainText != nil {
			ch0 <- xo.plainText
		}
	}()

	name1 := RichTextRunTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.richTextRuns {
			ch1 <- cxo
		}
	}()

	name2 := RPhTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.rPhs {
			ch2 <- cxo
		}
	}()

	name3 := PhoneticPrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.phoneticPr != nil {
			ch3 <- xo.phoneticPr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *WorksheetSheetDataRowCIs) Child(name string) Element {
	switch name {
	case PlainTextTagName:
		return xo.plainText
	case RichTextRunTagName:
		if len(xo.richTextRuns) > 0 {
			return xo.richTextRuns[0]
		}
	case RPhTagName:
		if len(xo.rPhs) > 0 {
			return xo.rPhs[0]
		}
	case PhoneticPrTagName:
		return xo.phoneticPr
	}

	return nil
}

func (xo *WorksheetSheetDataRowCIs) NewChild(name string) Element {
	switch name {
	case PlainTextTagName:
		xo.plainText = &PlainText{}
		return xo.plainText
	case RichTextRunTagName:
		cxo := &RichTextRun{}
		xo.richTextRuns = append(xo.richTextRuns, cxo)
		return cxo
	case RPhTagName:
		cxo := &RPh{}
		xo.rPhs = append(xo.rPhs, cxo)
		return cxo
	case PhoneticPrTagName:
		xo.phoneticPr = &PhoneticPr{}
		return xo.phoneticPr
	}

	return nil
}

func (xo *WorksheetSheetDataRowCIs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowCIs) PlainText() *PlainText {
	return xo.plainText
}

func (xo *WorksheetSheetDataRowCIs) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) DeletePlainText() {
	xo.plainText = nil
}

func (xo *WorksheetSheetDataRowCIs) RichTextRuns() []*RichTextRun {
	return xo.richTextRuns
}

func (xo *WorksheetSheetDataRowCIs) NewRichTextRun() *RichTextRun {
	cxo := &RichTextRun{nameSpace: xo.nameSpace}
	xo.richTextRuns = append(xo.richTextRuns, cxo)
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) UpdateRichTextRuns(cxos []*RichTextRun) {
	xo.richTextRuns = cxos
}

func (xo *WorksheetSheetDataRowCIs) DeleteRichTextRun(i int) {
	xo.richTextRuns = append(xo.richTextRuns[:i], xo.richTextRuns[i+1:]...)
}

func (xo *WorksheetSheetDataRowCIs) RPhs() []*RPh {
	return xo.rPhs
}

func (xo *WorksheetSheetDataRowCIs) NewRPh() *RPh {
	cxo := &RPh{nameSpace: xo.nameSpace}
	xo.rPhs = append(xo.rPhs, cxo)
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) UpdateRPhs(cxos []*RPh) {
	xo.rPhs = cxos
}

func (xo *WorksheetSheetDataRowCIs) DeleteRPh(i int) {
	xo.rPhs = append(xo.rPhs[:i], xo.rPhs[i+1:]...)
}

func (xo *WorksheetSheetDataRowCIs) PhoneticPr() *PhoneticPr {
	return xo.phoneticPr
}

func (xo *WorksheetSheetDataRowCIs) NewPhoneticPr() *PhoneticPr {
	cxo := &PhoneticPr{nameSpace: xo.nameSpace}
	xo.phoneticPr = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) DeletePhoneticPr() {
	xo.phoneticPr = nil
}

func (xo *WorksheetTableParts) Name() string {
	return WorksheetTablePartsTagName
}

func (xo *WorksheetTableParts) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTableParts) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.tableParts {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetTableParts) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetTableParts) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetTableParts) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetTableParts) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetTableParts) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetTableParts) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetTableParts) GetCount() string {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetTableParts) SetCount(value string) {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetTableParts) RemoveCount() {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetTableParts) HasCharData() bool {
	return false
}

func (xo *WorksheetTableParts) CharData() string {
	return ""
}

func (xo *WorksheetTableParts) SetCharData(charData string) {
}

func (xo *WorksheetTableParts) HasChildren() bool {
	return true
}

func (xo *WorksheetTableParts) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetTablePartsTablePartTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.tableParts {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetTableParts) Child(name string) Element {
	switch name {
	case WorksheetTablePartsTablePartTagName:
		if len(xo.tableParts) > 0 {
			return xo.tableParts[0]
		}
	}

	return nil
}

func (xo *WorksheetTableParts) NewChild(name string) Element {
	switch name {
	case WorksheetTablePartsTablePartTagName:
		cxo := &WorksheetTablePartsTablePart{}
		xo.tableParts = append(xo.tableParts, cxo)
		return cxo
	}

	return nil
}

func (xo *WorksheetTableParts) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetTableParts) TableParts() []*WorksheetTablePartsTablePart {
	return xo.tableParts
}

func (xo *WorksheetTableParts) NewTablePart() *WorksheetTablePartsTablePart {
	cxo := &WorksheetTablePartsTablePart{nameSpace: xo.nameSpace}
	xo.tableParts = append(xo.tableParts, cxo)
	return cxo
}

func (xo *WorksheetTableParts) UpdateTableParts(cxos []*WorksheetTablePartsTablePart) {
	xo.tableParts = cxos
}

func (xo *WorksheetTableParts) DeleteTablePart(i int) {
	xo.tableParts = append(xo.tableParts[:i], xo.tableParts[i+1:]...)
}

func (xo *WorksheetTablePartsTablePart) Name() string {
	return WorksheetTablePartsTablePartTagName
}

func (xo *WorksheetTablePartsTablePart) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTablePartsTablePart) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetTablePartsTablePart) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetTablePartsTablePart) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetTablePartsTablePart) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetTablePartsTablePart) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetTablePartsTablePart) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetTablePartsTablePart) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetTablePartsTablePart) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetTablePartsTablePart) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetTablePartsTablePart) RemoveId(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetTablePartsTablePart) HasCharData() bool {
	return false
}

func (xo *WorksheetTablePartsTablePart) CharData() string {
	return ""
}

func (xo *WorksheetTablePartsTablePart) SetCharData(charData string) {
}

func (xo *WorksheetTablePartsTablePart) HasChildren() bool {
	return false
}

func (xo *WorksheetTablePartsTablePart) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetTablePartsTablePart) Child(name string) Element {
	return nil
}

func (xo *WorksheetTablePartsTablePart) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetTablePartsTablePart) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
