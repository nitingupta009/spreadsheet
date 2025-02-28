package types

import (
	"encoding/xml"
)

type PlainText struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type RichText struct {
	nameSpace string
	attrs     []*xml.Attr
	rPr       *RichTextRPr
	plainText *PlainText
}

type RichTextRPr struct {
	nameSpace string
	attrs     []*xml.Attr
	rFont     *RichTextRPrRFont
	charset   *RichTextRPrCharset
	family    *RichTextRPrFamily
	b         *RichTextRPrB
	i         *RichTextRPrI
	strike    *RichTextRPrStrike
	outline   *RichTextRPrOutline
	shadow    *RichTextRPrShadow
	condense  *RichTextRPrCondense
	extend    *RichTextRPrExtend
	color     *RichTextRPrColor
	sz        *RichTextRPrSz
	u         *RichTextRPrU
	vertAlign *RichTextRPrVertAlign
	scheme    *RichTextRPrScheme
}

type RichTextRPrRFont struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrCharset struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrFamily struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrB struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrI struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrStrike struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrOutline struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrShadow struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrCondense struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrExtend struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrColor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrSz struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrU struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrVertAlign struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRPrScheme struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RPh struct {
	nameSpace string
	attrs     []*xml.Attr
	plainText *PlainText
}

type PhoneticPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ExtLst struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	PlainTextTagName                = "t"
	RichTextTagName                 = "r"
	RichTextRPrTagName              = "rPr"
	RichTextRPrRFontTagName         = "rFont"
	RichTextRPrRFontValAttrName     = "val"
	RichTextRPrCharsetTagName       = "charset"
	RichTextRPrCharsetValAttrName   = "val"
	RichTextRPrFamilyTagName        = "family"
	RichTextRPrFamilyValAttrName    = "val"
	RichTextRPrBTagName             = "b"
	RichTextRPrBValAttrName         = "val"
	RichTextRPrITagName             = "i"
	RichTextRPrIValAttrName         = "val"
	RichTextRPrStrikeTagName        = "strike"
	RichTextRPrStrikeValAttrName    = "val"
	RichTextRPrOutlineTagName       = "outline"
	RichTextRPrOutlineValAttrName   = "val"
	RichTextRPrShadowTagName        = "shadow"
	RichTextRPrShadowValAttrName    = "val"
	RichTextRPrCondenseTagName      = "condense"
	RichTextRPrCondenseValAttrName  = "val"
	RichTextRPrExtendTagName        = "extend"
	RichTextRPrExtendValAttrName    = "val"
	RichTextRPrColorTagName         = "color"
	RichTextRPrColorAutoAttrName    = "auto"
	RichTextRPrColorIndexedAttrName = "indexed"
	RichTextRPrColorRgbAttrName     = "rgb"
	RichTextRPrColorThemeAttrName   = "theme"
	RichTextRPrColorTintAttrName    = "tint"
	RichTextRPrSzTagName            = "sz"
	RichTextRPrSzValAttrName        = "val"
	RichTextRPrUTagName             = "u"
	RichTextRPrUValAttrName         = "val"
	RichTextRPrVertAlignTagName     = "vertAlign"
	RichTextRPrVertAlignValAttrName = "val"
	RichTextRPrSchemeTagName        = "scheme"
	RichTextRPrSchemeValAttrName    = "val"
	RPhTagName                      = "rPh"
	RPhSbAttrName                   = "sb"
	RPhEbAttrName                   = "eb"
	PhoneticPrTagName               = "phoneticPr"
	PhoneticPrFontIdAttrName        = "fontId"
	PhoneticPrTypeAttrName          = "type"
	PhoneticPrAlignmentAttrName     = "alignment"
	ExtLstTagName                   = "extLst"
)

func (xo *PlainText) Name() string {
	return PlainTextTagName
}

func (xo *PlainText) NameSpace() string {
	return xo.nameSpace
}

func (xo *PlainText) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *PlainText) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *PlainText) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *PlainText) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *PlainText) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *PlainText) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *PlainText) HasCharData() bool {
	return true
}

func (xo *PlainText) CharData() string {
	return xo.charData
}

func (xo *PlainText) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *PlainText) HasChildren() bool {
	return false
}

func (xo *PlainText) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *PlainText) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *PlainText) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichText) Name() string {
	return RichTextTagName
}

