package types

import (
	"encoding/xml"
)

type PlainText struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type RichTextRun struct {
	nameSpace string
	attrs     []*xml.Attr
	rPr       *RichTextRunRPr
	plainText *PlainText
}

type RichTextRunRPr struct {
	nameSpace string
	attrs     []*xml.Attr
	rFont     *RichTextRunRPrRFont
	charset   *RichTextRunRPrCharset
	family    *RichTextRunRPrFamily
	b         *RichTextRunRPrB
	i         *RichTextRunRPrI
	strike    *RichTextRunRPrStrike
	outline   *RichTextRunRPrOutline
	shadow    *RichTextRunRPrShadow
	condense  *RichTextRunRPrCondense
	extend    *RichTextRunRPrExtend
	color     *RichTextRunRPrColor
	sz        *RichTextRunRPrSz
	u         *RichTextRunRPrU
	vertAlign *RichTextRunRPrVertAlign
	scheme    *RichTextRunRPrScheme
}

type RichTextRunRPrRFont struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrCharset struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrFamily struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrB struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrI struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrStrike struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrOutline struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrShadow struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrCondense struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrExtend struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrColor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrSz struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrU struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrVertAlign struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RichTextRunRPrScheme struct {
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
	PlainTextTagName                   = "t"
	RichTextRunTagName                 = "r"
	RichTextRunRPrTagName              = "rPr"
	RichTextRunRPrRFontTagName         = "rFont"
	RichTextRunRPrRFontValAttrName     = "val"
	RichTextRunRPrCharsetTagName       = "charset"
	RichTextRunRPrCharsetValAttrName   = "val"
	RichTextRunRPrFamilyTagName        = "family"
	RichTextRunRPrFamilyValAttrName    = "val"
	RichTextRunRPrBTagName             = "b"
	RichTextRunRPrBValAttrName         = "val"
	RichTextRunRPrITagName             = "i"
	RichTextRunRPrIValAttrName         = "val"
	RichTextRunRPrStrikeTagName        = "strike"
	RichTextRunRPrStrikeValAttrName    = "val"
	RichTextRunRPrOutlineTagName       = "outline"
	RichTextRunRPrOutlineValAttrName   = "val"
	RichTextRunRPrShadowTagName        = "shadow"
	RichTextRunRPrShadowValAttrName    = "val"
	RichTextRunRPrCondenseTagName      = "condense"
	RichTextRunRPrCondenseValAttrName  = "val"
	RichTextRunRPrExtendTagName        = "extend"
	RichTextRunRPrExtendValAttrName    = "val"
	RichTextRunRPrColorTagName         = "color"
	RichTextRunRPrColorAutoAttrName    = "auto"
	RichTextRunRPrColorIndexedAttrName = "indexed"
	RichTextRunRPrColorRgbAttrName     = "rgb"
	RichTextRunRPrColorThemeAttrName   = "theme"
	RichTextRunRPrColorTintAttrName    = "tint"
	RichTextRunRPrSzTagName            = "sz"
	RichTextRunRPrSzValAttrName        = "val"
	RichTextRunRPrUTagName             = "u"
	RichTextRunRPrUValAttrName         = "val"
	RichTextRunRPrVertAlignTagName     = "vertAlign"
	RichTextRunRPrVertAlignValAttrName = "val"
	RichTextRunRPrSchemeTagName        = "scheme"
	RichTextRunRPrSchemeValAttrName    = "val"
	RPhTagName                         = "rPh"
	RPhSbAttrName                      = "sb"
	RPhEbAttrName                      = "eb"
	PhoneticPrTagName                  = "phoneticPr"
	PhoneticPrFontIdAttrName           = "fontId"
	PhoneticPrTypeAttrName             = "type"
	PhoneticPrAlignmentAttrName        = "alignment"
	ExtLstTagName                      = "extLst"
)

func (xo *PlainText) Name() string {
	return PlainTextTagName
}

func (xo *PlainText) NameSpace() string {
	return xo.nameSpace
}

func (xo *PlainText) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *PlainText) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *PlainText) Child(name string) Element {
	return nil
}

