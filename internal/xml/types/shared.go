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

type SolidFill struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type GradFill struct {
	nameSpace string
	attrs     []*xml.Attr
	gsLst     *GradFillGsLst
	lin       *GradFillLin
	path      *GradFillPath
	tileRect  *GradFillTileRect
}

type GradFillGsLst struct {
	nameSpace string
	attrs     []*xml.Attr
	gss       []*GradFillGsLstGs
}

type GradFillGsLstGs struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type GradFillLin struct {
	nameSpace string
	attrs     []*xml.Attr
}

type GradFillPath struct {
	nameSpace  string
	attrs      []*xml.Attr
	fillToRect *GradFillPathFillToRect
}

type GradFillPathFillToRect struct {
	nameSpace string
	attrs     []*xml.Attr
}

type GradFillTileRect struct {
	nameSpace string
	attrs     []*xml.Attr
}

type PattFill struct {
	nameSpace string
	attrs     []*xml.Attr
	fgClr     *PattFillFgClr
	bgClr     *PattFillBgClr
}

type PattFillFgClr struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type PattFillBgClr struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ScrgbClr struct {
	nameSpace string
	attrs     []*xml.Attr
	tint      *Tint
	shade     *Shade
	comp      *Comp
	inv       *Inv
	gray      *Gray
	alpha     *Alpha
	alphaOff  *AlphaOff
	alphaMod  *AlphaMod
	hue       *Hue
	hueOff    *HueOff
	hueMod    *HueMod
	sat       *Sat
	satOff    *SatOff
	satMod    *SatMod
	lum       *Lum
	lumOff    *LumOff
	lumMod    *LumMod
	red       *Red
	redOff    *RedOff
	redMod    *RedMod
	green     *Green
	greenOff  *GreenOff
	greenMod  *GreenMod
	blue      *Blue
	blueOff   *BlueOff
	blueMod   *BlueMod
	gamma     *Gamma
	invGamma  *InvGamma
}

type SrgbClr struct {
	nameSpace string
	attrs     []*xml.Attr
	tint      *Tint
	shade     *Shade
	comp      *Comp
	inv       *Inv
	gray      *Gray
	alpha     *Alpha
	alphaOff  *AlphaOff
	alphaMod  *AlphaMod
	hue       *Hue
	hueOff    *HueOff
	hueMod    *HueMod
	sat       *Sat
	satOff    *SatOff
	satMod    *SatMod
	lum       *Lum
	lumOff    *LumOff
	lumMod    *LumMod
	red       *Red
	redOff    *RedOff
	redMod    *RedMod
	green     *Green
	greenOff  *GreenOff
	greenMod  *GreenMod
	blue      *Blue
	blueOff   *BlueOff
	blueMod   *BlueMod
	gamma     *Gamma
	invGamma  *InvGamma
}

type HslClr struct {
	nameSpace string
	attrs     []*xml.Attr
	tint      *Tint
	shade     *Shade
	comp      *Comp
	inv       *Inv
	gray      *Gray
	alpha     *Alpha
	alphaOff  *AlphaOff
	alphaMod  *AlphaMod
	hue       *Hue
	hueOff    *HueOff
	hueMod    *HueMod
	sat       *Sat
	satOff    *SatOff
	satMod    *SatMod
	lum       *Lum
	lumOff    *LumOff
	lumMod    *LumMod
	red       *Red
	redOff    *RedOff
	redMod    *RedMod
	green     *Green
	greenOff  *GreenOff
	greenMod  *GreenMod
	blue      *Blue
	blueOff   *BlueOff
	blueMod   *BlueMod
	gamma     *Gamma
	invGamma  *InvGamma
}

type SysClr struct {
	nameSpace string
	attrs     []*xml.Attr
	tint      *Tint
	shade     *Shade
	comp      *Comp
	inv       *Inv
	gray      *Gray
	alpha     *Alpha
	alphaOff  *AlphaOff
	alphaMod  *AlphaMod
	hue       *Hue
	hueOff    *HueOff
	hueMod    *HueMod
	sat       *Sat
	satOff    *SatOff
	satMod    *SatMod
	lum       *Lum
	lumOff    *LumOff
	lumMod    *LumMod
	red       *Red
	redOff    *RedOff
	redMod    *RedMod
	green     *Green
	greenOff  *GreenOff
	greenMod  *GreenMod
	blue      *Blue
	blueOff   *BlueOff
	blueMod   *BlueMod
	gamma     *Gamma
	invGamma  *InvGamma
}

type SchemeClr struct {
	nameSpace string
	attrs     []*xml.Attr
	tint      *Tint
	shade     *Shade
	comp      *Comp
	inv       *Inv
	gray      *Gray
	alpha     *Alpha
	alphaOff  *AlphaOff
	alphaMod  *AlphaMod
	hue       *Hue
	hueOff    *HueOff
	hueMod    *HueMod
	sat       *Sat
	satOff    *SatOff
	satMod    *SatMod
	lum       *Lum
	lumOff    *LumOff
	lumMod    *LumMod
	red       *Red
	redOff    *RedOff
	redMod    *RedMod
	green     *Green
	greenOff  *GreenOff
	greenMod  *GreenMod
	blue      *Blue
	blueOff   *BlueOff
	blueMod   *BlueMod
	gamma     *Gamma
	invGamma  *InvGamma
}

type PrstClr struct {
	nameSpace string
	attrs     []*xml.Attr
	tint      *Tint
	shade     *Shade
	comp      *Comp
	inv       *Inv
	gray      *Gray
	alpha     *Alpha
	alphaOff  *AlphaOff
	alphaMod  *AlphaMod
	hue       *Hue
	hueOff    *HueOff
	hueMod    *HueMod
	sat       *Sat
	satOff    *SatOff
	satMod    *SatMod
	lum       *Lum
	lumOff    *LumOff
	lumMod    *LumMod
	red       *Red
	redOff    *RedOff
	redMod    *RedMod
	green     *Green
	greenOff  *GreenOff
	greenMod  *GreenMod
	blue      *Blue
	blueOff   *BlueOff
	blueMod   *BlueMod
	gamma     *Gamma
	invGamma  *InvGamma
}

type Tint struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Shade struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Comp struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Inv struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Gray struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Alpha struct {
	nameSpace string
	attrs     []*xml.Attr
}

type AlphaOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type AlphaMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Hue struct {
	nameSpace string
	attrs     []*xml.Attr
}

type HueOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type HueMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Sat struct {
	nameSpace string
	attrs     []*xml.Attr
}

type SatOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type SatMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Lum struct {
	nameSpace string
	attrs     []*xml.Attr
}

type LumOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type LumMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Red struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RedOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type RedMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Green struct {
	nameSpace string
	attrs     []*xml.Attr
}

type GreenOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type GreenMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Blue struct {
	nameSpace string
	attrs     []*xml.Attr
}

type BlueOff struct {
	nameSpace string
	attrs     []*xml.Attr
}

type BlueMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Gamma struct {
	nameSpace string
	attrs     []*xml.Attr
}

type InvGamma struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Latin struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Ea struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Cs struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Font struct {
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
	SolidFillTagName                   = "solidFill"
	GradFillTagName                    = "gradFill"
	GradFillFlipAttrName               = "flip"
	GradFillRotWithShapeAttrName       = "rotWithShape"
	GradFillGsLstTagName               = "gsLst"
	GradFillGsLstGsTagName             = "gs"
	GradFillGsLstGsPosAttrName         = "pos"
	GradFillLinTagName                 = "lin"
	GradFillLinAngAttrName             = "ang"
	GradFillLinScaledAttrName          = "scaled"
	GradFillPathTagName                = "path"
	GradFillPathPathAttrName           = "path"
	GradFillPathFillToRectTagName      = "fillToRect"
	GradFillPathFillToRectLAttrName    = "l"
	GradFillPathFillToRectTAttrName    = "t"
	GradFillPathFillToRectRAttrName    = "r"
	GradFillPathFillToRectBAttrName    = "b"
	GradFillTileRectTagName            = "tileRect"
	GradFillTileRectLAttrName          = "l"
	GradFillTileRectTAttrName          = "t"
	GradFillTileRectRAttrName          = "r"
	GradFillTileRectBAttrName          = "b"
	PattFillTagName                    = "pattFill"
	PattFillPrstAttrName               = "prst"
	PattFillFgClrTagName               = "fgClr"
	PattFillBgClrTagName               = "bgClr"
	ScrgbClrTagName                    = "scrgbClr"
	ScrgbClrRAttrName                  = "r"
	ScrgbClrGAttrName                  = "g"
	ScrgbClrBAttrName                  = "b"
	SrgbClrTagName                     = "srgbClr"
	SrgbClrValAttrName                 = "val"
	HslClrTagName                      = "hslClr"
	HslClrHueAttrName                  = "hue"
	HslClrSatAttrName                  = "sat"
	HslClrLumAttrName                  = "lum"
	SysClrTagName                      = "sysClr"
	SysClrValAttrName                  = "val"
	SysClrLastClrAttrName              = "lastClr"
	SchemeClrTagName                   = "schemeClr"
	SchemeClrValAttrName               = "val"
	PrstClrTagName                     = "prstClr"
	PrstClrValAttrName                 = "val"
	TintTagName                        = "tint"
	TintValAttrName                    = "val"
	ShadeTagName                       = "shade"
	ShadeValAttrName                   = "val"
	CompTagName                        = "comp"
	InvTagName                         = "inv"
	GrayTagName                        = "gray"
	AlphaTagName                       = "alpha"
	AlphaValAttrName                   = "val"
	AlphaOffTagName                    = "alphaOff"
	AlphaOffValAttrName                = "val"
	AlphaModTagName                    = "alphaMod"
	AlphaModValAttrName                = "val"
	HueTagName                         = "hue"
	HueValAttrName                     = "val"
	HueOffTagName                      = "hueOff"
	HueOffValAttrName                  = "val"
	HueModTagName                      = "hueMod"
	HueModValAttrName                  = "val"
	SatTagName                         = "sat"
	SatValAttrName                     = "val"
	SatOffTagName                      = "satOff"
	SatOffValAttrName                  = "val"
	SatModTagName                      = "satMod"
	SatModValAttrName                  = "val"
	LumTagName                         = "lum"
	LumValAttrName                     = "val"
	LumOffTagName                      = "lumOff"
	LumOffValAttrName                  = "val"
	LumModTagName                      = "lumMod"
	LumModValAttrName                  = "val"
	RedTagName                         = "red"
	RedValAttrName                     = "val"
	RedOffTagName                      = "redOff"
	RedOffValAttrName                  = "val"
	RedModTagName                      = "redMod"
	RedModValAttrName                  = "val"
	GreenTagName                       = "green"
	GreenValAttrName                   = "val"
	GreenOffTagName                    = "greenOff"
	GreenOffValAttrName                = "val"
	GreenModTagName                    = "greenMod"
	GreenModValAttrName                = "val"
	BlueTagName                        = "blue"
	BlueValAttrName                    = "val"
	BlueOffTagName                     = "blueOff"
	BlueOffValAttrName                 = "val"
	BlueModTagName                     = "blueMod"
	BlueModValAttrName                 = "val"
	GammaTagName                       = "gamma"
	InvGammaTagName                    = "invGamma"
	LatinTagName                       = "latin"
	LatinTypefaceAttrName              = "typeface"
	LatinPanoseAttrName                = "panose"
	LatinPitchFamilyAttrName           = "pitchFamily"
	LatinCharsetAttrName               = "charset"
	EaTagName                          = "ea"
	EaTypefaceAttrName                 = "typeface"
	EaPanoseAttrName                   = "panose"
	EaPitchFamilyAttrName              = "pitchFamily"
	EaCharsetAttrName                  = "charset"
	CsTagName                          = "cs"
	CsTypefaceAttrName                 = "typeface"
	CsPanoseAttrName                   = "panose"
	CsPitchFamilyAttrName              = "pitchFamily"
	CsCharsetAttrName                  = "charset"
	FontTagName                        = "font"
	FontScriptAttrName                 = "script"
	FontTypefaceAttrName               = "typeface"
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

func (xo *SolidFill) Name() string {
	return SolidFillTagName
}

func (xo *SolidFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *SolidFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.scrgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.srgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hslClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sysClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.schemeClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.prstClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *SolidFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SolidFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SolidFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SolidFill) RemoveAttribute(name xml.Name) {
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

func (xo *SolidFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SolidFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SolidFill) HasCharData() bool {
	return false
}

func (xo *SolidFill) CharData() string {
	return ""
}

func (xo *SolidFill) SetCharData(charData string) {
}

func (xo *SolidFill) HasChildren() bool {
	return true
}

func (xo *SolidFill) ReadNamedChildren() []*NamedChannel {
	name0 := ScrgbClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.scrgbClr != nil {
			ch0 <- xo.scrgbClr
		}
	}()

	name1 := SrgbClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.srgbClr != nil {
			ch1 <- xo.srgbClr
		}
	}()

	name2 := HslClrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.hslClr != nil {
			ch2 <- xo.hslClr
		}
	}()

	name3 := SysClrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.sysClr != nil {
			ch3 <- xo.sysClr
		}
	}()

	name4 := SchemeClrTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.schemeClr != nil {
			ch4 <- xo.schemeClr
		}
	}()

	name5 := PrstClrTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.prstClr != nil {
			ch5 <- xo.prstClr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
	}
}

func (xo *SolidFill) Child(name string) Element {
	switch name {
	case ScrgbClrTagName:
		return xo.scrgbClr
	case SrgbClrTagName:
		return xo.srgbClr
	case HslClrTagName:
		return xo.hslClr
	case SysClrTagName:
		return xo.sysClr
	case SchemeClrTagName:
		return xo.schemeClr
	case PrstClrTagName:
		return xo.prstClr
	}

	return nil
}

func (xo *SolidFill) NewChild(name string) Element {
	switch name {
	case ScrgbClrTagName:
		xo.scrgbClr = &ScrgbClr{}
		return xo.scrgbClr
	case SrgbClrTagName:
		xo.srgbClr = &SrgbClr{}
		return xo.srgbClr
	case HslClrTagName:
		xo.hslClr = &HslClr{}
		return xo.hslClr
	case SysClrTagName:
		xo.sysClr = &SysClr{}
		return xo.sysClr
	case SchemeClrTagName:
		xo.schemeClr = &SchemeClr{}
		return xo.schemeClr
	case PrstClrTagName:
		xo.prstClr = &PrstClr{}
		return xo.prstClr
	}

	return nil
}

func (xo *SolidFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SolidFill) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *SolidFill) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *SolidFill) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *SolidFill) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *SolidFill) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *SolidFill) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *SolidFill) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *SolidFill) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *SolidFill) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *SolidFill) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *SolidFill) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *SolidFill) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *SolidFill) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *SolidFill) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *SolidFill) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *SolidFill) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *SolidFill) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *SolidFill) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *GradFill) Name() string {
	return GradFillTagName
}

func (xo *GradFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.gsLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lin; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.path; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tileRect; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *GradFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFill) RemoveAttribute(name xml.Name) {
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

func (xo *GradFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFill) GetFlip() string {
	name := xml.Name{Local: GradFillFlipAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFill) SetFlip(value string) {
	name := xml.Name{Local: GradFillFlipAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFill) RemoveFlip() {
	name := xml.Name{Local: GradFillFlipAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFill) GetRotWithShape() string {
	name := xml.Name{Local: GradFillRotWithShapeAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFill) SetRotWithShape(value string) {
	name := xml.Name{Local: GradFillRotWithShapeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFill) RemoveRotWithShape() {
	name := xml.Name{Local: GradFillRotWithShapeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFill) HasCharData() bool {
	return false
}

func (xo *GradFill) CharData() string {
	return ""
}

func (xo *GradFill) SetCharData(charData string) {
}

func (xo *GradFill) HasChildren() bool {
	return true
}

func (xo *GradFill) ReadNamedChildren() []*NamedChannel {
	name0 := GradFillGsLstTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.gsLst != nil {
			ch0 <- xo.gsLst
		}
	}()

	name1 := GradFillLinTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.lin != nil {
			ch1 <- xo.lin
		}
	}()

	name2 := GradFillPathTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.path != nil {
			ch2 <- xo.path
		}
	}()

	name3 := GradFillTileRectTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.tileRect != nil {
			ch3 <- xo.tileRect
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *GradFill) Child(name string) Element {
	switch name {
	case GradFillGsLstTagName:
		return xo.gsLst
	case GradFillLinTagName:
		return xo.lin
	case GradFillPathTagName:
		return xo.path
	case GradFillTileRectTagName:
		return xo.tileRect
	}

	return nil
}

func (xo *GradFill) NewChild(name string) Element {
	switch name {
	case GradFillGsLstTagName:
		xo.gsLst = &GradFillGsLst{}
		return xo.gsLst
	case GradFillLinTagName:
		xo.lin = &GradFillLin{}
		return xo.lin
	case GradFillPathTagName:
		xo.path = &GradFillPath{}
		return xo.path
	case GradFillTileRectTagName:
		xo.tileRect = &GradFillTileRect{}
		return xo.tileRect
	}

	return nil
}

func (xo *GradFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GradFill) GsLst() *GradFillGsLst {
	return xo.gsLst
}

func (xo *GradFill) NewGsLst() *GradFillGsLst {
	cxo := &GradFillGsLst{nameSpace: xo.nameSpace}
	xo.gsLst = cxo
	return cxo
}

func (xo *GradFill) DeleteGsLst() {
	xo.gsLst = nil
}

func (xo *GradFill) Lin() *GradFillLin {
	return xo.lin
}

func (xo *GradFill) NewLin() *GradFillLin {
	cxo := &GradFillLin{nameSpace: xo.nameSpace}
	xo.lin = cxo
	return cxo
}

func (xo *GradFill) DeleteLin() {
	xo.lin = nil
}

func (xo *GradFill) Path() *GradFillPath {
	return xo.path
}

func (xo *GradFill) NewPath() *GradFillPath {
	cxo := &GradFillPath{nameSpace: xo.nameSpace}
	xo.path = cxo
	return cxo
}

func (xo *GradFill) DeletePath() {
	xo.path = nil
}

func (xo *GradFill) TileRect() *GradFillTileRect {
	return xo.tileRect
}

func (xo *GradFill) NewTileRect() *GradFillTileRect {
	cxo := &GradFillTileRect{nameSpace: xo.nameSpace}
	xo.tileRect = cxo
	return cxo
}

func (xo *GradFill) DeleteTileRect() {
	xo.tileRect = nil
}

func (xo *GradFillGsLst) Name() string {
	return GradFillGsLstTagName
}

func (xo *GradFillGsLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFillGsLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.gss {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *GradFillGsLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFillGsLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFillGsLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFillGsLst) RemoveAttribute(name xml.Name) {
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

func (xo *GradFillGsLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFillGsLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFillGsLst) HasCharData() bool {
	return false
}

func (xo *GradFillGsLst) CharData() string {
	return ""
}

func (xo *GradFillGsLst) SetCharData(charData string) {
}

func (xo *GradFillGsLst) HasChildren() bool {
	return true
}

func (xo *GradFillGsLst) ReadNamedChildren() []*NamedChannel {
	name0 := GradFillGsLstGsTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.gss {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *GradFillGsLst) Child(name string) Element {
	switch name {
	case GradFillGsLstGsTagName:
		if len(xo.gss) > 0 {
			return xo.gss[0]
		}
	}

	return nil
}

func (xo *GradFillGsLst) NewChild(name string) Element {
	switch name {
	case GradFillGsLstGsTagName:
		cxo := &GradFillGsLstGs{}
		xo.gss = append(xo.gss, cxo)
		return cxo
	}

	return nil
}

func (xo *GradFillGsLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GradFillGsLst) Gss() []*GradFillGsLstGs {
	return xo.gss
}

func (xo *GradFillGsLst) NewGs() *GradFillGsLstGs {
	cxo := &GradFillGsLstGs{nameSpace: xo.nameSpace}
	xo.gss = append(xo.gss, cxo)
	return cxo
}

func (xo *GradFillGsLst) UpdateGss(cxos []*GradFillGsLstGs) {
	xo.gss = cxos
}

func (xo *GradFillGsLstGs) Name() string {
	return GradFillGsLstGsTagName
}

func (xo *GradFillGsLstGs) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFillGsLstGs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.scrgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.srgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hslClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sysClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.schemeClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.prstClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *GradFillGsLstGs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFillGsLstGs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFillGsLstGs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFillGsLstGs) RemoveAttribute(name xml.Name) {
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

func (xo *GradFillGsLstGs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFillGsLstGs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFillGsLstGs) GetPos() string {
	name := xml.Name{Local: GradFillGsLstGsPosAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillGsLstGs) SetPos(value string) {
	name := xml.Name{Local: GradFillGsLstGsPosAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillGsLstGs) RemovePos() {
	name := xml.Name{Local: GradFillGsLstGsPosAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillGsLstGs) HasCharData() bool {
	return false
}

func (xo *GradFillGsLstGs) CharData() string {
	return ""
}

func (xo *GradFillGsLstGs) SetCharData(charData string) {
}

func (xo *GradFillGsLstGs) HasChildren() bool {
	return true
}

func (xo *GradFillGsLstGs) ReadNamedChildren() []*NamedChannel {
	name0 := ScrgbClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.scrgbClr != nil {
			ch0 <- xo.scrgbClr
		}
	}()

	name1 := SrgbClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.srgbClr != nil {
			ch1 <- xo.srgbClr
		}
	}()

	name2 := HslClrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.hslClr != nil {
			ch2 <- xo.hslClr
		}
	}()

	name3 := SysClrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.sysClr != nil {
			ch3 <- xo.sysClr
		}
	}()

	name4 := SchemeClrTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.schemeClr != nil {
			ch4 <- xo.schemeClr
		}
	}()

	name5 := PrstClrTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.prstClr != nil {
			ch5 <- xo.prstClr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
	}
}

func (xo *GradFillGsLstGs) Child(name string) Element {
	switch name {
	case ScrgbClrTagName:
		return xo.scrgbClr
	case SrgbClrTagName:
		return xo.srgbClr
	case HslClrTagName:
		return xo.hslClr
	case SysClrTagName:
		return xo.sysClr
	case SchemeClrTagName:
		return xo.schemeClr
	case PrstClrTagName:
		return xo.prstClr
	}

	return nil
}

func (xo *GradFillGsLstGs) NewChild(name string) Element {
	switch name {
	case ScrgbClrTagName:
		xo.scrgbClr = &ScrgbClr{}
		return xo.scrgbClr
	case SrgbClrTagName:
		xo.srgbClr = &SrgbClr{}
		return xo.srgbClr
	case HslClrTagName:
		xo.hslClr = &HslClr{}
		return xo.hslClr
	case SysClrTagName:
		xo.sysClr = &SysClr{}
		return xo.sysClr
	case SchemeClrTagName:
		xo.schemeClr = &SchemeClr{}
		return xo.schemeClr
	case PrstClrTagName:
		xo.prstClr = &PrstClr{}
		return xo.prstClr
	}

	return nil
}

func (xo *GradFillGsLstGs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GradFillGsLstGs) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *GradFillGsLstGs) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *GradFillGsLstGs) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *GradFillGsLstGs) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *GradFillGsLstGs) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *GradFillGsLstGs) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *GradFillGsLstGs) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *GradFillGsLstGs) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *GradFillGsLstGs) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *GradFillGsLstGs) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *GradFillGsLstGs) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *GradFillGsLstGs) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *GradFillGsLstGs) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *GradFillGsLstGs) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *GradFillGsLstGs) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *GradFillGsLstGs) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *GradFillGsLstGs) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *GradFillGsLstGs) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *GradFillLin) Name() string {
	return GradFillLinTagName
}