func (xo *RichText) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichText) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichText) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichText) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichText) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichText) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichText) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichText) HasCharData() bool {
	return false
}

func (xo *RichText) CharData() string {
	return ""
}

func (xo *RichText) SetCharData(charData string) {
}

func (xo *RichText) HasChildren() bool {
	return true
}

func (xo *RichText) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.rPr != nil {
			ch <- xo.rPr
		}

		if xo.plainText != nil {
			ch <- xo.plainText
		}

		close(ch)
	}()

	return ch
}

func (xo *RichText) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrTagName}
	ch0 := make(chan Element)
	go func() {
		if xo.rPr != nil {
			ch0 <- xo.rPr
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}
	ch1 := make(chan Element)
	go func() {
		if xo.plainText != nil {
			ch1 <- xo.plainText
		}

		close(ch1)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *RichText) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrTagName}:
		cxo := &RichTextRPr{}
		xo.rPr = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}:
		cxo := &PlainText{}
		xo.plainText = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *RichText) RPr() *RichTextRPr {
	return xo.rPr
}

func (xo *RichText) NewRPr() *RichTextRPr {
	cxo := &RichTextRPr{nameSpace: xo.nameSpace}
	xo.rPr = cxo
	return cxo
}

func (xo *RichText) PlainText() *PlainText {
	return xo.plainText
}

func (xo *RichText) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *RichTextRPr) Name() string {
	return RichTextRPrTagName
}

func (xo *RichTextRPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPr) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPr) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPr) HasCharData() bool {
	return false
}

func (xo *RichTextRPr) CharData() string {
	return ""
}

func (xo *RichTextRPr) SetCharData(charData string) {
}

func (xo *RichTextRPr) HasChildren() bool {
	return true
}

func (xo *RichTextRPr) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.rFont != nil {
			ch <- xo.rFont
		}

		if xo.charset != nil {
			ch <- xo.charset
		}

		if xo.family != nil {
			ch <- xo.family
		}

		if xo.b != nil {
			ch <- xo.b
		}

		if xo.i != nil {
			ch <- xo.i
		}

		if xo.strike != nil {
			ch <- xo.strike
		}

		if xo.outline != nil {
			ch <- xo.outline
		}

		if xo.shadow != nil {
			ch <- xo.shadow
		}

		if xo.condense != nil {
			ch <- xo.condense
		}

		if xo.extend != nil {
			ch <- xo.extend
		}

		if xo.color != nil {
			ch <- xo.color
		}

		if xo.sz != nil {
			ch <- xo.sz
		}

		if xo.u != nil {
			ch <- xo.u
		}

		if xo.vertAlign != nil {
			ch <- xo.vertAlign
		}

		if xo.scheme != nil {
			ch <- xo.scheme
		}

		close(ch)
	}()

	return ch
}