func (xo *PlainText) NewChild(name string) Element {
	return nil
}

func (xo *PlainText) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRun) Name() string {
	return RichTextRunTagName
}

func (xo *RichTextRun) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRun) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.rPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.plainText; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *RichTextRun) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRun) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRun) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRun) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRun) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRun) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRun) HasCharData() bool {
	return false
}

func (xo *RichTextRun) CharData() string {
	return ""
}

func (xo *RichTextRun) SetCharData(charData string) {
}

func (xo *RichTextRun) HasChildren() bool {
	return true
}

func (xo *RichTextRun) ReadNamedChildren() []*NamedChannel {
	name0 := RichTextRunRPrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.rPr != nil {
			ch0 <- xo.rPr
		}
	}()

	name1 := PlainTextTagName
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

func (xo *RichTextRun) Child(name string) Element {
	switch name {
	case RichTextRunRPrTagName:
		return xo.rPr
	case PlainTextTagName:
		return xo.plainText
	}

	return nil
}

func (xo *RichTextRun) NewChild(name string) Element {
	switch name {
	case RichTextRunRPrTagName:
		xo.rPr = &RichTextRunRPr{}
		return xo.rPr
	case PlainTextTagName:
		xo.plainText = &PlainText{}
		return xo.plainText
	}

	return nil
}

func (xo *RichTextRun) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRun) RPr() *RichTextRunRPr {
	return xo.rPr
}

func (xo *RichTextRun) NewRPr() *RichTextRunRPr {
	cxo := &RichTextRunRPr{nameSpace: xo.nameSpace}
	xo.rPr = cxo
	return cxo
}

func (xo *RichTextRun) DeleteRPr() {
	xo.rPr = nil
}

func (xo *RichTextRun) PlainText() *PlainText {
	return xo.plainText
}

func (xo *RichTextRun) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *RichTextRun) DeletePlainText() {
	xo.plainText = nil
}

func (xo *RichTextRunRPr) Name() string {
	return RichTextRunRPrTagName
}

func (xo *RichTextRunRPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.rFont; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.charset; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.family; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.b; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.i; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.strike; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.outline; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shadow; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.condense; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extend; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sz; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.u; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.vertAlign; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.scheme; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *RichTextRunRPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPr) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPr) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPr) CharData() string {
	return ""
}

func (xo *RichTextRunRPr) SetCharData(charData string) {
}

func (xo *RichTextRunRPr) HasChildren() bool {
	return true
}

func (xo *RichTextRunRPr) ReadNamedChildren() []*NamedChannel {
	name0 := RichTextRunRPrRFontTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.rFont != nil {
			ch0 <- xo.rFont
		}
	}()

	name1 := RichTextRunRPrCharsetTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.charset != nil {
			ch1 <- xo.charset
		}
	}()

	name2 := RichTextRunRPrFamilyTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.family != nil {
			ch2 <- xo.family
		}
	}()

	name3 := RichTextRunRPrBTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.b != nil {
			ch3 <- xo.b
		}
	}()

	name4 := RichTextRunRPrITagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.i != nil {
			ch4 <- xo.i
		}
	}()

	name5 := RichTextRunRPrStrikeTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.strike != nil {
			ch5 <- xo.strike
		}
	}()

	name6 := RichTextRunRPrOutlineTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.outline != nil {
			ch6 <- xo.outline
		}
	}()

	name7 := RichTextRunRPrShadowTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.shadow != nil {
			ch7 <- xo.shadow
		}
	}()

	name8 := RichTextRunRPrCondenseTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.condense != nil {
			ch8 <- xo.condense
		}
	}()

	name9 := RichTextRunRPrExtendTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.extend != nil {
			ch9 <- xo.extend
		}
	}()

	name10 := RichTextRunRPrColorTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.color != nil {
			ch10 <- xo.color
		}
	}()

	name11 := RichTextRunRPrSzTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sz != nil {
			ch11 <- xo.sz
		}
	}()

	name12 := RichTextRunRPrUTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.u != nil {
			ch12 <- xo.u
		}
	}()

	name13 := RichTextRunRPrVertAlignTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.vertAlign != nil {
			ch13 <- xo.vertAlign
		}
	}()

	name14 := RichTextRunRPrSchemeTagName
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