func (xo *GradFillLin) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFillLin) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *GradFillLin) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFillLin) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFillLin) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFillLin) RemoveAttribute(name xml.Name) {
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

func (xo *GradFillLin) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFillLin) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFillLin) GetAng() string {
	name := xml.Name{Local: GradFillLinAngAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillLin) SetAng(value string) {
	name := xml.Name{Local: GradFillLinAngAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillLin) RemoveAng() {
	name := xml.Name{Local: GradFillLinAngAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillLin) GetScaled() string {
	name := xml.Name{Local: GradFillLinScaledAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillLin) SetScaled(value string) {
	name := xml.Name{Local: GradFillLinScaledAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillLin) RemoveScaled() {
	name := xml.Name{Local: GradFillLinScaledAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillLin) HasCharData() bool {
	return false
}

func (xo *GradFillLin) CharData() string {
	return ""
}

func (xo *GradFillLin) SetCharData(charData string) {
}

func (xo *GradFillLin) HasChildren() bool {
	return false
}

func (xo *GradFillLin) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *GradFillLin) Child(name string) Element {
	return nil
}

func (xo *GradFillLin) NewChild(name string) Element {
	return nil
}

func (xo *GradFillLin) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GradFillPath) Name() string {
	return GradFillPathTagName
}

func (xo *GradFillPath) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFillPath) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.fillToRect; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *GradFillPath) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFillPath) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFillPath) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFillPath) RemoveAttribute(name xml.Name) {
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

func (xo *GradFillPath) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFillPath) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFillPath) GetPath() string {
	name := xml.Name{Local: GradFillPathPathAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillPath) SetPath(value string) {
	name := xml.Name{Local: GradFillPathPathAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillPath) RemovePath() {
	name := xml.Name{Local: GradFillPathPathAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillPath) HasCharData() bool {
	return false
}

func (xo *GradFillPath) CharData() string {
	return ""
}

func (xo *GradFillPath) SetCharData(charData string) {
}

func (xo *GradFillPath) HasChildren() bool {
	return true
}

func (xo *GradFillPath) ReadNamedChildren() []*NamedChannel {
	name0 := GradFillPathFillToRectTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fillToRect != nil {
			ch0 <- xo.fillToRect
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *GradFillPath) Child(name string) Element {
	switch name {
	case GradFillPathFillToRectTagName:
		return xo.fillToRect
	}

	return nil
}

func (xo *GradFillPath) NewChild(name string) Element {
	switch name {
	case GradFillPathFillToRectTagName:
		xo.fillToRect = &GradFillPathFillToRect{}
		return xo.fillToRect
	}

	return nil
}

func (xo *GradFillPath) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GradFillPath) FillToRect() *GradFillPathFillToRect {
	return xo.fillToRect
}

func (xo *GradFillPath) NewFillToRect() *GradFillPathFillToRect {
	cxo := &GradFillPathFillToRect{nameSpace: xo.nameSpace}
	xo.fillToRect = cxo
	return cxo
}

func (xo *GradFillPath) DeleteFillToRect() {
	xo.fillToRect = nil
}

func (xo *GradFillPathFillToRect) Name() string {
	return GradFillPathFillToRectTagName
}

func (xo *GradFillPathFillToRect) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFillPathFillToRect) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *GradFillPathFillToRect) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFillPathFillToRect) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFillPathFillToRect) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFillPathFillToRect) RemoveAttribute(name xml.Name) {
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

func (xo *GradFillPathFillToRect) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFillPathFillToRect) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFillPathFillToRect) GetL() string {
	name := xml.Name{Local: GradFillPathFillToRectLAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillPathFillToRect) SetL(value string) {
	name := xml.Name{Local: GradFillPathFillToRectLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillPathFillToRect) RemoveL() {
	name := xml.Name{Local: GradFillPathFillToRectLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillPathFillToRect) GetT() string {
	name := xml.Name{Local: GradFillPathFillToRectTAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillPathFillToRect) SetT(value string) {
	name := xml.Name{Local: GradFillPathFillToRectTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillPathFillToRect) RemoveT() {
	name := xml.Name{Local: GradFillPathFillToRectTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillPathFillToRect) GetR() string {
	name := xml.Name{Local: GradFillPathFillToRectRAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillPathFillToRect) SetR(value string) {
	name := xml.Name{Local: GradFillPathFillToRectRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillPathFillToRect) RemoveR() {
	name := xml.Name{Local: GradFillPathFillToRectRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillPathFillToRect) GetB() string {
	name := xml.Name{Local: GradFillPathFillToRectBAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillPathFillToRect) SetB(value string) {
	name := xml.Name{Local: GradFillPathFillToRectBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillPathFillToRect) RemoveB() {
	name := xml.Name{Local: GradFillPathFillToRectBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillPathFillToRect) HasCharData() bool {
	return false
}

func (xo *GradFillPathFillToRect) CharData() string {
	return ""
}

func (xo *GradFillPathFillToRect) SetCharData(charData string) {
}

func (xo *GradFillPathFillToRect) HasChildren() bool {
	return false
}

func (xo *GradFillPathFillToRect) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *GradFillPathFillToRect) Child(name string) Element {
	return nil
}

func (xo *GradFillPathFillToRect) NewChild(name string) Element {
	return nil
}

func (xo *GradFillPathFillToRect) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GradFillTileRect) Name() string {
	return GradFillTileRectTagName
}

func (xo *GradFillTileRect) NameSpace() string {
	return xo.nameSpace
}

func (xo *GradFillTileRect) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *GradFillTileRect) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GradFillTileRect) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GradFillTileRect) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GradFillTileRect) RemoveAttribute(name xml.Name) {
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

func (xo *GradFillTileRect) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GradFillTileRect) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GradFillTileRect) GetL() string {
	name := xml.Name{Local: GradFillTileRectLAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillTileRect) SetL(value string) {
	name := xml.Name{Local: GradFillTileRectLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillTileRect) RemoveL() {
	name := xml.Name{Local: GradFillTileRectLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillTileRect) GetT() string {
	name := xml.Name{Local: GradFillTileRectTAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillTileRect) SetT(value string) {
	name := xml.Name{Local: GradFillTileRectTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillTileRect) RemoveT() {
	name := xml.Name{Local: GradFillTileRectTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillTileRect) GetR() string {
	name := xml.Name{Local: GradFillTileRectRAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillTileRect) SetR(value string) {
	name := xml.Name{Local: GradFillTileRectRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillTileRect) RemoveR() {
	name := xml.Name{Local: GradFillTileRectRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillTileRect) GetB() string {
	name := xml.Name{Local: GradFillTileRectBAttrName}
	return xo.GetAttribute(name)
}

func (xo *GradFillTileRect) SetB(value string) {
	name := xml.Name{Local: GradFillTileRectBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GradFillTileRect) RemoveB() {
	name := xml.Name{Local: GradFillTileRectBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GradFillTileRect) HasCharData() bool {
	return false
}

func (xo *GradFillTileRect) CharData() string {
	return ""
}

func (xo *GradFillTileRect) SetCharData(charData string) {
}

func (xo *GradFillTileRect) HasChildren() bool {
	return false
}

func (xo *GradFillTileRect) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *GradFillTileRect) Child(name string) Element {
	return nil
}

func (xo *GradFillTileRect) NewChild(name string) Element {
	return nil
}

func (xo *GradFillTileRect) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *PattFill) Name() string {
	return PattFillTagName
}

func (xo *PattFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *PattFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.fgClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.bgClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *PattFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *PattFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *PattFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *PattFill) RemoveAttribute(name xml.Name) {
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

func (xo *PattFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *PattFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *PattFill) GetPrst() string {
	name := xml.Name{Local: PattFillPrstAttrName}
	return xo.GetAttribute(name)
}

func (xo *PattFill) SetPrst(value string) {
	name := xml.Name{Local: PattFillPrstAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PattFill) RemovePrst() {
	name := xml.Name{Local: PattFillPrstAttrName}
	xo.RemoveAttribute(name)
}

func (xo *PattFill) HasCharData() bool {
	return false
}

func (xo *PattFill) CharData() string {
	return ""
}

func (xo *PattFill) SetCharData(charData string) {
}

func (xo *PattFill) HasChildren() bool {
	return true
}

func (xo *PattFill) ReadNamedChildren() []*NamedChannel {
	name0 := PattFillFgClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fgClr != nil {
			ch0 <- xo.fgClr
		}
	}()

	name1 := PattFillBgClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.bgClr != nil {
			ch1 <- xo.bgClr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *PattFill) Child(name string) Element {
	switch name {
	case PattFillFgClrTagName:
		return xo.fgClr
	case PattFillBgClrTagName:
		return xo.bgClr
	}

	return nil
}

func (xo *PattFill) NewChild(name string) Element {
	switch name {
	case PattFillFgClrTagName:
		xo.fgClr = &PattFillFgClr{}
		return xo.fgClr
	case PattFillBgClrTagName:
		xo.bgClr = &PattFillBgClr{}
		return xo.bgClr
	}

	return nil
}

func (xo *PattFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *PattFill) FgClr() *PattFillFgClr {
	return xo.fgClr
}

func (xo *PattFill) NewFgClr() *PattFillFgClr {
	cxo := &PattFillFgClr{nameSpace: xo.nameSpace}
	xo.fgClr = cxo
	return cxo
}

func (xo *PattFill) DeleteFgClr() {
	xo.fgClr = nil
}

func (xo *PattFill) BgClr() *PattFillBgClr {
	return xo.bgClr
}

func (xo *PattFill) NewBgClr() *PattFillBgClr {
	cxo := &PattFillBgClr{nameSpace: xo.nameSpace}
	xo.bgClr = cxo
	return cxo
}

func (xo *PattFill) DeleteBgClr() {
	xo.bgClr = nil
}

func (xo *PattFillFgClr) Name() string {
	return PattFillFgClrTagName
}

func (xo *PattFillFgClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *PattFillFgClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.scrgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.srgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hslClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sysClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.schemeClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.prstClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *PattFillFgClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *PattFillFgClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *PattFillFgClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *PattFillFgClr) RemoveAttribute(name xml.Name) {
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

func (xo *PattFillFgClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *PattFillFgClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *PattFillFgClr) HasCharData() bool {
	return false
}

func (xo *PattFillFgClr) CharData() string {
	return ""
}

func (xo *PattFillFgClr) SetCharData(charData string) {
}

func (xo *PattFillFgClr) HasChildren() bool {
	return true
}

func (xo *PattFillFgClr) ReadNamedChildren() []*NamedChannel {
	name0 := ScrgbClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.scrgbClr != nil {
			ch0 <- xo.scrgbClr
		}
	}()

	name1 := SrgbClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.srgbClr != nil {
			ch1 <- xo.srgbClr
		}
	}()

	name2 := HslClrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.hslClr != nil {
			ch2 <- xo.hslClr
		}
	}()

	name3 := SysClrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.sysClr != nil {
			ch3 <- xo.sysClr
		}
	}()

	name4 := SchemeClrTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.schemeClr != nil {
			ch4 <- xo.schemeClr
		}
	}()

	name5 := PrstClrTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.prstClr != nil {
			ch5 <- xo.prstClr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
	}
}

func (xo *PattFillFgClr) Child(name string) Element {
	switch name {
	case ScrgbClrTagName:
		return xo.scrgbClr
	case SrgbClrTagName:
		return xo.srgbClr
	case HslClrTagName:
		return xo.hslClr
	case SysClrTagName:
		return xo.sysClr
	case SchemeClrTagName:
		return xo.schemeClr
	case PrstClrTagName:
		return xo.prstClr
	}

	return nil
}

func (xo *PattFillFgClr) NewChild(name string) Element {
	switch name {
	case ScrgbClrTagName:
		xo.scrgbClr = &ScrgbClr{}
		return xo.scrgbClr
	case SrgbClrTagName:
		xo.srgbClr = &SrgbClr{}
		return xo.srgbClr
	case HslClrTagName:
		xo.hslClr = &HslClr{}
		return xo.hslClr
	case SysClrTagName:
		xo.sysClr = &SysClr{}
		return xo.sysClr
	case SchemeClrTagName:
		xo.schemeClr = &SchemeClr{}
		return xo.schemeClr
	case PrstClrTagName:
		xo.prstClr = &PrstClr{}
		return xo.prstClr
	}

	return nil
}

func (xo *PattFillFgClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *PattFillFgClr) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *PattFillFgClr) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *PattFillFgClr) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *PattFillFgClr) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *PattFillFgClr) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *PattFillFgClr) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *PattFillFgClr) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *PattFillFgClr) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *PattFillFgClr) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *PattFillFgClr) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *PattFillFgClr) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *PattFillFgClr) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *PattFillFgClr) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *PattFillFgClr) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *PattFillFgClr) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *PattFillFgClr) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *PattFillFgClr) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *PattFillFgClr) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *PattFillBgClr) Name() string {
	return PattFillBgClrTagName
}

func (xo *PattFillBgClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *PattFillBgClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.scrgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.srgbClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hslClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sysClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.schemeClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.prstClr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *PattFillBgClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *PattFillBgClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *PattFillBgClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *PattFillBgClr) RemoveAttribute(name xml.Name) {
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

func (xo *PattFillBgClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *PattFillBgClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *PattFillBgClr) HasCharData() bool {
	return false
}

func (xo *PattFillBgClr) CharData() string {
	return ""
}

func (xo *PattFillBgClr) SetCharData(charData string) {
}

func (xo *PattFillBgClr) HasChildren() bool {
	return true
}

func (xo *PattFillBgClr) ReadNamedChildren() []*NamedChannel {
	name0 := ScrgbClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.scrgbClr != nil {
			ch0 <- xo.scrgbClr
		}
	}()

	name1 := SrgbClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.srgbClr != nil {
			ch1 <- xo.srgbClr
		}
	}()

	name2 := HslClrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.hslClr != nil {
			ch2 <- xo.hslClr
		}
	}()

	name3 := SysClrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.sysClr != nil {
			ch3 <- xo.sysClr
		}
	}()

	name4 := SchemeClrTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.schemeClr != nil {
			ch4 <- xo.schemeClr
		}
	}()

	name5 := PrstClrTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.prstClr != nil {
			ch5 <- xo.prstClr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
	}
}

func (xo *PattFillBgClr) Child(name string) Element {
	switch name {
	case ScrgbClrTagName:
		return xo.scrgbClr
	case SrgbClrTagName:
		return xo.srgbClr
	case HslClrTagName:
		return xo.hslClr
	case SysClrTagName:
		return xo.sysClr
	case SchemeClrTagName:
		return xo.schemeClr
	case PrstClrTagName:
		return xo.prstClr
	}

	return nil
}

func (xo *PattFillBgClr) NewChild(name string) Element {
	switch name {
	case ScrgbClrTagName:
		xo.scrgbClr = &ScrgbClr{}
		return xo.scrgbClr
	case SrgbClrTagName:
		xo.srgbClr = &SrgbClr{}
		return xo.srgbClr
	case HslClrTagName:
		xo.hslClr = &HslClr{}
		return xo.hslClr
	case SysClrTagName:
		xo.sysClr = &SysClr{}
		return xo.sysClr
	case SchemeClrTagName:
		xo.schemeClr = &SchemeClr{}
		return xo.schemeClr
	case PrstClrTagName:
		xo.prstClr = &PrstClr{}
		return xo.prstClr
	}

	return nil
}

func (xo *PattFillBgClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *PattFillBgClr) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *PattFillBgClr) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *PattFillBgClr) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *PattFillBgClr) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *PattFillBgClr) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *PattFillBgClr) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *PattFillBgClr) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *PattFillBgClr) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *PattFillBgClr) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *PattFillBgClr) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *PattFillBgClr) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *PattFillBgClr) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *PattFillBgClr) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *PattFillBgClr) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *PattFillBgClr) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *PattFillBgClr) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *PattFillBgClr) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *PattFillBgClr) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ScrgbClr) Name() string {
	return ScrgbClrTagName
}

func (xo *ScrgbClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *ScrgbClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shade; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.comp; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.inv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gray; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alpha; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sat; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.red; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.green; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.invGamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ScrgbClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ScrgbClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ScrgbClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ScrgbClr) RemoveAttribute(name xml.Name) {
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

func (xo *ScrgbClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ScrgbClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ScrgbClr) GetR() string {
	name := xml.Name{Local: ScrgbClrRAttrName}
	return xo.GetAttribute(name)
}

func (xo *ScrgbClr) SetR(value string) {
	name := xml.Name{Local: ScrgbClrRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ScrgbClr) RemoveR() {
	name := xml.Name{Local: ScrgbClrRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ScrgbClr) GetG() string {
	name := xml.Name{Local: ScrgbClrGAttrName}
	return xo.GetAttribute(name)
}

func (xo *ScrgbClr) SetG(value string) {
	name := xml.Name{Local: ScrgbClrGAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ScrgbClr) RemoveG() {
	name := xml.Name{Local: ScrgbClrGAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ScrgbClr) GetB() string {
	name := xml.Name{Local: ScrgbClrBAttrName}
	return xo.GetAttribute(name)
}

func (xo *ScrgbClr) SetB(value string) {
	name := xml.Name{Local: ScrgbClrBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ScrgbClr) RemoveB() {
	name := xml.Name{Local: ScrgbClrBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ScrgbClr) HasCharData() bool {
	return false
}

func (xo *ScrgbClr) CharData() string {
	return ""
}

func (xo *ScrgbClr) SetCharData(charData string) {
}

func (xo *ScrgbClr) HasChildren() bool {
	return true
}

func (xo *ScrgbClr) ReadNamedChildren() []*NamedChannel {
	name0 := TintTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tint != nil {
			ch0 <- xo.tint
		}
	}()

	name1 := ShadeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.shade != nil {
			ch1 <- xo.shade
		}
	}()

	name2 := CompTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.comp != nil {
			ch2 <- xo.comp
		}
	}()

	name3 := InvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.inv != nil {
			ch3 <- xo.inv
		}
	}()

	name4 := GrayTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.gray != nil {
			ch4 <- xo.gray
		}
	}()

	name5 := AlphaTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alpha != nil {
			ch5 <- xo.alpha
		}
	}()

	name6 := AlphaOffTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaOff != nil {
			ch6 <- xo.alphaOff
		}
	}()

	name7 := AlphaModTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.alphaMod != nil {
			ch7 <- xo.alphaMod
		}
	}()

	name8 := HueTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.hue != nil {
			ch8 <- xo.hue
		}
	}()

	name9 := HueOffTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.hueOff != nil {
			ch9 <- xo.hueOff
		}
	}()

	name10 := HueModTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hueMod != nil {
			ch10 <- xo.hueMod
		}
	}()

	name11 := SatTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sat != nil {
			ch11 <- xo.sat
		}
	}()

	name12 := SatOffTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.satOff != nil {
			ch12 <- xo.satOff
		}
	}()

	name13 := SatModTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.satMod != nil {
			ch13 <- xo.satMod
		}
	}()

	name14 := LumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := LumOffTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lumOff != nil {
			ch15 <- xo.lumOff
		}
	}()

	name16 := LumModTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.lumMod != nil {
			ch16 <- xo.lumMod
		}
	}()

	name17 := RedTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.red != nil {
			ch17 <- xo.red
		}
	}()

	name18 := RedOffTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.redOff != nil {
			ch18 <- xo.redOff
		}
	}()

	name19 := RedModTagName
	ch19 := make(chan Element)
	go func() {
		defer close(ch19)
		if xo.redMod != nil {
			ch19 <- xo.redMod
		}
	}()

	name20 := GreenTagName
	ch20 := make(chan Element)
	go func() {
		defer close(ch20)
		if xo.green != nil {
			ch20 <- xo.green
		}
	}()

	name21 := GreenOffTagName
	ch21 := make(chan Element)
	go func() {
		defer close(ch21)
		if xo.greenOff != nil {
			ch21 <- xo.greenOff
		}
	}()

	name22 := GreenModTagName
	ch22 := make(chan Element)
	go func() {
		defer close(ch22)
		if xo.greenMod != nil {
			ch22 <- xo.greenMod
		}
	}()

	name23 := BlueTagName
	ch23 := make(chan Element)
	go func() {
		defer close(ch23)
		if xo.blue != nil {
			ch23 <- xo.blue
		}
	}()

	name24 := BlueOffTagName
	ch24 := make(chan Element)
	go func() {
		defer close(ch24)
		if xo.blueOff != nil {
			ch24 <- xo.blueOff
		}
	}()

	name25 := BlueModTagName
	ch25 := make(chan Element)
	go func() {
		defer close(ch25)
		if xo.blueMod != nil {
			ch25 <- xo.blueMod
		}
	}()

	name26 := GammaTagName
	ch26 := make(chan Element)
	go func() {
		defer close(ch26)
		if xo.gamma != nil {
			ch26 <- xo.gamma
		}
	}()

	name27 := InvGammaTagName
	ch27 := make(chan Element)
	go func() {
		defer close(ch27)
		if xo.invGamma != nil {
			ch27 <- xo.invGamma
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
		&NamedChannel{Name: name15, Channel: ch15},
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
		&NamedChannel{Name: name19, Channel: ch19},
		&NamedChannel{Name: name20, Channel: ch20},
		&NamedChannel{Name: name21, Channel: ch21},
		&NamedChannel{Name: name22, Channel: ch22},
		&NamedChannel{Name: name23, Channel: ch23},
		&NamedChannel{Name: name24, Channel: ch24},
		&NamedChannel{Name: name25, Channel: ch25},
		&NamedChannel{Name: name26, Channel: ch26},
		&NamedChannel{Name: name27, Channel: ch27},
	}
}