func (xo *RichTextRPr) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrRFontTagName}
	ch0 := make(chan Element)
	go func() {
		if xo.rFont != nil {
			ch0 <- xo.rFont
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrCharsetTagName}
	ch1 := make(chan Element)
	go func() {
		if xo.charset != nil {
			ch1 <- xo.charset
		}

		close(ch1)
	}()

	name2 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrFamilyTagName}
	ch2 := make(chan Element)
	go func() {
		if xo.family != nil {
			ch2 <- xo.family
		}

		close(ch2)
	}()

	name3 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrBTagName}
	ch3 := make(chan Element)
	go func() {
		if xo.b != nil {
			ch3 <- xo.b
		}

		close(ch3)
	}()

	name4 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrITagName}
	ch4 := make(chan Element)
	go func() {
		if xo.i != nil {
			ch4 <- xo.i
		}

		close(ch4)
	}()

	name5 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrStrikeTagName}
	ch5 := make(chan Element)
	go func() {
		if xo.strike != nil {
			ch5 <- xo.strike
		}

		close(ch5)
	}()

	name6 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrOutlineTagName}
	ch6 := make(chan Element)
	go func() {
		if xo.outline != nil {
			ch6 <- xo.outline
		}

		close(ch6)
	}()

	name7 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrShadowTagName}
	ch7 := make(chan Element)
	go func() {
		if xo.shadow != nil {
			ch7 <- xo.shadow
		}

		close(ch7)
	}()

	name8 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrCondenseTagName}
	ch8 := make(chan Element)
	go func() {
		if xo.condense != nil {
			ch8 <- xo.condense
		}

		close(ch8)
	}()

	name9 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrExtendTagName}
	ch9 := make(chan Element)
	go func() {
		if xo.extend != nil {
			ch9 <- xo.extend
		}

		close(ch9)
	}()

	name10 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrColorTagName}
	ch10 := make(chan Element)
	go func() {
		if xo.color != nil {
			ch10 <- xo.color
		}

		close(ch10)
	}()

	name11 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrSzTagName}
	ch11 := make(chan Element)
	go func() {
		if xo.sz != nil {
			ch11 <- xo.sz
		}

		close(ch11)
	}()

	name12 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrUTagName}
	ch12 := make(chan Element)
	go func() {
		if xo.u != nil {
			ch12 <- xo.u
		}

		close(ch12)
	}()

	name13 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrVertAlignTagName}
	ch13 := make(chan Element)
	go func() {
		if xo.vertAlign != nil {
			ch13 <- xo.vertAlign
		}

		close(ch13)
	}()

	name14 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrSchemeTagName}
	ch14 := make(chan Element)
	go func() {
		if xo.scheme != nil {
			ch14 <- xo.scheme
		}

		close(ch14)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
		NamedChannel{Name: name2, Channel: ch2},
		NamedChannel{Name: name3, Channel: ch3},
		NamedChannel{Name: name4, Channel: ch4},
		NamedChannel{Name: name5, Channel: ch5},
		NamedChannel{Name: name6, Channel: ch6},
		NamedChannel{Name: name7, Channel: ch7},
		NamedChannel{Name: name8, Channel: ch8},
		NamedChannel{Name: name9, Channel: ch9},
		NamedChannel{Name: name10, Channel: ch10},
		NamedChannel{Name: name11, Channel: ch11},
		NamedChannel{Name: name12, Channel: ch12},
		NamedChannel{Name: name13, Channel: ch13},
		NamedChannel{Name: name14, Channel: ch14},
	}
}

func (xo *RichTextRPr) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrRFontTagName}:
		cxo := &RichTextRPrRFont{}
		xo.rFont = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrCharsetTagName}:
		cxo := &RichTextRPrCharset{}
		xo.charset = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrFamilyTagName}:
		cxo := &RichTextRPrFamily{}
		xo.family = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrBTagName}:
		cxo := &RichTextRPrB{}
		xo.b = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrITagName}:
		cxo := &RichTextRPrI{}
		xo.i = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrStrikeTagName}:
		cxo := &RichTextRPrStrike{}
		xo.strike = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrOutlineTagName}:
		cxo := &RichTextRPrOutline{}
		xo.outline = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrShadowTagName}:
		cxo := &RichTextRPrShadow{}
		xo.shadow = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrCondenseTagName}:
		cxo := &RichTextRPrCondense{}
		xo.condense = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrExtendTagName}:
		cxo := &RichTextRPrExtend{}
		xo.extend = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrColorTagName}:
		cxo := &RichTextRPrColor{}
		xo.color = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrSzTagName}:
		cxo := &RichTextRPrSz{}
		xo.sz = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrUTagName}:
		cxo := &RichTextRPrU{}
		xo.u = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrVertAlignTagName}:
		cxo := &RichTextRPrVertAlign{}
		xo.vertAlign = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: RichTextRPrSchemeTagName}:
		cxo := &RichTextRPrScheme{}
		xo.scheme = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *RichTextRPr) RFont() *RichTextRPrRFont {
	return xo.rFont
}

func (xo *RichTextRPr) NewRFont() *RichTextRPrRFont {
	cxo := &RichTextRPrRFont{nameSpace: xo.nameSpace}
	xo.rFont = cxo
	return cxo
}

func (xo *RichTextRPr) Charset() *RichTextRPrCharset {
	return xo.charset
}

func (xo *RichTextRPr) NewCharset() *RichTextRPrCharset {
	cxo := &RichTextRPrCharset{nameSpace: xo.nameSpace}
	xo.charset = cxo
	return cxo
}

func (xo *RichTextRPr) Family() *RichTextRPrFamily {
	return xo.family
}

func (xo *RichTextRPr) NewFamily() *RichTextRPrFamily {
	cxo := &RichTextRPrFamily{nameSpace: xo.nameSpace}
	xo.family = cxo
	return cxo
}

func (xo *RichTextRPr) B() *RichTextRPrB {
	return xo.b
}

func (xo *RichTextRPr) NewB() *RichTextRPrB {
	cxo := &RichTextRPrB{nameSpace: xo.nameSpace}
	xo.b = cxo
	return cxo
}