func (xo *RichTextRunRPr) Child(name string) Element {
	switch name {
	case RichTextRunRPrRFontTagName:
		return xo.rFont
	case RichTextRunRPrCharsetTagName:
		return xo.charset
	case RichTextRunRPrFamilyTagName:
		return xo.family
	case RichTextRunRPrBTagName:
		return xo.b
	case RichTextRunRPrITagName:
		return xo.i
	case RichTextRunRPrStrikeTagName:
		return xo.strike
	case RichTextRunRPrOutlineTagName:
		return xo.outline
	case RichTextRunRPrShadowTagName:
		return xo.shadow
	case RichTextRunRPrCondenseTagName:
		return xo.condense
	case RichTextRunRPrExtendTagName:
		return xo.extend
	case RichTextRunRPrColorTagName:
		return xo.color
	case RichTextRunRPrSzTagName:
		return xo.sz
	case RichTextRunRPrUTagName:
		return xo.u
	case RichTextRunRPrVertAlignTagName:
		return xo.vertAlign
	case RichTextRunRPrSchemeTagName:
		return xo.scheme
	}

	return nil
}

func (xo *RichTextRunRPr) NewChild(name string) Element {
	switch name {
	case RichTextRunRPrRFontTagName:
		xo.rFont = &RichTextRunRPrRFont{}
		return xo.rFont
	case RichTextRunRPrCharsetTagName:
		xo.charset = &RichTextRunRPrCharset{}
		return xo.charset
	case RichTextRunRPrFamilyTagName:
		xo.family = &RichTextRunRPrFamily{}
		return xo.family
	case RichTextRunRPrBTagName:
		xo.b = &RichTextRunRPrB{}
		return xo.b
	case RichTextRunRPrITagName:
		xo.i = &RichTextRunRPrI{}
		return xo.i
	case RichTextRunRPrStrikeTagName:
		xo.strike = &RichTextRunRPrStrike{}
		return xo.strike
	case RichTextRunRPrOutlineTagName:
		xo.outline = &RichTextRunRPrOutline{}
		return xo.outline
	case RichTextRunRPrShadowTagName:
		xo.shadow = &RichTextRunRPrShadow{}
		return xo.shadow
	case RichTextRunRPrCondenseTagName:
		xo.condense = &RichTextRunRPrCondense{}
		return xo.condense
	case RichTextRunRPrExtendTagName:
		xo.extend = &RichTextRunRPrExtend{}
		return xo.extend
	case RichTextRunRPrColorTagName:
		xo.color = &RichTextRunRPrColor{}
		return xo.color
	case RichTextRunRPrSzTagName:
		xo.sz = &RichTextRunRPrSz{}
		return xo.sz
	case RichTextRunRPrUTagName:
		xo.u = &RichTextRunRPrU{}
		return xo.u
	case RichTextRunRPrVertAlignTagName:
		xo.vertAlign = &RichTextRunRPrVertAlign{}
		return xo.vertAlign
	case RichTextRunRPrSchemeTagName:
		xo.scheme = &RichTextRunRPrScheme{}
		return xo.scheme
	}

	return nil
}

func (xo *RichTextRunRPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPr) RFont() *RichTextRunRPrRFont {
	return xo.rFont
}