func (xo *ScrgbClr) Child(name string) Element {
	switch name {
	case TintTagName:
		return xo.tint
	case ShadeTagName:
		return xo.shade
	case CompTagName:
		return xo.comp
	case InvTagName:
		return xo.inv
	case GrayTagName:
		return xo.gray
	case AlphaTagName:
		return xo.alpha
	case AlphaOffTagName:
		return xo.alphaOff
	case AlphaModTagName:
		return xo.alphaMod
	case HueTagName:
		return xo.hue
	case HueOffTagName:
		return xo.hueOff
	case HueModTagName:
		return xo.hueMod
	case SatTagName:
		return xo.sat
	case SatOffTagName:
		return xo.satOff
	case SatModTagName:
		return xo.satMod
	case LumTagName:
		return xo.lum
	case LumOffTagName:
		return xo.lumOff
	case LumModTagName:
		return xo.lumMod
	case RedTagName:
		return xo.red
	case RedOffTagName:
		return xo.redOff
	case RedModTagName:
		return xo.redMod
	case GreenTagName:
		return xo.green
	case GreenOffTagName:
		return xo.greenOff
	case GreenModTagName:
		return xo.greenMod
	case BlueTagName:
		return xo.blue
	case BlueOffTagName:
		return xo.blueOff
	case BlueModTagName:
		return xo.blueMod
	case GammaTagName:
		return xo.gamma
	case InvGammaTagName:
		return xo.invGamma
	}

	return nil
}

func (xo *ScrgbClr) NewChild(name string) Element {
	switch name {
	case TintTagName:
		xo.tint = &Tint{}
		return xo.tint
	case ShadeTagName:
		xo.shade = &Shade{}
		return xo.shade
	case CompTagName:
		xo.comp = &Comp{}
		return xo.comp
	case InvTagName:
		xo.inv = &Inv{}
		return xo.inv
	case GrayTagName:
		xo.gray = &Gray{}
		return xo.gray
	case AlphaTagName:
		xo.alpha = &Alpha{}
		return xo.alpha
	case AlphaOffTagName:
		xo.alphaOff = &AlphaOff{}
		return xo.alphaOff
	case AlphaModTagName:
		xo.alphaMod = &AlphaMod{}
		return xo.alphaMod
	case HueTagName:
		xo.hue = &Hue{}
		return xo.hue
	case HueOffTagName:
		xo.hueOff = &HueOff{}
		return xo.hueOff
	case HueModTagName:
		xo.hueMod = &HueMod{}
		return xo.hueMod
	case SatTagName:
		xo.sat = &Sat{}
		return xo.sat
	case SatOffTagName:
		xo.satOff = &SatOff{}
		return xo.satOff
	case SatModTagName:
		xo.satMod = &SatMod{}
		return xo.satMod
	case LumTagName:
		xo.lum = &Lum{}
		return xo.lum
	case LumOffTagName:
		xo.lumOff = &LumOff{}
		return xo.lumOff
	case LumModTagName:
		xo.lumMod = &LumMod{}
		return xo.lumMod
	case RedTagName:
		xo.red = &Red{}
		return xo.red
	case RedOffTagName:
		xo.redOff = &RedOff{}
		return xo.redOff
	case RedModTagName:
		xo.redMod = &RedMod{}
		return xo.redMod
	case GreenTagName:
		xo.green = &Green{}
		return xo.green
	case GreenOffTagName:
		xo.greenOff = &GreenOff{}
		return xo.greenOff
	case GreenModTagName:
		xo.greenMod = &GreenMod{}
		return xo.greenMod
	case BlueTagName:
		xo.blue = &Blue{}
		return xo.blue
	case BlueOffTagName:
		xo.blueOff = &BlueOff{}
		return xo.blueOff
	case BlueModTagName:
		xo.blueMod = &BlueMod{}
		return xo.blueMod
	case GammaTagName:
		xo.gamma = &Gamma{}
		return xo.gamma
	case InvGammaTagName:
		xo.invGamma = &InvGamma{}
		return xo.invGamma
	}

	return nil
}

func (xo *ScrgbClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ScrgbClr) Tint() *Tint {
	return xo.tint
}