func (xo *RichTextRPr) I() *RichTextRPrI {
	return xo.i
}

func (xo *RichTextRPr) NewI() *RichTextRPrI {
	cxo := &RichTextRPrI{nameSpace: xo.nameSpace}
	xo.i = cxo
	return cxo
}

func (xo *RichTextRPr) Strike() *RichTextRPrStrike {
	return xo.strike
}

func (xo *RichTextRPr) NewStrike() *RichTextRPrStrike {
	cxo := &RichTextRPrStrike{nameSpace: xo.nameSpace}
	xo.strike = cxo
	return cxo
}

func (xo *RichTextRPr) Outline() *RichTextRPrOutline {
	return xo.outline
}

func (xo *RichTextRPr) NewOutline() *RichTextRPrOutline {
	cxo := &RichTextRPrOutline{nameSpace: xo.nameSpace}
	xo.outline = cxo
	return cxo
}

func (xo *RichTextRPr) Shadow() *RichTextRPrShadow {
	return xo.shadow
}

func (xo *RichTextRPr) NewShadow() *RichTextRPrShadow {
	cxo := &RichTextRPrShadow{nameSpace: xo.nameSpace}
	xo.shadow = cxo
	return cxo
}

func (xo *RichTextRPr) Condense() *RichTextRPrCondense {
	return xo.condense
}

func (xo *RichTextRPr) NewCondense() *RichTextRPrCondense {
	cxo := &RichTextRPrCondense{nameSpace: xo.nameSpace}
	xo.condense = cxo
	return cxo
}

func (xo *RichTextRPr) Extend() *RichTextRPrExtend {
	return xo.extend
}

func (xo *RichTextRPr) NewExtend() *RichTextRPrExtend {
	cxo := &RichTextRPrExtend{nameSpace: xo.nameSpace}
	xo.extend = cxo
	return cxo
}

func (xo *RichTextRPr) Color() *RichTextRPrColor {
	return xo.color
}

func (xo *RichTextRPr) NewColor() *RichTextRPrColor {
	cxo := &RichTextRPrColor{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *RichTextRPr) Sz() *RichTextRPrSz {
	return xo.sz
}

func (xo *RichTextRPr) NewSz() *RichTextRPrSz {
	cxo := &RichTextRPrSz{nameSpace: xo.nameSpace}
	xo.sz = cxo
	return cxo
}

func (xo *RichTextRPr) U() *RichTextRPrU {
	return xo.u
}

func (xo *RichTextRPr) NewU() *RichTextRPrU {
	cxo := &RichTextRPrU{nameSpace: xo.nameSpace}
	xo.u = cxo
	return cxo
}

func (xo *RichTextRPr) VertAlign() *RichTextRPrVertAlign {
	return xo.vertAlign
}

func (xo *RichTextRPr) NewVertAlign() *RichTextRPrVertAlign {
	cxo := &RichTextRPrVertAlign{nameSpace: xo.nameSpace}
	xo.vertAlign = cxo
	return cxo
}

func (xo *RichTextRPr) Scheme() *RichTextRPrScheme {
	return xo.scheme
}

func (xo *RichTextRPr) NewScheme() *RichTextRPrScheme {
	cxo := &RichTextRPrScheme{nameSpace: xo.nameSpace}
	xo.scheme = cxo
	return cxo
}

func (xo *RichTextRPrRFont) Name() string {
	return RichTextRPrRFontTagName
}

func (xo *RichTextRPrRFont) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrRFont) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrRFont) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrRFont) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrRFont) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrRFont) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrRFont) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrRFont) GetVal() string {
	name := xml.Name{Local: RichTextRPrRFontValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrRFont) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrRFontValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrRFont) HasCharData() bool {
	return false
}

func (xo *RichTextRPrRFont) CharData() string {
	return ""
}

func (xo *RichTextRPrRFont) SetCharData(charData string) {
}

func (xo *RichTextRPrRFont) HasChildren() bool {
	return false
}

func (xo *RichTextRPrRFont) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrRFont) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrRFont) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrCharset) Name() string {
	return RichTextRPrCharsetTagName
}

func (xo *RichTextRPrCharset) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrCharset) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrCharset) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrCharset) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrCharset) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrCharset) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrCharset) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrCharset) GetVal() string {
	name := xml.Name{Local: RichTextRPrCharsetValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrCharset) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrCharsetValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrCharset) HasCharData() bool {
	return false
}

