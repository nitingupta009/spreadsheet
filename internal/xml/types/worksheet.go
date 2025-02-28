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
	nameSpace string
	attrs     []*xml.Attr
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

type Row struct {
	nameSpace string
	attrs     []*xml.Attr
	cs        []*RowC
	extLst    *ExtLst
}

type RowC struct {
	nameSpace string
	attrs     []*xml.Attr
	f         *RowCF
	v         *RowCV
	is        *RowCIs
	extLst    *ExtLst
}

type RowCF struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RowCV struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type RowCIs struct {
	nameSpace  string
	attrs      []*xml.Attr
	plainText  *PlainText
	richTexts  []*RichText
	rPhs       []*RPh
	phoneticPr *PhoneticPr
}

const (
	WorksheetTagName                       = "worksheet"
	WorksheetDimensionTagName              = "dimension"
	WorksheetDimensionRefAttrName          = "ref"
	WorksheetSheetDataTagName              = "sheetData"
	WorksheetTablePartsTagName             = "tableParts"
	WorksheetTablePartsCountAttrName       = "count"
	WorksheetTablePartsTablePartTagName    = "tablePart"
	WorksheetTablePartsTablePartIdAttrName = "id"
	RowTagName                             = "row"
	RowRAttrName                           = "r"
	RowSpansAttrName                       = "spans"
	RowSAttrName                           = "s"
	RowCustomFormatAttrName                = "customFormat"
	RowHtAttrName                          = "ht"
	RowHiddenAttrName                      = "hidden"
	RowCustomHeightAttrName                = "customHeight"
	RowOutlineLevelAttrName                = "outlineLevel"
	RowCollapsedAttrName                   = "collapsed"
	RowThickTopAttrName                    = "thickTop"
	RowThickBotAttrName                    = "thickBot"
	RowPhAttrName                          = "ph"
	RowCTagName                            = "c"
	RowCRAttrName                          = "r"
	RowCSAttrName                          = "s"
	RowCTAttrName                          = "t"
	RowCCmAttrName                         = "cm"
	RowCVmAttrName                         = "vm"
	RowCPhAttrName                         = "ph"
	RowCFTagName                           = "f"
	RowCFTAttrName                         = "t"
	RowCFAcaAttrName                       = "aca"
	RowCFRefAttrName                       = "ref"
	RowCFDt2DAttrName                      = "dt2D"
	RowCFDtrAttrName                       = "dtr"
	RowCFDel1AttrName                      = "del1"
	RowCFDel2AttrName                      = "del2"
	RowCFR1AttrName                        = "r1"
	RowCFR2AttrName                        = "r2"
	RowCFCaAttrName                        = "ca"
	RowCFSiAttrName                        = "si"
	RowCFBxAttrName                        = "bx"
	RowCVTagName                           = "v"
	RowCIsTagName                          = "is"
)

func (xo *Worksheet) Name() string {
	return WorksheetTagName
}

func (xo *Worksheet) NameSpace() string {
	return xo.nameSpace
}

func (xo *Worksheet) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *Worksheet) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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

func (xo *Worksheet) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.dimension != nil {
			ch <- xo.dimension
		}

		if xo.sheetData != nil {
			ch <- xo.sheetData
		}

		if xo.tableParts != nil {
			ch <- xo.tableParts
		}

		close(ch)
	}()

	return ch
}

func (xo *Worksheet) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: WorksheetDimensionTagName}
	ch0 := make(chan Element)
	go func() {
		if xo.dimension != nil {
			ch0 <- xo.dimension
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: WorksheetSheetDataTagName}
	ch1 := make(chan Element)
	go func() {
		if xo.sheetData != nil {
			ch1 <- xo.sheetData
		}

		close(ch1)
	}()

	name2 := xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTagName}
	ch2 := make(chan Element)
	go func() {
		if xo.tableParts != nil {
			ch2 <- xo.tableParts
		}

		close(ch2)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
		NamedChannel{Name: name2, Channel: ch2},
	}
}