func (xo *ScrgbClr) NewTint() *Tint {
	cxo := &Tint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteTint() {
	xo.tint = nil
}

func (xo *ScrgbClr) Shade() *Shade {
	return xo.shade
}

func (xo *ScrgbClr) NewShade() *Shade {
	cxo := &Shade{nameSpace: xo.nameSpace}
	xo.shade = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteShade() {
	xo.shade = nil
}

func (xo *ScrgbClr) Comp() *Comp {
	return xo.comp
}

func (xo *ScrgbClr) NewComp() *Comp {
	cxo := &Comp{nameSpace: xo.nameSpace}
	xo.comp = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteComp() {
	xo.comp = nil
}

func (xo *ScrgbClr) Inv() *Inv {
	return xo.inv
}

func (xo *ScrgbClr) NewInv() *Inv {
	cxo := &Inv{nameSpace: xo.nameSpace}
	xo.inv = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteInv() {
	xo.inv = nil
}

func (xo *ScrgbClr) Gray() *Gray {
	return xo.gray
}

func (xo *ScrgbClr) NewGray() *Gray {
	cxo := &Gray{nameSpace: xo.nameSpace}
	xo.gray = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteGray() {
	xo.gray = nil
}

func (xo *ScrgbClr) Alpha() *Alpha {
	return xo.alpha
}

func (xo *ScrgbClr) NewAlpha() *Alpha {
	cxo := &Alpha{nameSpace: xo.nameSpace}
	xo.alpha = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteAlpha() {
	xo.alpha = nil
}

func (xo *ScrgbClr) AlphaOff() *AlphaOff {
	return xo.alphaOff
}

func (xo *ScrgbClr) NewAlphaOff() *AlphaOff {
	cxo := &AlphaOff{nameSpace: xo.nameSpace}
	xo.alphaOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteAlphaOff() {
	xo.alphaOff = nil
}

func (xo *ScrgbClr) AlphaMod() *AlphaMod {
	return xo.alphaMod
}

func (xo *ScrgbClr) NewAlphaMod() *AlphaMod {
	cxo := &AlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *ScrgbClr) Hue() *Hue {
	return xo.hue
}

func (xo *ScrgbClr) NewHue() *Hue {
	cxo := &Hue{nameSpace: xo.nameSpace}
	xo.hue = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteHue() {
	xo.hue = nil
}

func (xo *ScrgbClr) HueOff() *HueOff {
	return xo.hueOff
}

func (xo *ScrgbClr) NewHueOff() *HueOff {
	cxo := &HueOff{nameSpace: xo.nameSpace}
	xo.hueOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteHueOff() {
	xo.hueOff = nil
}

func (xo *ScrgbClr) HueMod() *HueMod {
	return xo.hueMod
}

func (xo *ScrgbClr) NewHueMod() *HueMod {
	cxo := &HueMod{nameSpace: xo.nameSpace}
	xo.hueMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteHueMod() {
	xo.hueMod = nil
}

func (xo *ScrgbClr) Sat() *Sat {
	return xo.sat
}

func (xo *ScrgbClr) NewSat() *Sat {
	cxo := &Sat{nameSpace: xo.nameSpace}
	xo.sat = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteSat() {
	xo.sat = nil
}

func (xo *ScrgbClr) SatOff() *SatOff {
	return xo.satOff
}

func (xo *ScrgbClr) NewSatOff() *SatOff {
	cxo := &SatOff{nameSpace: xo.nameSpace}
	xo.satOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteSatOff() {
	xo.satOff = nil
}

func (xo *ScrgbClr) SatMod() *SatMod {
	return xo.satMod
}

func (xo *ScrgbClr) NewSatMod() *SatMod {
	cxo := &SatMod{nameSpace: xo.nameSpace}
	xo.satMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteSatMod() {
	xo.satMod = nil
}

func (xo *ScrgbClr) Lum() *Lum {
	return xo.lum
}

func (xo *ScrgbClr) NewLum() *Lum {
	cxo := &Lum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteLum() {
	xo.lum = nil
}

func (xo *ScrgbClr) LumOff() *LumOff {
	return xo.lumOff
}

func (xo *ScrgbClr) NewLumOff() *LumOff {
	cxo := &LumOff{nameSpace: xo.nameSpace}
	xo.lumOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteLumOff() {
	xo.lumOff = nil
}

func (xo *ScrgbClr) LumMod() *LumMod {
	return xo.lumMod
}

func (xo *ScrgbClr) NewLumMod() *LumMod {
	cxo := &LumMod{nameSpace: xo.nameSpace}
	xo.lumMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteLumMod() {
	xo.lumMod = nil
}

func (xo *ScrgbClr) Red() *Red {
	return xo.red
}

func (xo *ScrgbClr) NewRed() *Red {
	cxo := &Red{nameSpace: xo.nameSpace}
	xo.red = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteRed() {
	xo.red = nil
}

func (xo *ScrgbClr) RedOff() *RedOff {
	return xo.redOff
}

func (xo *ScrgbClr) NewRedOff() *RedOff {
	cxo := &RedOff{nameSpace: xo.nameSpace}
	xo.redOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteRedOff() {
	xo.redOff = nil
}

func (xo *ScrgbClr) RedMod() *RedMod {
	return xo.redMod
}

func (xo *ScrgbClr) NewRedMod() *RedMod {
	cxo := &RedMod{nameSpace: xo.nameSpace}
	xo.redMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteRedMod() {
	xo.redMod = nil
}

func (xo *ScrgbClr) Green() *Green {
	return xo.green
}

func (xo *ScrgbClr) NewGreen() *Green {
	cxo := &Green{nameSpace: xo.nameSpace}
	xo.green = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteGreen() {
	xo.green = nil
}

func (xo *ScrgbClr) GreenOff() *GreenOff {
	return xo.greenOff
}

func (xo *ScrgbClr) NewGreenOff() *GreenOff {
	cxo := &GreenOff{nameSpace: xo.nameSpace}
	xo.greenOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteGreenOff() {
	xo.greenOff = nil
}

func (xo *ScrgbClr) GreenMod() *GreenMod {
	return xo.greenMod
}

func (xo *ScrgbClr) NewGreenMod() *GreenMod {
	cxo := &GreenMod{nameSpace: xo.nameSpace}
	xo.greenMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteGreenMod() {
	xo.greenMod = nil
}

func (xo *ScrgbClr) Blue() *Blue {
	return xo.blue
}

func (xo *ScrgbClr) NewBlue() *Blue {
	cxo := &Blue{nameSpace: xo.nameSpace}
	xo.blue = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteBlue() {
	xo.blue = nil
}

func (xo *ScrgbClr) BlueOff() *BlueOff {
	return xo.blueOff
}

func (xo *ScrgbClr) NewBlueOff() *BlueOff {
	cxo := &BlueOff{nameSpace: xo.nameSpace}
	xo.blueOff = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteBlueOff() {
	xo.blueOff = nil
}

func (xo *ScrgbClr) BlueMod() *BlueMod {
	return xo.blueMod
}

func (xo *ScrgbClr) NewBlueMod() *BlueMod {
	cxo := &BlueMod{nameSpace: xo.nameSpace}
	xo.blueMod = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteBlueMod() {
	xo.blueMod = nil
}

func (xo *ScrgbClr) Gamma() *Gamma {
	return xo.gamma
}

func (xo *ScrgbClr) NewGamma() *Gamma {
	cxo := &Gamma{nameSpace: xo.nameSpace}
	xo.gamma = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteGamma() {
	xo.gamma = nil
}

func (xo *ScrgbClr) InvGamma() *InvGamma {
	return xo.invGamma
}

func (xo *ScrgbClr) NewInvGamma() *InvGamma {
	cxo := &InvGamma{nameSpace: xo.nameSpace}
	xo.invGamma = cxo
	return cxo
}

func (xo *ScrgbClr) DeleteInvGamma() {
	xo.invGamma = nil
}

func (xo *SrgbClr) Name() string {
	return SrgbClrTagName
}

func (xo *SrgbClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *SrgbClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shade; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.comp; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.inv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gray; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alpha; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sat; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.red; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.green; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.invGamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *SrgbClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SrgbClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SrgbClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SrgbClr) RemoveAttribute(name xml.Name) {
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

func (xo *SrgbClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SrgbClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SrgbClr) GetVal() string {
	name := xml.Name{Local: SrgbClrValAttrName}
	return xo.GetAttribute(name)
}

func (xo *SrgbClr) SetVal(value string) {
	name := xml.Name{Local: SrgbClrValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *SrgbClr) RemoveVal() {
	name := xml.Name{Local: SrgbClrValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *SrgbClr) HasCharData() bool {
	return false
}

func (xo *SrgbClr) CharData() string {
	return ""
}

func (xo *SrgbClr) SetCharData(charData string) {
}

func (xo *SrgbClr) HasChildren() bool {
	return true
}

func (xo *SrgbClr) ReadNamedChildren() []*NamedChannel {
	name0 := TintTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tint != nil {
			ch0 <- xo.tint
		}
	}()

	name1 := ShadeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.shade != nil {
			ch1 <- xo.shade
		}
	}()

	name2 := CompTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.comp != nil {
			ch2 <- xo.comp
		}
	}()

	name3 := InvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.inv != nil {
			ch3 <- xo.inv
		}
	}()

	name4 := GrayTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.gray != nil {
			ch4 <- xo.gray
		}
	}()

	name5 := AlphaTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alpha != nil {
			ch5 <- xo.alpha
		}
	}()

	name6 := AlphaOffTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaOff != nil {
			ch6 <- xo.alphaOff
		}
	}()

	name7 := AlphaModTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.alphaMod != nil {
			ch7 <- xo.alphaMod
		}
	}()

	name8 := HueTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.hue != nil {
			ch8 <- xo.hue
		}
	}()

	name9 := HueOffTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.hueOff != nil {
			ch9 <- xo.hueOff
		}
	}()

	name10 := HueModTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hueMod != nil {
			ch10 <- xo.hueMod
		}
	}()

	name11 := SatTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sat != nil {
			ch11 <- xo.sat
		}
	}()

	name12 := SatOffTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.satOff != nil {
			ch12 <- xo.satOff
		}
	}()

	name13 := SatModTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.satMod != nil {
			ch13 <- xo.satMod
		}
	}()

	name14 := LumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := LumOffTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lumOff != nil {
			ch15 <- xo.lumOff
		}
	}()

	name16 := LumModTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.lumMod != nil {
			ch16 <- xo.lumMod
		}
	}()

	name17 := RedTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.red != nil {
			ch17 <- xo.red
		}
	}()

	name18 := RedOffTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.redOff != nil {
			ch18 <- xo.redOff
		}
	}()

	name19 := RedModTagName
	ch19 := make(chan Element)
	go func() {
		defer close(ch19)
		if xo.redMod != nil {
			ch19 <- xo.redMod
		}
	}()

	name20 := GreenTagName
	ch20 := make(chan Element)
	go func() {
		defer close(ch20)
		if xo.green != nil {
			ch20 <- xo.green
		}
	}()

	name21 := GreenOffTagName
	ch21 := make(chan Element)
	go func() {
		defer close(ch21)
		if xo.greenOff != nil {
			ch21 <- xo.greenOff
		}
	}()

	name22 := GreenModTagName
	ch22 := make(chan Element)
	go func() {
		defer close(ch22)
		if xo.greenMod != nil {
			ch22 <- xo.greenMod
		}
	}()

	name23 := BlueTagName
	ch23 := make(chan Element)
	go func() {
		defer close(ch23)
		if xo.blue != nil {
			ch23 <- xo.blue
		}
	}()

	name24 := BlueOffTagName
	ch24 := make(chan Element)
	go func() {
		defer close(ch24)
		if xo.blueOff != nil {
			ch24 <- xo.blueOff
		}
	}()

	name25 := BlueModTagName
	ch25 := make(chan Element)
	go func() {
		defer close(ch25)
		if xo.blueMod != nil {
			ch25 <- xo.blueMod
		}
	}()

	name26 := GammaTagName
	ch26 := make(chan Element)
	go func() {
		defer close(ch26)
		if xo.gamma != nil {
			ch26 <- xo.gamma
		}
	}()

	name27 := InvGammaTagName
	ch27 := make(chan Element)
	go func() {
		defer close(ch27)
		if xo.invGamma != nil {
			ch27 <- xo.invGamma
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
		&NamedChannel{Name: name15, Channel: ch15},
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
		&NamedChannel{Name: name19, Channel: ch19},
		&NamedChannel{Name: name20, Channel: ch20},
		&NamedChannel{Name: name21, Channel: ch21},
		&NamedChannel{Name: name22, Channel: ch22},
		&NamedChannel{Name: name23, Channel: ch23},
		&NamedChannel{Name: name24, Channel: ch24},
		&NamedChannel{Name: name25, Channel: ch25},
		&NamedChannel{Name: name26, Channel: ch26},
		&NamedChannel{Name: name27, Channel: ch27},
	}
}

func (xo *SrgbClr) Child(name string) Element {
	switch name {
	case TintTagName:
		return xo.tint
	case ShadeTagName:
		return xo.shade
	case CompTagName:
		return xo.comp
	case InvTagName:
		return xo.inv
	case GrayTagName:
		return xo.gray
	case AlphaTagName:
		return xo.alpha
	case AlphaOffTagName:
		return xo.alphaOff
	case AlphaModTagName:
		return xo.alphaMod
	case HueTagName:
		return xo.hue
	case HueOffTagName:
		return xo.hueOff
	case HueModTagName:
		return xo.hueMod
	case SatTagName:
		return xo.sat
	case SatOffTagName:
		return xo.satOff
	case SatModTagName:
		return xo.satMod
	case LumTagName:
		return xo.lum
	case LumOffTagName:
		return xo.lumOff
	case LumModTagName:
		return xo.lumMod
	case RedTagName:
		return xo.red
	case RedOffTagName:
		return xo.redOff
	case RedModTagName:
		return xo.redMod
	case GreenTagName:
		return xo.green
	case GreenOffTagName:
		return xo.greenOff
	case GreenModTagName:
		return xo.greenMod
	case BlueTagName:
		return xo.blue
	case BlueOffTagName:
		return xo.blueOff
	case BlueModTagName:
		return xo.blueMod
	case GammaTagName:
		return xo.gamma
	case InvGammaTagName:
		return xo.invGamma
	}

	return nil
}

func (xo *SrgbClr) NewChild(name string) Element {
	switch name {
	case TintTagName:
		xo.tint = &Tint{}
		return xo.tint
	case ShadeTagName:
		xo.shade = &Shade{}
		return xo.shade
	case CompTagName:
		xo.comp = &Comp{}
		return xo.comp
	case InvTagName:
		xo.inv = &Inv{}
		return xo.inv
	case GrayTagName:
		xo.gray = &Gray{}
		return xo.gray
	case AlphaTagName:
		xo.alpha = &Alpha{}
		return xo.alpha
	case AlphaOffTagName:
		xo.alphaOff = &AlphaOff{}
		return xo.alphaOff
	case AlphaModTagName:
		xo.alphaMod = &AlphaMod{}
		return xo.alphaMod
	case HueTagName:
		xo.hue = &Hue{}
		return xo.hue
	case HueOffTagName:
		xo.hueOff = &HueOff{}
		return xo.hueOff
	case HueModTagName:
		xo.hueMod = &HueMod{}
		return xo.hueMod
	case SatTagName:
		xo.sat = &Sat{}
		return xo.sat
	case SatOffTagName:
		xo.satOff = &SatOff{}
		return xo.satOff
	case SatModTagName:
		xo.satMod = &SatMod{}
		return xo.satMod
	case LumTagName:
		xo.lum = &Lum{}
		return xo.lum
	case LumOffTagName:
		xo.lumOff = &LumOff{}
		return xo.lumOff
	case LumModTagName:
		xo.lumMod = &LumMod{}
		return xo.lumMod
	case RedTagName:
		xo.red = &Red{}
		return xo.red
	case RedOffTagName:
		xo.redOff = &RedOff{}
		return xo.redOff
	case RedModTagName:
		xo.redMod = &RedMod{}
		return xo.redMod
	case GreenTagName:
		xo.green = &Green{}
		return xo.green
	case GreenOffTagName:
		xo.greenOff = &GreenOff{}
		return xo.greenOff
	case GreenModTagName:
		xo.greenMod = &GreenMod{}
		return xo.greenMod
	case BlueTagName:
		xo.blue = &Blue{}
		return xo.blue
	case BlueOffTagName:
		xo.blueOff = &BlueOff{}
		return xo.blueOff
	case BlueModTagName:
		xo.blueMod = &BlueMod{}
		return xo.blueMod
	case GammaTagName:
		xo.gamma = &Gamma{}
		return xo.gamma
	case InvGammaTagName:
		xo.invGamma = &InvGamma{}
		return xo.invGamma
	}

	return nil
}

func (xo *SrgbClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SrgbClr) Tint() *Tint {
	return xo.tint
}

func (xo *SrgbClr) NewTint() *Tint {
	cxo := &Tint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *SrgbClr) DeleteTint() {
	xo.tint = nil
}

func (xo *SrgbClr) Shade() *Shade {
	return xo.shade
}

func (xo *SrgbClr) NewShade() *Shade {
	cxo := &Shade{nameSpace: xo.nameSpace}
	xo.shade = cxo
	return cxo
}

func (xo *SrgbClr) DeleteShade() {
	xo.shade = nil
}

func (xo *SrgbClr) Comp() *Comp {
	return xo.comp
}

func (xo *SrgbClr) NewComp() *Comp {
	cxo := &Comp{nameSpace: xo.nameSpace}
	xo.comp = cxo
	return cxo
}

func (xo *SrgbClr) DeleteComp() {
	xo.comp = nil
}

func (xo *SrgbClr) Inv() *Inv {
	return xo.inv
}

func (xo *SrgbClr) NewInv() *Inv {
	cxo := &Inv{nameSpace: xo.nameSpace}
	xo.inv = cxo
	return cxo
}

func (xo *SrgbClr) DeleteInv() {
	xo.inv = nil
}

func (xo *SrgbClr) Gray() *Gray {
	return xo.gray
}

func (xo *SrgbClr) NewGray() *Gray {
	cxo := &Gray{nameSpace: xo.nameSpace}
	xo.gray = cxo
	return cxo
}

func (xo *SrgbClr) DeleteGray() {
	xo.gray = nil
}

func (xo *SrgbClr) Alpha() *Alpha {
	return xo.alpha
}

func (xo *SrgbClr) NewAlpha() *Alpha {
	cxo := &Alpha{nameSpace: xo.nameSpace}
	xo.alpha = cxo
	return cxo
}

func (xo *SrgbClr) DeleteAlpha() {
	xo.alpha = nil
}

func (xo *SrgbClr) AlphaOff() *AlphaOff {
	return xo.alphaOff
}

func (xo *SrgbClr) NewAlphaOff() *AlphaOff {
	cxo := &AlphaOff{nameSpace: xo.nameSpace}
	xo.alphaOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteAlphaOff() {
	xo.alphaOff = nil
}

func (xo *SrgbClr) AlphaMod() *AlphaMod {
	return xo.alphaMod
}

func (xo *SrgbClr) NewAlphaMod() *AlphaMod {
	cxo := &AlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *SrgbClr) Hue() *Hue {
	return xo.hue
}

func (xo *SrgbClr) NewHue() *Hue {
	cxo := &Hue{nameSpace: xo.nameSpace}
	xo.hue = cxo
	return cxo
}

func (xo *SrgbClr) DeleteHue() {
	xo.hue = nil
}

func (xo *SrgbClr) HueOff() *HueOff {
	return xo.hueOff
}

func (xo *SrgbClr) NewHueOff() *HueOff {
	cxo := &HueOff{nameSpace: xo.nameSpace}
	xo.hueOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteHueOff() {
	xo.hueOff = nil
}

func (xo *SrgbClr) HueMod() *HueMod {
	return xo.hueMod
}

func (xo *SrgbClr) NewHueMod() *HueMod {
	cxo := &HueMod{nameSpace: xo.nameSpace}
	xo.hueMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteHueMod() {
	xo.hueMod = nil
}

func (xo *SrgbClr) Sat() *Sat {
	return xo.sat
}

func (xo *SrgbClr) NewSat() *Sat {
	cxo := &Sat{nameSpace: xo.nameSpace}
	xo.sat = cxo
	return cxo
}

func (xo *SrgbClr) DeleteSat() {
	xo.sat = nil
}

func (xo *SrgbClr) SatOff() *SatOff {
	return xo.satOff
}

func (xo *SrgbClr) NewSatOff() *SatOff {
	cxo := &SatOff{nameSpace: xo.nameSpace}
	xo.satOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteSatOff() {
	xo.satOff = nil
}

func (xo *SrgbClr) SatMod() *SatMod {
	return xo.satMod
}

func (xo *SrgbClr) NewSatMod() *SatMod {
	cxo := &SatMod{nameSpace: xo.nameSpace}
	xo.satMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteSatMod() {
	xo.satMod = nil
}

func (xo *SrgbClr) Lum() *Lum {
	return xo.lum
}

func (xo *SrgbClr) NewLum() *Lum {
	cxo := &Lum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *SrgbClr) DeleteLum() {
	xo.lum = nil
}

func (xo *SrgbClr) LumOff() *LumOff {
	return xo.lumOff
}

func (xo *SrgbClr) NewLumOff() *LumOff {
	cxo := &LumOff{nameSpace: xo.nameSpace}
	xo.lumOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteLumOff() {
	xo.lumOff = nil
}

func (xo *SrgbClr) LumMod() *LumMod {
	return xo.lumMod
}

func (xo *SrgbClr) NewLumMod() *LumMod {
	cxo := &LumMod{nameSpace: xo.nameSpace}
	xo.lumMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteLumMod() {
	xo.lumMod = nil
}

func (xo *SrgbClr) Red() *Red {
	return xo.red
}

func (xo *SrgbClr) NewRed() *Red {
	cxo := &Red{nameSpace: xo.nameSpace}
	xo.red = cxo
	return cxo
}

func (xo *SrgbClr) DeleteRed() {
	xo.red = nil
}

func (xo *SrgbClr) RedOff() *RedOff {
	return xo.redOff
}

func (xo *SrgbClr) NewRedOff() *RedOff {
	cxo := &RedOff{nameSpace: xo.nameSpace}
	xo.redOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteRedOff() {
	xo.redOff = nil
}

func (xo *SrgbClr) RedMod() *RedMod {
	return xo.redMod
}

func (xo *SrgbClr) NewRedMod() *RedMod {
	cxo := &RedMod{nameSpace: xo.nameSpace}
	xo.redMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteRedMod() {
	xo.redMod = nil
}

func (xo *SrgbClr) Green() *Green {
	return xo.green
}

func (xo *SrgbClr) NewGreen() *Green {
	cxo := &Green{nameSpace: xo.nameSpace}
	xo.green = cxo
	return cxo
}

func (xo *SrgbClr) DeleteGreen() {
	xo.green = nil
}

func (xo *SrgbClr) GreenOff() *GreenOff {
	return xo.greenOff
}

func (xo *SrgbClr) NewGreenOff() *GreenOff {
	cxo := &GreenOff{nameSpace: xo.nameSpace}
	xo.greenOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteGreenOff() {
	xo.greenOff = nil
}

func (xo *SrgbClr) GreenMod() *GreenMod {
	return xo.greenMod
}

func (xo *SrgbClr) NewGreenMod() *GreenMod {
	cxo := &GreenMod{nameSpace: xo.nameSpace}
	xo.greenMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteGreenMod() {
	xo.greenMod = nil
}

func (xo *SrgbClr) Blue() *Blue {
	return xo.blue
}

func (xo *SrgbClr) NewBlue() *Blue {
	cxo := &Blue{nameSpace: xo.nameSpace}
	xo.blue = cxo
	return cxo
}

func (xo *SrgbClr) DeleteBlue() {
	xo.blue = nil
}

func (xo *SrgbClr) BlueOff() *BlueOff {
	return xo.blueOff
}

func (xo *SrgbClr) NewBlueOff() *BlueOff {
	cxo := &BlueOff{nameSpace: xo.nameSpace}
	xo.blueOff = cxo
	return cxo
}

func (xo *SrgbClr) DeleteBlueOff() {
	xo.blueOff = nil
}

func (xo *SrgbClr) BlueMod() *BlueMod {
	return xo.blueMod
}

func (xo *SrgbClr) NewBlueMod() *BlueMod {
	cxo := &BlueMod{nameSpace: xo.nameSpace}
	xo.blueMod = cxo
	return cxo
}

func (xo *SrgbClr) DeleteBlueMod() {
	xo.blueMod = nil
}

func (xo *SrgbClr) Gamma() *Gamma {
	return xo.gamma
}

func (xo *SrgbClr) NewGamma() *Gamma {
	cxo := &Gamma{nameSpace: xo.nameSpace}
	xo.gamma = cxo
	return cxo
}

func (xo *SrgbClr) DeleteGamma() {
	xo.gamma = nil
}

func (xo *SrgbClr) InvGamma() *InvGamma {
	return xo.invGamma
}

func (xo *SrgbClr) NewInvGamma() *InvGamma {
	cxo := &InvGamma{nameSpace: xo.nameSpace}
	xo.invGamma = cxo
	return cxo
}

func (xo *SrgbClr) DeleteInvGamma() {
	xo.invGamma = nil
}

func (xo *HslClr) Name() string {
	return HslClrTagName
}

func (xo *HslClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *HslClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shade; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.comp; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.inv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gray; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alpha; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sat; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.red; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.green; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.invGamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *HslClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *HslClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *HslClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *HslClr) RemoveAttribute(name xml.Name) {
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

func (xo *HslClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *HslClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *HslClr) GetHue() string {
	name := xml.Name{Local: HslClrHueAttrName}
	return xo.GetAttribute(name)
}

func (xo *HslClr) SetHue(value string) {
	name := xml.Name{Local: HslClrHueAttrName}
	xo.SetAttribute(name, value)
}

func (xo *HslClr) RemoveHue() {
	name := xml.Name{Local: HslClrHueAttrName}
	xo.RemoveAttribute(name)
}

func (xo *HslClr) GetSat() string {
	name := xml.Name{Local: HslClrSatAttrName}
	return xo.GetAttribute(name)
}

func (xo *HslClr) SetSat(value string) {
	name := xml.Name{Local: HslClrSatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *HslClr) RemoveSat() {
	name := xml.Name{Local: HslClrSatAttrName}
	xo.RemoveAttribute(name)
}

func (xo *HslClr) GetLum() string {
	name := xml.Name{Local: HslClrLumAttrName}
	return xo.GetAttribute(name)
}

func (xo *HslClr) SetLum(value string) {
	name := xml.Name{Local: HslClrLumAttrName}
	xo.SetAttribute(name, value)
}

func (xo *HslClr) RemoveLum() {
	name := xml.Name{Local: HslClrLumAttrName}
	xo.RemoveAttribute(name)
}

func (xo *HslClr) HasCharData() bool {
	return false
}

func (xo *HslClr) CharData() string {
	return ""
}

func (xo *HslClr) SetCharData(charData string) {
}

func (xo *HslClr) HasChildren() bool {
	return true
}

func (xo *HslClr) ReadNamedChildren() []*NamedChannel {
	name0 := TintTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tint != nil {
			ch0 <- xo.tint
		}
	}()

	name1 := ShadeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.shade != nil {
			ch1 <- xo.shade
		}
	}()

	name2 := CompTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.comp != nil {
			ch2 <- xo.comp
		}
	}()

	name3 := InvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.inv != nil {
			ch3 <- xo.inv
		}
	}()

	name4 := GrayTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.gray != nil {
			ch4 <- xo.gray
		}
	}()

	name5 := AlphaTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alpha != nil {
			ch5 <- xo.alpha
		}
	}()

	name6 := AlphaOffTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaOff != nil {
			ch6 <- xo.alphaOff
		}
	}()

	name7 := AlphaModTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.alphaMod != nil {
			ch7 <- xo.alphaMod
		}
	}()

	name8 := HueTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.hue != nil {
			ch8 <- xo.hue
		}
	}()

	name9 := HueOffTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.hueOff != nil {
			ch9 <- xo.hueOff
		}
	}()

	name10 := HueModTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hueMod != nil {
			ch10 <- xo.hueMod
		}
	}()

	name11 := SatTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sat != nil {
			ch11 <- xo.sat
		}
	}()

	name12 := SatOffTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.satOff != nil {
			ch12 <- xo.satOff
		}
	}()

	name13 := SatModTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.satMod != nil {
			ch13 <- xo.satMod
		}
	}()

	name14 := LumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := LumOffTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lumOff != nil {
			ch15 <- xo.lumOff
		}
	}()

	name16 := LumModTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.lumMod != nil {
			ch16 <- xo.lumMod
		}
	}()

	name17 := RedTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.red != nil {
			ch17 <- xo.red
		}
	}()

	name18 := RedOffTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.redOff != nil {
			ch18 <- xo.redOff
		}
	}()

	name19 := RedModTagName
	ch19 := make(chan Element)
	go func() {
		defer close(ch19)
		if xo.redMod != nil {
			ch19 <- xo.redMod
		}
	}()

	name20 := GreenTagName
	ch20 := make(chan Element)
	go func() {
		defer close(ch20)
		if xo.green != nil {
			ch20 <- xo.green
		}
	}()

	name21 := GreenOffTagName
	ch21 := make(chan Element)
	go func() {
		defer close(ch21)
		if xo.greenOff != nil {
			ch21 <- xo.greenOff
		}
	}()

	name22 := GreenModTagName
	ch22 := make(chan Element)
	go func() {
		defer close(ch22)
		if xo.greenMod != nil {
			ch22 <- xo.greenMod
		}
	}()

	name23 := BlueTagName
	ch23 := make(chan Element)
	go func() {
		defer close(ch23)
		if xo.blue != nil {
			ch23 <- xo.blue
		}
	}()

	name24 := BlueOffTagName
	ch24 := make(chan Element)
	go func() {
		defer close(ch24)
		if xo.blueOff != nil {
			ch24 <- xo.blueOff
		}
	}()

	name25 := BlueModTagName
	ch25 := make(chan Element)
	go func() {
		defer close(ch25)
		if xo.blueMod != nil {
			ch25 <- xo.blueMod
		}
	}()

	name26 := GammaTagName
	ch26 := make(chan Element)
	go func() {
		defer close(ch26)
		if xo.gamma != nil {
			ch26 <- xo.gamma
		}
	}()

	name27 := InvGammaTagName
	ch27 := make(chan Element)
	go func() {
		defer close(ch27)
		if xo.invGamma != nil {
			ch27 <- xo.invGamma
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
		&NamedChannel{Name: name15, Channel: ch15},
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
		&NamedChannel{Name: name19, Channel: ch19},
		&NamedChannel{Name: name20, Channel: ch20},
		&NamedChannel{Name: name21, Channel: ch21},
		&NamedChannel{Name: name22, Channel: ch22},
		&NamedChannel{Name: name23, Channel: ch23},
		&NamedChannel{Name: name24, Channel: ch24},
		&NamedChannel{Name: name25, Channel: ch25},
		&NamedChannel{Name: name26, Channel: ch26},
		&NamedChannel{Name: name27, Channel: ch27},
	}
}

func (xo *HslClr) Child(name string) Element {
	switch name {
	case TintTagName:
		return xo.tint
	case ShadeTagName:
		return xo.shade
	case CompTagName:
		return xo.comp
	case InvTagName:
		return xo.inv
	case GrayTagName:
		return xo.gray
	case AlphaTagName:
		return xo.alpha
	case AlphaOffTagName:
		return xo.alphaOff
	case AlphaModTagName:
		return xo.alphaMod
	case HueTagName:
		return xo.hue
	case HueOffTagName:
		return xo.hueOff
	case HueModTagName:
		return xo.hueMod
	case SatTagName:
		return xo.sat
	case SatOffTagName:
		return xo.satOff
	case SatModTagName:
		return xo.satMod
	case LumTagName:
		return xo.lum
	case LumOffTagName:
		return xo.lumOff
	case LumModTagName:
		return xo.lumMod
	case RedTagName:
		return xo.red
	case RedOffTagName:
		return xo.redOff
	case RedModTagName:
		return xo.redMod
	case GreenTagName:
		return xo.green
	case GreenOffTagName:
		return xo.greenOff
	case GreenModTagName:
		return xo.greenMod
	case BlueTagName:
		return xo.blue
	case BlueOffTagName:
		return xo.blueOff
	case BlueModTagName:
		return xo.blueMod
	case GammaTagName:
		return xo.gamma
	case InvGammaTagName:
		return xo.invGamma
	}

	return nil
}

func (xo *HslClr) NewChild(name string) Element {
	switch name {
	case TintTagName:
		xo.tint = &Tint{}
		return xo.tint
	case ShadeTagName:
		xo.shade = &Shade{}
		return xo.shade
	case CompTagName:
		xo.comp = &Comp{}
		return xo.comp
	case InvTagName:
		xo.inv = &Inv{}
		return xo.inv
	case GrayTagName:
		xo.gray = &Gray{}
		return xo.gray
	case AlphaTagName:
		xo.alpha = &Alpha{}
		return xo.alpha
	case AlphaOffTagName:
		xo.alphaOff = &AlphaOff{}
		return xo.alphaOff
	case AlphaModTagName:
		xo.alphaMod = &AlphaMod{}
		return xo.alphaMod
	case HueTagName:
		xo.hue = &Hue{}
		return xo.hue
	case HueOffTagName:
		xo.hueOff = &HueOff{}
		return xo.hueOff
	case HueModTagName:
		xo.hueMod = &HueMod{}
		return xo.hueMod
	case SatTagName:
		xo.sat = &Sat{}
		return xo.sat
	case SatOffTagName:
		xo.satOff = &SatOff{}
		return xo.satOff
	case SatModTagName:
		xo.satMod = &SatMod{}
		return xo.satMod
	case LumTagName:
		xo.lum = &Lum{}
		return xo.lum
	case LumOffTagName:
		xo.lumOff = &LumOff{}
		return xo.lumOff
	case LumModTagName:
		xo.lumMod = &LumMod{}
		return xo.lumMod
	case RedTagName:
		xo.red = &Red{}
		return xo.red
	case RedOffTagName:
		xo.redOff = &RedOff{}
		return xo.redOff
	case RedModTagName:
		xo.redMod = &RedMod{}
		return xo.redMod
	case GreenTagName:
		xo.green = &Green{}
		return xo.green
	case GreenOffTagName:
		xo.greenOff = &GreenOff{}
		return xo.greenOff
	case GreenModTagName:
		xo.greenMod = &GreenMod{}
		return xo.greenMod
	case BlueTagName:
		xo.blue = &Blue{}
		return xo.blue
	case BlueOffTagName:
		xo.blueOff = &BlueOff{}
		return xo.blueOff
	case BlueModTagName:
		xo.blueMod = &BlueMod{}
		return xo.blueMod
	case GammaTagName:
		xo.gamma = &Gamma{}
		return xo.gamma
	case InvGammaTagName:
		xo.invGamma = &InvGamma{}
		return xo.invGamma
	}

	return nil
}

func (xo *HslClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *HslClr) Tint() *Tint {
	return xo.tint
}

func (xo *HslClr) NewTint() *Tint {
	cxo := &Tint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *HslClr) DeleteTint() {
	xo.tint = nil
}

func (xo *HslClr) Shade() *Shade {
	return xo.shade
}

func (xo *HslClr) NewShade() *Shade {
	cxo := &Shade{nameSpace: xo.nameSpace}
	xo.shade = cxo
	return cxo
}

func (xo *HslClr) DeleteShade() {
	xo.shade = nil
}

func (xo *HslClr) Comp() *Comp {
	return xo.comp
}

func (xo *HslClr) NewComp() *Comp {
	cxo := &Comp{nameSpace: xo.nameSpace}
	xo.comp = cxo
	return cxo
}

func (xo *HslClr) DeleteComp() {
	xo.comp = nil
}

func (xo *HslClr) Inv() *Inv {
	return xo.inv
}

func (xo *HslClr) NewInv() *Inv {
	cxo := &Inv{nameSpace: xo.nameSpace}
	xo.inv = cxo
	return cxo
}

func (xo *HslClr) DeleteInv() {
	xo.inv = nil
}

func (xo *HslClr) Gray() *Gray {
	return xo.gray
}

func (xo *HslClr) NewGray() *Gray {
	cxo := &Gray{nameSpace: xo.nameSpace}
	xo.gray = cxo
	return cxo
}

func (xo *HslClr) DeleteGray() {
	xo.gray = nil
}

func (xo *HslClr) Alpha() *Alpha {
	return xo.alpha
}

func (xo *HslClr) NewAlpha() *Alpha {
	cxo := &Alpha{nameSpace: xo.nameSpace}
	xo.alpha = cxo
	return cxo
}

func (xo *HslClr) DeleteAlpha() {
	xo.alpha = nil
}

func (xo *HslClr) AlphaOff() *AlphaOff {
	return xo.alphaOff
}

func (xo *HslClr) NewAlphaOff() *AlphaOff {
	cxo := &AlphaOff{nameSpace: xo.nameSpace}
	xo.alphaOff = cxo
	return cxo
}

func (xo *HslClr) DeleteAlphaOff() {
	xo.alphaOff = nil
}

func (xo *HslClr) AlphaMod() *AlphaMod {
	return xo.alphaMod
}

func (xo *HslClr) NewAlphaMod() *AlphaMod {
	cxo := &AlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *HslClr) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *HslClr) Hue() *Hue {
	return xo.hue
}

func (xo *HslClr) NewHue() *Hue {
	cxo := &Hue{nameSpace: xo.nameSpace}
	xo.hue = cxo
	return cxo
}

func (xo *HslClr) DeleteHue() {
	xo.hue = nil
}

func (xo *HslClr) HueOff() *HueOff {
	return xo.hueOff
}

func (xo *HslClr) NewHueOff() *HueOff {
	cxo := &HueOff{nameSpace: xo.nameSpace}
	xo.hueOff = cxo
	return cxo
}

func (xo *HslClr) DeleteHueOff() {
	xo.hueOff = nil
}

func (xo *HslClr) HueMod() *HueMod {
	return xo.hueMod
}

func (xo *HslClr) NewHueMod() *HueMod {
	cxo := &HueMod{nameSpace: xo.nameSpace}
	xo.hueMod = cxo
	return cxo
}

func (xo *HslClr) DeleteHueMod() {
	xo.hueMod = nil
}

func (xo *HslClr) Sat() *Sat {
	return xo.sat
}

func (xo *HslClr) NewSat() *Sat {
	cxo := &Sat{nameSpace: xo.nameSpace}
	xo.sat = cxo
	return cxo
}

func (xo *HslClr) DeleteSat() {
	xo.sat = nil
}

func (xo *HslClr) SatOff() *SatOff {
	return xo.satOff
}

func (xo *HslClr) NewSatOff() *SatOff {
	cxo := &SatOff{nameSpace: xo.nameSpace}
	xo.satOff = cxo
	return cxo
}

func (xo *HslClr) DeleteSatOff() {
	xo.satOff = nil
}

func (xo *HslClr) SatMod() *SatMod {
	return xo.satMod
}

func (xo *HslClr) NewSatMod() *SatMod {
	cxo := &SatMod{nameSpace: xo.nameSpace}
	xo.satMod = cxo
	return cxo
}

func (xo *HslClr) DeleteSatMod() {
	xo.satMod = nil
}

func (xo *HslClr) Lum() *Lum {
	return xo.lum
}

func (xo *HslClr) NewLum() *Lum {
	cxo := &Lum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *HslClr) DeleteLum() {
	xo.lum = nil
}

func (xo *HslClr) LumOff() *LumOff {
	return xo.lumOff
}

func (xo *HslClr) NewLumOff() *LumOff {
	cxo := &LumOff{nameSpace: xo.nameSpace}
	xo.lumOff = cxo
	return cxo
}

func (xo *HslClr) DeleteLumOff() {
	xo.lumOff = nil
}

func (xo *HslClr) LumMod() *LumMod {
	return xo.lumMod
}

func (xo *HslClr) NewLumMod() *LumMod {
	cxo := &LumMod{nameSpace: xo.nameSpace}
	xo.lumMod = cxo
	return cxo
}

func (xo *HslClr) DeleteLumMod() {
	xo.lumMod = nil
}

func (xo *HslClr) Red() *Red {
	return xo.red
}

func (xo *HslClr) NewRed() *Red {
	cxo := &Red{nameSpace: xo.nameSpace}
	xo.red = cxo
	return cxo
}

func (xo *HslClr) DeleteRed() {
	xo.red = nil
}

func (xo *HslClr) RedOff() *RedOff {
	return xo.redOff
}

func (xo *HslClr) NewRedOff() *RedOff {
	cxo := &RedOff{nameSpace: xo.nameSpace}
	xo.redOff = cxo
	return cxo
}

func (xo *HslClr) DeleteRedOff() {
	xo.redOff = nil
}

func (xo *HslClr) RedMod() *RedMod {
	return xo.redMod
}

func (xo *HslClr) NewRedMod() *RedMod {
	cxo := &RedMod{nameSpace: xo.nameSpace}
	xo.redMod = cxo
	return cxo
}

func (xo *HslClr) DeleteRedMod() {
	xo.redMod = nil
}

func (xo *HslClr) Green() *Green {
	return xo.green
}

func (xo *HslClr) NewGreen() *Green {
	cxo := &Green{nameSpace: xo.nameSpace}
	xo.green = cxo
	return cxo
}

func (xo *HslClr) DeleteGreen() {
	xo.green = nil
}

func (xo *HslClr) GreenOff() *GreenOff {
	return xo.greenOff
}

func (xo *HslClr) NewGreenOff() *GreenOff {
	cxo := &GreenOff{nameSpace: xo.nameSpace}
	xo.greenOff = cxo
	return cxo
}

func (xo *HslClr) DeleteGreenOff() {
	xo.greenOff = nil
}

func (xo *HslClr) GreenMod() *GreenMod {
	return xo.greenMod
}

func (xo *HslClr) NewGreenMod() *GreenMod {
	cxo := &GreenMod{nameSpace: xo.nameSpace}
	xo.greenMod = cxo
	return cxo
}

func (xo *HslClr) DeleteGreenMod() {
	xo.greenMod = nil
}

func (xo *HslClr) Blue() *Blue {
	return xo.blue
}

func (xo *HslClr) NewBlue() *Blue {
	cxo := &Blue{nameSpace: xo.nameSpace}
	xo.blue = cxo
	return cxo
}

func (xo *HslClr) DeleteBlue() {
	xo.blue = nil
}

func (xo *HslClr) BlueOff() *BlueOff {
	return xo.blueOff
}

func (xo *HslClr) NewBlueOff() *BlueOff {
	cxo := &BlueOff{nameSpace: xo.nameSpace}
	xo.blueOff = cxo
	return cxo
}

func (xo *HslClr) DeleteBlueOff() {
	xo.blueOff = nil
}

func (xo *HslClr) BlueMod() *BlueMod {
	return xo.blueMod
}

func (xo *HslClr) NewBlueMod() *BlueMod {
	cxo := &BlueMod{nameSpace: xo.nameSpace}
	xo.blueMod = cxo
	return cxo
}

func (xo *HslClr) DeleteBlueMod() {
	xo.blueMod = nil
}

func (xo *HslClr) Gamma() *Gamma {
	return xo.gamma
}

func (xo *HslClr) NewGamma() *Gamma {
	cxo := &Gamma{nameSpace: xo.nameSpace}
	xo.gamma = cxo
	return cxo
}

func (xo *HslClr) DeleteGamma() {
	xo.gamma = nil
}

func (xo *HslClr) InvGamma() *InvGamma {
	return xo.invGamma
}

func (xo *HslClr) NewInvGamma() *InvGamma {
	cxo := &InvGamma{nameSpace: xo.nameSpace}
	xo.invGamma = cxo
	return cxo
}

func (xo *HslClr) DeleteInvGamma() {
	xo.invGamma = nil
}

func (xo *SysClr) Name() string {
	return SysClrTagName
}

func (xo *SysClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *SysClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shade; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.comp; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.inv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gray; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alpha; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sat; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.red; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.green; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.invGamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *SysClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SysClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SysClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SysClr) RemoveAttribute(name xml.Name) {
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

func (xo *SysClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SysClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SysClr) GetVal() string {
	name := xml.Name{Local: SysClrValAttrName}
	return xo.GetAttribute(name)
}

func (xo *SysClr) SetVal(value string) {
	name := xml.Name{Local: SysClrValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *SysClr) RemoveVal() {
	name := xml.Name{Local: SysClrValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *SysClr) GetLastClr() string {
	name := xml.Name{Local: SysClrLastClrAttrName}
	return xo.GetAttribute(name)
}

func (xo *SysClr) SetLastClr(value string) {
	name := xml.Name{Local: SysClrLastClrAttrName}
	xo.SetAttribute(name, value)
}

func (xo *SysClr) RemoveLastClr() {
	name := xml.Name{Local: SysClrLastClrAttrName}
	xo.RemoveAttribute(name)
}

func (xo *SysClr) HasCharData() bool {
	return false
}

func (xo *SysClr) CharData() string {
	return ""
}

func (xo *SysClr) SetCharData(charData string) {
}

func (xo *SysClr) HasChildren() bool {
	return true
}

func (xo *SysClr) ReadNamedChildren() []*NamedChannel {
	name0 := TintTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tint != nil {
			ch0 <- xo.tint
		}
	}()

	name1 := ShadeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.shade != nil {
			ch1 <- xo.shade
		}
	}()

	name2 := CompTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.comp != nil {
			ch2 <- xo.comp
		}
	}()

	name3 := InvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.inv != nil {
			ch3 <- xo.inv
		}
	}()

	name4 := GrayTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.gray != nil {
			ch4 <- xo.gray
		}
	}()

	name5 := AlphaTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alpha != nil {
			ch5 <- xo.alpha
		}
	}()

	name6 := AlphaOffTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaOff != nil {
			ch6 <- xo.alphaOff
		}
	}()

	name7 := AlphaModTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.alphaMod != nil {
			ch7 <- xo.alphaMod
		}
	}()

	name8 := HueTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.hue != nil {
			ch8 <- xo.hue
		}
	}()

	name9 := HueOffTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.hueOff != nil {
			ch9 <- xo.hueOff
		}
	}()

	name10 := HueModTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hueMod != nil {
			ch10 <- xo.hueMod
		}
	}()

	name11 := SatTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sat != nil {
			ch11 <- xo.sat
		}
	}()

	name12 := SatOffTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.satOff != nil {
			ch12 <- xo.satOff
		}
	}()

	name13 := SatModTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.satMod != nil {
			ch13 <- xo.satMod
		}
	}()

	name14 := LumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := LumOffTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lumOff != nil {
			ch15 <- xo.lumOff
		}
	}()

	name16 := LumModTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.lumMod != nil {
			ch16 <- xo.lumMod
		}
	}()

	name17 := RedTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.red != nil {
			ch17 <- xo.red
		}
	}()

	name18 := RedOffTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.redOff != nil {
			ch18 <- xo.redOff
		}
	}()

	name19 := RedModTagName
	ch19 := make(chan Element)
	go func() {
		defer close(ch19)
		if xo.redMod != nil {
			ch19 <- xo.redMod
		}
	}()

	name20 := GreenTagName
	ch20 := make(chan Element)
	go func() {
		defer close(ch20)
		if xo.green != nil {
			ch20 <- xo.green
		}
	}()

	name21 := GreenOffTagName
	ch21 := make(chan Element)
	go func() {
		defer close(ch21)
		if xo.greenOff != nil {
			ch21 <- xo.greenOff
		}
	}()

	name22 := GreenModTagName
	ch22 := make(chan Element)
	go func() {
		defer close(ch22)
		if xo.greenMod != nil {
			ch22 <- xo.greenMod
		}
	}()

	name23 := BlueTagName
	ch23 := make(chan Element)
	go func() {
		defer close(ch23)
		if xo.blue != nil {
			ch23 <- xo.blue
		}
	}()

	name24 := BlueOffTagName
	ch24 := make(chan Element)
	go func() {
		defer close(ch24)
		if xo.blueOff != nil {
			ch24 <- xo.blueOff
		}
	}()

	name25 := BlueModTagName
	ch25 := make(chan Element)
	go func() {
		defer close(ch25)
		if xo.blueMod != nil {
			ch25 <- xo.blueMod
		}
	}()

	name26 := GammaTagName
	ch26 := make(chan Element)
	go func() {
		defer close(ch26)
		if xo.gamma != nil {
			ch26 <- xo.gamma
		}
	}()

	name27 := InvGammaTagName
	ch27 := make(chan Element)
	go func() {
		defer close(ch27)
		if xo.invGamma != nil {
			ch27 <- xo.invGamma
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
		&NamedChannel{Name: name15, Channel: ch15},
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
		&NamedChannel{Name: name19, Channel: ch19},
		&NamedChannel{Name: name20, Channel: ch20},
		&NamedChannel{Name: name21, Channel: ch21},
		&NamedChannel{Name: name22, Channel: ch22},
		&NamedChannel{Name: name23, Channel: ch23},
		&NamedChannel{Name: name24, Channel: ch24},
		&NamedChannel{Name: name25, Channel: ch25},
		&NamedChannel{Name: name26, Channel: ch26},
		&NamedChannel{Name: name27, Channel: ch27},
	}
}