func (xo *RichTextRPrCharset) CharData() string {
	return ""
}

func (xo *RichTextRPrCharset) SetCharData(charData string) {
}

func (xo *RichTextRPrCharset) HasChildren() bool {
	return false
}

func (xo *RichTextRPrCharset) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrCharset) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrCharset) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrFamily) Name() string {
	return RichTextRPrFamilyTagName
}

func (xo *RichTextRPrFamily) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrFamily) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrFamily) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrFamily) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrFamily) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrFamily) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrFamily) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrFamily) GetVal() string {
	name := xml.Name{Local: RichTextRPrFamilyValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrFamily) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrFamilyValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrFamily) HasCharData() bool {
	return false
}

func (xo *RichTextRPrFamily) CharData() string {
	return ""
}

func (xo *RichTextRPrFamily) SetCharData(charData string) {
}

func (xo *RichTextRPrFamily) HasChildren() bool {
	return false
}

func (xo *RichTextRPrFamily) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrFamily) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrFamily) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrB) Name() string {
	return RichTextRPrBTagName
}

func (xo *RichTextRPrB) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrB) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrB) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrB) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrB) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrB) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrB) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrB) GetVal() string {
	name := xml.Name{Local: RichTextRPrBValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrB) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrBValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrB) HasCharData() bool {
	return false
}

func (xo *RichTextRPrB) CharData() string {
	return ""
}

func (xo *RichTextRPrB) SetCharData(charData string) {
}

func (xo *RichTextRPrB) HasChildren() bool {
	return false
}

func (xo *RichTextRPrB) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrB) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrB) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrI) Name() string {
	return RichTextRPrITagName
}

func (xo *RichTextRPrI) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrI) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrI) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrI) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrI) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrI) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrI) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrI) GetVal() string {
	name := xml.Name{Local: RichTextRPrIValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrI) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrIValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrI) HasCharData() bool {
	return false
}

func (xo *RichTextRPrI) CharData() string {
	return ""
}

func (xo *RichTextRPrI) SetCharData(charData string) {
}

func (xo *RichTextRPrI) HasChildren() bool {
	return false
}

func (xo *RichTextRPrI) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrI) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrI) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrStrike) Name() string {
	return RichTextRPrStrikeTagName
}

func (xo *RichTextRPrStrike) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrStrike) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrStrike) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrStrike) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrStrike) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrStrike) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrStrike) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrStrike) GetVal() string {
	name := xml.Name{Local: RichTextRPrStrikeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrStrike) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrStrikeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrStrike) HasCharData() bool {
	return false
}

func (xo *RichTextRPrStrike) CharData() string {
	return ""
}

func (xo *RichTextRPrStrike) SetCharData(charData string) {
}

func (xo *RichTextRPrStrike) HasChildren() bool {
	return false
}

func (xo *RichTextRPrStrike) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrStrike) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrStrike) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrOutline) Name() string {
	return RichTextRPrOutlineTagName
}

func (xo *RichTextRPrOutline) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrOutline) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrOutline) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrOutline) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrOutline) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrOutline) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrOutline) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrOutline) GetVal() string {
	name := xml.Name{Local: RichTextRPrOutlineValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrOutline) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrOutlineValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrOutline) HasCharData() bool {
	return false
}

func (xo *RichTextRPrOutline) CharData() string {
	return ""
}

func (xo *RichTextRPrOutline) SetCharData(charData string) {
}

func (xo *RichTextRPrOutline) HasChildren() bool {
	return false
}

func (xo *RichTextRPrOutline) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrOutline) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrOutline) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrShadow) Name() string {
	return RichTextRPrShadowTagName
}

func (xo *RichTextRPrShadow) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrShadow) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrShadow) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrShadow) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrShadow) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrShadow) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrShadow) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrShadow) GetVal() string {
	name := xml.Name{Local: RichTextRPrShadowValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrShadow) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrShadowValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrShadow) HasCharData() bool {
	return false
}

func (xo *RichTextRPrShadow) CharData() string {
	return ""
}

func (xo *RichTextRPrShadow) SetCharData(charData string) {
}

func (xo *RichTextRPrShadow) HasChildren() bool {
	return false
}

func (xo *RichTextRPrShadow) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrShadow) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrShadow) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrCondense) Name() string {
	return RichTextRPrCondenseTagName
}