func (xo *RichTextRunRPr) NewRFont() *RichTextRunRPrRFont {
	cxo := &RichTextRunRPrRFont{nameSpace: xo.nameSpace}
	xo.rFont = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteRFont() {
	xo.rFont = nil
}

func (xo *RichTextRunRPr) Charset() *RichTextRunRPrCharset {
	return xo.charset
}

func (xo *RichTextRunRPr) NewCharset() *RichTextRunRPrCharset {
	cxo := &RichTextRunRPrCharset{nameSpace: xo.nameSpace}
	xo.charset = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteCharset() {
	xo.charset = nil
}

func (xo *RichTextRunRPr) Family() *RichTextRunRPrFamily {
	return xo.family
}

func (xo *RichTextRunRPr) NewFamily() *RichTextRunRPrFamily {
	cxo := &RichTextRunRPrFamily{nameSpace: xo.nameSpace}
	xo.family = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteFamily() {
	xo.family = nil
}

func (xo *RichTextRunRPr) B() *RichTextRunRPrB {
	return xo.b
}

func (xo *RichTextRunRPr) NewB() *RichTextRunRPrB {
	cxo := &RichTextRunRPrB{nameSpace: xo.nameSpace}
	xo.b = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteB() {
	xo.b = nil
}

func (xo *RichTextRunRPr) I() *RichTextRunRPrI {
	return xo.i
}

func (xo *RichTextRunRPr) NewI() *RichTextRunRPrI {
	cxo := &RichTextRunRPrI{nameSpace: xo.nameSpace}
	xo.i = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteI() {
	xo.i = nil
}

func (xo *RichTextRunRPr) Strike() *RichTextRunRPrStrike {
	return xo.strike
}

func (xo *RichTextRunRPr) NewStrike() *RichTextRunRPrStrike {
	cxo := &RichTextRunRPrStrike{nameSpace: xo.nameSpace}
	xo.strike = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteStrike() {
	xo.strike = nil
}

func (xo *RichTextRunRPr) Outline() *RichTextRunRPrOutline {
	return xo.outline
}

func (xo *RichTextRunRPr) NewOutline() *RichTextRunRPrOutline {
	cxo := &RichTextRunRPrOutline{nameSpace: xo.nameSpace}
	xo.outline = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteOutline() {
	xo.outline = nil
}

func (xo *RichTextRunRPr) Shadow() *RichTextRunRPrShadow {
	return xo.shadow
}

func (xo *RichTextRunRPr) NewShadow() *RichTextRunRPrShadow {
	cxo := &RichTextRunRPrShadow{nameSpace: xo.nameSpace}
	xo.shadow = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteShadow() {
	xo.shadow = nil
}

func (xo *RichTextRunRPr) Condense() *RichTextRunRPrCondense {
	return xo.condense
}

func (xo *RichTextRunRPr) NewCondense() *RichTextRunRPrCondense {
	cxo := &RichTextRunRPrCondense{nameSpace: xo.nameSpace}
	xo.condense = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteCondense() {
	xo.condense = nil
}

func (xo *RichTextRunRPr) Extend() *RichTextRunRPrExtend {
	return xo.extend
}

func (xo *RichTextRunRPr) NewExtend() *RichTextRunRPrExtend {
	cxo := &RichTextRunRPrExtend{nameSpace: xo.nameSpace}
	xo.extend = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteExtend() {
	xo.extend = nil
}

func (xo *RichTextRunRPr) Color() *RichTextRunRPrColor {
	return xo.color
}

func (xo *RichTextRunRPr) NewColor() *RichTextRunRPrColor {
	cxo := &RichTextRunRPrColor{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteColor() {
	xo.color = nil
}

func (xo *RichTextRunRPr) Sz() *RichTextRunRPrSz {
	return xo.sz
}

func (xo *RichTextRunRPr) NewSz() *RichTextRunRPrSz {
	cxo := &RichTextRunRPrSz{nameSpace: xo.nameSpace}
	xo.sz = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteSz() {
	xo.sz = nil
}

func (xo *RichTextRunRPr) U() *RichTextRunRPrU {
	return xo.u
}

func (xo *RichTextRunRPr) NewU() *RichTextRunRPrU {
	cxo := &RichTextRunRPrU{nameSpace: xo.nameSpace}
	xo.u = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteU() {
	xo.u = nil
}

func (xo *RichTextRunRPr) VertAlign() *RichTextRunRPrVertAlign {
	return xo.vertAlign
}

func (xo *RichTextRunRPr) NewVertAlign() *RichTextRunRPrVertAlign {
	cxo := &RichTextRunRPrVertAlign{nameSpace: xo.nameSpace}
	xo.vertAlign = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteVertAlign() {
	xo.vertAlign = nil
}

func (xo *RichTextRunRPr) Scheme() *RichTextRunRPrScheme {
	return xo.scheme
}

func (xo *RichTextRunRPr) NewScheme() *RichTextRunRPrScheme {
	cxo := &RichTextRunRPrScheme{nameSpace: xo.nameSpace}
	xo.scheme = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteScheme() {
	xo.scheme = nil
}

func (xo *RichTextRunRPrRFont) Name() string {
	return RichTextRunRPrRFontTagName
}

func (xo *RichTextRunRPrRFont) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrRFont) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrRFont) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrRFont) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrRFont) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrRFont) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrRFont) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrRFont) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrRFont) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrRFontValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrRFont) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrRFontValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrRFont) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrRFontValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrRFont) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrRFont) CharData() string {
	return ""
}

func (xo *RichTextRunRPrRFont) SetCharData(charData string) {
}

func (xo *RichTextRunRPrRFont) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrRFont) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrRFont) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrRFont) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrRFont) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrCharset) Name() string {
	return RichTextRunRPrCharsetTagName
}

