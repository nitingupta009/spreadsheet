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

func (xo *PlainText) RemoveAttribute(name xml.Name) {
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

func (xo *PlainText) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichText) RemoveAttribute(name xml.Name) {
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

func (xo *RichText) ReadNamedChildren() []*NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrTagName}
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.rPr != nil {
			ch0 <- xo.rPr
		}
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.plainText != nil {
			ch1 <- xo.plainText
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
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

func (xo *RichText) DeleteRPr() {
	xo.rPr = nil
}

func (xo *RichText) PlainText() *PlainText {
	return xo.plainText
}

func (xo *RichText) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *RichText) DeletePlainText() {
	xo.plainText = nil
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

func (xo *RichTextRPr) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPr) ReadNamedChildren() []*NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrRFontTagName}
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.rFont != nil {
			ch0 <- xo.rFont
		}
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrCharsetTagName}
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.charset != nil {
			ch1 <- xo.charset
		}
	}()

	name2 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrFamilyTagName}
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.family != nil {
			ch2 <- xo.family
		}
	}()

	name3 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrBTagName}
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.b != nil {
			ch3 <- xo.b
		}
	}()

	name4 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrITagName}
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.i != nil {
			ch4 <- xo.i
		}
	}()

	name5 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrStrikeTagName}
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.strike != nil {
			ch5 <- xo.strike
		}
	}()

	name6 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrOutlineTagName}
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.outline != nil {
			ch6 <- xo.outline
		}
	}()

	name7 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrShadowTagName}
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.shadow != nil {
			ch7 <- xo.shadow
		}
	}()

	name8 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrCondenseTagName}
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.condense != nil {
			ch8 <- xo.condense
		}
	}()

	name9 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrExtendTagName}
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.extend != nil {
			ch9 <- xo.extend
		}
	}()

	name10 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrColorTagName}
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.color != nil {
			ch10 <- xo.color
		}
	}()

	name11 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrSzTagName}
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sz != nil {
			ch11 <- xo.sz
		}
	}()

	name12 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrUTagName}
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.u != nil {
			ch12 <- xo.u
		}
	}()

	name13 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrVertAlignTagName}
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.vertAlign != nil {
			ch13 <- xo.vertAlign
		}
	}()

	name14 := xml.Name{Space: xo.nameSpace, Local: RichTextRPrSchemeTagName}
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.scheme != nil {
			ch14 <- xo.scheme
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
		&NamedChannel{Name: name11, Channel: ch11},
		&NamedChannel{Name: name12, Channel: ch12},
		&NamedChannel{Name: name13, Channel: ch13},
		&NamedChannel{Name: name14, Channel: ch14},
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

func (xo *RichTextRPr) DeleteRFont() {
	xo.rFont = nil
}

func (xo *RichTextRPr) Charset() *RichTextRPrCharset {
	return xo.charset
}

func (xo *RichTextRPr) NewCharset() *RichTextRPrCharset {
	cxo := &RichTextRPrCharset{nameSpace: xo.nameSpace}
	xo.charset = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteCharset() {
	xo.charset = nil
}

func (xo *RichTextRPr) Family() *RichTextRPrFamily {
	return xo.family
}

func (xo *RichTextRPr) NewFamily() *RichTextRPrFamily {
	cxo := &RichTextRPrFamily{nameSpace: xo.nameSpace}
	xo.family = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteFamily() {
	xo.family = nil
}

func (xo *RichTextRPr) B() *RichTextRPrB {
	return xo.b
}

func (xo *RichTextRPr) NewB() *RichTextRPrB {
	cxo := &RichTextRPrB{nameSpace: xo.nameSpace}
	xo.b = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteB() {
	xo.b = nil
}

func (xo *RichTextRPr) I() *RichTextRPrI {
	return xo.i
}

func (xo *RichTextRPr) NewI() *RichTextRPrI {
	cxo := &RichTextRPrI{nameSpace: xo.nameSpace}
	xo.i = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteI() {
	xo.i = nil
}

func (xo *RichTextRPr) Strike() *RichTextRPrStrike {
	return xo.strike
}

func (xo *RichTextRPr) NewStrike() *RichTextRPrStrike {
	cxo := &RichTextRPrStrike{nameSpace: xo.nameSpace}
	xo.strike = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteStrike() {
	xo.strike = nil
}

func (xo *RichTextRPr) Outline() *RichTextRPrOutline {
	return xo.outline
}

func (xo *RichTextRPr) NewOutline() *RichTextRPrOutline {
	cxo := &RichTextRPrOutline{nameSpace: xo.nameSpace}
	xo.outline = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteOutline() {
	xo.outline = nil
}

func (xo *RichTextRPr) Shadow() *RichTextRPrShadow {
	return xo.shadow
}

func (xo *RichTextRPr) NewShadow() *RichTextRPrShadow {
	cxo := &RichTextRPrShadow{nameSpace: xo.nameSpace}
	xo.shadow = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteShadow() {
	xo.shadow = nil
}

func (xo *RichTextRPr) Condense() *RichTextRPrCondense {
	return xo.condense
}

func (xo *RichTextRPr) NewCondense() *RichTextRPrCondense {
	cxo := &RichTextRPrCondense{nameSpace: xo.nameSpace}
	xo.condense = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteCondense() {
	xo.condense = nil
}

func (xo *RichTextRPr) Extend() *RichTextRPrExtend {
	return xo.extend
}

func (xo *RichTextRPr) NewExtend() *RichTextRPrExtend {
	cxo := &RichTextRPrExtend{nameSpace: xo.nameSpace}
	xo.extend = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteExtend() {
	xo.extend = nil
}

func (xo *RichTextRPr) Color() *RichTextRPrColor {
	return xo.color
}

func (xo *RichTextRPr) NewColor() *RichTextRPrColor {
	cxo := &RichTextRPrColor{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteColor() {
	xo.color = nil
}

func (xo *RichTextRPr) Sz() *RichTextRPrSz {
	return xo.sz
}

func (xo *RichTextRPr) NewSz() *RichTextRPrSz {
	cxo := &RichTextRPrSz{nameSpace: xo.nameSpace}
	xo.sz = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteSz() {
	xo.sz = nil
}

func (xo *RichTextRPr) U() *RichTextRPrU {
	return xo.u
}

func (xo *RichTextRPr) NewU() *RichTextRPrU {
	cxo := &RichTextRPrU{nameSpace: xo.nameSpace}
	xo.u = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteU() {
	xo.u = nil
}

func (xo *RichTextRPr) VertAlign() *RichTextRPrVertAlign {
	return xo.vertAlign
}

func (xo *RichTextRPr) NewVertAlign() *RichTextRPrVertAlign {
	cxo := &RichTextRPrVertAlign{nameSpace: xo.nameSpace}
	xo.vertAlign = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteVertAlign() {
	xo.vertAlign = nil
}

func (xo *RichTextRPr) Scheme() *RichTextRPrScheme {
	return xo.scheme
}

func (xo *RichTextRPr) NewScheme() *RichTextRPrScheme {
	cxo := &RichTextRPrScheme{nameSpace: xo.nameSpace}
	xo.scheme = cxo
	return cxo
}

func (xo *RichTextRPr) DeleteScheme() {
	xo.scheme = nil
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

func (xo *RichTextRPrRFont) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrRFont) RemoveVal() {
	name := xml.Name{Local: RichTextRPrRFontValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrRFont) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrCharset) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrCharset) RemoveVal() {
	name := xml.Name{Local: RichTextRPrCharsetValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrCharset) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrFamily) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrFamily) RemoveVal() {
	name := xml.Name{Local: RichTextRPrFamilyValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrFamily) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrB) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrB) RemoveVal() {
	name := xml.Name{Local: RichTextRPrBValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrB) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrI) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrI) RemoveVal() {
	name := xml.Name{Local: RichTextRPrIValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrI) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrStrike) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrStrike) RemoveVal() {
	name := xml.Name{Local: RichTextRPrStrikeValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrStrike) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrOutline) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrOutline) RemoveVal() {
	name := xml.Name{Local: RichTextRPrOutlineValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrOutline) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrShadow) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrShadow) RemoveVal() {
	name := xml.Name{Local: RichTextRPrShadowValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrShadow) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrCondense) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrCondense) RemoveVal() {
	name := xml.Name{Local: RichTextRPrCondenseValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrCondense) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrExtend) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrExtend) RemoveVal() {
	name := xml.Name{Local: RichTextRPrExtendValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrExtend) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrColor) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrColor) RemoveAuto() {
	name := xml.Name{Local: RichTextRPrColorAutoAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRPrColor) GetIndexed() string {
	name := xml.Name{Local: RichTextRPrColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetIndexed(value string) {
	name := xml.Name{Local: RichTextRPrColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) RemoveIndexed() {
	name := xml.Name{Local: RichTextRPrColorIndexedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRPrColor) GetRgb() string {
	name := xml.Name{Local: RichTextRPrColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetRgb(value string) {
	name := xml.Name{Local: RichTextRPrColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) RemoveRgb() {
	name := xml.Name{Local: RichTextRPrColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRPrColor) GetTheme() string {
	name := xml.Name{Local: RichTextRPrColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetTheme(value string) {
	name := xml.Name{Local: RichTextRPrColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) RemoveTheme() {
	name := xml.Name{Local: RichTextRPrColorThemeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRPrColor) GetTint() string {
	name := xml.Name{Local: RichTextRPrColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRPrColor) SetTint(value string) {
	name := xml.Name{Local: RichTextRPrColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRPrColor) RemoveTint() {
	name := xml.Name{Local: RichTextRPrColorTintAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrColor) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrSz) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrSz) RemoveVal() {
	name := xml.Name{Local: RichTextRPrSzValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrSz) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrU) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrU) RemoveVal() {
	name := xml.Name{Local: RichTextRPrUValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrU) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrVertAlign) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrVertAlign) RemoveVal() {
	name := xml.Name{Local: RichTextRPrVertAlignValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrVertAlign) ReadNamedChildren() []*NamedChannel {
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

func (xo *RichTextRPrScheme) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRPrScheme) RemoveVal() {
	name := xml.Name{Local: RichTextRPrSchemeValAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RichTextRPrScheme) ReadNamedChildren() []*NamedChannel {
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

func (xo *RPh) RemoveAttribute(name xml.Name) {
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

func (xo *RPh) RemoveSb() {
	name := xml.Name{Local: RPhSbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RPh) GetEb() string {
	name := xml.Name{Local: RPhEbAttrName}
	return xo.GetAttribute(name)
}

func (xo *RPh) SetEb(value string) {
	name := xml.Name{Local: RPhEbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RPh) RemoveEb() {
	name := xml.Name{Local: RPhEbAttrName}
	xo.RemoveAttribute(name)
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

func (xo *RPh) ReadNamedChildren() []*NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: PlainTextTagName}
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.plainText != nil {
			ch0 <- xo.plainText
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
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

func (xo *RPh) DeletePlainText() {
	xo.plainText = nil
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

func (xo *PhoneticPr) RemoveAttribute(name xml.Name) {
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

func (xo *PhoneticPr) RemoveFontId() {
	name := xml.Name{Local: PhoneticPrFontIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *PhoneticPr) GetType() string {
	name := xml.Name{Local: PhoneticPrTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *PhoneticPr) SetType(value string) {
	name := xml.Name{Local: PhoneticPrTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PhoneticPr) RemoveType() {
	name := xml.Name{Local: PhoneticPrTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *PhoneticPr) GetAlignment() string {
	name := xml.Name{Local: PhoneticPrAlignmentAttrName}
	return xo.GetAttribute(name)
}

func (xo *PhoneticPr) SetAlignment(value string) {
	name := xml.Name{Local: PhoneticPrAlignmentAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PhoneticPr) RemoveAlignment() {
	name := xml.Name{Local: PhoneticPrAlignmentAttrName}
	xo.RemoveAttribute(name)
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

func (xo *PhoneticPr) ReadNamedChildren() []*NamedChannel {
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

func (xo *ExtLst) RemoveAttribute(name xml.Name) {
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

func (xo *ExtLst) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ExtLst) NewChild(name xml.Name) Element {
	return nil
}