func (xo *SysClr) Child(name string) Element {
	switch name {
	case TintTagName:
		return xo.tint
	case ShadeTagName:
		return xo.shade
	case CompTagName:
		return xo.comp
	case InvTagName:
		return xo.inv
	case GrayTagName:
		return xo.gray
	case AlphaTagName:
		return xo.alpha
	case AlphaOffTagName:
		return xo.alphaOff
	case AlphaModTagName:
		return xo.alphaMod
	case HueTagName:
		return xo.hue
	case HueOffTagName:
		return xo.hueOff
	case HueModTagName:
		return xo.hueMod
	case SatTagName:
		return xo.sat
	case SatOffTagName:
		return xo.satOff
	case SatModTagName:
		return xo.satMod
	case LumTagName:
		return xo.lum
	case LumOffTagName:
		return xo.lumOff
	case LumModTagName:
		return xo.lumMod
	case RedTagName:
		return xo.red
	case RedOffTagName:
		return xo.redOff
	case RedModTagName:
		return xo.redMod
	case GreenTagName:
		return xo.green
	case GreenOffTagName:
		return xo.greenOff
	case GreenModTagName:
		return xo.greenMod
	case BlueTagName:
		return xo.blue
	case BlueOffTagName:
		return xo.blueOff
	case BlueModTagName:
		return xo.blueMod
	case GammaTagName:
		return xo.gamma
	case InvGammaTagName:
		return xo.invGamma
	}

	return nil
}

func (xo *SysClr) NewChild(name string) Element {
	switch name {
	case TintTagName:
		xo.tint = &Tint{}
		return xo.tint
	case ShadeTagName:
		xo.shade = &Shade{}
		return xo.shade
	case CompTagName:
		xo.comp = &Comp{}
		return xo.comp
	case InvTagName:
		xo.inv = &Inv{}
		return xo.inv
	case GrayTagName:
		xo.gray = &Gray{}
		return xo.gray
	case AlphaTagName:
		xo.alpha = &Alpha{}
		return xo.alpha
	case AlphaOffTagName:
		xo.alphaOff = &AlphaOff{}
		return xo.alphaOff
	case AlphaModTagName:
		xo.alphaMod = &AlphaMod{}
		return xo.alphaMod
	case HueTagName:
		xo.hue = &Hue{}
		return xo.hue
	case HueOffTagName:
		xo.hueOff = &HueOff{}
		return xo.hueOff
	case HueModTagName:
		xo.hueMod = &HueMod{}
		return xo.hueMod
	case SatTagName:
		xo.sat = &Sat{}
		return xo.sat
	case SatOffTagName:
		xo.satOff = &SatOff{}
		return xo.satOff
	case SatModTagName:
		xo.satMod = &SatMod{}
		return xo.satMod
	case LumTagName:
		xo.lum = &Lum{}
		return xo.lum
	case LumOffTagName:
		xo.lumOff = &LumOff{}
		return xo.lumOff
	case LumModTagName:
		xo.lumMod = &LumMod{}
		return xo.lumMod
	case RedTagName:
		xo.red = &Red{}
		return xo.red
	case RedOffTagName:
		xo.redOff = &RedOff{}
		return xo.redOff
	case RedModTagName:
		xo.redMod = &RedMod{}
		return xo.redMod
	case GreenTagName:
		xo.green = &Green{}
		return xo.green
	case GreenOffTagName:
		xo.greenOff = &GreenOff{}
		return xo.greenOff
	case GreenModTagName:
		xo.greenMod = &GreenMod{}
		return xo.greenMod
	case BlueTagName:
		xo.blue = &Blue{}
		return xo.blue
	case BlueOffTagName:
		xo.blueOff = &BlueOff{}
		return xo.blueOff
	case BlueModTagName:
		xo.blueMod = &BlueMod{}
		return xo.blueMod
	case GammaTagName:
		xo.gamma = &Gamma{}
		return xo.gamma
	case InvGammaTagName:
		xo.invGamma = &InvGamma{}
		return xo.invGamma
	}

	return nil
}

func (xo *SysClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SysClr) Tint() *Tint {
	return xo.tint
}

func (xo *SysClr) NewTint() *Tint {
	cxo := &Tint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *SysClr) DeleteTint() {
	xo.tint = nil
}

func (xo *SysClr) Shade() *Shade {
	return xo.shade
}

func (xo *SysClr) NewShade() *Shade {
	cxo := &Shade{nameSpace: xo.nameSpace}
	xo.shade = cxo
	return cxo
}

func (xo *SysClr) DeleteShade() {
	xo.shade = nil
}

func (xo *SysClr) Comp() *Comp {
	return xo.comp
}

func (xo *SysClr) NewComp() *Comp {
	cxo := &Comp{nameSpace: xo.nameSpace}
	xo.comp = cxo
	return cxo
}

func (xo *SysClr) DeleteComp() {
	xo.comp = nil
}

func (xo *SysClr) Inv() *Inv {
	return xo.inv
}

func (xo *SysClr) NewInv() *Inv {
	cxo := &Inv{nameSpace: xo.nameSpace}
	xo.inv = cxo
	return cxo
}

func (xo *SysClr) DeleteInv() {
	xo.inv = nil
}

func (xo *SysClr) Gray() *Gray {
	return xo.gray
}

func (xo *SysClr) NewGray() *Gray {
	cxo := &Gray{nameSpace: xo.nameSpace}
	xo.gray = cxo
	return cxo
}

func (xo *SysClr) DeleteGray() {
	xo.gray = nil
}

func (xo *SysClr) Alpha() *Alpha {
	return xo.alpha
}

func (xo *SysClr) NewAlpha() *Alpha {
	cxo := &Alpha{nameSpace: xo.nameSpace}
	xo.alpha = cxo
	return cxo
}

func (xo *SysClr) DeleteAlpha() {
	xo.alpha = nil
}

func (xo *SysClr) AlphaOff() *AlphaOff {
	return xo.alphaOff
}

func (xo *SysClr) NewAlphaOff() *AlphaOff {
	cxo := &AlphaOff{nameSpace: xo.nameSpace}
	xo.alphaOff = cxo
	return cxo
}

func (xo *SysClr) DeleteAlphaOff() {
	xo.alphaOff = nil
}

func (xo *SysClr) AlphaMod() *AlphaMod {
	return xo.alphaMod
}

func (xo *SysClr) NewAlphaMod() *AlphaMod {
	cxo := &AlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *SysClr) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *SysClr) Hue() *Hue {
	return xo.hue
}

func (xo *SysClr) NewHue() *Hue {
	cxo := &Hue{nameSpace: xo.nameSpace}
	xo.hue = cxo
	return cxo
}

func (xo *SysClr) DeleteHue() {
	xo.hue = nil
}

func (xo *SysClr) HueOff() *HueOff {
	return xo.hueOff
}

func (xo *SysClr) NewHueOff() *HueOff {
	cxo := &HueOff{nameSpace: xo.nameSpace}
	xo.hueOff = cxo
	return cxo
}

func (xo *SysClr) DeleteHueOff() {
	xo.hueOff = nil
}

func (xo *SysClr) HueMod() *HueMod {
	return xo.hueMod
}

func (xo *SysClr) NewHueMod() *HueMod {
	cxo := &HueMod{nameSpace: xo.nameSpace}
	xo.hueMod = cxo
	return cxo
}

func (xo *SysClr) DeleteHueMod() {
	xo.hueMod = nil
}

func (xo *SysClr) Sat() *Sat {
	return xo.sat
}

func (xo *SysClr) NewSat() *Sat {
	cxo := &Sat{nameSpace: xo.nameSpace}
	xo.sat = cxo
	return cxo
}

func (xo *SysClr) DeleteSat() {
	xo.sat = nil
}

func (xo *SysClr) SatOff() *SatOff {
	return xo.satOff
}

func (xo *SysClr) NewSatOff() *SatOff {
	cxo := &SatOff{nameSpace: xo.nameSpace}
	xo.satOff = cxo
	return cxo
}

func (xo *SysClr) DeleteSatOff() {
	xo.satOff = nil
}

func (xo *SysClr) SatMod() *SatMod {
	return xo.satMod
}

func (xo *SysClr) NewSatMod() *SatMod {
	cxo := &SatMod{nameSpace: xo.nameSpace}
	xo.satMod = cxo
	return cxo
}

func (xo *SysClr) DeleteSatMod() {
	xo.satMod = nil
}

func (xo *SysClr) Lum() *Lum {
	return xo.lum
}

func (xo *SysClr) NewLum() *Lum {
	cxo := &Lum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *SysClr) DeleteLum() {
	xo.lum = nil
}

func (xo *SysClr) LumOff() *LumOff {
	return xo.lumOff
}

func (xo *SysClr) NewLumOff() *LumOff {
	cxo := &LumOff{nameSpace: xo.nameSpace}
	xo.lumOff = cxo
	return cxo
}

func (xo *SysClr) DeleteLumOff() {
	xo.lumOff = nil
}

func (xo *SysClr) LumMod() *LumMod {
	return xo.lumMod
}

func (xo *SysClr) NewLumMod() *LumMod {
	cxo := &LumMod{nameSpace: xo.nameSpace}
	xo.lumMod = cxo
	return cxo
}

func (xo *SysClr) DeleteLumMod() {
	xo.lumMod = nil
}

func (xo *SysClr) Red() *Red {
	return xo.red
}

func (xo *SysClr) NewRed() *Red {
	cxo := &Red{nameSpace: xo.nameSpace}
	xo.red = cxo
	return cxo
}

func (xo *SysClr) DeleteRed() {
	xo.red = nil
}

func (xo *SysClr) RedOff() *RedOff {
	return xo.redOff
}

func (xo *SysClr) NewRedOff() *RedOff {
	cxo := &RedOff{nameSpace: xo.nameSpace}
	xo.redOff = cxo
	return cxo
}

func (xo *SysClr) DeleteRedOff() {
	xo.redOff = nil
}

func (xo *SysClr) RedMod() *RedMod {
	return xo.redMod
}

func (xo *SysClr) NewRedMod() *RedMod {
	cxo := &RedMod{nameSpace: xo.nameSpace}
	xo.redMod = cxo
	return cxo
}

func (xo *SysClr) DeleteRedMod() {
	xo.redMod = nil
}

func (xo *SysClr) Green() *Green {
	return xo.green
}

func (xo *SysClr) NewGreen() *Green {
	cxo := &Green{nameSpace: xo.nameSpace}
	xo.green = cxo
	return cxo
}

func (xo *SysClr) DeleteGreen() {
	xo.green = nil
}

func (xo *SysClr) GreenOff() *GreenOff {
	return xo.greenOff
}

func (xo *SysClr) NewGreenOff() *GreenOff {
	cxo := &GreenOff{nameSpace: xo.nameSpace}
	xo.greenOff = cxo
	return cxo
}

func (xo *SysClr) DeleteGreenOff() {
	xo.greenOff = nil
}

func (xo *SysClr) GreenMod() *GreenMod {
	return xo.greenMod
}

func (xo *SysClr) NewGreenMod() *GreenMod {
	cxo := &GreenMod{nameSpace: xo.nameSpace}
	xo.greenMod = cxo
	return cxo
}

func (xo *SysClr) DeleteGreenMod() {
	xo.greenMod = nil
}

func (xo *SysClr) Blue() *Blue {
	return xo.blue
}

func (xo *SysClr) NewBlue() *Blue {
	cxo := &Blue{nameSpace: xo.nameSpace}
	xo.blue = cxo
	return cxo
}

func (xo *SysClr) DeleteBlue() {
	xo.blue = nil
}

func (xo *SysClr) BlueOff() *BlueOff {
	return xo.blueOff
}

func (xo *SysClr) NewBlueOff() *BlueOff {
	cxo := &BlueOff{nameSpace: xo.nameSpace}
	xo.blueOff = cxo
	return cxo
}

func (xo *SysClr) DeleteBlueOff() {
	xo.blueOff = nil
}

func (xo *SysClr) BlueMod() *BlueMod {
	return xo.blueMod
}

func (xo *SysClr) NewBlueMod() *BlueMod {
	cxo := &BlueMod{nameSpace: xo.nameSpace}
	xo.blueMod = cxo
	return cxo
}

func (xo *SysClr) DeleteBlueMod() {
	xo.blueMod = nil
}

func (xo *SysClr) Gamma() *Gamma {
	return xo.gamma
}

func (xo *SysClr) NewGamma() *Gamma {
	cxo := &Gamma{nameSpace: xo.nameSpace}
	xo.gamma = cxo
	return cxo
}