func (xo *RichTextRunRPrCharset) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrCharset) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrCharset) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrCharset) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrCharset) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrCharset) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrCharset) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrCharset) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrCharset) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrCharsetValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrCharset) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrCharsetValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrCharset) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrCharsetValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrCharset) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrCharset) CharData() string {
	return ""
}

func (xo *RichTextRunRPrCharset) SetCharData(charData string) {
}

func (xo *RichTextRunRPrCharset) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrCharset) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrCharset) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrCharset) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrCharset) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrFamily) Name() string {
	return RichTextRunRPrFamilyTagName
}

func (xo *RichTextRunRPrFamily) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrFamily) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrFamily) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrFamily) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrFamily) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrFamily) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrFamily) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrFamily) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrFamily) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrFamilyValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrFamily) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrFamilyValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrFamily) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrFamilyValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrFamily) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrFamily) CharData() string {
	return ""
}

func (xo *RichTextRunRPrFamily) SetCharData(charData string) {
}

func (xo *RichTextRunRPrFamily) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrFamily) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrFamily) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrFamily) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrFamily) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrB) Name() string {
	return RichTextRunRPrBTagName
}

func (xo *RichTextRunRPrB) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrB) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrB) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrB) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrB) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrB) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrB) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrB) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrB) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrBValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrB) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrBValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrB) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrBValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrB) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrB) CharData() string {
	return ""
}

func (xo *RichTextRunRPrB) SetCharData(charData string) {
}

func (xo *RichTextRunRPrB) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrB) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrB) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrB) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrB) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrI) Name() string {
	return RichTextRunRPrITagName
}

func (xo *RichTextRunRPrI) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrI) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrI) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrI) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrI) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrI) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrI) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrI) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrI) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrIValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrI) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrIValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrI) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrIValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrI) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrI) CharData() string {
	return ""
}

func (xo *RichTextRunRPrI) SetCharData(charData string) {
}

func (xo *RichTextRunRPrI) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrI) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrI) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrI) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrI) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrStrike) Name() string {
	return RichTextRunRPrStrikeTagName
}

func (xo *RichTextRunRPrStrike) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrStrike) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrStrike) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrStrike) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrStrike) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrStrike) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrStrike) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrStrike) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrStrike) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrStrikeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrStrike) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrStrikeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrStrike) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrStrikeValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrStrike) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrStrike) CharData() string {
	return ""
}

func (xo *RichTextRunRPrStrike) SetCharData(charData string) {
}

func (xo *RichTextRunRPrStrike) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrStrike) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrStrike) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrStrike) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrStrike) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrOutline) Name() string {
	return RichTextRunRPrOutlineTagName
}

func (xo *RichTextRunRPrOutline) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrOutline) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrOutline) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrOutline) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrOutline) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrOutline) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrOutline) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrOutline) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrOutline) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrOutlineValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrOutline) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrOutlineValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrOutline) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrOutlineValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrOutline) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrOutline) CharData() string {
	return ""
}