func (xo *Worksheet) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: WorksheetDimensionTagName}:
		cxo := &WorksheetDimension{}
		xo.dimension = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: WorksheetSheetDataTagName}:
		cxo := &WorksheetSheetData{}
		xo.sheetData = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTagName}:
		cxo := &WorksheetTableParts{}
		xo.tableParts = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *Worksheet) Dimension() *WorksheetDimension {
	return xo.dimension
}

func (xo *Worksheet) NewDimension() *WorksheetDimension {
	cxo := &WorksheetDimension{nameSpace: xo.nameSpace}
	xo.dimension = cxo
	return cxo
}

func (xo *Worksheet) SheetData() *WorksheetSheetData {
	return xo.sheetData
}

func (xo *Worksheet) NewSheetData() *WorksheetSheetData {
	cxo := &WorksheetSheetData{nameSpace: xo.nameSpace}
	xo.sheetData = cxo
	return cxo
}

func (xo *Worksheet) TableParts() *WorksheetTableParts {
	return xo.tableParts
}

func (xo *Worksheet) NewTableParts() *WorksheetTableParts {
	cxo := &WorksheetTableParts{nameSpace: xo.nameSpace}
	xo.tableParts = cxo
	return cxo
}

func (xo *WorksheetDimension) Name() string {
	return WorksheetDimensionTagName
}

func (xo *WorksheetDimension) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetDimension) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetDimension) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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

func (xo *WorksheetDimension) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *WorksheetDimension) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *WorksheetDimension) NewChild(name xml.Name) Element {
	return nil
}

func (xo *WorksheetSheetData) Name() string {
	return WorksheetSheetDataTagName
}

func (xo *WorksheetSheetData) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetData) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetData) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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
	return false
}

func (xo *WorksheetSheetData) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *WorksheetSheetData) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *WorksheetSheetData) NewChild(name xml.Name) Element {
	return nil
}

func (xo *WorksheetTableParts) Name() string {
	return WorksheetTablePartsTagName
}

func (xo *WorksheetTableParts) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTableParts) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetTableParts) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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

func (xo *WorksheetTableParts) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.tableParts {
			ch <- cxo
		}

		close(ch)
	}()

	return ch
}

func (xo *WorksheetTableParts) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTablePartTagName}
	ch0 := make(chan Element)
	go func() {
		for _, cxo := range xo.tableParts {
			ch0 <- cxo
		}

		close(ch0)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetTableParts) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTablePartTagName}:
		cxo := &WorksheetTablePartsTablePart{}
		xo.tableParts = append(xo.tableParts, cxo)
		return cxo
	default:
		return nil
	}
}

func (xo *WorksheetTableParts) TableParts() []*WorksheetTablePartsTablePart {
	return xo.tableParts
}

func (xo *WorksheetTableParts) NewTablePart() *WorksheetTablePartsTablePart {
	cxo := &WorksheetTablePartsTablePart{nameSpace: xo.nameSpace}
	xo.tableParts = append(xo.tableParts, cxo)
	return cxo
}

func (xo *WorksheetTablePartsTablePart) Name() string {
	return WorksheetTablePartsTablePartTagName
}

func (xo *WorksheetTablePartsTablePart) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTablePartsTablePart) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetTablePartsTablePart) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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

func (xo *WorksheetTablePartsTablePart) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *WorksheetTablePartsTablePart) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *WorksheetTablePartsTablePart) NewChild(name xml.Name) Element {
	return nil
}

func (xo *Row) Name() string {
	return RowTagName
}

func (xo *Row) NameSpace() string {
	return xo.nameSpace
}