func (xo *SysClr) DeleteGamma() {
	xo.gamma = nil
}

func (xo *SysClr) InvGamma() *InvGamma {
	return xo.invGamma
}

func (xo *SysClr) NewInvGamma() *InvGamma {
	cxo := &InvGamma{nameSpace: xo.nameSpace}
	xo.invGamma = cxo
	return cxo
}

func (xo *SysClr) DeleteInvGamma() {
	xo.invGamma = nil
}

func (xo *SchemeClr) Name() string {
	return SchemeClrTagName
}

func (xo *SchemeClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *SchemeClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shade; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.comp; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.inv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gray; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alpha; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sat; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.red; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.green; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.invGamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *SchemeClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SchemeClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SchemeClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SchemeClr) RemoveAttribute(name xml.Name) {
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

func (xo *SchemeClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SchemeClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SchemeClr) GetVal() string {
	name := xml.Name{Local: SchemeClrValAttrName}
	return xo.GetAttribute(name)
}

func (xo *SchemeClr) SetVal(value string) {
	name := xml.Name{Local: SchemeClrValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *SchemeClr) RemoveVal() {
	name := xml.Name{Local: SchemeClrValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *SchemeClr) HasCharData() bool {
	return false
}

func (xo *SchemeClr) CharData() string {
	return ""
}

func (xo *SchemeClr) SetCharData(charData string) {
}

func (xo *SchemeClr) HasChildren() bool {
	return true
}

func (xo *SchemeClr) ReadNamedChildren() []*NamedChannel {
	name0 := TintTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tint != nil {
			ch0 <- xo.tint
		}
	}()

	name1 := ShadeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.shade != nil {
			ch1 <- xo.shade
		}
	}()

	name2 := CompTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.comp != nil {
			ch2 <- xo.comp
		}
	}()

	name3 := InvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.inv != nil {
			ch3 <- xo.inv
		}
	}()

	name4 := GrayTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.gray != nil {
			ch4 <- xo.gray
		}
	}()

	name5 := AlphaTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alpha != nil {
			ch5 <- xo.alpha
		}
	}()

	name6 := AlphaOffTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaOff != nil {
			ch6 <- xo.alphaOff
		}
	}()

	name7 := AlphaModTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.alphaMod != nil {
			ch7 <- xo.alphaMod
		}
	}()

	name8 := HueTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.hue != nil {
			ch8 <- xo.hue
		}
	}()

	name9 := HueOffTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.hueOff != nil {
			ch9 <- xo.hueOff
		}
	}()

	name10 := HueModTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hueMod != nil {
			ch10 <- xo.hueMod
		}
	}()

	name11 := SatTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sat != nil {
			ch11 <- xo.sat
		}
	}()

	name12 := SatOffTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.satOff != nil {
			ch12 <- xo.satOff
		}
	}()

	name13 := SatModTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.satMod != nil {
			ch13 <- xo.satMod
		}
	}()

	name14 := LumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := LumOffTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lumOff != nil {
			ch15 <- xo.lumOff
		}
	}()

	name16 := LumModTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.lumMod != nil {
			ch16 <- xo.lumMod
		}
	}()

	name17 := RedTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.red != nil {
			ch17 <- xo.red
		}
	}()

	name18 := RedOffTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.redOff != nil {
			ch18 <- xo.redOff
		}
	}()

	name19 := RedModTagName
	ch19 := make(chan Element)
	go func() {
		defer close(ch19)
		if xo.redMod != nil {
			ch19 <- xo.redMod
		}
	}()

	name20 := GreenTagName
	ch20 := make(chan Element)
	go func() {
		defer close(ch20)
		if xo.green != nil {
			ch20 <- xo.green
		}
	}()

	name21 := GreenOffTagName
	ch21 := make(chan Element)
	go func() {
		defer close(ch21)
		if xo.greenOff != nil {
			ch21 <- xo.greenOff
		}
	}()

	name22 := GreenModTagName
	ch22 := make(chan Element)
	go func() {
		defer close(ch22)
		if xo.greenMod != nil {
			ch22 <- xo.greenMod
		}
	}()

	name23 := BlueTagName
	ch23 := make(chan Element)
	go func() {
		defer close(ch23)
		if xo.blue != nil {
			ch23 <- xo.blue
		}
	}()

	name24 := BlueOffTagName
	ch24 := make(chan Element)
	go func() {
		defer close(ch24)
		if xo.blueOff != nil {
			ch24 <- xo.blueOff
		}
	}()

	name25 := BlueModTagName
	ch25 := make(chan Element)
	go func() {
		defer close(ch25)
		if xo.blueMod != nil {
			ch25 <- xo.blueMod
		}
	}()

	name26 := GammaTagName
	ch26 := make(chan Element)
	go func() {
		defer close(ch26)
		if xo.gamma != nil {
			ch26 <- xo.gamma
		}
	}()

	name27 := InvGammaTagName
	ch27 := make(chan Element)
	go func() {
		defer close(ch27)
		if xo.invGamma != nil {
			ch27 <- xo.invGamma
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
		&NamedChannel{Name: name15, Channel: ch15},
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
		&NamedChannel{Name: name19, Channel: ch19},
		&NamedChannel{Name: name20, Channel: ch20},
		&NamedChannel{Name: name21, Channel: ch21},
		&NamedChannel{Name: name22, Channel: ch22},
		&NamedChannel{Name: name23, Channel: ch23},
		&NamedChannel{Name: name24, Channel: ch24},
		&NamedChannel{Name: name25, Channel: ch25},
		&NamedChannel{Name: name26, Channel: ch26},
		&NamedChannel{Name: name27, Channel: ch27},
	}
}

func (xo *SchemeClr) Child(name string) Element {
	switch name {
	case TintTagName:
		return xo.tint
	case ShadeTagName:
		return xo.shade
	case CompTagName:
		return xo.comp
	case InvTagName:
		return xo.inv
	case GrayTagName:
		return xo.gray
	case AlphaTagName:
		return xo.alpha
	case AlphaOffTagName:
		return xo.alphaOff
	case AlphaModTagName:
		return xo.alphaMod
	case HueTagName:
		return xo.hue
	case HueOffTagName:
		return xo.hueOff
	case HueModTagName:
		return xo.hueMod
	case SatTagName:
		return xo.sat
	case SatOffTagName:
		return xo.satOff
	case SatModTagName:
		return xo.satMod
	case LumTagName:
		return xo.lum
	case LumOffTagName:
		return xo.lumOff
	case LumModTagName:
		return xo.lumMod
	case RedTagName:
		return xo.red
	case RedOffTagName:
		return xo.redOff
	case RedModTagName:
		return xo.redMod
	case GreenTagName:
		return xo.green
	case GreenOffTagName:
		return xo.greenOff
	case GreenModTagName:
		return xo.greenMod
	case BlueTagName:
		return xo.blue
	case BlueOffTagName:
		return xo.blueOff
	case BlueModTagName:
		return xo.blueMod
	case GammaTagName:
		return xo.gamma
	case InvGammaTagName:
		return xo.invGamma
	}

	return nil
}

func (xo *SchemeClr) NewChild(name string) Element {
	switch name {
	case TintTagName:
		xo.tint = &Tint{}
		return xo.tint
	case ShadeTagName:
		xo.shade = &Shade{}
		return xo.shade
	case CompTagName:
		xo.comp = &Comp{}
		return xo.comp
	case InvTagName:
		xo.inv = &Inv{}
		return xo.inv
	case GrayTagName:
		xo.gray = &Gray{}
		return xo.gray
	case AlphaTagName:
		xo.alpha = &Alpha{}
		return xo.alpha
	case AlphaOffTagName:
		xo.alphaOff = &AlphaOff{}
		return xo.alphaOff
	case AlphaModTagName:
		xo.alphaMod = &AlphaMod{}
		return xo.alphaMod
	case HueTagName:
		xo.hue = &Hue{}
		return xo.hue
	case HueOffTagName:
		xo.hueOff = &HueOff{}
		return xo.hueOff
	case HueModTagName:
		xo.hueMod = &HueMod{}
		return xo.hueMod
	case SatTagName:
		xo.sat = &Sat{}
		return xo.sat
	case SatOffTagName:
		xo.satOff = &SatOff{}
		return xo.satOff
	case SatModTagName:
		xo.satMod = &SatMod{}
		return xo.satMod
	case LumTagName:
		xo.lum = &Lum{}
		return xo.lum
	case LumOffTagName:
		xo.lumOff = &LumOff{}
		return xo.lumOff
	case LumModTagName:
		xo.lumMod = &LumMod{}
		return xo.lumMod
	case RedTagName:
		xo.red = &Red{}
		return xo.red
	case RedOffTagName:
		xo.redOff = &RedOff{}
		return xo.redOff
	case RedModTagName:
		xo.redMod = &RedMod{}
		return xo.redMod
	case GreenTagName:
		xo.green = &Green{}
		return xo.green
	case GreenOffTagName:
		xo.greenOff = &GreenOff{}
		return xo.greenOff
	case GreenModTagName:
		xo.greenMod = &GreenMod{}
		return xo.greenMod
	case BlueTagName:
		xo.blue = &Blue{}
		return xo.blue
	case BlueOffTagName:
		xo.blueOff = &BlueOff{}
		return xo.blueOff
	case BlueModTagName:
		xo.blueMod = &BlueMod{}
		return xo.blueMod
	case GammaTagName:
		xo.gamma = &Gamma{}
		return xo.gamma
	case InvGammaTagName:
		xo.invGamma = &InvGamma{}
		return xo.invGamma
	}

	return nil
}

func (xo *SchemeClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SchemeClr) Tint() *Tint {
	return xo.tint
}

func (xo *SchemeClr) NewTint() *Tint {
	cxo := &Tint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *SchemeClr) DeleteTint() {
	xo.tint = nil
}

func (xo *SchemeClr) Shade() *Shade {
	return xo.shade
}

func (xo *SchemeClr) NewShade() *Shade {
	cxo := &Shade{nameSpace: xo.nameSpace}
	xo.shade = cxo
	return cxo
}

func (xo *SchemeClr) DeleteShade() {
	xo.shade = nil
}

func (xo *SchemeClr) Comp() *Comp {
	return xo.comp
}

func (xo *SchemeClr) NewComp() *Comp {
	cxo := &Comp{nameSpace: xo.nameSpace}
	xo.comp = cxo
	return cxo
}

func (xo *SchemeClr) DeleteComp() {
	xo.comp = nil
}

func (xo *SchemeClr) Inv() *Inv {
	return xo.inv
}

func (xo *SchemeClr) NewInv() *Inv {
	cxo := &Inv{nameSpace: xo.nameSpace}
	xo.inv = cxo
	return cxo
}

func (xo *SchemeClr) DeleteInv() {
	xo.inv = nil
}

func (xo *SchemeClr) Gray() *Gray {
	return xo.gray
}

func (xo *SchemeClr) NewGray() *Gray {
	cxo := &Gray{nameSpace: xo.nameSpace}
	xo.gray = cxo
	return cxo
}

func (xo *SchemeClr) DeleteGray() {
	xo.gray = nil
}

func (xo *SchemeClr) Alpha() *Alpha {
	return xo.alpha
}

func (xo *SchemeClr) NewAlpha() *Alpha {
	cxo := &Alpha{nameSpace: xo.nameSpace}
	xo.alpha = cxo
	return cxo
}

func (xo *SchemeClr) DeleteAlpha() {
	xo.alpha = nil
}

func (xo *SchemeClr) AlphaOff() *AlphaOff {
	return xo.alphaOff
}

func (xo *SchemeClr) NewAlphaOff() *AlphaOff {
	cxo := &AlphaOff{nameSpace: xo.nameSpace}
	xo.alphaOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteAlphaOff() {
	xo.alphaOff = nil
}

func (xo *SchemeClr) AlphaMod() *AlphaMod {
	return xo.alphaMod
}

func (xo *SchemeClr) NewAlphaMod() *AlphaMod {
	cxo := &AlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *SchemeClr) Hue() *Hue {
	return xo.hue
}

func (xo *SchemeClr) NewHue() *Hue {
	cxo := &Hue{nameSpace: xo.nameSpace}
	xo.hue = cxo
	return cxo
}

func (xo *SchemeClr) DeleteHue() {
	xo.hue = nil
}

func (xo *SchemeClr) HueOff() *HueOff {
	return xo.hueOff
}

func (xo *SchemeClr) NewHueOff() *HueOff {
	cxo := &HueOff{nameSpace: xo.nameSpace}
	xo.hueOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteHueOff() {
	xo.hueOff = nil
}

func (xo *SchemeClr) HueMod() *HueMod {
	return xo.hueMod
}

func (xo *SchemeClr) NewHueMod() *HueMod {
	cxo := &HueMod{nameSpace: xo.nameSpace}
	xo.hueMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteHueMod() {
	xo.hueMod = nil
}

func (xo *SchemeClr) Sat() *Sat {
	return xo.sat
}

func (xo *SchemeClr) NewSat() *Sat {
	cxo := &Sat{nameSpace: xo.nameSpace}
	xo.sat = cxo
	return cxo
}

func (xo *SchemeClr) DeleteSat() {
	xo.sat = nil
}

func (xo *SchemeClr) SatOff() *SatOff {
	return xo.satOff
}

func (xo *SchemeClr) NewSatOff() *SatOff {
	cxo := &SatOff{nameSpace: xo.nameSpace}
	xo.satOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteSatOff() {
	xo.satOff = nil
}

func (xo *SchemeClr) SatMod() *SatMod {
	return xo.satMod
}

func (xo *SchemeClr) NewSatMod() *SatMod {
	cxo := &SatMod{nameSpace: xo.nameSpace}
	xo.satMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteSatMod() {
	xo.satMod = nil
}

func (xo *SchemeClr) Lum() *Lum {
	return xo.lum
}

func (xo *SchemeClr) NewLum() *Lum {
	cxo := &Lum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *SchemeClr) DeleteLum() {
	xo.lum = nil
}

func (xo *SchemeClr) LumOff() *LumOff {
	return xo.lumOff
}

func (xo *SchemeClr) NewLumOff() *LumOff {
	cxo := &LumOff{nameSpace: xo.nameSpace}
	xo.lumOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteLumOff() {
	xo.lumOff = nil
}

func (xo *SchemeClr) LumMod() *LumMod {
	return xo.lumMod
}

func (xo *SchemeClr) NewLumMod() *LumMod {
	cxo := &LumMod{nameSpace: xo.nameSpace}
	xo.lumMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteLumMod() {
	xo.lumMod = nil
}

func (xo *SchemeClr) Red() *Red {
	return xo.red
}

func (xo *SchemeClr) NewRed() *Red {
	cxo := &Red{nameSpace: xo.nameSpace}
	xo.red = cxo
	return cxo
}

func (xo *SchemeClr) DeleteRed() {
	xo.red = nil
}

func (xo *SchemeClr) RedOff() *RedOff {
	return xo.redOff
}

func (xo *SchemeClr) NewRedOff() *RedOff {
	cxo := &RedOff{nameSpace: xo.nameSpace}
	xo.redOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteRedOff() {
	xo.redOff = nil
}

func (xo *SchemeClr) RedMod() *RedMod {
	return xo.redMod
}

func (xo *SchemeClr) NewRedMod() *RedMod {
	cxo := &RedMod{nameSpace: xo.nameSpace}
	xo.redMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteRedMod() {
	xo.redMod = nil
}

func (xo *SchemeClr) Green() *Green {
	return xo.green
}

func (xo *SchemeClr) NewGreen() *Green {
	cxo := &Green{nameSpace: xo.nameSpace}
	xo.green = cxo
	return cxo
}

func (xo *SchemeClr) DeleteGreen() {
	xo.green = nil
}

func (xo *SchemeClr) GreenOff() *GreenOff {
	return xo.greenOff
}

func (xo *SchemeClr) NewGreenOff() *GreenOff {
	cxo := &GreenOff{nameSpace: xo.nameSpace}
	xo.greenOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteGreenOff() {
	xo.greenOff = nil
}

func (xo *SchemeClr) GreenMod() *GreenMod {
	return xo.greenMod
}

func (xo *SchemeClr) NewGreenMod() *GreenMod {
	cxo := &GreenMod{nameSpace: xo.nameSpace}
	xo.greenMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteGreenMod() {
	xo.greenMod = nil
}

func (xo *SchemeClr) Blue() *Blue {
	return xo.blue
}

func (xo *SchemeClr) NewBlue() *Blue {
	cxo := &Blue{nameSpace: xo.nameSpace}
	xo.blue = cxo
	return cxo
}

func (xo *SchemeClr) DeleteBlue() {
	xo.blue = nil
}

func (xo *SchemeClr) BlueOff() *BlueOff {
	return xo.blueOff
}

func (xo *SchemeClr) NewBlueOff() *BlueOff {
	cxo := &BlueOff{nameSpace: xo.nameSpace}
	xo.blueOff = cxo
	return cxo
}

func (xo *SchemeClr) DeleteBlueOff() {
	xo.blueOff = nil
}

func (xo *SchemeClr) BlueMod() *BlueMod {
	return xo.blueMod
}

func (xo *SchemeClr) NewBlueMod() *BlueMod {
	cxo := &BlueMod{nameSpace: xo.nameSpace}
	xo.blueMod = cxo
	return cxo
}

func (xo *SchemeClr) DeleteBlueMod() {
	xo.blueMod = nil
}

func (xo *SchemeClr) Gamma() *Gamma {
	return xo.gamma
}

func (xo *SchemeClr) NewGamma() *Gamma {
	cxo := &Gamma{nameSpace: xo.nameSpace}
	xo.gamma = cxo
	return cxo
}

func (xo *SchemeClr) DeleteGamma() {
	xo.gamma = nil
}

func (xo *SchemeClr) InvGamma() *InvGamma {
	return xo.invGamma
}

func (xo *SchemeClr) NewInvGamma() *InvGamma {
	cxo := &InvGamma{nameSpace: xo.nameSpace}
	xo.invGamma = cxo
	return cxo
}

func (xo *SchemeClr) DeleteInvGamma() {
	xo.invGamma = nil
}

func (xo *PrstClr) Name() string {
	return PrstClrTagName
}

func (xo *PrstClr) NameSpace() string {
	return xo.nameSpace
}

func (xo *PrstClr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.shade; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.comp; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.inv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gray; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alpha; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sat; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.satMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lumMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.red; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.redMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.green; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.greenMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blue; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueOff; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blueMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.invGamma; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *PrstClr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *PrstClr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *PrstClr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *PrstClr) RemoveAttribute(name xml.Name) {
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

func (xo *PrstClr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *PrstClr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *PrstClr) GetVal() string {
	name := xml.Name{Local: PrstClrValAttrName}
	return xo.GetAttribute(name)
}

func (xo *PrstClr) SetVal(value string) {
	name := xml.Name{Local: PrstClrValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *PrstClr) RemoveVal() {
	name := xml.Name{Local: PrstClrValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *PrstClr) HasCharData() bool {
	return false
}

func (xo *PrstClr) CharData() string {
	return ""
}

func (xo *PrstClr) SetCharData(charData string) {
}

func (xo *PrstClr) HasChildren() bool {
	return true
}

func (xo *PrstClr) ReadNamedChildren() []*NamedChannel {
	name0 := TintTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tint != nil {
			ch0 <- xo.tint
		}
	}()

	name1 := ShadeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.shade != nil {
			ch1 <- xo.shade
		}
	}()

	name2 := CompTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.comp != nil {
			ch2 <- xo.comp
		}
	}()

	name3 := InvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.inv != nil {
			ch3 <- xo.inv
		}
	}()

	name4 := GrayTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.gray != nil {
			ch4 <- xo.gray
		}
	}()

	name5 := AlphaTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alpha != nil {
			ch5 <- xo.alpha
		}
	}()

	name6 := AlphaOffTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaOff != nil {
			ch6 <- xo.alphaOff
		}
	}()

	name7 := AlphaModTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.alphaMod != nil {
			ch7 <- xo.alphaMod
		}
	}()

	name8 := HueTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.hue != nil {
			ch8 <- xo.hue
		}
	}()

	name9 := HueOffTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.hueOff != nil {
			ch9 <- xo.hueOff
		}
	}()

	name10 := HueModTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hueMod != nil {
			ch10 <- xo.hueMod
		}
	}()

	name11 := SatTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sat != nil {
			ch11 <- xo.sat
		}
	}()

	name12 := SatOffTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.satOff != nil {
			ch12 <- xo.satOff
		}
	}()

	name13 := SatModTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.satMod != nil {
			ch13 <- xo.satMod
		}
	}()

	name14 := LumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := LumOffTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lumOff != nil {
			ch15 <- xo.lumOff
		}
	}()

	name16 := LumModTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.lumMod != nil {
			ch16 <- xo.lumMod
		}
	}()

	name17 := RedTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.red != nil {
			ch17 <- xo.red
		}
	}()

	name18 := RedOffTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.redOff != nil {
			ch18 <- xo.redOff
		}
	}()

	name19 := RedModTagName
	ch19 := make(chan Element)
	go func() {
		defer close(ch19)
		if xo.redMod != nil {
			ch19 <- xo.redMod
		}
	}()

	name20 := GreenTagName
	ch20 := make(chan Element)
	go func() {
		defer close(ch20)
		if xo.green != nil {
			ch20 <- xo.green
		}
	}()

	name21 := GreenOffTagName
	ch21 := make(chan Element)
	go func() {
		defer close(ch21)
		if xo.greenOff != nil {
			ch21 <- xo.greenOff
		}
	}()

	name22 := GreenModTagName
	ch22 := make(chan Element)
	go func() {
		defer close(ch22)
		if xo.greenMod != nil {
			ch22 <- xo.greenMod
		}
	}()

	name23 := BlueTagName
	ch23 := make(chan Element)
	go func() {
		defer close(ch23)
		if xo.blue != nil {
			ch23 <- xo.blue
		}
	}()

	name24 := BlueOffTagName
	ch24 := make(chan Element)
	go func() {
		defer close(ch24)
		if xo.blueOff != nil {
			ch24 <- xo.blueOff
		}
	}()

	name25 := BlueModTagName
	ch25 := make(chan Element)
	go func() {
		defer close(ch25)
		if xo.blueMod != nil {
			ch25 <- xo.blueMod
		}
	}()

	name26 := GammaTagName
	ch26 := make(chan Element)
	go func() {
		defer close(ch26)
		if xo.gamma != nil {
			ch26 <- xo.gamma
		}
	}()

	name27 := InvGammaTagName
	ch27 := make(chan Element)
	go func() {
		defer close(ch27)
		if xo.invGamma != nil {
			ch27 <- xo.invGamma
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
		&NamedChannel{Name: name15, Channel: ch15},
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
		&NamedChannel{Name: name19, Channel: ch19},
		&NamedChannel{Name: name20, Channel: ch20},
		&NamedChannel{Name: name21, Channel: ch21},
		&NamedChannel{Name: name22, Channel: ch22},
		&NamedChannel{Name: name23, Channel: ch23},
		&NamedChannel{Name: name24, Channel: ch24},
		&NamedChannel{Name: name25, Channel: ch25},
		&NamedChannel{Name: name26, Channel: ch26},
		&NamedChannel{Name: name27, Channel: ch27},
	}
}