func (xo *RichTextRPrCondense) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrCondense) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrCondense) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrCondense) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrCondense) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrCondense) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrCondense) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrCondense) GetVal() string {
	name := xml.Name{Local: RichTextRPrCondenseValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrCondense) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrCondenseValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrCondense) HasCharData() bool {
	return false
}

func (xo *RichTextRPrCondense) CharData() string {
	return ""
}

func (xo *RichTextRPrCondense) SetCharData(charData string) {
}

func (xo *RichTextRPrCondense) HasChildren() bool {
	return false
}

func (xo *RichTextRPrCondense) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrCondense) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrCondense) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrExtend) Name() string {
	return RichTextRPrExtendTagName
}

func (xo *RichTextRPrExtend) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrExtend) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrExtend) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrExtend) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrExtend) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrExtend) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrExtend) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrExtend) GetVal() string {
	name := xml.Name{Local: RichTextRPrExtendValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrExtend) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrExtendValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrExtend) HasCharData() bool {
	return false
}

func (xo *RichTextRPrExtend) CharData() string {
	return ""
}

func (xo *RichTextRPrExtend) SetCharData(charData string) {
}

func (xo *RichTextRPrExtend) HasChildren() bool {
	return false
}

func (xo *RichTextRPrExtend) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrExtend) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrExtend) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrColor) Name() string {
	return RichTextRPrColorTagName
}

func (xo *RichTextRPrColor) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrColor) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrColor) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrColor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrColor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrColor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrColor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrColor) GetAuto() string {
	name := xml.Name{Local: RichTextRPrColorAutoAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetAuto(value string) {
	name := xml.Name{Local: RichTextRPrColorAutoAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) GetIndexed() string {
	name := xml.Name{Local: RichTextRPrColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetIndexed(value string) {
	name := xml.Name{Local: RichTextRPrColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) GetRgb() string {
	name := xml.Name{Local: RichTextRPrColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetRgb(value string) {
	name := xml.Name{Local: RichTextRPrColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) GetTheme() string {
	name := xml.Name{Local: RichTextRPrColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetTheme(value string) {
	name := xml.Name{Local: RichTextRPrColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) GetTint() string {
	name := xml.Name{Local: RichTextRPrColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetTint(value string) {
	name := xml.Name{Local: RichTextRPrColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) HasCharData() bool {
	return false
}

func (xo *RichTextRPrColor) CharData() string {
	return ""
}

func (xo *RichTextRPrColor) SetCharData(charData string) {
}

func (xo *RichTextRPrColor) HasChildren() bool {
	return false
}

func (xo *RichTextRPrColor) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrColor) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrColor) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrSz) Name() string {
	return RichTextRPrSzTagName
}

func (xo *RichTextRPrSz) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrSz) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrSz) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrSz) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrSz) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrSz) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrSz) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrSz) GetVal() string {
	name := xml.Name{Local: RichTextRPrSzValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrSz) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrSzValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrSz) HasCharData() bool {
	return false
}

func (xo *RichTextRPrSz) CharData() string {
	return ""
}

func (xo *RichTextRPrSz) SetCharData(charData string) {
}

func (xo *RichTextRPrSz) HasChildren() bool {
	return false
}

func (xo *RichTextRPrSz) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrSz) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrSz) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrU) Name() string {
	return RichTextRPrUTagName
}

func (xo *RichTextRPrU) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrU) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrU) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrU) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrU) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrU) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrU) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrU) GetVal() string {
	name := xml.Name{Local: RichTextRPrUValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrU) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrUValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrU) HasCharData() bool {
	return false
}

func (xo *RichTextRPrU) CharData() string {
	return ""
}

func (xo *RichTextRPrU) SetCharData(charData string) {
}

func (xo *RichTextRPrU) HasChildren() bool {
	return false
}

func (xo *RichTextRPrU) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrU) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrU) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrVertAlign) Name() string {
	return RichTextRPrVertAlignTagName
}

func (xo *RichTextRPrVertAlign) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrVertAlign) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrVertAlign) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrVertAlign) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrVertAlign) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrVertAlign) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrVertAlign) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrVertAlign) GetVal() string {
	name := xml.Name{Local: RichTextRPrVertAlignValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrVertAlign) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrVertAlignValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrVertAlign) HasCharData() bool {
	return false
}

func (xo *RichTextRPrVertAlign) CharData() string {
	return ""
}