func (xo *Row) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *Row) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *Row) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Row) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Row) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Row) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Row) GetR() string {
	name := xml.Name{Local: RowRAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetR(value string) {
	name := xml.Name{Local: RowRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetSpans() string {
	name := xml.Name{Local: RowSpansAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetSpans(value string) {
	name := xml.Name{Local: RowSpansAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetS() string {
	name := xml.Name{Local: RowSAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetS(value string) {
	name := xml.Name{Local: RowSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetCustomFormat() string {
	name := xml.Name{Local: RowCustomFormatAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetCustomFormat(value string) {
	name := xml.Name{Local: RowCustomFormatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetHt() string {
	name := xml.Name{Local: RowHtAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetHt(value string) {
	name := xml.Name{Local: RowHtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetHidden() string {
	name := xml.Name{Local: RowHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetHidden(value string) {
	name := xml.Name{Local: RowHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetCustomHeight() string {
	name := xml.Name{Local: RowCustomHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetCustomHeight(value string) {
	name := xml.Name{Local: RowCustomHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetOutlineLevel() string {
	name := xml.Name{Local: RowOutlineLevelAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetOutlineLevel(value string) {
	name := xml.Name{Local: RowOutlineLevelAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetCollapsed() string {
	name := xml.Name{Local: RowCollapsedAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetCollapsed(value string) {
	name := xml.Name{Local: RowCollapsedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetThickTop() string {
	name := xml.Name{Local: RowThickTopAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetThickTop(value string) {
	name := xml.Name{Local: RowThickTopAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetThickBot() string {
	name := xml.Name{Local: RowThickBotAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetThickBot(value string) {
	name := xml.Name{Local: RowThickBotAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) GetPh() string {
	name := xml.Name{Local: RowPhAttrName}
	return xo.GetAttribute(name)
}

func (xo *Row) SetPh(value string) {
	name := xml.Name{Local: RowPhAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Row) HasCharData() bool {
	return false
}

func (xo *Row) CharData() string {
	return ""
}

func (xo *Row) SetCharData(charData string) {
}

func (xo *Row) HasChildren() bool {
	return true
}

func (xo *Row) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.cs {
			ch <- cxo
		}

		if xo.extLst != nil {
			ch <- xo.extLst
		}

		close(ch)
	}()

	return ch
}

func (xo *Row) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: RowCTagName}
	ch0 := make(chan Element)
	go func() {
		for _, cxo := range xo.cs {
			ch0 <- cxo
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: ExtLstTagName}
	ch1 := make(chan Element)
	go func() {
		if xo.extLst != nil {
			ch1 <- xo.extLst
		}

		close(ch1)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *Row) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: RowCTagName}:
		cxo := &RowC{}
		xo.cs = append(xo.cs, cxo)
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: ExtLstTagName}:
		cxo := &ExtLst{}
		xo.extLst = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *Row) Cs() []*RowC {
	return xo.cs
}

func (xo *Row) NewC() *RowC {
	cxo := &RowC{nameSpace: xo.nameSpace}
	xo.cs = append(xo.cs, cxo)
	return cxo
}

func (xo *Row) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *Row) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *RowC) Name() string {
	return RowCTagName
}

func (xo *RowC) NameSpace() string {
	return xo.nameSpace
}

func (xo *RowC) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RowC) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RowC) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RowC) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RowC) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RowC) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RowC) GetR() string {
	name := xml.Name{Local: RowCRAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowC) SetR(value string) {
	name := xml.Name{Local: RowCRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowC) GetS() string {
	name := xml.Name{Local: RowCSAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowC) SetS(value string) {
	name := xml.Name{Local: RowCSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowC) GetT() string {
	name := xml.Name{Local: RowCTAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowC) SetT(value string) {
	name := xml.Name{Local: RowCTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowC) GetCm() string {
	name := xml.Name{Local: RowCCmAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowC) SetCm(value string) {
	name := xml.Name{Local: RowCCmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowC) GetVm() string {
	name := xml.Name{Local: RowCVmAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowC) SetVm(value string) {
	name := xml.Name{Local: RowCVmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowC) GetPh() string {
	name := xml.Name{Local: RowCPhAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowC) SetPh(value string) {
	name := xml.Name{Local: RowCPhAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowC) HasCharData() bool {
	return false
}

func (xo *RowC) CharData() string {
	return ""
}

func (xo *RowC) SetCharData(charData string) {
}

func (xo *RowC) HasChildren() bool {
	return true
}

func (xo *RowC) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.f != nil {
			ch <- xo.f
		}

		if xo.v != nil {
			ch <- xo.v
		}

		if xo.is != nil {
			ch <- xo.is
		}

		if xo.extLst != nil {
			ch <- xo.extLst
		}

		close(ch)
	}()

	return ch
}

func (xo *RowC) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: RowCFTagName}
	ch0 := make(chan Element)
	go func() {
		if xo.f != nil {
			ch0 <- xo.f
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: RowCVTagName}
	ch1 := make(chan Element)
	go func() {
		if xo.v != nil {
			ch1 <- xo.v
		}

		close(ch1)
	}()

	name2 := xml.Name{Space: xo.nameSpace, Local: RowCIsTagName}
	ch2 := make(chan Element)
	go func() {
		if xo.is != nil {
			ch2 <- xo.is
		}

		close(ch2)
	}()

	name3 := xml.Name{Space: xo.nameSpace, Local: ExtLstTagName}
	ch3 := make(chan Element)
	go func() {
		if xo.extLst != nil {
			ch3 <- xo.extLst
		}

		close(ch3)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
		NamedChannel{Name: name2, Channel: ch2},
		NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *RowC) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: RowCFTagName}:
		cxo := &RowCF{}
		xo.f = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RowCVTagName}:
		cxo := &RowCV{}
		xo.v = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RowCIsTagName}:
		cxo := &RowCIs{}
		xo.is = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: ExtLstTagName}:
		cxo := &ExtLst{}
		xo.extLst = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *RowC) F() *RowCF {
	return xo.f
}

func (xo *RowC) NewF() *RowCF {
	cxo := &RowCF{nameSpace: xo.nameSpace}
	xo.f = cxo
	return cxo
}

func (xo *RowC) V() *RowCV {
	return xo.v
}

func (xo *RowC) NewV() *RowCV {
	cxo := &RowCV{nameSpace: xo.nameSpace}
	xo.v = cxo
	return cxo
}

func (xo *RowC) Is() *RowCIs {
	return xo.is
}

func (xo *RowC) NewIs() *RowCIs {
	cxo := &RowCIs{nameSpace: xo.nameSpace}
	xo.is = cxo
	return cxo
}

func (xo *RowC) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *RowC) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *RowCF) Name() string {
	return RowCFTagName
}

func (xo *RowCF) NameSpace() string {
	return xo.nameSpace
}

func (xo *RowCF) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RowCF) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RowCF) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RowCF) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RowCF) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RowCF) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RowCF) GetT() string {
	name := xml.Name{Local: RowCFTAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetT(value string) {
	name := xml.Name{Local: RowCFTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetAca() string {
	name := xml.Name{Local: RowCFAcaAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetAca(value string) {
	name := xml.Name{Local: RowCFAcaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetRef() string {
	name := xml.Name{Local: RowCFRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetRef(value string) {
	name := xml.Name{Local: RowCFRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetDt2D() string {
	name := xml.Name{Local: RowCFDt2DAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetDt2D(value string) {
	name := xml.Name{Local: RowCFDt2DAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetDtr() string {
	name := xml.Name{Local: RowCFDtrAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetDtr(value string) {
	name := xml.Name{Local: RowCFDtrAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetDel1() string {
	name := xml.Name{Local: RowCFDel1AttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetDel1(value string) {
	name := xml.Name{Local: RowCFDel1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetDel2() string {
	name := xml.Name{Local: RowCFDel2AttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetDel2(value string) {
	name := xml.Name{Local: RowCFDel2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetR1() string {
	name := xml.Name{Local: RowCFR1AttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetR1(value string) {
	name := xml.Name{Local: RowCFR1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetR2() string {
	name := xml.Name{Local: RowCFR2AttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetR2(value string) {
	name := xml.Name{Local: RowCFR2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetCa() string {
	name := xml.Name{Local: RowCFCaAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetCa(value string) {
	name := xml.Name{Local: RowCFCaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetSi() string {
	name := xml.Name{Local: RowCFSiAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetSi(value string) {
	name := xml.Name{Local: RowCFSiAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) GetBx() string {
	name := xml.Name{Local: RowCFBxAttrName}
	return xo.GetAttribute(name)
}

func (xo *RowCF) SetBx(value string) {
	name := xml.Name{Local: RowCFBxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RowCF) HasCharData() bool {
	return false
}

func (xo *RowCF) CharData() string {
	return ""
}

func (xo *RowCF) SetCharData(charData string) {
}

func (xo *RowCF) HasChildren() bool {
	return false
}

func (xo *RowCF) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RowCF) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RowCF) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RowCV) Name() string {
	return RowCVTagName
}

func (xo *RowCV) NameSpace() string {
	return xo.nameSpace
}

func (xo *RowCV) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RowCV) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RowCV) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RowCV) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RowCV) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RowCV) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RowCV) HasCharData() bool {
	return true
}

func (xo *RowCV) CharData() string {
	return xo.charData
}

func (xo *RowCV) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *RowCV) HasChildren() bool {
	return false
}

func (xo *RowCV) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RowCV) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RowCV) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RowCIs) Name() string {
	return RowCIsTagName
}

func (xo *RowCIs) NameSpace() string {
	return xo.nameSpace
}

func (xo *RowCIs) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RowCIs) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RowCIs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RowCIs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RowCIs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RowCIs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RowCIs) HasCharData() bool {
	return false
}

func (xo *RowCIs) CharData() string {
	return ""
}

func (xo *RowCIs) SetCharData(charData string) {
}

func (xo *RowCIs) HasChildren() bool {
	return true
}

func (xo *RowCIs) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.plainText != nil {
			ch <- xo.plainText
		}

		for _, cxo := range xo.richTexts {
			ch <- cxo
		}

		for _, cxo := range xo.rPhs {
			ch <- cxo
		}

		if xo.phoneticPr != nil {
			ch <- xo.phoneticPr
		}

		close(ch)
	}()

	return ch
}

func (xo *RowCIs) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}
	ch0 := make(chan Element)
	go func() {
		if xo.plainText != nil {
			ch0 <- xo.plainText
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: RichTextTagName}
	ch1 := make(chan Element)
	go func() {
		for _, cxo := range xo.richTexts {
			ch1 <- cxo
		}

		close(ch1)
	}()

	name2 := xml.Name{Space: xo.nameSpace, Local: RPhTagName}
	ch2 := make(chan Element)
	go func() {
		for _, cxo := range xo.rPhs {
			ch2 <- cxo
		}

		close(ch2)
	}()

	name3 := xml.Name{Space: xo.nameSpace, Local: PhoneticPrTagName}
	ch3 := make(chan Element)
	go func() {
		if xo.phoneticPr != nil {
			ch3 <- xo.phoneticPr
		}

		close(ch3)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
		NamedChannel{Name: name2, Channel: ch2},
		NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *RowCIs) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}:
		cxo := &PlainText{}
		xo.plainText = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextTagName}:
		cxo := &RichText{}
		xo.richTexts = append(xo.richTexts, cxo)
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RPhTagName}:
		cxo := &RPh{}
		xo.rPhs = append(xo.rPhs, cxo)
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: PhoneticPrTagName}:
		cxo := &PhoneticPr{}
		xo.phoneticPr = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *RowCIs) PlainText() *PlainText {
	return xo.plainText
}

func (xo *RowCIs) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *RowCIs) RichTexts() []*RichText {
	return xo.richTexts
}

func (xo *RowCIs) NewRichText() *RichText {
	cxo := &RichText{nameSpace: xo.nameSpace}
	xo.richTexts = append(xo.richTexts, cxo)
	return cxo
}

func (xo *RowCIs) RPhs() []*RPh {
	return xo.rPhs
}

func (xo *RowCIs) NewRPh() *RPh {
	cxo := &RPh{nameSpace: xo.nameSpace}
	xo.rPhs = append(xo.rPhs, cxo)
	return cxo
}

func (xo *RowCIs) PhoneticPr() *PhoneticPr {
	return xo.phoneticPr
}

func (xo *RowCIs) NewPhoneticPr() *PhoneticPr {
	cxo := &PhoneticPr{nameSpace: xo.nameSpace}
	xo.phoneticPr = cxo
	return cxo
}