func (xo *RichTextRunRPrOutline) SetCharData(charData string) {
}

func (xo *RichTextRunRPrOutline) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrOutline) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrOutline) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrOutline) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrOutline) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrShadow) Name() string {
	return RichTextRunRPrShadowTagName
}

func (xo *RichTextRunRPrShadow) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrShadow) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrShadow) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrShadow) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrShadow) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrShadow) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrShadow) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrShadow) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrShadow) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrShadowValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrShadow) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrShadowValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrShadow) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrShadowValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrShadow) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrShadow) CharData() string {
	return ""
}

func (xo *RichTextRunRPrShadow) SetCharData(charData string) {
}

func (xo *RichTextRunRPrShadow) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrShadow) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrShadow) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrShadow) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrShadow) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrCondense) Name() string {
	return RichTextRunRPrCondenseTagName
}

func (xo *RichTextRunRPrCondense) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrCondense) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrCondense) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrCondense) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrCondense) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrCondense) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrCondense) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrCondense) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrCondense) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrCondenseValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrCondense) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrCondenseValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrCondense) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrCondenseValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrCondense) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrCondense) CharData() string {
	return ""
}

func (xo *RichTextRunRPrCondense) SetCharData(charData string) {
}

func (xo *RichTextRunRPrCondense) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrCondense) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrCondense) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrCondense) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrCondense) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrExtend) Name() string {
	return RichTextRunRPrExtendTagName
}

func (xo *RichTextRunRPrExtend) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrExtend) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrExtend) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrExtend) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrExtend) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrExtend) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrExtend) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrExtend) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrExtend) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrExtendValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrExtend) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrExtendValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrExtend) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrExtendValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrExtend) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrExtend) CharData() string {
	return ""
}

func (xo *RichTextRunRPrExtend) SetCharData(charData string) {
}

func (xo *RichTextRunRPrExtend) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrExtend) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrExtend) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrExtend) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrExtend) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrColor) Name() string {
	return RichTextRunRPrColorTagName
}

func (xo *RichTextRunRPrColor) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrColor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrColor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrColor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrColor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrColor) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrColor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrColor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrColor) GetAuto() string {
	name := xml.Name{Local: RichTextRunRPrColorAutoAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrColor) SetAuto(value string) {
	name := xml.Name{Local: RichTextRunRPrColorAutoAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrColor) RemoveAuto() {
	name := xml.Name{Local: RichTextRunRPrColorAutoAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrColor) GetIndexed() string {
	name := xml.Name{Local: RichTextRunRPrColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrColor) SetIndexed(value string) {
	name := xml.Name{Local: RichTextRunRPrColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrColor) RemoveIndexed() {
	name := xml.Name{Local: RichTextRunRPrColorIndexedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrColor) GetRgb() string {
	name := xml.Name{Local: RichTextRunRPrColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrColor) SetRgb(value string) {
	name := xml.Name{Local: RichTextRunRPrColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrColor) RemoveRgb() {
	name := xml.Name{Local: RichTextRunRPrColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrColor) GetTheme() string {
	name := xml.Name{Local: RichTextRunRPrColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrColor) SetTheme(value string) {
	name := xml.Name{Local: RichTextRunRPrColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrColor) RemoveTheme() {
	name := xml.Name{Local: RichTextRunRPrColorThemeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrColor) GetTint() string {
	name := xml.Name{Local: RichTextRunRPrColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrColor) SetTint(value string) {
	name := xml.Name{Local: RichTextRunRPrColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrColor) RemoveTint() {
	name := xml.Name{Local: RichTextRunRPrColorTintAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrColor) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrColor) CharData() string {
	return ""
}

func (xo *RichTextRunRPrColor) SetCharData(charData string) {
}

func (xo *RichTextRunRPrColor) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrColor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrColor) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrColor) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrColor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrSz) Name() string {
	return RichTextRunRPrSzTagName
}

func (xo *RichTextRunRPrSz) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrSz) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrSz) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrSz) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrSz) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrSz) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrSz) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrSz) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrSz) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrSzValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrSz) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrSzValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrSz) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrSzValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrSz) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrSz) CharData() string {
	return ""
}