func (xo *RichTextRPrVertAlign) SetCharData(charData string) {
}

func (xo *RichTextRPrVertAlign) HasChildren() bool {
	return false
}

func (xo *RichTextRPrVertAlign) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrVertAlign) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrVertAlign) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RichTextRPrScheme) Name() string {
	return RichTextRPrSchemeTagName
}

func (xo *RichTextRPrScheme) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRPrScheme) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRPrScheme) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RichTextRPrScheme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRPrScheme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRPrScheme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRPrScheme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRPrScheme) GetVal() string {
	name := xml.Name{Local: RichTextRPrSchemeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrScheme) SetVal(value string) {
	name := xml.Name{Local: RichTextRPrSchemeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrScheme) HasCharData() bool {
	return false
}

func (xo *RichTextRPrScheme) CharData() string {
	return ""
}

func (xo *RichTextRPrScheme) SetCharData(charData string) {
}

func (xo *RichTextRPrScheme) HasChildren() bool {
	return false
}

func (xo *RichTextRPrScheme) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *RichTextRPrScheme) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *RichTextRPrScheme) NewChild(name xml.Name) Element {
	return nil
}

func (xo *RPh) Name() string {
	return RPhTagName
}

func (xo *RPh) NameSpace() string {
	return xo.nameSpace
}

func (xo *RPh) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RPh) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *RPh) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RPh) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RPh) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RPh) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RPh) GetSb() string {
	name := xml.Name{Local: RPhSbAttrName}
	return xo.GetAttribute(name)
}

func (xo *RPh) SetSb(value string) {
	name := xml.Name{Local: RPhSbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RPh) GetEb() string {
	name := xml.Name{Local: RPhEbAttrName}
	return xo.GetAttribute(name)
}

func (xo *RPh) SetEb(value string) {
	name := xml.Name{Local: RPhEbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RPh) HasCharData() bool {
	return false
}

func (xo *RPh) CharData() string {
	return ""
}

func (xo *RPh) SetCharData(charData string) {
}

func (xo *RPh) HasChildren() bool {
	return true
}

func (xo *RPh) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.plainText != nil {
			ch <- xo.plainText
		}

		close(ch)
	}()

	return ch
}

func (xo *RPh) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}
	ch0 := make(chan Element)
	go func() {
		if xo.plainText != nil {
			ch0 <- xo.plainText
		}

		close(ch0)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *RPh) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}:
		cxo := &PlainText{}
		xo.plainText = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *RPh) PlainText() *PlainText {
	return xo.plainText
}

func (xo *RPh) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *PhoneticPr) Name() string {
	return PhoneticPrTagName
}

func (xo *PhoneticPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *PhoneticPr) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *PhoneticPr) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *PhoneticPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *PhoneticPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *PhoneticPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *PhoneticPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *PhoneticPr) GetFontId() string {
	name := xml.Name{Local: PhoneticPrFontIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *PhoneticPr) SetFontId(value string) {
	name := xml.Name{Local: PhoneticPrFontIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PhoneticPr) GetType() string {
	name := xml.Name{Local: PhoneticPrTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *PhoneticPr) SetType(value string) {
	name := xml.Name{Local: PhoneticPrTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PhoneticPr) GetAlignment() string {
	name := xml.Name{Local: PhoneticPrAlignmentAttrName}
	return xo.GetAttribute(name)
}

func (xo *PhoneticPr) SetAlignment(value string) {
	name := xml.Name{Local: PhoneticPrAlignmentAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PhoneticPr) HasCharData() bool {
	return false
}

func (xo *PhoneticPr) CharData() string {
	return ""
}

func (xo *PhoneticPr) SetCharData(charData string) {
}

func (xo *PhoneticPr) HasChildren() bool {
	return false
}

func (xo *PhoneticPr) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *PhoneticPr) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *PhoneticPr) NewChild(name xml.Name) Element {
	return nil
}

func (xo *ExtLst) Name() string {
	return ExtLstTagName
}

func (xo *ExtLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ExtLst) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *ExtLst) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *ExtLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ExtLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ExtLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ExtLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ExtLst) HasCharData() bool {
	return false
}

func (xo *ExtLst) CharData() string {
	return ""
}

func (xo *ExtLst) SetCharData(charData string) {
}

func (xo *ExtLst) HasChildren() bool {
	return false
}

func (xo *ExtLst) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *ExtLst) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *ExtLst) NewChild(name xml.Name) Element {
	return nil
}