func (xo *PrstClr) Child(name string) Element {
	switch name {
	case TintTagName:
		return xo.tint
	case ShadeTagName:
		return xo.shade
	case CompTagName:
		return xo.comp
	case InvTagName:
		return xo.inv
	case GrayTagName:
		return xo.gray
	case AlphaTagName:
		return xo.alpha
	case AlphaOffTagName:
		return xo.alphaOff
	case AlphaModTagName:
		return xo.alphaMod
	case HueTagName:
		return xo.hue
	case HueOffTagName:
		return xo.hueOff
	case HueModTagName:
		return xo.hueMod
	case SatTagName:
		return xo.sat
	case SatOffTagName:
		return xo.satOff
	case SatModTagName:
		return xo.satMod
	case LumTagName:
		return xo.lum
	case LumOffTagName:
		return xo.lumOff
	case LumModTagName:
		return xo.lumMod
	case RedTagName:
		return xo.red
	case RedOffTagName:
		return xo.redOff
	case RedModTagName:
		return xo.redMod
	case GreenTagName:
		return xo.green
	case GreenOffTagName:
		return xo.greenOff
	case GreenModTagName:
		return xo.greenMod
	case BlueTagName:
		return xo.blue
	case BlueOffTagName:
		return xo.blueOff
	case BlueModTagName:
		return xo.blueMod
	case GammaTagName:
		return xo.gamma
	case InvGammaTagName:
		return xo.invGamma
	}

	return nil
}

func (xo *PrstClr) NewChild(name string) Element {
	switch name {
	case TintTagName:
		xo.tint = &Tint{}
		return xo.tint
	case ShadeTagName:
		xo.shade = &Shade{}
		return xo.shade
	case CompTagName:
		xo.comp = &Comp{}
		return xo.comp
	case InvTagName:
		xo.inv = &Inv{}
		return xo.inv
	case GrayTagName:
		xo.gray = &Gray{}
		return xo.gray
	case AlphaTagName:
		xo.alpha = &Alpha{}
		return xo.alpha
	case AlphaOffTagName:
		xo.alphaOff = &AlphaOff{}
		return xo.alphaOff
	case AlphaModTagName:
		xo.alphaMod = &AlphaMod{}
		return xo.alphaMod
	case HueTagName:
		xo.hue = &Hue{}
		return xo.hue
	case HueOffTagName:
		xo.hueOff = &HueOff{}
		return xo.hueOff
	case HueModTagName:
		xo.hueMod = &HueMod{}
		return xo.hueMod
	case SatTagName:
		xo.sat = &Sat{}
		return xo.sat
	case SatOffTagName:
		xo.satOff = &SatOff{}
		return xo.satOff
	case SatModTagName:
		xo.satMod = &SatMod{}
		return xo.satMod
	case LumTagName:
		xo.lum = &Lum{}
		return xo.lum
	case LumOffTagName:
		xo.lumOff = &LumOff{}
		return xo.lumOff
	case LumModTagName:
		xo.lumMod = &LumMod{}
		return xo.lumMod
	case RedTagName:
		xo.red = &Red{}
		return xo.red
	case RedOffTagName:
		xo.redOff = &RedOff{}
		return xo.redOff
	case RedModTagName:
		xo.redMod = &RedMod{}
		return xo.redMod
	case GreenTagName:
		xo.green = &Green{}
		return xo.green
	case GreenOffTagName:
		xo.greenOff = &GreenOff{}
		return xo.greenOff
	case GreenModTagName:
		xo.greenMod = &GreenMod{}
		return xo.greenMod
	case BlueTagName:
		xo.blue = &Blue{}
		return xo.blue
	case BlueOffTagName:
		xo.blueOff = &BlueOff{}
		return xo.blueOff
	case BlueModTagName:
		xo.blueMod = &BlueMod{}
		return xo.blueMod
	case GammaTagName:
		xo.gamma = &Gamma{}
		return xo.gamma
	case InvGammaTagName:
		xo.invGamma = &InvGamma{}
		return xo.invGamma
	}

	return nil
}

func (xo *PrstClr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *PrstClr) Tint() *Tint {
	return xo.tint
}

func (xo *PrstClr) NewTint() *Tint {
	cxo := &Tint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *PrstClr) DeleteTint() {
	xo.tint = nil
}

func (xo *PrstClr) Shade() *Shade {
	return xo.shade
}

func (xo *PrstClr) NewShade() *Shade {
	cxo := &Shade{nameSpace: xo.nameSpace}
	xo.shade = cxo
	return cxo
}

func (xo *PrstClr) DeleteShade() {
	xo.shade = nil
}

func (xo *PrstClr) Comp() *Comp {
	return xo.comp
}

func (xo *PrstClr) NewComp() *Comp {
	cxo := &Comp{nameSpace: xo.nameSpace}
	xo.comp = cxo
	return cxo
}

func (xo *PrstClr) DeleteComp() {
	xo.comp = nil
}

func (xo *PrstClr) Inv() *Inv {
	return xo.inv
}

func (xo *PrstClr) NewInv() *Inv {
	cxo := &Inv{nameSpace: xo.nameSpace}
	xo.inv = cxo
	return cxo
}

func (xo *PrstClr) DeleteInv() {
	xo.inv = nil
}

func (xo *PrstClr) Gray() *Gray {
	return xo.gray
}

func (xo *PrstClr) NewGray() *Gray {
	cxo := &Gray{nameSpace: xo.nameSpace}
	xo.gray = cxo
	return cxo
}

func (xo *PrstClr) DeleteGray() {
	xo.gray = nil
}

func (xo *PrstClr) Alpha() *Alpha {
	return xo.alpha
}

func (xo *PrstClr) NewAlpha() *Alpha {
	cxo := &Alpha{nameSpace: xo.nameSpace}
	xo.alpha = cxo
	return cxo
}

func (xo *PrstClr) DeleteAlpha() {
	xo.alpha = nil
}

func (xo *PrstClr) AlphaOff() *AlphaOff {
	return xo.alphaOff
}

func (xo *PrstClr) NewAlphaOff() *AlphaOff {
	cxo := &AlphaOff{nameSpace: xo.nameSpace}
	xo.alphaOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteAlphaOff() {
	xo.alphaOff = nil
}

func (xo *PrstClr) AlphaMod() *AlphaMod {
	return xo.alphaMod
}

func (xo *PrstClr) NewAlphaMod() *AlphaMod {
	cxo := &AlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *PrstClr) Hue() *Hue {
	return xo.hue
}

func (xo *PrstClr) NewHue() *Hue {
	cxo := &Hue{nameSpace: xo.nameSpace}
	xo.hue = cxo
	return cxo
}

func (xo *PrstClr) DeleteHue() {
	xo.hue = nil
}

func (xo *PrstClr) HueOff() *HueOff {
	return xo.hueOff
}

func (xo *PrstClr) NewHueOff() *HueOff {
	cxo := &HueOff{nameSpace: xo.nameSpace}
	xo.hueOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteHueOff() {
	xo.hueOff = nil
}

func (xo *PrstClr) HueMod() *HueMod {
	return xo.hueMod
}

func (xo *PrstClr) NewHueMod() *HueMod {
	cxo := &HueMod{nameSpace: xo.nameSpace}
	xo.hueMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteHueMod() {
	xo.hueMod = nil
}

func (xo *PrstClr) Sat() *Sat {
	return xo.sat
}

func (xo *PrstClr) NewSat() *Sat {
	cxo := &Sat{nameSpace: xo.nameSpace}
	xo.sat = cxo
	return cxo
}

func (xo *PrstClr) DeleteSat() {
	xo.sat = nil
}

func (xo *PrstClr) SatOff() *SatOff {
	return xo.satOff
}

func (xo *PrstClr) NewSatOff() *SatOff {
	cxo := &SatOff{nameSpace: xo.nameSpace}
	xo.satOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteSatOff() {
	xo.satOff = nil
}

func (xo *PrstClr) SatMod() *SatMod {
	return xo.satMod
}

func (xo *PrstClr) NewSatMod() *SatMod {
	cxo := &SatMod{nameSpace: xo.nameSpace}
	xo.satMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteSatMod() {
	xo.satMod = nil
}

func (xo *PrstClr) Lum() *Lum {
	return xo.lum
}

func (xo *PrstClr) NewLum() *Lum {
	cxo := &Lum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *PrstClr) DeleteLum() {
	xo.lum = nil
}

func (xo *PrstClr) LumOff() *LumOff {
	return xo.lumOff
}

func (xo *PrstClr) NewLumOff() *LumOff {
	cxo := &LumOff{nameSpace: xo.nameSpace}
	xo.lumOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteLumOff() {
	xo.lumOff = nil
}

func (xo *PrstClr) LumMod() *LumMod {
	return xo.lumMod
}

func (xo *PrstClr) NewLumMod() *LumMod {
	cxo := &LumMod{nameSpace: xo.nameSpace}
	xo.lumMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteLumMod() {
	xo.lumMod = nil
}

func (xo *PrstClr) Red() *Red {
	return xo.red
}

func (xo *PrstClr) NewRed() *Red {
	cxo := &Red{nameSpace: xo.nameSpace}
	xo.red = cxo
	return cxo
}

func (xo *PrstClr) DeleteRed() {
	xo.red = nil
}

func (xo *PrstClr) RedOff() *RedOff {
	return xo.redOff
}

func (xo *PrstClr) NewRedOff() *RedOff {
	cxo := &RedOff{nameSpace: xo.nameSpace}
	xo.redOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteRedOff() {
	xo.redOff = nil
}

func (xo *PrstClr) RedMod() *RedMod {
	return xo.redMod
}

func (xo *PrstClr) NewRedMod() *RedMod {
	cxo := &RedMod{nameSpace: xo.nameSpace}
	xo.redMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteRedMod() {
	xo.redMod = nil
}

func (xo *PrstClr) Green() *Green {
	return xo.green
}

func (xo *PrstClr) NewGreen() *Green {
	cxo := &Green{nameSpace: xo.nameSpace}
	xo.green = cxo
	return cxo
}

func (xo *PrstClr) DeleteGreen() {
	xo.green = nil
}

func (xo *PrstClr) GreenOff() *GreenOff {
	return xo.greenOff
}

func (xo *PrstClr) NewGreenOff() *GreenOff {
	cxo := &GreenOff{nameSpace: xo.nameSpace}
	xo.greenOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteGreenOff() {
	xo.greenOff = nil
}

func (xo *PrstClr) GreenMod() *GreenMod {
	return xo.greenMod
}

func (xo *PrstClr) NewGreenMod() *GreenMod {
	cxo := &GreenMod{nameSpace: xo.nameSpace}
	xo.greenMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteGreenMod() {
	xo.greenMod = nil
}

func (xo *PrstClr) Blue() *Blue {
	return xo.blue
}

func (xo *PrstClr) NewBlue() *Blue {
	cxo := &Blue{nameSpace: xo.nameSpace}
	xo.blue = cxo
	return cxo
}

func (xo *PrstClr) DeleteBlue() {
	xo.blue = nil
}

func (xo *PrstClr) BlueOff() *BlueOff {
	return xo.blueOff
}

func (xo *PrstClr) NewBlueOff() *BlueOff {
	cxo := &BlueOff{nameSpace: xo.nameSpace}
	xo.blueOff = cxo
	return cxo
}

func (xo *PrstClr) DeleteBlueOff() {
	xo.blueOff = nil
}

func (xo *PrstClr) BlueMod() *BlueMod {
	return xo.blueMod
}

func (xo *PrstClr) NewBlueMod() *BlueMod {
	cxo := &BlueMod{nameSpace: xo.nameSpace}
	xo.blueMod = cxo
	return cxo
}

func (xo *PrstClr) DeleteBlueMod() {
	xo.blueMod = nil
}

func (xo *PrstClr) Gamma() *Gamma {
	return xo.gamma
}

func (xo *PrstClr) NewGamma() *Gamma {
	cxo := &Gamma{nameSpace: xo.nameSpace}
	xo.gamma = cxo
	return cxo
}

func (xo *PrstClr) DeleteGamma() {
	xo.gamma = nil
}

func (xo *PrstClr) InvGamma() *InvGamma {
	return xo.invGamma
}

func (xo *PrstClr) NewInvGamma() *InvGamma {
	cxo := &InvGamma{nameSpace: xo.nameSpace}
	xo.invGamma = cxo
	return cxo
}

func (xo *PrstClr) DeleteInvGamma() {
	xo.invGamma = nil
}

func (xo *Tint) Name() string {
	return TintTagName
}

func (xo *Tint) NameSpace() string {
	return xo.nameSpace
}

func (xo *Tint) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Tint) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Tint) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Tint) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Tint) RemoveAttribute(name xml.Name) {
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

func (xo *Tint) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Tint) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Tint) GetVal() string {
	name := xml.Name{Local: TintValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Tint) SetVal(value string) {
	name := xml.Name{Local: TintValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Tint) RemoveVal() {
	name := xml.Name{Local: TintValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Tint) HasCharData() bool {
	return false
}

func (xo *Tint) CharData() string {
	return ""
}

func (xo *Tint) SetCharData(charData string) {
}

func (xo *Tint) HasChildren() bool {
	return false
}

func (xo *Tint) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Tint) Child(name string) Element {
	return nil
}

func (xo *Tint) NewChild(name string) Element {
	return nil
}

func (xo *Tint) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Shade) Name() string {
	return ShadeTagName
}

func (xo *Shade) NameSpace() string {
	return xo.nameSpace
}

func (xo *Shade) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Shade) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Shade) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Shade) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Shade) RemoveAttribute(name xml.Name) {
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

func (xo *Shade) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Shade) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Shade) GetVal() string {
	name := xml.Name{Local: ShadeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Shade) SetVal(value string) {
	name := xml.Name{Local: ShadeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Shade) RemoveVal() {
	name := xml.Name{Local: ShadeValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Shade) HasCharData() bool {
	return false
}

func (xo *Shade) CharData() string {
	return ""
}

func (xo *Shade) SetCharData(charData string) {
}

func (xo *Shade) HasChildren() bool {
	return false
}

func (xo *Shade) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Shade) Child(name string) Element {
	return nil
}

func (xo *Shade) NewChild(name string) Element {
	return nil
}

func (xo *Shade) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Comp) Name() string {
	return CompTagName
}

func (xo *Comp) NameSpace() string {
	return xo.nameSpace
}

func (xo *Comp) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Comp) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Comp) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Comp) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Comp) RemoveAttribute(name xml.Name) {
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

func (xo *Comp) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Comp) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Comp) HasCharData() bool {
	return false
}

func (xo *Comp) CharData() string {
	return ""
}

func (xo *Comp) SetCharData(charData string) {
}

func (xo *Comp) HasChildren() bool {
	return false
}

func (xo *Comp) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Comp) Child(name string) Element {
	return nil
}

func (xo *Comp) NewChild(name string) Element {
	return nil
}

func (xo *Comp) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Inv) Name() string {
	return InvTagName
}

func (xo *Inv) NameSpace() string {
	return xo.nameSpace
}

func (xo *Inv) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Inv) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Inv) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Inv) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Inv) RemoveAttribute(name xml.Name) {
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

func (xo *Inv) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Inv) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Inv) HasCharData() bool {
	return false
}

func (xo *Inv) CharData() string {
	return ""
}

func (xo *Inv) SetCharData(charData string) {
}

func (xo *Inv) HasChildren() bool {
	return false
}

func (xo *Inv) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Inv) Child(name string) Element {
	return nil
}

func (xo *Inv) NewChild(name string) Element {
	return nil
}

func (xo *Inv) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Gray) Name() string {
	return GrayTagName
}

func (xo *Gray) NameSpace() string {
	return xo.nameSpace
}

func (xo *Gray) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Gray) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Gray) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Gray) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Gray) RemoveAttribute(name xml.Name) {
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

func (xo *Gray) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Gray) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Gray) HasCharData() bool {
	return false
}

func (xo *Gray) CharData() string {
	return ""
}

func (xo *Gray) SetCharData(charData string) {
}

func (xo *Gray) HasChildren() bool {
	return false
}

func (xo *Gray) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Gray) Child(name string) Element {
	return nil
}

func (xo *Gray) NewChild(name string) Element {
	return nil
}

func (xo *Gray) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Alpha) Name() string {
	return AlphaTagName
}

func (xo *Alpha) NameSpace() string {
	return xo.nameSpace
}