func (xo *RichTextRunRPrSz) SetCharData(charData string) {
}

func (xo *RichTextRunRPrSz) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrSz) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrSz) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrSz) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrSz) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrU) Name() string {
	return RichTextRunRPrUTagName
}

func (xo *RichTextRunRPrU) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrU) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrU) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrU) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrU) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrU) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrU) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrU) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrU) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrUValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrU) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrUValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrU) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrUValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrU) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrU) CharData() string {
	return ""
}

func (xo *RichTextRunRPrU) SetCharData(charData string) {
}

func (xo *RichTextRunRPrU) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrU) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrU) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrU) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrU) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrVertAlign) Name() string {
	return RichTextRunRPrVertAlignTagName
}

func (xo *RichTextRunRPrVertAlign) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrVertAlign) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrVertAlign) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrVertAlign) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrVertAlign) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrVertAlign) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrVertAlign) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrVertAlign) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrVertAlign) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrVertAlignValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrVertAlign) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrVertAlignValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrVertAlign) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrVertAlignValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrVertAlign) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrVertAlign) CharData() string {
	return ""
}

func (xo *RichTextRunRPrVertAlign) SetCharData(charData string) {
}

func (xo *RichTextRunRPrVertAlign) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrVertAlign) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrVertAlign) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrVertAlign) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrVertAlign) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RichTextRunRPrScheme) Name() string {
	return RichTextRunRPrSchemeTagName
}

func (xo *RichTextRunRPrScheme) NameSpace() string {
	return xo.nameSpace
}

func (xo *RichTextRunRPrScheme) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RichTextRunRPrScheme) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RichTextRunRPrScheme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RichTextRunRPrScheme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RichTextRunRPrScheme) RemoveAttribute(name xml.Name) {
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

func (xo *RichTextRunRPrScheme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RichTextRunRPrScheme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RichTextRunRPrScheme) GetVal() string {
	name := xml.Name{Local: RichTextRunRPrSchemeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RichTextRunRPrScheme) SetVal(value string) {
	name := xml.Name{Local: RichTextRunRPrSchemeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RichTextRunRPrScheme) RemoveVal() {
	name := xml.Name{Local: RichTextRunRPrSchemeValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RichTextRunRPrScheme) HasCharData() bool {
	return false
}

func (xo *RichTextRunRPrScheme) CharData() string {
	return ""
}

func (xo *RichTextRunRPrScheme) SetCharData(charData string) {
}

func (xo *RichTextRunRPrScheme) HasChildren() bool {
	return false
}

func (xo *RichTextRunRPrScheme) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RichTextRunRPrScheme) Child(name string) Element {
	return nil
}

func (xo *RichTextRunRPrScheme) NewChild(name string) Element {
	return nil
}

func (xo *RichTextRunRPrScheme) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RPh) Name() string {
	return RPhTagName
}

func (xo *RPh) NameSpace() string {
	return xo.nameSpace
}

func (xo *RPh) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.plainText; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *RPh) Attributes() []*xml.Attr {
	return xo.attrs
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
	name0 := PlainTextTagName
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

func (xo *RPh) Child(name string) Element {
	switch name {
	case PlainTextTagName:
		return xo.plainText
	}

	return nil
}

func (xo *RPh) NewChild(name string) Element {
	switch name {
	case PlainTextTagName:
		xo.plainText = &PlainText{}
		return xo.plainText
	}

	return nil
}

func (xo *RPh) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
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

func (xo *PhoneticPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *PhoneticPr) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *PhoneticPr) Child(name string) Element {
	return nil
}

func (xo *PhoneticPr) NewChild(name string) Element {
	return nil
}

func (xo *PhoneticPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ExtLst) Name() string {
	return ExtLstTagName
}

func (xo *ExtLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ExtLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ExtLst) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *ExtLst) Child(name string) Element {
	return nil
}

func (xo *ExtLst) NewChild(name string) Element {
	return nil
}

func (xo *ExtLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