func (xo *Alpha) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Alpha) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Alpha) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Alpha) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Alpha) RemoveAttribute(name xml.Name) {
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

func (xo *Alpha) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Alpha) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Alpha) GetVal() string {
	name := xml.Name{Local: AlphaValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alpha) SetVal(value string) {
	name := xml.Name{Local: AlphaValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alpha) RemoveVal() {
	name := xml.Name{Local: AlphaValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alpha) HasCharData() bool {
	return false
}

func (xo *Alpha) CharData() string {
	return ""
}

func (xo *Alpha) SetCharData(charData string) {
}

func (xo *Alpha) HasChildren() bool {
	return false
}

func (xo *Alpha) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Alpha) Child(name string) Element {
	return nil
}

func (xo *Alpha) NewChild(name string) Element {
	return nil
}

func (xo *Alpha) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *AlphaOff) Name() string {
	return AlphaOffTagName
}

func (xo *AlphaOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *AlphaOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *AlphaOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *AlphaOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *AlphaOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *AlphaOff) RemoveAttribute(name xml.Name) {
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

func (xo *AlphaOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *AlphaOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *AlphaOff) GetVal() string {
	name := xml.Name{Local: AlphaOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *AlphaOff) SetVal(value string) {
	name := xml.Name{Local: AlphaOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *AlphaOff) RemoveVal() {
	name := xml.Name{Local: AlphaOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *AlphaOff) HasCharData() bool {
	return false
}

func (xo *AlphaOff) CharData() string {
	return ""
}

func (xo *AlphaOff) SetCharData(charData string) {
}

func (xo *AlphaOff) HasChildren() bool {
	return false
}

func (xo *AlphaOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *AlphaOff) Child(name string) Element {
	return nil
}

func (xo *AlphaOff) NewChild(name string) Element {
	return nil
}

func (xo *AlphaOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *AlphaMod) Name() string {
	return AlphaModTagName
}

func (xo *AlphaMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *AlphaMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *AlphaMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *AlphaMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *AlphaMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *AlphaMod) RemoveAttribute(name xml.Name) {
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

func (xo *AlphaMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *AlphaMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *AlphaMod) GetVal() string {
	name := xml.Name{Local: AlphaModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *AlphaMod) SetVal(value string) {
	name := xml.Name{Local: AlphaModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *AlphaMod) RemoveVal() {
	name := xml.Name{Local: AlphaModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *AlphaMod) HasCharData() bool {
	return false
}

func (xo *AlphaMod) CharData() string {
	return ""
}

func (xo *AlphaMod) SetCharData(charData string) {
}

func (xo *AlphaMod) HasChildren() bool {
	return false
}

func (xo *AlphaMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *AlphaMod) Child(name string) Element {
	return nil
}

func (xo *AlphaMod) NewChild(name string) Element {
	return nil
}

func (xo *AlphaMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Hue) Name() string {
	return HueTagName
}

func (xo *Hue) NameSpace() string {
	return xo.nameSpace
}

func (xo *Hue) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Hue) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Hue) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Hue) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Hue) RemoveAttribute(name xml.Name) {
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

func (xo *Hue) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Hue) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Hue) GetVal() string {
	name := xml.Name{Local: HueValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Hue) SetVal(value string) {
	name := xml.Name{Local: HueValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Hue) RemoveVal() {
	name := xml.Name{Local: HueValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Hue) HasCharData() bool {
	return false
}

func (xo *Hue) CharData() string {
	return ""
}

func (xo *Hue) SetCharData(charData string) {
}

func (xo *Hue) HasChildren() bool {
	return false
}

func (xo *Hue) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Hue) Child(name string) Element {
	return nil
}

func (xo *Hue) NewChild(name string) Element {
	return nil
}

func (xo *Hue) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *HueOff) Name() string {
	return HueOffTagName
}

func (xo *HueOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *HueOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *HueOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *HueOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *HueOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *HueOff) RemoveAttribute(name xml.Name) {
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

func (xo *HueOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *HueOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *HueOff) GetVal() string {
	name := xml.Name{Local: HueOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *HueOff) SetVal(value string) {
	name := xml.Name{Local: HueOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *HueOff) RemoveVal() {
	name := xml.Name{Local: HueOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *HueOff) HasCharData() bool {
	return false
}

func (xo *HueOff) CharData() string {
	return ""
}

func (xo *HueOff) SetCharData(charData string) {
}

func (xo *HueOff) HasChildren() bool {
	return false
}

func (xo *HueOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *HueOff) Child(name string) Element {
	return nil
}

func (xo *HueOff) NewChild(name string) Element {
	return nil
}

func (xo *HueOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *HueMod) Name() string {
	return HueModTagName
}

func (xo *HueMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *HueMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *HueMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *HueMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *HueMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *HueMod) RemoveAttribute(name xml.Name) {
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

func (xo *HueMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *HueMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *HueMod) GetVal() string {
	name := xml.Name{Local: HueModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *HueMod) SetVal(value string) {
	name := xml.Name{Local: HueModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *HueMod) RemoveVal() {
	name := xml.Name{Local: HueModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *HueMod) HasCharData() bool {
	return false
}

func (xo *HueMod) CharData() string {
	return ""
}

func (xo *HueMod) SetCharData(charData string) {
}

func (xo *HueMod) HasChildren() bool {
	return false
}

func (xo *HueMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *HueMod) Child(name string) Element {
	return nil
}

func (xo *HueMod) NewChild(name string) Element {
	return nil
}

func (xo *HueMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Sat) Name() string {
	return SatTagName
}

func (xo *Sat) NameSpace() string {
	return xo.nameSpace
}

func (xo *Sat) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Sat) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Sat) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Sat) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Sat) RemoveAttribute(name xml.Name) {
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

func (xo *Sat) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Sat) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Sat) GetVal() string {
	name := xml.Name{Local: SatValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Sat) SetVal(value string) {
	name := xml.Name{Local: SatValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Sat) RemoveVal() {
	name := xml.Name{Local: SatValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Sat) HasCharData() bool {
	return false
}

func (xo *Sat) CharData() string {
	return ""
}

func (xo *Sat) SetCharData(charData string) {
}

func (xo *Sat) HasChildren() bool {
	return false
}

func (xo *Sat) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Sat) Child(name string) Element {
	return nil
}

func (xo *Sat) NewChild(name string) Element {
	return nil
}

func (xo *Sat) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SatOff) Name() string {
	return SatOffTagName
}

func (xo *SatOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *SatOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *SatOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SatOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SatOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SatOff) RemoveAttribute(name xml.Name) {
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

func (xo *SatOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SatOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SatOff) GetVal() string {
	name := xml.Name{Local: SatOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *SatOff) SetVal(value string) {
	name := xml.Name{Local: SatOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *SatOff) RemoveVal() {
	name := xml.Name{Local: SatOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *SatOff) HasCharData() bool {
	return false
}

func (xo *SatOff) CharData() string {
	return ""
}

func (xo *SatOff) SetCharData(charData string) {
}

func (xo *SatOff) HasChildren() bool {
	return false
}

func (xo *SatOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *SatOff) Child(name string) Element {
	return nil
}

func (xo *SatOff) NewChild(name string) Element {
	return nil
}

func (xo *SatOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SatMod) Name() string {
	return SatModTagName
}

func (xo *SatMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *SatMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *SatMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SatMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SatMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SatMod) RemoveAttribute(name xml.Name) {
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

func (xo *SatMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SatMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SatMod) GetVal() string {
	name := xml.Name{Local: SatModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *SatMod) SetVal(value string) {
	name := xml.Name{Local: SatModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *SatMod) RemoveVal() {
	name := xml.Name{Local: SatModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *SatMod) HasCharData() bool {
	return false
}

func (xo *SatMod) CharData() string {
	return ""
}

func (xo *SatMod) SetCharData(charData string) {
}

func (xo *SatMod) HasChildren() bool {
	return false
}

func (xo *SatMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *SatMod) Child(name string) Element {
	return nil
}

func (xo *SatMod) NewChild(name string) Element {
	return nil
}

func (xo *SatMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Lum) Name() string {
	return LumTagName
}

func (xo *Lum) NameSpace() string {
	return xo.nameSpace
}

func (xo *Lum) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Lum) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Lum) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Lum) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Lum) RemoveAttribute(name xml.Name) {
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

func (xo *Lum) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Lum) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Lum) GetVal() string {
	name := xml.Name{Local: LumValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Lum) SetVal(value string) {
	name := xml.Name{Local: LumValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Lum) RemoveVal() {
	name := xml.Name{Local: LumValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Lum) HasCharData() bool {
	return false
}

func (xo *Lum) CharData() string {
	return ""
}

func (xo *Lum) SetCharData(charData string) {
}

func (xo *Lum) HasChildren() bool {
	return false
}

func (xo *Lum) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Lum) Child(name string) Element {
	return nil
}

func (xo *Lum) NewChild(name string) Element {
	return nil
}

func (xo *Lum) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *LumOff) Name() string {
	return LumOffTagName
}

func (xo *LumOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *LumOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *LumOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *LumOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *LumOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *LumOff) RemoveAttribute(name xml.Name) {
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

func (xo *LumOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *LumOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *LumOff) GetVal() string {
	name := xml.Name{Local: LumOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *LumOff) SetVal(value string) {
	name := xml.Name{Local: LumOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *LumOff) RemoveVal() {
	name := xml.Name{Local: LumOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *LumOff) HasCharData() bool {
	return false
}

func (xo *LumOff) CharData() string {
	return ""
}

func (xo *LumOff) SetCharData(charData string) {
}

func (xo *LumOff) HasChildren() bool {
	return false
}

func (xo *LumOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *LumOff) Child(name string) Element {
	return nil
}

func (xo *LumOff) NewChild(name string) Element {
	return nil
}

func (xo *LumOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *LumMod) Name() string {
	return LumModTagName
}

func (xo *LumMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *LumMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *LumMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *LumMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *LumMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *LumMod) RemoveAttribute(name xml.Name) {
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

func (xo *LumMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *LumMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *LumMod) GetVal() string {
	name := xml.Name{Local: LumModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *LumMod) SetVal(value string) {
	name := xml.Name{Local: LumModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *LumMod) RemoveVal() {
	name := xml.Name{Local: LumModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *LumMod) HasCharData() bool {
	return false
}

func (xo *LumMod) CharData() string {
	return ""
}

func (xo *LumMod) SetCharData(charData string) {
}

func (xo *LumMod) HasChildren() bool {
	return false
}

func (xo *LumMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *LumMod) Child(name string) Element {
	return nil
}

func (xo *LumMod) NewChild(name string) Element {
	return nil
}

func (xo *LumMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Red) Name() string {
	return RedTagName
}

func (xo *Red) NameSpace() string {
	return xo.nameSpace
}

func (xo *Red) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Red) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Red) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Red) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Red) RemoveAttribute(name xml.Name) {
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

func (xo *Red) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Red) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Red) GetVal() string {
	name := xml.Name{Local: RedValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Red) SetVal(value string) {
	name := xml.Name{Local: RedValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Red) RemoveVal() {
	name := xml.Name{Local: RedValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Red) HasCharData() bool {
	return false
}

func (xo *Red) CharData() string {
	return ""
}

func (xo *Red) SetCharData(charData string) {
}

func (xo *Red) HasChildren() bool {
	return false
}

func (xo *Red) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Red) Child(name string) Element {
	return nil
}

func (xo *Red) NewChild(name string) Element {
	return nil
}

func (xo *Red) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RedOff) Name() string {
	return RedOffTagName
}

func (xo *RedOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *RedOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RedOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RedOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RedOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RedOff) RemoveAttribute(name xml.Name) {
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

func (xo *RedOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RedOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RedOff) GetVal() string {
	name := xml.Name{Local: RedOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RedOff) SetVal(value string) {
	name := xml.Name{Local: RedOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RedOff) RemoveVal() {
	name := xml.Name{Local: RedOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RedOff) HasCharData() bool {
	return false
}

func (xo *RedOff) CharData() string {
	return ""
}

func (xo *RedOff) SetCharData(charData string) {
}

func (xo *RedOff) HasChildren() bool {
	return false
}

func (xo *RedOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RedOff) Child(name string) Element {
	return nil
}

func (xo *RedOff) NewChild(name string) Element {
	return nil
}

func (xo *RedOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *RedMod) Name() string {
	return RedModTagName
}

func (xo *RedMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *RedMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RedMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RedMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RedMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RedMod) RemoveAttribute(name xml.Name) {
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

func (xo *RedMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RedMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RedMod) GetVal() string {
	name := xml.Name{Local: RedModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *RedMod) SetVal(value string) {
	name := xml.Name{Local: RedModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RedMod) RemoveVal() {
	name := xml.Name{Local: RedModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RedMod) HasCharData() bool {
	return false
}

func (xo *RedMod) CharData() string {
	return ""
}

func (xo *RedMod) SetCharData(charData string) {
}

func (xo *RedMod) HasChildren() bool {
	return false
}

func (xo *RedMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RedMod) Child(name string) Element {
	return nil
}

func (xo *RedMod) NewChild(name string) Element {
	return nil
}

func (xo *RedMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Green) Name() string {
	return GreenTagName
}

func (xo *Green) NameSpace() string {
	return xo.nameSpace
}

func (xo *Green) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Green) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Green) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Green) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Green) RemoveAttribute(name xml.Name) {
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

func (xo *Green) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Green) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Green) GetVal() string {
	name := xml.Name{Local: GreenValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Green) SetVal(value string) {
	name := xml.Name{Local: GreenValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Green) RemoveVal() {
	name := xml.Name{Local: GreenValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Green) HasCharData() bool {
	return false
}

func (xo *Green) CharData() string {
	return ""
}

func (xo *Green) SetCharData(charData string) {
}

func (xo *Green) HasChildren() bool {
	return false
}

func (xo *Green) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Green) Child(name string) Element {
	return nil
}

func (xo *Green) NewChild(name string) Element {
	return nil
}

func (xo *Green) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GreenOff) Name() string {
	return GreenOffTagName
}

func (xo *GreenOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *GreenOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *GreenOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GreenOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GreenOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GreenOff) RemoveAttribute(name xml.Name) {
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

func (xo *GreenOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GreenOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GreenOff) GetVal() string {
	name := xml.Name{Local: GreenOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *GreenOff) SetVal(value string) {
	name := xml.Name{Local: GreenOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GreenOff) RemoveVal() {
	name := xml.Name{Local: GreenOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GreenOff) HasCharData() bool {
	return false
}

func (xo *GreenOff) CharData() string {
	return ""
}

func (xo *GreenOff) SetCharData(charData string) {
}

func (xo *GreenOff) HasChildren() bool {
	return false
}

func (xo *GreenOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *GreenOff) Child(name string) Element {
	return nil
}

func (xo *GreenOff) NewChild(name string) Element {
	return nil
}

func (xo *GreenOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *GreenMod) Name() string {
	return GreenModTagName
}

func (xo *GreenMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *GreenMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *GreenMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *GreenMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *GreenMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *GreenMod) RemoveAttribute(name xml.Name) {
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

func (xo *GreenMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *GreenMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *GreenMod) GetVal() string {
	name := xml.Name{Local: GreenModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *GreenMod) SetVal(value string) {
	name := xml.Name{Local: GreenModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *GreenMod) RemoveVal() {
	name := xml.Name{Local: GreenModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *GreenMod) HasCharData() bool {
	return false
}

func (xo *GreenMod) CharData() string {
	return ""
}

func (xo *GreenMod) SetCharData(charData string) {
}

func (xo *GreenMod) HasChildren() bool {
	return false
}

func (xo *GreenMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *GreenMod) Child(name string) Element {
	return nil
}

func (xo *GreenMod) NewChild(name string) Element {
	return nil
}

func (xo *GreenMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Blue) Name() string {
	return BlueTagName
}

func (xo *Blue) NameSpace() string {
	return xo.nameSpace
}

func (xo *Blue) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Blue) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Blue) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Blue) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Blue) RemoveAttribute(name xml.Name) {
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

func (xo *Blue) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Blue) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Blue) GetVal() string {
	name := xml.Name{Local: BlueValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Blue) SetVal(value string) {
	name := xml.Name{Local: BlueValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Blue) RemoveVal() {
	name := xml.Name{Local: BlueValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Blue) HasCharData() bool {
	return false
}

func (xo *Blue) CharData() string {
	return ""
}

func (xo *Blue) SetCharData(charData string) {
}

func (xo *Blue) HasChildren() bool {
	return false
}

func (xo *Blue) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Blue) Child(name string) Element {
	return nil
}

func (xo *Blue) NewChild(name string) Element {
	return nil
}

func (xo *Blue) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BlueOff) Name() string {
	return BlueOffTagName
}

func (xo *BlueOff) NameSpace() string {
	return xo.nameSpace
}

func (xo *BlueOff) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *BlueOff) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BlueOff) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BlueOff) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BlueOff) RemoveAttribute(name xml.Name) {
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

func (xo *BlueOff) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BlueOff) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BlueOff) GetVal() string {
	name := xml.Name{Local: BlueOffValAttrName}
	return xo.GetAttribute(name)
}

func (xo *BlueOff) SetVal(value string) {
	name := xml.Name{Local: BlueOffValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BlueOff) RemoveVal() {
	name := xml.Name{Local: BlueOffValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BlueOff) HasCharData() bool {
	return false
}

func (xo *BlueOff) CharData() string {
	return ""
}

func (xo *BlueOff) SetCharData(charData string) {
}

func (xo *BlueOff) HasChildren() bool {
	return false
}

func (xo *BlueOff) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *BlueOff) Child(name string) Element {
	return nil
}

func (xo *BlueOff) NewChild(name string) Element {
	return nil
}

func (xo *BlueOff) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BlueMod) Name() string {
	return BlueModTagName
}

func (xo *BlueMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *BlueMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *BlueMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BlueMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BlueMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BlueMod) RemoveAttribute(name xml.Name) {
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

func (xo *BlueMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BlueMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BlueMod) GetVal() string {
	name := xml.Name{Local: BlueModValAttrName}
	return xo.GetAttribute(name)
}

func (xo *BlueMod) SetVal(value string) {
	name := xml.Name{Local: BlueModValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BlueMod) RemoveVal() {
	name := xml.Name{Local: BlueModValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BlueMod) HasCharData() bool {
	return false
}

func (xo *BlueMod) CharData() string {
	return ""
}

func (xo *BlueMod) SetCharData(charData string) {
}

func (xo *BlueMod) HasChildren() bool {
	return false
}

func (xo *BlueMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *BlueMod) Child(name string) Element {
	return nil
}

func (xo *BlueMod) NewChild(name string) Element {
	return nil
}

func (xo *BlueMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Gamma) Name() string {
	return GammaTagName
}

func (xo *Gamma) NameSpace() string {
	return xo.nameSpace
}

func (xo *Gamma) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Gamma) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Gamma) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Gamma) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Gamma) RemoveAttribute(name xml.Name) {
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

func (xo *Gamma) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Gamma) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Gamma) HasCharData() bool {
	return false
}

func (xo *Gamma) CharData() string {
	return ""
}

func (xo *Gamma) SetCharData(charData string) {
}

func (xo *Gamma) HasChildren() bool {
	return false
}

func (xo *Gamma) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Gamma) Child(name string) Element {
	return nil
}

func (xo *Gamma) NewChild(name string) Element {
	return nil
}

func (xo *Gamma) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *InvGamma) Name() string {
	return InvGammaTagName
}

func (xo *InvGamma) NameSpace() string {
	return xo.nameSpace
}

func (xo *InvGamma) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *InvGamma) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *InvGamma) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *InvGamma) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *InvGamma) RemoveAttribute(name xml.Name) {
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

func (xo *InvGamma) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *InvGamma) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *InvGamma) HasCharData() bool {
	return false
}

func (xo *InvGamma) CharData() string {
	return ""
}

func (xo *InvGamma) SetCharData(charData string) {
}

func (xo *InvGamma) HasChildren() bool {
	return false
}

func (xo *InvGamma) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *InvGamma) Child(name string) Element {
	return nil
}

func (xo *InvGamma) NewChild(name string) Element {
	return nil
}

func (xo *InvGamma) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Latin) Name() string {
	return LatinTagName
}

func (xo *Latin) NameSpace() string {
	return xo.nameSpace
}

func (xo *Latin) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Latin) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Latin) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Latin) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Latin) RemoveAttribute(name xml.Name) {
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

func (xo *Latin) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Latin) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Latin) GetTypeface() string {
	name := xml.Name{Local: LatinTypefaceAttrName}
	return xo.GetAttribute(name)
}

func (xo *Latin) SetTypeface(value string) {
	name := xml.Name{Local: LatinTypefaceAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Latin) RemoveTypeface() {
	name := xml.Name{Local: LatinTypefaceAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Latin) GetPanose() string {
	name := xml.Name{Local: LatinPanoseAttrName}
	return xo.GetAttribute(name)
}

func (xo *Latin) SetPanose(value string) {
	name := xml.Name{Local: LatinPanoseAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Latin) RemovePanose() {
	name := xml.Name{Local: LatinPanoseAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Latin) GetPitchFamily() string {
	name := xml.Name{Local: LatinPitchFamilyAttrName}
	return xo.GetAttribute(name)
}

func (xo *Latin) SetPitchFamily(value string) {
	name := xml.Name{Local: LatinPitchFamilyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Latin) RemovePitchFamily() {
	name := xml.Name{Local: LatinPitchFamilyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Latin) GetCharset() string {
	name := xml.Name{Local: LatinCharsetAttrName}
	return xo.GetAttribute(name)
}

func (xo *Latin) SetCharset(value string) {
	name := xml.Name{Local: LatinCharsetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Latin) RemoveCharset() {
	name := xml.Name{Local: LatinCharsetAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Latin) HasCharData() bool {
	return false
}

func (xo *Latin) CharData() string {
	return ""
}

func (xo *Latin) SetCharData(charData string) {
}

func (xo *Latin) HasChildren() bool {
	return false
}

func (xo *Latin) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Latin) Child(name string) Element {
	return nil
}

func (xo *Latin) NewChild(name string) Element {
	return nil
}

func (xo *Latin) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Ea) Name() string {
	return EaTagName
}

func (xo *Ea) NameSpace() string {
	return xo.nameSpace
}

func (xo *Ea) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Ea) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Ea) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Ea) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Ea) RemoveAttribute(name xml.Name) {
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

func (xo *Ea) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Ea) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Ea) GetTypeface() string {
	name := xml.Name{Local: EaTypefaceAttrName}
	return xo.GetAttribute(name)
}

func (xo *Ea) SetTypeface(value string) {
	name := xml.Name{Local: EaTypefaceAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Ea) RemoveTypeface() {
	name := xml.Name{Local: EaTypefaceAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Ea) GetPanose() string {
	name := xml.Name{Local: EaPanoseAttrName}
	return xo.GetAttribute(name)
}

func (xo *Ea) SetPanose(value string) {
	name := xml.Name{Local: EaPanoseAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Ea) RemovePanose() {
	name := xml.Name{Local: EaPanoseAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Ea) GetPitchFamily() string {
	name := xml.Name{Local: EaPitchFamilyAttrName}
	return xo.GetAttribute(name)
}

func (xo *Ea) SetPitchFamily(value string) {
	name := xml.Name{Local: EaPitchFamilyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Ea) RemovePitchFamily() {
	name := xml.Name{Local: EaPitchFamilyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Ea) GetCharset() string {
	name := xml.Name{Local: EaCharsetAttrName}
	return xo.GetAttribute(name)
}

func (xo *Ea) SetCharset(value string) {
	name := xml.Name{Local: EaCharsetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Ea) RemoveCharset() {
	name := xml.Name{Local: EaCharsetAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Ea) HasCharData() bool {
	return false
}

func (xo *Ea) CharData() string {
	return ""
}

func (xo *Ea) SetCharData(charData string) {
}

func (xo *Ea) HasChildren() bool {
	return false
}

func (xo *Ea) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Ea) Child(name string) Element {
	return nil
}

func (xo *Ea) NewChild(name string) Element {
	return nil
}

func (xo *Ea) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Cs) Name() string {
	return CsTagName
}

func (xo *Cs) NameSpace() string {
	return xo.nameSpace
}

func (xo *Cs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Cs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Cs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Cs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Cs) RemoveAttribute(name xml.Name) {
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

func (xo *Cs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Cs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Cs) GetTypeface() string {
	name := xml.Name{Local: CsTypefaceAttrName}
	return xo.GetAttribute(name)
}

func (xo *Cs) SetTypeface(value string) {
	name := xml.Name{Local: CsTypefaceAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Cs) RemoveTypeface() {
	name := xml.Name{Local: CsTypefaceAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Cs) GetPanose() string {
	name := xml.Name{Local: CsPanoseAttrName}
	return xo.GetAttribute(name)
}

func (xo *Cs) SetPanose(value string) {
	name := xml.Name{Local: CsPanoseAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Cs) RemovePanose() {
	name := xml.Name{Local: CsPanoseAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Cs) GetPitchFamily() string {
	name := xml.Name{Local: CsPitchFamilyAttrName}
	return xo.GetAttribute(name)
}

func (xo *Cs) SetPitchFamily(value string) {
	name := xml.Name{Local: CsPitchFamilyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Cs) RemovePitchFamily() {
	name := xml.Name{Local: CsPitchFamilyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Cs) GetCharset() string {
	name := xml.Name{Local: CsCharsetAttrName}
	return xo.GetAttribute(name)
}

func (xo *Cs) SetCharset(value string) {
	name := xml.Name{Local: CsCharsetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Cs) RemoveCharset() {
	name := xml.Name{Local: CsCharsetAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Cs) HasCharData() bool {
	return false
}

func (xo *Cs) CharData() string {
	return ""
}

func (xo *Cs) SetCharData(charData string) {
}

func (xo *Cs) HasChildren() bool {
	return false
}

func (xo *Cs) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Cs) Child(name string) Element {
	return nil
}

func (xo *Cs) NewChild(name string) Element {
	return nil
}

func (xo *Cs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Font) Name() string {
	return FontTagName
}

func (xo *Font) NameSpace() string {
	return xo.nameSpace
}

func (xo *Font) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Font) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Font) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Font) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Font) RemoveAttribute(name xml.Name) {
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

func (xo *Font) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Font) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Font) GetScript() string {
	name := xml.Name{Local: FontScriptAttrName}
	return xo.GetAttribute(name)
}

func (xo *Font) SetScript(value string) {
	name := xml.Name{Local: FontScriptAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Font) RemoveScript() {
	name := xml.Name{Local: FontScriptAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Font) GetTypeface() string {
	name := xml.Name{Local: FontTypefaceAttrName}
	return xo.GetAttribute(name)
}

func (xo *Font) SetTypeface(value string) {
	name := xml.Name{Local: FontTypefaceAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Font) RemoveTypeface() {
	name := xml.Name{Local: FontTypefaceAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Font) HasCharData() bool {
	return false
}

func (xo *Font) CharData() string {
	return ""
}

func (xo *Font) SetCharData(charData string) {
}

func (xo *Font) HasChildren() bool {
	return false
}

func (xo *Font) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Font) Child(name string) Element {
	return nil
}

func (xo *Font) NewChild(name string) Element {
	return nil
}

func (xo *Font) NewAsyncChild(name string) (Element, func()) {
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
