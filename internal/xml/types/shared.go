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
	charset   *Charset
	family    *Family
	b         *B
	i         *I
	strike    *Strike
	outline   *Outline
	shadow    *Shadow
	condense  *Condense
	extend    *Extend
	color     *Color
	sz        *Sz
	u         *U
	vertAlign *VertAlign
	scheme    *Scheme
}

type RichTextRunRPrRFont struct {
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

type NumFmt struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Font struct {
	nameSpace string
	attrs     []*xml.Attr
	fontName  *FontFontName
	charset   *Charset
	family    *Family
	b         *B
	i         *I
	strike    *Strike
	outline   *Outline
	shadow    *Shadow
	condense  *Condense
	extend    *Extend
	color     *Color
	sz        *Sz
	u         *U
	vertAlign *VertAlign
	scheme    *Scheme
}

type FontFontName struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Charset struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Family struct {
	nameSpace string
	attrs     []*xml.Attr
}

type B struct {
	nameSpace string
	attrs     []*xml.Attr
}

type I struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Strike struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Outline struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Shadow struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Condense struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Extend struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Color struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Sz struct {
	nameSpace string
	attrs     []*xml.Attr
}

type U struct {
	nameSpace string
	attrs     []*xml.Attr
}

type VertAlign struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Scheme struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Xf struct {
	nameSpace  string
	attrs      []*xml.Attr
	alignment  *Alignment
	protection *Protection
	extLst     *ExtLst
}

type Alignment struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Protection struct {
	nameSpace string
	attrs     []*xml.Attr
}

type Fill struct {
	nameSpace    string
	attrs        []*xml.Attr
	patternFill  *FillPatternFill
	gradientFill *FillGradientFill
}

type FillPatternFill struct {
	nameSpace string
	attrs     []*xml.Attr
	fgColor   *FillPatternFillFgColor
	bgColor   *FillPatternFillBgColor
}

type FillPatternFillFgColor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type FillPatternFillBgColor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type FillGradientFill struct {
	nameSpace string
	attrs     []*xml.Attr
	stops     []*FillGradientFillStop
}

type FillGradientFillStop struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type Border struct {
	nameSpace  string
	attrs      []*xml.Attr
	left       *BorderLeft
	right      *BorderRight
	top        *BorderTop
	bottom     *BorderBottom
	diagonal   *BorderDiagonal
	vertical   *BorderVertical
	horizontal *BorderHorizontal
}

type BorderLeft struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type BorderRight struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type BorderTop struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type BorderBottom struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type BorderDiagonal struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type BorderVertical struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
}

type BorderHorizontal struct {
	nameSpace string
	attrs     []*xml.Attr
	color     *Color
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

type ThemeFont struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ExtLst struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	PlainTextTagName                      = "t"
	RichTextRunTagName                    = "r"
	RichTextRunRPrTagName                 = "rPr"
	RichTextRunRPrRFontTagName            = "rFont"
	RichTextRunRPrRFontValAttrName        = "val"
	RPhTagName                            = "rPh"
	RPhSbAttrName                         = "sb"
	RPhEbAttrName                         = "eb"
	PhoneticPrTagName                     = "phoneticPr"
	PhoneticPrFontIdAttrName              = "fontId"
	PhoneticPrTypeAttrName                = "type"
	PhoneticPrAlignmentAttrName           = "alignment"
	NumFmtTagName                         = "numFmt"
	NumFmtNumFmtIdAttrName                = "numFmtId"
	NumFmtFormatCodeAttrName              = "formatCode"
	FontTagName                           = "font"
	FontFontNameTagName                   = "name"
	FontFontNameValAttrName               = "val"
	CharsetTagName                        = "charset"
	CharsetValAttrName                    = "val"
	FamilyTagName                         = "family"
	FamilyValAttrName                     = "val"
	BTagName                              = "b"
	BValAttrName                          = "val"
	ITagName                              = "i"
	IValAttrName                          = "val"
	StrikeTagName                         = "strike"
	StrikeValAttrName                     = "val"
	OutlineTagName                        = "outline"
	OutlineValAttrName                    = "val"
	ShadowTagName                         = "shadow"
	ShadowValAttrName                     = "val"
	CondenseTagName                       = "condense"
	CondenseValAttrName                   = "val"
	ExtendTagName                         = "extend"
	ExtendValAttrName                     = "val"
	ColorTagName                          = "color"
	ColorAutoAttrName                     = "auto"
	ColorIndexedAttrName                  = "indexed"
	ColorRgbAttrName                      = "rgb"
	ColorThemeAttrName                    = "theme"
	ColorTintAttrName                     = "tint"
	SzTagName                             = "sz"
	SzValAttrName                         = "val"
	UTagName                              = "u"
	UValAttrName                          = "val"
	VertAlignTagName                      = "vertAlign"
	VertAlignValAttrName                  = "val"
	SchemeTagName                         = "scheme"
	SchemeValAttrName                     = "val"
	XfTagName                             = "xf"
	XfNumFmtIdAttrName                    = "numFmtId"
	XfFontIdAttrName                      = "fontId"
	XfFillIdAttrName                      = "fillId"
	XfBorderIdAttrName                    = "borderId"
	XfXfIdAttrName                        = "xfId"
	XfQuotePrefixAttrName                 = "quotePrefix"
	XfPivotButtonAttrName                 = "pivotButton"
	XfApplyNumberFormatAttrName           = "applyNumberFormat"
	XfApplyFontAttrName                   = "applyFont"
	XfApplyFillAttrName                   = "applyFill"
	XfApplyBorderAttrName                 = "applyBorder"
	XfApplyAlignmentAttrName              = "applyAlignment"
	XfApplyProtectionAttrName             = "applyProtection"
	AlignmentTagName                      = "alignment"
	AlignmentHorizontalAttrName           = "horizontal"
	AlignmentVerticalAttrName             = "vertical"
	AlignmentTextRotationAttrName         = "textRotation"
	AlignmentWrapTextAttrName             = "wrapText"
	AlignmentIndentAttrName               = "indent"
	AlignmentRelativeIndentAttrName       = "relativeIndent"
	AlignmentJustifyLastLineAttrName      = "justifyLastLine"
	AlignmentShrinkToFitAttrName          = "shrinkToFit"
	AlignmentReadingOrderAttrName         = "readingOrder"
	ProtectionTagName                     = "protection"
	ProtectionLockedAttrName              = "locked"
	ProtectionHiddenAttrName              = "hidden"
	FillTagName                           = "fill"
	FillPatternFillTagName                = "patternFill"
	FillPatternFillPatternTypeAttrName    = "patternType"
	FillPatternFillFgColorTagName         = "fgColor"
	FillPatternFillFgColorAutoAttrName    = "auto"
	FillPatternFillFgColorIndexedAttrName = "indexed"
	FillPatternFillFgColorRgbAttrName     = "rgb"
	FillPatternFillFgColorThemeAttrName   = "theme"
	FillPatternFillFgColorTintAttrName    = "tint"
	FillPatternFillBgColorTagName         = "bgColor"
	FillPatternFillBgColorAutoAttrName    = "auto"
	FillPatternFillBgColorIndexedAttrName = "indexed"
	FillPatternFillBgColorRgbAttrName     = "rgb"
	FillPatternFillBgColorThemeAttrName   = "theme"
	FillPatternFillBgColorTintAttrName    = "tint"
	FillGradientFillTagName               = "gradientFill"
	FillGradientFillTypeAttrName          = "type"
	FillGradientFillDegreeAttrName        = "degree"
	FillGradientFillLeftAttrName          = "left"
	FillGradientFillRightAttrName         = "right"
	FillGradientFillTopAttrName           = "top"
	FillGradientFillBottomAttrName        = "bottom"
	FillGradientFillStopTagName           = "stop"
	FillGradientFillStopPositionAttrName  = "position"
	BorderTagName                         = "border"
	BorderDiagonalUpAttrName              = "diagonalUp"
	BorderDiagonalDownAttrName            = "diagonalDown"
	BorderOutlineAttrName                 = "outline"
	BorderLeftTagName                     = "left"
	BorderLeftStyleAttrName               = "style"
	BorderRightTagName                    = "right"
	BorderRightStyleAttrName              = "style"
	BorderTopTagName                      = "top"
	BorderTopStyleAttrName                = "style"
	BorderBottomTagName                   = "bottom"
	BorderBottomStyleAttrName             = "style"
	BorderDiagonalTagName                 = "diagonal"
	BorderDiagonalStyleAttrName           = "style"
	BorderVerticalTagName                 = "vertical"
	BorderVerticalStyleAttrName           = "style"
	BorderHorizontalTagName               = "horizontal"
	BorderHorizontalStyleAttrName         = "style"
	SolidFillTagName                      = "solidFill"
	GradFillTagName                       = "gradFill"
	GradFillFlipAttrName                  = "flip"
	GradFillRotWithShapeAttrName          = "rotWithShape"
	GradFillGsLstTagName                  = "gsLst"
	GradFillGsLstGsTagName                = "gs"
	GradFillGsLstGsPosAttrName            = "pos"
	GradFillLinTagName                    = "lin"
	GradFillLinAngAttrName                = "ang"
	GradFillLinScaledAttrName             = "scaled"
	GradFillPathTagName                   = "path"
	GradFillPathPathAttrName              = "path"
	GradFillPathFillToRectTagName         = "fillToRect"
	GradFillPathFillToRectLAttrName       = "l"
	GradFillPathFillToRectTAttrName       = "t"
	GradFillPathFillToRectRAttrName       = "r"
	GradFillPathFillToRectBAttrName       = "b"
	GradFillTileRectTagName               = "tileRect"
	GradFillTileRectLAttrName             = "l"
	GradFillTileRectTAttrName             = "t"
	GradFillTileRectRAttrName             = "r"
	GradFillTileRectBAttrName             = "b"
	PattFillTagName                       = "pattFill"
	PattFillPrstAttrName                  = "prst"
	PattFillFgClrTagName                  = "fgClr"
	PattFillBgClrTagName                  = "bgClr"
	ScrgbClrTagName                       = "scrgbClr"
	ScrgbClrRAttrName                     = "r"
	ScrgbClrGAttrName                     = "g"
	ScrgbClrBAttrName                     = "b"
	SrgbClrTagName                        = "srgbClr"
	SrgbClrValAttrName                    = "val"
	HslClrTagName                         = "hslClr"
	HslClrHueAttrName                     = "hue"
	HslClrSatAttrName                     = "sat"
	HslClrLumAttrName                     = "lum"
	SysClrTagName                         = "sysClr"
	SysClrValAttrName                     = "val"
	SysClrLastClrAttrName                 = "lastClr"
	SchemeClrTagName                      = "schemeClr"
	SchemeClrValAttrName                  = "val"
	PrstClrTagName                        = "prstClr"
	PrstClrValAttrName                    = "val"
	TintTagName                           = "tint"
	TintValAttrName                       = "val"
	ShadeTagName                          = "shade"
	ShadeValAttrName                      = "val"
	CompTagName                           = "comp"
	InvTagName                            = "inv"
	GrayTagName                           = "gray"
	AlphaTagName                          = "alpha"
	AlphaValAttrName                      = "val"
	AlphaOffTagName                       = "alphaOff"
	AlphaOffValAttrName                   = "val"
	AlphaModTagName                       = "alphaMod"
	AlphaModValAttrName                   = "val"
	HueTagName                            = "hue"
	HueValAttrName                        = "val"
	HueOffTagName                         = "hueOff"
	HueOffValAttrName                     = "val"
	HueModTagName                         = "hueMod"
	HueModValAttrName                     = "val"
	SatTagName                            = "sat"
	SatValAttrName                        = "val"
	SatOffTagName                         = "satOff"
	SatOffValAttrName                     = "val"
	SatModTagName                         = "satMod"
	SatModValAttrName                     = "val"
	LumTagName                            = "lum"
	LumValAttrName                        = "val"
	LumOffTagName                         = "lumOff"
	LumOffValAttrName                     = "val"
	LumModTagName                         = "lumMod"
	LumModValAttrName                     = "val"
	RedTagName                            = "red"
	RedValAttrName                        = "val"
	RedOffTagName                         = "redOff"
	RedOffValAttrName                     = "val"
	RedModTagName                         = "redMod"
	RedModValAttrName                     = "val"
	GreenTagName                          = "green"
	GreenValAttrName                      = "val"
	GreenOffTagName                       = "greenOff"
	GreenOffValAttrName                   = "val"
	GreenModTagName                       = "greenMod"
	GreenModValAttrName                   = "val"
	BlueTagName                           = "blue"
	BlueValAttrName                       = "val"
	BlueOffTagName                        = "blueOff"
	BlueOffValAttrName                    = "val"
	BlueModTagName                        = "blueMod"
	BlueModValAttrName                    = "val"
	GammaTagName                          = "gamma"
	InvGammaTagName                       = "invGamma"
	LatinTagName                          = "latin"
	LatinTypefaceAttrName                 = "typeface"
	LatinPanoseAttrName                   = "panose"
	LatinPitchFamilyAttrName              = "pitchFamily"
	LatinCharsetAttrName                  = "charset"
	EaTagName                             = "ea"
	EaTypefaceAttrName                    = "typeface"
	EaPanoseAttrName                      = "panose"
	EaPitchFamilyAttrName                 = "pitchFamily"
	EaCharsetAttrName                     = "charset"
	CsTagName                             = "cs"
	CsTypefaceAttrName                    = "typeface"
	CsPanoseAttrName                      = "panose"
	CsPitchFamilyAttrName                 = "pitchFamily"
	CsCharsetAttrName                     = "charset"
	ThemeFontTagName                      = "font"
	ThemeFontScriptAttrName               = "script"
	ThemeFontTypefaceAttrName             = "typeface"
	ExtLstTagName                         = "extLst"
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

	name1 := CharsetTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.charset != nil {
			ch1 <- xo.charset
		}
	}()

	name2 := FamilyTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.family != nil {
			ch2 <- xo.family
		}
	}()

	name3 := BTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.b != nil {
			ch3 <- xo.b
		}
	}()

	name4 := ITagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.i != nil {
			ch4 <- xo.i
		}
	}()

	name5 := StrikeTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.strike != nil {
			ch5 <- xo.strike
		}
	}()

	name6 := OutlineTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.outline != nil {
			ch6 <- xo.outline
		}
	}()

	name7 := ShadowTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.shadow != nil {
			ch7 <- xo.shadow
		}
	}()

	name8 := CondenseTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.condense != nil {
			ch8 <- xo.condense
		}
	}()

	name9 := ExtendTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.extend != nil {
			ch9 <- xo.extend
		}
	}()

	name10 := ColorTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.color != nil {
			ch10 <- xo.color
		}
	}()

	name11 := SzTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sz != nil {
			ch11 <- xo.sz
		}
	}()

	name12 := UTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.u != nil {
			ch12 <- xo.u
		}
	}()

	name13 := VertAlignTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.vertAlign != nil {
			ch13 <- xo.vertAlign
		}
	}()

	name14 := SchemeTagName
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
	case CharsetTagName:
		return xo.charset
	case FamilyTagName:
		return xo.family
	case BTagName:
		return xo.b
	case ITagName:
		return xo.i
	case StrikeTagName:
		return xo.strike
	case OutlineTagName:
		return xo.outline
	case ShadowTagName:
		return xo.shadow
	case CondenseTagName:
		return xo.condense
	case ExtendTagName:
		return xo.extend
	case ColorTagName:
		return xo.color
	case SzTagName:
		return xo.sz
	case UTagName:
		return xo.u
	case VertAlignTagName:
		return xo.vertAlign
	case SchemeTagName:
		return xo.scheme
	}

	return nil
}

func (xo *RichTextRunRPr) NewChild(name string) Element {
	switch name {
	case RichTextRunRPrRFontTagName:
		xo.rFont = &RichTextRunRPrRFont{}
		return xo.rFont
	case CharsetTagName:
		xo.charset = &Charset{}
		return xo.charset
	case FamilyTagName:
		xo.family = &Family{}
		return xo.family
	case BTagName:
		xo.b = &B{}
		return xo.b
	case ITagName:
		xo.i = &I{}
		return xo.i
	case StrikeTagName:
		xo.strike = &Strike{}
		return xo.strike
	case OutlineTagName:
		xo.outline = &Outline{}
		return xo.outline
	case ShadowTagName:
		xo.shadow = &Shadow{}
		return xo.shadow
	case CondenseTagName:
		xo.condense = &Condense{}
		return xo.condense
	case ExtendTagName:
		xo.extend = &Extend{}
		return xo.extend
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	case SzTagName:
		xo.sz = &Sz{}
		return xo.sz
	case UTagName:
		xo.u = &U{}
		return xo.u
	case VertAlignTagName:
		xo.vertAlign = &VertAlign{}
		return xo.vertAlign
	case SchemeTagName:
		xo.scheme = &Scheme{}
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

func (xo *RichTextRunRPr) Charset() *Charset {
	return xo.charset
}

func (xo *RichTextRunRPr) NewCharset() *Charset {
	cxo := &Charset{nameSpace: xo.nameSpace}
	xo.charset = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteCharset() {
	xo.charset = nil
}

func (xo *RichTextRunRPr) Family() *Family {
	return xo.family
}

func (xo *RichTextRunRPr) NewFamily() *Family {
	cxo := &Family{nameSpace: xo.nameSpace}
	xo.family = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteFamily() {
	xo.family = nil
}

func (xo *RichTextRunRPr) B() *B {
	return xo.b
}

func (xo *RichTextRunRPr) NewB() *B {
	cxo := &B{nameSpace: xo.nameSpace}
	xo.b = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteB() {
	xo.b = nil
}

func (xo *RichTextRunRPr) I() *I {
	return xo.i
}

func (xo *RichTextRunRPr) NewI() *I {
	cxo := &I{nameSpace: xo.nameSpace}
	xo.i = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteI() {
	xo.i = nil
}

func (xo *RichTextRunRPr) Strike() *Strike {
	return xo.strike
}

func (xo *RichTextRunRPr) NewStrike() *Strike {
	cxo := &Strike{nameSpace: xo.nameSpace}
	xo.strike = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteStrike() {
	xo.strike = nil
}

func (xo *RichTextRunRPr) Outline() *Outline {
	return xo.outline
}

func (xo *RichTextRunRPr) NewOutline() *Outline {
	cxo := &Outline{nameSpace: xo.nameSpace}
	xo.outline = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteOutline() {
	xo.outline = nil
}

func (xo *RichTextRunRPr) Shadow() *Shadow {
	return xo.shadow
}

func (xo *RichTextRunRPr) NewShadow() *Shadow {
	cxo := &Shadow{nameSpace: xo.nameSpace}
	xo.shadow = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteShadow() {
	xo.shadow = nil
}

func (xo *RichTextRunRPr) Condense() *Condense {
	return xo.condense
}

func (xo *RichTextRunRPr) NewCondense() *Condense {
	cxo := &Condense{nameSpace: xo.nameSpace}
	xo.condense = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteCondense() {
	xo.condense = nil
}

func (xo *RichTextRunRPr) Extend() *Extend {
	return xo.extend
}

func (xo *RichTextRunRPr) NewExtend() *Extend {
	cxo := &Extend{nameSpace: xo.nameSpace}
	xo.extend = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteExtend() {
	xo.extend = nil
}

func (xo *RichTextRunRPr) Color() *Color {
	return xo.color
}

func (xo *RichTextRunRPr) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteColor() {
	xo.color = nil
}

func (xo *RichTextRunRPr) Sz() *Sz {
	return xo.sz
}

func (xo *RichTextRunRPr) NewSz() *Sz {
	cxo := &Sz{nameSpace: xo.nameSpace}
	xo.sz = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteSz() {
	xo.sz = nil
}

func (xo *RichTextRunRPr) U() *U {
	return xo.u
}

func (xo *RichTextRunRPr) NewU() *U {
	cxo := &U{nameSpace: xo.nameSpace}
	xo.u = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteU() {
	xo.u = nil
}

func (xo *RichTextRunRPr) VertAlign() *VertAlign {
	return xo.vertAlign
}

func (xo *RichTextRunRPr) NewVertAlign() *VertAlign {
	cxo := &VertAlign{nameSpace: xo.nameSpace}
	xo.vertAlign = cxo
	return cxo
}

func (xo *RichTextRunRPr) DeleteVertAlign() {
	xo.vertAlign = nil
}

func (xo *RichTextRunRPr) Scheme() *Scheme {
	return xo.scheme
}

func (xo *RichTextRunRPr) NewScheme() *Scheme {
	cxo := &Scheme{nameSpace: xo.nameSpace}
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

func (xo *NumFmt) Name() string {
	return NumFmtTagName
}

func (xo *NumFmt) NameSpace() string {
	return xo.nameSpace
}

func (xo *NumFmt) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *NumFmt) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *NumFmt) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *NumFmt) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *NumFmt) RemoveAttribute(name xml.Name) {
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

func (xo *NumFmt) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *NumFmt) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *NumFmt) GetNumFmtId() string {
	name := xml.Name{Local: NumFmtNumFmtIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *NumFmt) SetNumFmtId(value string) {
	name := xml.Name{Local: NumFmtNumFmtIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *NumFmt) RemoveNumFmtId() {
	name := xml.Name{Local: NumFmtNumFmtIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *NumFmt) GetFormatCode() string {
	name := xml.Name{Local: NumFmtFormatCodeAttrName}
	return xo.GetAttribute(name)
}

func (xo *NumFmt) SetFormatCode(value string) {
	name := xml.Name{Local: NumFmtFormatCodeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *NumFmt) RemoveFormatCode() {
	name := xml.Name{Local: NumFmtFormatCodeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *NumFmt) HasCharData() bool {
	return false
}

func (xo *NumFmt) CharData() string {
	return ""
}

func (xo *NumFmt) SetCharData(charData string) {
}

func (xo *NumFmt) HasChildren() bool {
	return false
}

func (xo *NumFmt) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *NumFmt) Child(name string) Element {
	return nil
}

func (xo *NumFmt) NewChild(name string) Element {
	return nil
}

func (xo *NumFmt) NewAsyncChild(name string) (Element, func()) {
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
	if !recursive {
		return
	}

	if cxo := xo.fontName; cxo != nil {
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

func (xo *Font) HasCharData() bool {
	return false
}

func (xo *Font) CharData() string {
	return ""
}

func (xo *Font) SetCharData(charData string) {
}

func (xo *Font) HasChildren() bool {
	return true
}

func (xo *Font) ReadNamedChildren() []*NamedChannel {
	name0 := FontFontNameTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fontName != nil {
			ch0 <- xo.fontName
		}
	}()

	name1 := CharsetTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.charset != nil {
			ch1 <- xo.charset
		}
	}()

	name2 := FamilyTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.family != nil {
			ch2 <- xo.family
		}
	}()

	name3 := BTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.b != nil {
			ch3 <- xo.b
		}
	}()

	name4 := ITagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.i != nil {
			ch4 <- xo.i
		}
	}()

	name5 := StrikeTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.strike != nil {
			ch5 <- xo.strike
		}
	}()

	name6 := OutlineTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.outline != nil {
			ch6 <- xo.outline
		}
	}()

	name7 := ShadowTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.shadow != nil {
			ch7 <- xo.shadow
		}
	}()

	name8 := CondenseTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.condense != nil {
			ch8 <- xo.condense
		}
	}()

	name9 := ExtendTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.extend != nil {
			ch9 <- xo.extend
		}
	}()

	name10 := ColorTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.color != nil {
			ch10 <- xo.color
		}
	}()

	name11 := SzTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.sz != nil {
			ch11 <- xo.sz
		}
	}()

	name12 := UTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.u != nil {
			ch12 <- xo.u
		}
	}()

	name13 := VertAlignTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.vertAlign != nil {
			ch13 <- xo.vertAlign
		}
	}()

	name14 := SchemeTagName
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

func (xo *Font) Child(name string) Element {
	switch name {
	case FontFontNameTagName:
		return xo.fontName
	case CharsetTagName:
		return xo.charset
	case FamilyTagName:
		return xo.family
	case BTagName:
		return xo.b
	case ITagName:
		return xo.i
	case StrikeTagName:
		return xo.strike
	case OutlineTagName:
		return xo.outline
	case ShadowTagName:
		return xo.shadow
	case CondenseTagName:
		return xo.condense
	case ExtendTagName:
		return xo.extend
	case ColorTagName:
		return xo.color
	case SzTagName:
		return xo.sz
	case UTagName:
		return xo.u
	case VertAlignTagName:
		return xo.vertAlign
	case SchemeTagName:
		return xo.scheme
	}

	return nil
}

func (xo *Font) NewChild(name string) Element {
	switch name {
	case FontFontNameTagName:
		xo.fontName = &FontFontName{}
		return xo.fontName
	case CharsetTagName:
		xo.charset = &Charset{}
		return xo.charset
	case FamilyTagName:
		xo.family = &Family{}
		return xo.family
	case BTagName:
		xo.b = &B{}
		return xo.b
	case ITagName:
		xo.i = &I{}
		return xo.i
	case StrikeTagName:
		xo.strike = &Strike{}
		return xo.strike
	case OutlineTagName:
		xo.outline = &Outline{}
		return xo.outline
	case ShadowTagName:
		xo.shadow = &Shadow{}
		return xo.shadow
	case CondenseTagName:
		xo.condense = &Condense{}
		return xo.condense
	case ExtendTagName:
		xo.extend = &Extend{}
		return xo.extend
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	case SzTagName:
		xo.sz = &Sz{}
		return xo.sz
	case UTagName:
		xo.u = &U{}
		return xo.u
	case VertAlignTagName:
		xo.vertAlign = &VertAlign{}
		return xo.vertAlign
	case SchemeTagName:
		xo.scheme = &Scheme{}
		return xo.scheme
	}

	return nil
}

func (xo *Font) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Font) FontName() *FontFontName {
	return xo.fontName
}

func (xo *Font) NewFontName() *FontFontName {
	cxo := &FontFontName{nameSpace: xo.nameSpace}
	xo.fontName = cxo
	return cxo
}

func (xo *Font) DeleteFontName() {
	xo.fontName = nil
}

func (xo *Font) Charset() *Charset {
	return xo.charset
}

func (xo *Font) NewCharset() *Charset {
	cxo := &Charset{nameSpace: xo.nameSpace}
	xo.charset = cxo
	return cxo
}

func (xo *Font) DeleteCharset() {
	xo.charset = nil
}

func (xo *Font) Family() *Family {
	return xo.family
}

func (xo *Font) NewFamily() *Family {
	cxo := &Family{nameSpace: xo.nameSpace}
	xo.family = cxo
	return cxo
}

func (xo *Font) DeleteFamily() {
	xo.family = nil
}

func (xo *Font) B() *B {
	return xo.b
}

func (xo *Font) NewB() *B {
	cxo := &B{nameSpace: xo.nameSpace}
	xo.b = cxo
	return cxo
}

func (xo *Font) DeleteB() {
	xo.b = nil
}

func (xo *Font) I() *I {
	return xo.i
}

func (xo *Font) NewI() *I {
	cxo := &I{nameSpace: xo.nameSpace}
	xo.i = cxo
	return cxo
}

func (xo *Font) DeleteI() {
	xo.i = nil
}

func (xo *Font) Strike() *Strike {
	return xo.strike
}

func (xo *Font) NewStrike() *Strike {
	cxo := &Strike{nameSpace: xo.nameSpace}
	xo.strike = cxo
	return cxo
}

func (xo *Font) DeleteStrike() {
	xo.strike = nil
}

func (xo *Font) Outline() *Outline {
	return xo.outline
}

func (xo *Font) NewOutline() *Outline {
	cxo := &Outline{nameSpace: xo.nameSpace}
	xo.outline = cxo
	return cxo
}

func (xo *Font) DeleteOutline() {
	xo.outline = nil
}

func (xo *Font) Shadow() *Shadow {
	return xo.shadow
}

func (xo *Font) NewShadow() *Shadow {
	cxo := &Shadow{nameSpace: xo.nameSpace}
	xo.shadow = cxo
	return cxo
}

func (xo *Font) DeleteShadow() {
	xo.shadow = nil
}

func (xo *Font) Condense() *Condense {
	return xo.condense
}

func (xo *Font) NewCondense() *Condense {
	cxo := &Condense{nameSpace: xo.nameSpace}
	xo.condense = cxo
	return cxo
}

func (xo *Font) DeleteCondense() {
	xo.condense = nil
}

func (xo *Font) Extend() *Extend {
	return xo.extend
}

func (xo *Font) NewExtend() *Extend {
	cxo := &Extend{nameSpace: xo.nameSpace}
	xo.extend = cxo
	return cxo
}

func (xo *Font) DeleteExtend() {
	xo.extend = nil
}

func (xo *Font) Color() *Color {
	return xo.color
}

func (xo *Font) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *Font) DeleteColor() {
	xo.color = nil
}

func (xo *Font) Sz() *Sz {
	return xo.sz
}

func (xo *Font) NewSz() *Sz {
	cxo := &Sz{nameSpace: xo.nameSpace}
	xo.sz = cxo
	return cxo
}

func (xo *Font) DeleteSz() {
	xo.sz = nil
}

func (xo *Font) U() *U {
	return xo.u
}

func (xo *Font) NewU() *U {
	cxo := &U{nameSpace: xo.nameSpace}
	xo.u = cxo
	return cxo
}

func (xo *Font) DeleteU() {
	xo.u = nil
}

func (xo *Font) VertAlign() *VertAlign {
	return xo.vertAlign
}

func (xo *Font) NewVertAlign() *VertAlign {
	cxo := &VertAlign{nameSpace: xo.nameSpace}
	xo.vertAlign = cxo
	return cxo
}

func (xo *Font) DeleteVertAlign() {
	xo.vertAlign = nil
}

func (xo *Font) Scheme() *Scheme {
	return xo.scheme
}

func (xo *Font) NewScheme() *Scheme {
	cxo := &Scheme{nameSpace: xo.nameSpace}
	xo.scheme = cxo
	return cxo
}

func (xo *Font) DeleteScheme() {
	xo.scheme = nil
}

func (xo *FontFontName) Name() string {
	return FontFontNameTagName
}

func (xo *FontFontName) NameSpace() string {
	return xo.nameSpace
}

func (xo *FontFontName) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *FontFontName) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *FontFontName) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *FontFontName) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *FontFontName) RemoveAttribute(name xml.Name) {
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

func (xo *FontFontName) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *FontFontName) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *FontFontName) GetVal() string {
	name := xml.Name{Local: FontFontNameValAttrName}
	return xo.GetAttribute(name)
}

func (xo *FontFontName) SetVal(value string) {
	name := xml.Name{Local: FontFontNameValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FontFontName) RemoveVal() {
	name := xml.Name{Local: FontFontNameValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FontFontName) HasCharData() bool {
	return false
}

func (xo *FontFontName) CharData() string {
	return ""
}

func (xo *FontFontName) SetCharData(charData string) {
}

func (xo *FontFontName) HasChildren() bool {
	return false
}

func (xo *FontFontName) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *FontFontName) Child(name string) Element {
	return nil
}

func (xo *FontFontName) NewChild(name string) Element {
	return nil
}

func (xo *FontFontName) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Charset) Name() string {
	return CharsetTagName
}

func (xo *Charset) NameSpace() string {
	return xo.nameSpace
}

func (xo *Charset) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Charset) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Charset) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Charset) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Charset) RemoveAttribute(name xml.Name) {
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

func (xo *Charset) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Charset) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Charset) GetVal() string {
	name := xml.Name{Local: CharsetValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Charset) SetVal(value string) {
	name := xml.Name{Local: CharsetValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Charset) RemoveVal() {
	name := xml.Name{Local: CharsetValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Charset) HasCharData() bool {
	return false
}

func (xo *Charset) CharData() string {
	return ""
}

func (xo *Charset) SetCharData(charData string) {
}

func (xo *Charset) HasChildren() bool {
	return false
}

func (xo *Charset) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Charset) Child(name string) Element {
	return nil
}

func (xo *Charset) NewChild(name string) Element {
	return nil
}

func (xo *Charset) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Family) Name() string {
	return FamilyTagName
}

func (xo *Family) NameSpace() string {
	return xo.nameSpace
}

func (xo *Family) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Family) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Family) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Family) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Family) RemoveAttribute(name xml.Name) {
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

func (xo *Family) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Family) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Family) GetVal() string {
	name := xml.Name{Local: FamilyValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Family) SetVal(value string) {
	name := xml.Name{Local: FamilyValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Family) RemoveVal() {
	name := xml.Name{Local: FamilyValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Family) HasCharData() bool {
	return false
}

func (xo *Family) CharData() string {
	return ""
}

func (xo *Family) SetCharData(charData string) {
}

func (xo *Family) HasChildren() bool {
	return false
}

func (xo *Family) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Family) Child(name string) Element {
	return nil
}

func (xo *Family) NewChild(name string) Element {
	return nil
}

func (xo *Family) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *B) Name() string {
	return BTagName
}

func (xo *B) NameSpace() string {
	return xo.nameSpace
}

func (xo *B) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *B) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *B) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *B) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *B) RemoveAttribute(name xml.Name) {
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

func (xo *B) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *B) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *B) GetVal() string {
	name := xml.Name{Local: BValAttrName}
	return xo.GetAttribute(name)
}

func (xo *B) SetVal(value string) {
	name := xml.Name{Local: BValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *B) RemoveVal() {
	name := xml.Name{Local: BValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *B) HasCharData() bool {
	return false
}

func (xo *B) CharData() string {
	return ""
}

func (xo *B) SetCharData(charData string) {
}

func (xo *B) HasChildren() bool {
	return false
}

func (xo *B) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *B) Child(name string) Element {
	return nil
}

func (xo *B) NewChild(name string) Element {
	return nil
}

func (xo *B) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *I) Name() string {
	return ITagName
}

func (xo *I) NameSpace() string {
	return xo.nameSpace
}

func (xo *I) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *I) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *I) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *I) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *I) RemoveAttribute(name xml.Name) {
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

func (xo *I) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *I) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *I) GetVal() string {
	name := xml.Name{Local: IValAttrName}
	return xo.GetAttribute(name)
}

func (xo *I) SetVal(value string) {
	name := xml.Name{Local: IValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *I) RemoveVal() {
	name := xml.Name{Local: IValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *I) HasCharData() bool {
	return false
}

func (xo *I) CharData() string {
	return ""
}

func (xo *I) SetCharData(charData string) {
}

func (xo *I) HasChildren() bool {
	return false
}

func (xo *I) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *I) Child(name string) Element {
	return nil
}

func (xo *I) NewChild(name string) Element {
	return nil
}

func (xo *I) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Strike) Name() string {
	return StrikeTagName
}

func (xo *Strike) NameSpace() string {
	return xo.nameSpace
}

func (xo *Strike) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Strike) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Strike) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Strike) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Strike) RemoveAttribute(name xml.Name) {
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

func (xo *Strike) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Strike) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Strike) GetVal() string {
	name := xml.Name{Local: StrikeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Strike) SetVal(value string) {
	name := xml.Name{Local: StrikeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Strike) RemoveVal() {
	name := xml.Name{Local: StrikeValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Strike) HasCharData() bool {
	return false
}

func (xo *Strike) CharData() string {
	return ""
}

func (xo *Strike) SetCharData(charData string) {
}

func (xo *Strike) HasChildren() bool {
	return false
}

func (xo *Strike) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Strike) Child(name string) Element {
	return nil
}

func (xo *Strike) NewChild(name string) Element {
	return nil
}

func (xo *Strike) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Outline) Name() string {
	return OutlineTagName
}

func (xo *Outline) NameSpace() string {
	return xo.nameSpace
}

func (xo *Outline) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Outline) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Outline) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Outline) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Outline) RemoveAttribute(name xml.Name) {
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

func (xo *Outline) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Outline) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Outline) GetVal() string {
	name := xml.Name{Local: OutlineValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Outline) SetVal(value string) {
	name := xml.Name{Local: OutlineValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Outline) RemoveVal() {
	name := xml.Name{Local: OutlineValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Outline) HasCharData() bool {
	return false
}

func (xo *Outline) CharData() string {
	return ""
}

func (xo *Outline) SetCharData(charData string) {
}

func (xo *Outline) HasChildren() bool {
	return false
}

func (xo *Outline) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Outline) Child(name string) Element {
	return nil
}

func (xo *Outline) NewChild(name string) Element {
	return nil
}

func (xo *Outline) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Shadow) Name() string {
	return ShadowTagName
}

func (xo *Shadow) NameSpace() string {
	return xo.nameSpace
}

func (xo *Shadow) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Shadow) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Shadow) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Shadow) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Shadow) RemoveAttribute(name xml.Name) {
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

func (xo *Shadow) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Shadow) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Shadow) GetVal() string {
	name := xml.Name{Local: ShadowValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Shadow) SetVal(value string) {
	name := xml.Name{Local: ShadowValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Shadow) RemoveVal() {
	name := xml.Name{Local: ShadowValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Shadow) HasCharData() bool {
	return false
}

func (xo *Shadow) CharData() string {
	return ""
}

func (xo *Shadow) SetCharData(charData string) {
}

func (xo *Shadow) HasChildren() bool {
	return false
}

func (xo *Shadow) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Shadow) Child(name string) Element {
	return nil
}

func (xo *Shadow) NewChild(name string) Element {
	return nil
}

func (xo *Shadow) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Condense) Name() string {
	return CondenseTagName
}

func (xo *Condense) NameSpace() string {
	return xo.nameSpace
}

func (xo *Condense) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Condense) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Condense) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Condense) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Condense) RemoveAttribute(name xml.Name) {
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

func (xo *Condense) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Condense) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Condense) GetVal() string {
	name := xml.Name{Local: CondenseValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Condense) SetVal(value string) {
	name := xml.Name{Local: CondenseValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Condense) RemoveVal() {
	name := xml.Name{Local: CondenseValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Condense) HasCharData() bool {
	return false
}

func (xo *Condense) CharData() string {
	return ""
}

func (xo *Condense) SetCharData(charData string) {
}

func (xo *Condense) HasChildren() bool {
	return false
}

func (xo *Condense) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Condense) Child(name string) Element {
	return nil
}

func (xo *Condense) NewChild(name string) Element {
	return nil
}

func (xo *Condense) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Extend) Name() string {
	return ExtendTagName
}

func (xo *Extend) NameSpace() string {
	return xo.nameSpace
}

func (xo *Extend) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Extend) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Extend) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Extend) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Extend) RemoveAttribute(name xml.Name) {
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

func (xo *Extend) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Extend) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Extend) GetVal() string {
	name := xml.Name{Local: ExtendValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Extend) SetVal(value string) {
	name := xml.Name{Local: ExtendValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Extend) RemoveVal() {
	name := xml.Name{Local: ExtendValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Extend) HasCharData() bool {
	return false
}

func (xo *Extend) CharData() string {
	return ""
}

func (xo *Extend) SetCharData(charData string) {
}

func (xo *Extend) HasChildren() bool {
	return false
}

func (xo *Extend) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Extend) Child(name string) Element {
	return nil
}

func (xo *Extend) NewChild(name string) Element {
	return nil
}

func (xo *Extend) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Color) Name() string {
	return ColorTagName
}

func (xo *Color) NameSpace() string {
	return xo.nameSpace
}

func (xo *Color) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Color) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Color) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Color) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Color) RemoveAttribute(name xml.Name) {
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

func (xo *Color) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Color) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Color) GetAuto() string {
	name := xml.Name{Local: ColorAutoAttrName}
	return xo.GetAttribute(name)
}

func (xo *Color) SetAuto(value string) {
	name := xml.Name{Local: ColorAutoAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Color) RemoveAuto() {
	name := xml.Name{Local: ColorAutoAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Color) GetIndexed() string {
	name := xml.Name{Local: ColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *Color) SetIndexed(value string) {
	name := xml.Name{Local: ColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Color) RemoveIndexed() {
	name := xml.Name{Local: ColorIndexedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Color) GetRgb() string {
	name := xml.Name{Local: ColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *Color) SetRgb(value string) {
	name := xml.Name{Local: ColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Color) RemoveRgb() {
	name := xml.Name{Local: ColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Color) GetTheme() string {
	name := xml.Name{Local: ColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *Color) SetTheme(value string) {
	name := xml.Name{Local: ColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Color) RemoveTheme() {
	name := xml.Name{Local: ColorThemeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Color) GetTint() string {
	name := xml.Name{Local: ColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *Color) SetTint(value string) {
	name := xml.Name{Local: ColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Color) RemoveTint() {
	name := xml.Name{Local: ColorTintAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Color) HasCharData() bool {
	return false
}

func (xo *Color) CharData() string {
	return ""
}

func (xo *Color) SetCharData(charData string) {
}

func (xo *Color) HasChildren() bool {
	return false
}

func (xo *Color) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Color) Child(name string) Element {
	return nil
}

func (xo *Color) NewChild(name string) Element {
	return nil
}

func (xo *Color) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Sz) Name() string {
	return SzTagName
}

func (xo *Sz) NameSpace() string {
	return xo.nameSpace
}

func (xo *Sz) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Sz) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Sz) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Sz) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Sz) RemoveAttribute(name xml.Name) {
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

func (xo *Sz) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Sz) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Sz) GetVal() string {
	name := xml.Name{Local: SzValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Sz) SetVal(value string) {
	name := xml.Name{Local: SzValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Sz) RemoveVal() {
	name := xml.Name{Local: SzValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Sz) HasCharData() bool {
	return false
}

func (xo *Sz) CharData() string {
	return ""
}

func (xo *Sz) SetCharData(charData string) {
}

func (xo *Sz) HasChildren() bool {
	return false
}

func (xo *Sz) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Sz) Child(name string) Element {
	return nil
}

func (xo *Sz) NewChild(name string) Element {
	return nil
}

func (xo *Sz) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *U) Name() string {
	return UTagName
}

func (xo *U) NameSpace() string {
	return xo.nameSpace
}

func (xo *U) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *U) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *U) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *U) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *U) RemoveAttribute(name xml.Name) {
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

func (xo *U) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *U) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *U) GetVal() string {
	name := xml.Name{Local: UValAttrName}
	return xo.GetAttribute(name)
}

func (xo *U) SetVal(value string) {
	name := xml.Name{Local: UValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *U) RemoveVal() {
	name := xml.Name{Local: UValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *U) HasCharData() bool {
	return false
}

func (xo *U) CharData() string {
	return ""
}

func (xo *U) SetCharData(charData string) {
}

func (xo *U) HasChildren() bool {
	return false
}

func (xo *U) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *U) Child(name string) Element {
	return nil
}

func (xo *U) NewChild(name string) Element {
	return nil
}

func (xo *U) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *VertAlign) Name() string {
	return VertAlignTagName
}

func (xo *VertAlign) NameSpace() string {
	return xo.nameSpace
}

func (xo *VertAlign) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *VertAlign) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *VertAlign) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *VertAlign) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *VertAlign) RemoveAttribute(name xml.Name) {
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

func (xo *VertAlign) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *VertAlign) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *VertAlign) GetVal() string {
	name := xml.Name{Local: VertAlignValAttrName}
	return xo.GetAttribute(name)
}

func (xo *VertAlign) SetVal(value string) {
	name := xml.Name{Local: VertAlignValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *VertAlign) RemoveVal() {
	name := xml.Name{Local: VertAlignValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *VertAlign) HasCharData() bool {
	return false
}

func (xo *VertAlign) CharData() string {
	return ""
}

func (xo *VertAlign) SetCharData(charData string) {
}

func (xo *VertAlign) HasChildren() bool {
	return false
}

func (xo *VertAlign) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *VertAlign) Child(name string) Element {
	return nil
}

func (xo *VertAlign) NewChild(name string) Element {
	return nil
}

func (xo *VertAlign) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Scheme) Name() string {
	return SchemeTagName
}

func (xo *Scheme) NameSpace() string {
	return xo.nameSpace
}

func (xo *Scheme) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Scheme) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Scheme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Scheme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Scheme) RemoveAttribute(name xml.Name) {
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

func (xo *Scheme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Scheme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Scheme) GetVal() string {
	name := xml.Name{Local: SchemeValAttrName}
	return xo.GetAttribute(name)
}

func (xo *Scheme) SetVal(value string) {
	name := xml.Name{Local: SchemeValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Scheme) RemoveVal() {
	name := xml.Name{Local: SchemeValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Scheme) HasCharData() bool {
	return false
}

func (xo *Scheme) CharData() string {
	return ""
}

func (xo *Scheme) SetCharData(charData string) {
}

func (xo *Scheme) HasChildren() bool {
	return false
}

func (xo *Scheme) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Scheme) Child(name string) Element {
	return nil
}

func (xo *Scheme) NewChild(name string) Element {
	return nil
}

func (xo *Scheme) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Xf) Name() string {
	return XfTagName
}

func (xo *Xf) NameSpace() string {
	return xo.nameSpace
}

func (xo *Xf) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.alignment; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.protection; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Xf) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Xf) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Xf) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Xf) RemoveAttribute(name xml.Name) {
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

func (xo *Xf) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Xf) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Xf) GetNumFmtId() string {
	name := xml.Name{Local: XfNumFmtIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetNumFmtId(value string) {
	name := xml.Name{Local: XfNumFmtIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveNumFmtId() {
	name := xml.Name{Local: XfNumFmtIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetFontId() string {
	name := xml.Name{Local: XfFontIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetFontId(value string) {
	name := xml.Name{Local: XfFontIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveFontId() {
	name := xml.Name{Local: XfFontIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetFillId() string {
	name := xml.Name{Local: XfFillIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetFillId(value string) {
	name := xml.Name{Local: XfFillIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveFillId() {
	name := xml.Name{Local: XfFillIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetBorderId() string {
	name := xml.Name{Local: XfBorderIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetBorderId(value string) {
	name := xml.Name{Local: XfBorderIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveBorderId() {
	name := xml.Name{Local: XfBorderIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetXfId() string {
	name := xml.Name{Local: XfXfIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetXfId(value string) {
	name := xml.Name{Local: XfXfIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveXfId() {
	name := xml.Name{Local: XfXfIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetQuotePrefix() string {
	name := xml.Name{Local: XfQuotePrefixAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetQuotePrefix(value string) {
	name := xml.Name{Local: XfQuotePrefixAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveQuotePrefix() {
	name := xml.Name{Local: XfQuotePrefixAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetPivotButton() string {
	name := xml.Name{Local: XfPivotButtonAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetPivotButton(value string) {
	name := xml.Name{Local: XfPivotButtonAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemovePivotButton() {
	name := xml.Name{Local: XfPivotButtonAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetApplyNumberFormat() string {
	name := xml.Name{Local: XfApplyNumberFormatAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetApplyNumberFormat(value string) {
	name := xml.Name{Local: XfApplyNumberFormatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveApplyNumberFormat() {
	name := xml.Name{Local: XfApplyNumberFormatAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetApplyFont() string {
	name := xml.Name{Local: XfApplyFontAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetApplyFont(value string) {
	name := xml.Name{Local: XfApplyFontAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveApplyFont() {
	name := xml.Name{Local: XfApplyFontAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetApplyFill() string {
	name := xml.Name{Local: XfApplyFillAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetApplyFill(value string) {
	name := xml.Name{Local: XfApplyFillAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveApplyFill() {
	name := xml.Name{Local: XfApplyFillAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetApplyBorder() string {
	name := xml.Name{Local: XfApplyBorderAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetApplyBorder(value string) {
	name := xml.Name{Local: XfApplyBorderAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveApplyBorder() {
	name := xml.Name{Local: XfApplyBorderAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetApplyAlignment() string {
	name := xml.Name{Local: XfApplyAlignmentAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetApplyAlignment(value string) {
	name := xml.Name{Local: XfApplyAlignmentAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveApplyAlignment() {
	name := xml.Name{Local: XfApplyAlignmentAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) GetApplyProtection() string {
	name := xml.Name{Local: XfApplyProtectionAttrName}
	return xo.GetAttribute(name)
}

func (xo *Xf) SetApplyProtection(value string) {
	name := xml.Name{Local: XfApplyProtectionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Xf) RemoveApplyProtection() {
	name := xml.Name{Local: XfApplyProtectionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Xf) HasCharData() bool {
	return false
}

func (xo *Xf) CharData() string {
	return ""
}

func (xo *Xf) SetCharData(charData string) {
}

func (xo *Xf) HasChildren() bool {
	return true
}

func (xo *Xf) ReadNamedChildren() []*NamedChannel {
	name0 := AlignmentTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.alignment != nil {
			ch0 <- xo.alignment
		}
	}()

	name1 := ProtectionTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.protection != nil {
			ch1 <- xo.protection
		}
	}()

	name2 := ExtLstTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.extLst != nil {
			ch2 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
	}
}

func (xo *Xf) Child(name string) Element {
	switch name {
	case AlignmentTagName:
		return xo.alignment
	case ProtectionTagName:
		return xo.protection
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *Xf) NewChild(name string) Element {
	switch name {
	case AlignmentTagName:
		xo.alignment = &Alignment{}
		return xo.alignment
	case ProtectionTagName:
		xo.protection = &Protection{}
		return xo.protection
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *Xf) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Xf) Alignment() *Alignment {
	return xo.alignment
}

func (xo *Xf) NewAlignment() *Alignment {
	cxo := &Alignment{nameSpace: xo.nameSpace}
	xo.alignment = cxo
	return cxo
}

func (xo *Xf) DeleteAlignment() {
	xo.alignment = nil
}

func (xo *Xf) Protection() *Protection {
	return xo.protection
}

func (xo *Xf) NewProtection() *Protection {
	cxo := &Protection{nameSpace: xo.nameSpace}
	xo.protection = cxo
	return cxo
}

func (xo *Xf) DeleteProtection() {
	xo.protection = nil
}

func (xo *Xf) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *Xf) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *Xf) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *Alignment) Name() string {
	return AlignmentTagName
}

func (xo *Alignment) NameSpace() string {
	return xo.nameSpace
}

func (xo *Alignment) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Alignment) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Alignment) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Alignment) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Alignment) RemoveAttribute(name xml.Name) {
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

func (xo *Alignment) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Alignment) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Alignment) GetHorizontal() string {
	name := xml.Name{Local: AlignmentHorizontalAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetHorizontal(value string) {
	name := xml.Name{Local: AlignmentHorizontalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveHorizontal() {
	name := xml.Name{Local: AlignmentHorizontalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetVertical() string {
	name := xml.Name{Local: AlignmentVerticalAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetVertical(value string) {
	name := xml.Name{Local: AlignmentVerticalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveVertical() {
	name := xml.Name{Local: AlignmentVerticalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetTextRotation() string {
	name := xml.Name{Local: AlignmentTextRotationAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetTextRotation(value string) {
	name := xml.Name{Local: AlignmentTextRotationAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveTextRotation() {
	name := xml.Name{Local: AlignmentTextRotationAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetWrapText() string {
	name := xml.Name{Local: AlignmentWrapTextAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetWrapText(value string) {
	name := xml.Name{Local: AlignmentWrapTextAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveWrapText() {
	name := xml.Name{Local: AlignmentWrapTextAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetIndent() string {
	name := xml.Name{Local: AlignmentIndentAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetIndent(value string) {
	name := xml.Name{Local: AlignmentIndentAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveIndent() {
	name := xml.Name{Local: AlignmentIndentAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetRelativeIndent() string {
	name := xml.Name{Local: AlignmentRelativeIndentAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetRelativeIndent(value string) {
	name := xml.Name{Local: AlignmentRelativeIndentAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveRelativeIndent() {
	name := xml.Name{Local: AlignmentRelativeIndentAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetJustifyLastLine() string {
	name := xml.Name{Local: AlignmentJustifyLastLineAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetJustifyLastLine(value string) {
	name := xml.Name{Local: AlignmentJustifyLastLineAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveJustifyLastLine() {
	name := xml.Name{Local: AlignmentJustifyLastLineAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetShrinkToFit() string {
	name := xml.Name{Local: AlignmentShrinkToFitAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetShrinkToFit(value string) {
	name := xml.Name{Local: AlignmentShrinkToFitAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveShrinkToFit() {
	name := xml.Name{Local: AlignmentShrinkToFitAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) GetReadingOrder() string {
	name := xml.Name{Local: AlignmentReadingOrderAttrName}
	return xo.GetAttribute(name)
}

func (xo *Alignment) SetReadingOrder(value string) {
	name := xml.Name{Local: AlignmentReadingOrderAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Alignment) RemoveReadingOrder() {
	name := xml.Name{Local: AlignmentReadingOrderAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Alignment) HasCharData() bool {
	return false
}

func (xo *Alignment) CharData() string {
	return ""
}

func (xo *Alignment) SetCharData(charData string) {
}

func (xo *Alignment) HasChildren() bool {
	return false
}

func (xo *Alignment) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Alignment) Child(name string) Element {
	return nil
}

func (xo *Alignment) NewChild(name string) Element {
	return nil
}

func (xo *Alignment) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Protection) Name() string {
	return ProtectionTagName
}

func (xo *Protection) NameSpace() string {
	return xo.nameSpace
}

func (xo *Protection) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *Protection) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Protection) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Protection) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Protection) RemoveAttribute(name xml.Name) {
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

func (xo *Protection) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Protection) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Protection) GetLocked() string {
	name := xml.Name{Local: ProtectionLockedAttrName}
	return xo.GetAttribute(name)
}

func (xo *Protection) SetLocked(value string) {
	name := xml.Name{Local: ProtectionLockedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Protection) RemoveLocked() {
	name := xml.Name{Local: ProtectionLockedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Protection) GetHidden() string {
	name := xml.Name{Local: ProtectionHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *Protection) SetHidden(value string) {
	name := xml.Name{Local: ProtectionHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Protection) RemoveHidden() {
	name := xml.Name{Local: ProtectionHiddenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Protection) HasCharData() bool {
	return false
}

func (xo *Protection) CharData() string {
	return ""
}

func (xo *Protection) SetCharData(charData string) {
}

func (xo *Protection) HasChildren() bool {
	return false
}

func (xo *Protection) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *Protection) Child(name string) Element {
	return nil
}

func (xo *Protection) NewChild(name string) Element {
	return nil
}

func (xo *Protection) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Fill) Name() string {
	return FillTagName
}

func (xo *Fill) NameSpace() string {
	return xo.nameSpace
}

func (xo *Fill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.patternFill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gradientFill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Fill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Fill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Fill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Fill) RemoveAttribute(name xml.Name) {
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

func (xo *Fill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Fill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Fill) HasCharData() bool {
	return false
}

func (xo *Fill) CharData() string {
	return ""
}

func (xo *Fill) SetCharData(charData string) {
}

func (xo *Fill) HasChildren() bool {
	return true
}

func (xo *Fill) ReadNamedChildren() []*NamedChannel {
	name0 := FillPatternFillTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.patternFill != nil {
			ch0 <- xo.patternFill
		}
	}()

	name1 := FillGradientFillTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.gradientFill != nil {
			ch1 <- xo.gradientFill
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *Fill) Child(name string) Element {
	switch name {
	case FillPatternFillTagName:
		return xo.patternFill
	case FillGradientFillTagName:
		return xo.gradientFill
	}

	return nil
}

func (xo *Fill) NewChild(name string) Element {
	switch name {
	case FillPatternFillTagName:
		xo.patternFill = &FillPatternFill{}
		return xo.patternFill
	case FillGradientFillTagName:
		xo.gradientFill = &FillGradientFill{}
		return xo.gradientFill
	}

	return nil
}

func (xo *Fill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Fill) PatternFill() *FillPatternFill {
	return xo.patternFill
}

func (xo *Fill) NewPatternFill() *FillPatternFill {
	cxo := &FillPatternFill{nameSpace: xo.nameSpace}
	xo.patternFill = cxo
	return cxo
}

func (xo *Fill) DeletePatternFill() {
	xo.patternFill = nil
}

func (xo *Fill) GradientFill() *FillGradientFill {
	return xo.gradientFill
}

func (xo *Fill) NewGradientFill() *FillGradientFill {
	cxo := &FillGradientFill{nameSpace: xo.nameSpace}
	xo.gradientFill = cxo
	return cxo
}

func (xo *Fill) DeleteGradientFill() {
	xo.gradientFill = nil
}

func (xo *FillPatternFill) Name() string {
	return FillPatternFillTagName
}

func (xo *FillPatternFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *FillPatternFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.fgColor; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.bgColor; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *FillPatternFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *FillPatternFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *FillPatternFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *FillPatternFill) RemoveAttribute(name xml.Name) {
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

func (xo *FillPatternFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *FillPatternFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *FillPatternFill) GetPatternType() string {
	name := xml.Name{Local: FillPatternFillPatternTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFill) SetPatternType(value string) {
	name := xml.Name{Local: FillPatternFillPatternTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFill) RemovePatternType() {
	name := xml.Name{Local: FillPatternFillPatternTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFill) HasCharData() bool {
	return false
}

func (xo *FillPatternFill) CharData() string {
	return ""
}

func (xo *FillPatternFill) SetCharData(charData string) {
}

func (xo *FillPatternFill) HasChildren() bool {
	return true
}

func (xo *FillPatternFill) ReadNamedChildren() []*NamedChannel {
	name0 := FillPatternFillFgColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fgColor != nil {
			ch0 <- xo.fgColor
		}
	}()

	name1 := FillPatternFillBgColorTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.bgColor != nil {
			ch1 <- xo.bgColor
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *FillPatternFill) Child(name string) Element {
	switch name {
	case FillPatternFillFgColorTagName:
		return xo.fgColor
	case FillPatternFillBgColorTagName:
		return xo.bgColor
	}

	return nil
}

func (xo *FillPatternFill) NewChild(name string) Element {
	switch name {
	case FillPatternFillFgColorTagName:
		xo.fgColor = &FillPatternFillFgColor{}
		return xo.fgColor
	case FillPatternFillBgColorTagName:
		xo.bgColor = &FillPatternFillBgColor{}
		return xo.bgColor
	}

	return nil
}

func (xo *FillPatternFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *FillPatternFill) FgColor() *FillPatternFillFgColor {
	return xo.fgColor
}

func (xo *FillPatternFill) NewFgColor() *FillPatternFillFgColor {
	cxo := &FillPatternFillFgColor{nameSpace: xo.nameSpace}
	xo.fgColor = cxo
	return cxo
}

func (xo *FillPatternFill) DeleteFgColor() {
	xo.fgColor = nil
}

func (xo *FillPatternFill) BgColor() *FillPatternFillBgColor {
	return xo.bgColor
}

func (xo *FillPatternFill) NewBgColor() *FillPatternFillBgColor {
	cxo := &FillPatternFillBgColor{nameSpace: xo.nameSpace}
	xo.bgColor = cxo
	return cxo
}

func (xo *FillPatternFill) DeleteBgColor() {
	xo.bgColor = nil
}

func (xo *FillPatternFillFgColor) Name() string {
	return FillPatternFillFgColorTagName
}

func (xo *FillPatternFillFgColor) NameSpace() string {
	return xo.nameSpace
}

func (xo *FillPatternFillFgColor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *FillPatternFillFgColor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *FillPatternFillFgColor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *FillPatternFillFgColor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *FillPatternFillFgColor) RemoveAttribute(name xml.Name) {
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

func (xo *FillPatternFillFgColor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *FillPatternFillFgColor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *FillPatternFillFgColor) GetAuto() string {
	name := xml.Name{Local: FillPatternFillFgColorAutoAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillFgColor) SetAuto(value string) {
	name := xml.Name{Local: FillPatternFillFgColorAutoAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillFgColor) RemoveAuto() {
	name := xml.Name{Local: FillPatternFillFgColorAutoAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillFgColor) GetIndexed() string {
	name := xml.Name{Local: FillPatternFillFgColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillFgColor) SetIndexed(value string) {
	name := xml.Name{Local: FillPatternFillFgColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillFgColor) RemoveIndexed() {
	name := xml.Name{Local: FillPatternFillFgColorIndexedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillFgColor) GetRgb() string {
	name := xml.Name{Local: FillPatternFillFgColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillFgColor) SetRgb(value string) {
	name := xml.Name{Local: FillPatternFillFgColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillFgColor) RemoveRgb() {
	name := xml.Name{Local: FillPatternFillFgColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillFgColor) GetTheme() string {
	name := xml.Name{Local: FillPatternFillFgColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillFgColor) SetTheme(value string) {
	name := xml.Name{Local: FillPatternFillFgColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillFgColor) RemoveTheme() {
	name := xml.Name{Local: FillPatternFillFgColorThemeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillFgColor) GetTint() string {
	name := xml.Name{Local: FillPatternFillFgColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillFgColor) SetTint(value string) {
	name := xml.Name{Local: FillPatternFillFgColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillFgColor) RemoveTint() {
	name := xml.Name{Local: FillPatternFillFgColorTintAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillFgColor) HasCharData() bool {
	return false
}

func (xo *FillPatternFillFgColor) CharData() string {
	return ""
}

func (xo *FillPatternFillFgColor) SetCharData(charData string) {
}

func (xo *FillPatternFillFgColor) HasChildren() bool {
	return false
}

func (xo *FillPatternFillFgColor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *FillPatternFillFgColor) Child(name string) Element {
	return nil
}

func (xo *FillPatternFillFgColor) NewChild(name string) Element {
	return nil
}

func (xo *FillPatternFillFgColor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *FillPatternFillBgColor) Name() string {
	return FillPatternFillBgColorTagName
}

func (xo *FillPatternFillBgColor) NameSpace() string {
	return xo.nameSpace
}

func (xo *FillPatternFillBgColor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *FillPatternFillBgColor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *FillPatternFillBgColor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *FillPatternFillBgColor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *FillPatternFillBgColor) RemoveAttribute(name xml.Name) {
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

func (xo *FillPatternFillBgColor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *FillPatternFillBgColor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *FillPatternFillBgColor) GetAuto() string {
	name := xml.Name{Local: FillPatternFillBgColorAutoAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillBgColor) SetAuto(value string) {
	name := xml.Name{Local: FillPatternFillBgColorAutoAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillBgColor) RemoveAuto() {
	name := xml.Name{Local: FillPatternFillBgColorAutoAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillBgColor) GetIndexed() string {
	name := xml.Name{Local: FillPatternFillBgColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillBgColor) SetIndexed(value string) {
	name := xml.Name{Local: FillPatternFillBgColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillBgColor) RemoveIndexed() {
	name := xml.Name{Local: FillPatternFillBgColorIndexedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillBgColor) GetRgb() string {
	name := xml.Name{Local: FillPatternFillBgColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillBgColor) SetRgb(value string) {
	name := xml.Name{Local: FillPatternFillBgColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillBgColor) RemoveRgb() {
	name := xml.Name{Local: FillPatternFillBgColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillBgColor) GetTheme() string {
	name := xml.Name{Local: FillPatternFillBgColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillBgColor) SetTheme(value string) {
	name := xml.Name{Local: FillPatternFillBgColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillBgColor) RemoveTheme() {
	name := xml.Name{Local: FillPatternFillBgColorThemeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillBgColor) GetTint() string {
	name := xml.Name{Local: FillPatternFillBgColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillPatternFillBgColor) SetTint(value string) {
	name := xml.Name{Local: FillPatternFillBgColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillPatternFillBgColor) RemoveTint() {
	name := xml.Name{Local: FillPatternFillBgColorTintAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillPatternFillBgColor) HasCharData() bool {
	return false
}

func (xo *FillPatternFillBgColor) CharData() string {
	return ""
}

func (xo *FillPatternFillBgColor) SetCharData(charData string) {
}

func (xo *FillPatternFillBgColor) HasChildren() bool {
	return false
}

func (xo *FillPatternFillBgColor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *FillPatternFillBgColor) Child(name string) Element {
	return nil
}

func (xo *FillPatternFillBgColor) NewChild(name string) Element {
	return nil
}

func (xo *FillPatternFillBgColor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *FillGradientFill) Name() string {
	return FillGradientFillTagName
}

func (xo *FillGradientFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *FillGradientFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.stops {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *FillGradientFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *FillGradientFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *FillGradientFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *FillGradientFill) RemoveAttribute(name xml.Name) {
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

func (xo *FillGradientFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *FillGradientFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *FillGradientFill) GetType() string {
	name := xml.Name{Local: FillGradientFillTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFill) SetType(value string) {
	name := xml.Name{Local: FillGradientFillTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFill) RemoveType() {
	name := xml.Name{Local: FillGradientFillTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFill) GetDegree() string {
	name := xml.Name{Local: FillGradientFillDegreeAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFill) SetDegree(value string) {
	name := xml.Name{Local: FillGradientFillDegreeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFill) RemoveDegree() {
	name := xml.Name{Local: FillGradientFillDegreeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFill) GetLeft() string {
	name := xml.Name{Local: FillGradientFillLeftAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFill) SetLeft(value string) {
	name := xml.Name{Local: FillGradientFillLeftAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFill) RemoveLeft() {
	name := xml.Name{Local: FillGradientFillLeftAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFill) GetRight() string {
	name := xml.Name{Local: FillGradientFillRightAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFill) SetRight(value string) {
	name := xml.Name{Local: FillGradientFillRightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFill) RemoveRight() {
	name := xml.Name{Local: FillGradientFillRightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFill) GetTop() string {
	name := xml.Name{Local: FillGradientFillTopAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFill) SetTop(value string) {
	name := xml.Name{Local: FillGradientFillTopAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFill) RemoveTop() {
	name := xml.Name{Local: FillGradientFillTopAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFill) GetBottom() string {
	name := xml.Name{Local: FillGradientFillBottomAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFill) SetBottom(value string) {
	name := xml.Name{Local: FillGradientFillBottomAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFill) RemoveBottom() {
	name := xml.Name{Local: FillGradientFillBottomAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFill) HasCharData() bool {
	return false
}

func (xo *FillGradientFill) CharData() string {
	return ""
}

func (xo *FillGradientFill) SetCharData(charData string) {
}

func (xo *FillGradientFill) HasChildren() bool {
	return true
}

func (xo *FillGradientFill) ReadNamedChildren() []*NamedChannel {
	name0 := FillGradientFillStopTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.stops {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *FillGradientFill) Child(name string) Element {
	switch name {
	case FillGradientFillStopTagName:
		if len(xo.stops) > 0 {
			return xo.stops[0]
		}
	}

	return nil
}

func (xo *FillGradientFill) NewChild(name string) Element {
	switch name {
	case FillGradientFillStopTagName:
		cxo := &FillGradientFillStop{}
		xo.stops = append(xo.stops, cxo)
		return cxo
	}

	return nil
}

func (xo *FillGradientFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *FillGradientFill) Stops() []*FillGradientFillStop {
	return xo.stops
}

func (xo *FillGradientFill) NewStop() *FillGradientFillStop {
	cxo := &FillGradientFillStop{nameSpace: xo.nameSpace}
	xo.stops = append(xo.stops, cxo)
	return cxo
}

func (xo *FillGradientFill) UpdateStops(cxos []*FillGradientFillStop) {
	xo.stops = cxos
}

func (xo *FillGradientFillStop) Name() string {
	return FillGradientFillStopTagName
}

func (xo *FillGradientFillStop) NameSpace() string {
	return xo.nameSpace
}

func (xo *FillGradientFillStop) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *FillGradientFillStop) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *FillGradientFillStop) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *FillGradientFillStop) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *FillGradientFillStop) RemoveAttribute(name xml.Name) {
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

func (xo *FillGradientFillStop) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *FillGradientFillStop) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *FillGradientFillStop) GetPosition() string {
	name := xml.Name{Local: FillGradientFillStopPositionAttrName}
	return xo.GetAttribute(name)
}

func (xo *FillGradientFillStop) SetPosition(value string) {
	name := xml.Name{Local: FillGradientFillStopPositionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *FillGradientFillStop) RemovePosition() {
	name := xml.Name{Local: FillGradientFillStopPositionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *FillGradientFillStop) HasCharData() bool {
	return false
}

func (xo *FillGradientFillStop) CharData() string {
	return ""
}

func (xo *FillGradientFillStop) SetCharData(charData string) {
}

func (xo *FillGradientFillStop) HasChildren() bool {
	return true
}

func (xo *FillGradientFillStop) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *FillGradientFillStop) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *FillGradientFillStop) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *FillGradientFillStop) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *FillGradientFillStop) Color() *Color {
	return xo.color
}

func (xo *FillGradientFillStop) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *FillGradientFillStop) DeleteColor() {
	xo.color = nil
}

func (xo *Border) Name() string {
	return BorderTagName
}

func (xo *Border) NameSpace() string {
	return xo.nameSpace
}

func (xo *Border) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.left; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.right; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.top; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.bottom; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.diagonal; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.vertical; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.horizontal; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Border) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Border) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Border) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Border) RemoveAttribute(name xml.Name) {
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

func (xo *Border) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Border) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Border) GetDiagonalUp() string {
	name := xml.Name{Local: BorderDiagonalUpAttrName}
	return xo.GetAttribute(name)
}

func (xo *Border) SetDiagonalUp(value string) {
	name := xml.Name{Local: BorderDiagonalUpAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Border) RemoveDiagonalUp() {
	name := xml.Name{Local: BorderDiagonalUpAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Border) GetDiagonalDown() string {
	name := xml.Name{Local: BorderDiagonalDownAttrName}
	return xo.GetAttribute(name)
}

func (xo *Border) SetDiagonalDown(value string) {
	name := xml.Name{Local: BorderDiagonalDownAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Border) RemoveDiagonalDown() {
	name := xml.Name{Local: BorderDiagonalDownAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Border) GetOutline() string {
	name := xml.Name{Local: BorderOutlineAttrName}
	return xo.GetAttribute(name)
}

func (xo *Border) SetOutline(value string) {
	name := xml.Name{Local: BorderOutlineAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Border) RemoveOutline() {
	name := xml.Name{Local: BorderOutlineAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Border) HasCharData() bool {
	return false
}

func (xo *Border) CharData() string {
	return ""
}

func (xo *Border) SetCharData(charData string) {
}

func (xo *Border) HasChildren() bool {
	return true
}

func (xo *Border) ReadNamedChildren() []*NamedChannel {
	name0 := BorderLeftTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.left != nil {
			ch0 <- xo.left
		}
	}()

	name1 := BorderRightTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.right != nil {
			ch1 <- xo.right
		}
	}()

	name2 := BorderTopTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.top != nil {
			ch2 <- xo.top
		}
	}()

	name3 := BorderBottomTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.bottom != nil {
			ch3 <- xo.bottom
		}
	}()

	name4 := BorderDiagonalTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.diagonal != nil {
			ch4 <- xo.diagonal
		}
	}()

	name5 := BorderVerticalTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.vertical != nil {
			ch5 <- xo.vertical
		}
	}()

	name6 := BorderHorizontalTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.horizontal != nil {
			ch6 <- xo.horizontal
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

func (xo *Border) Child(name string) Element {
	switch name {
	case BorderLeftTagName:
		return xo.left
	case BorderRightTagName:
		return xo.right
	case BorderTopTagName:
		return xo.top
	case BorderBottomTagName:
		return xo.bottom
	case BorderDiagonalTagName:
		return xo.diagonal
	case BorderVerticalTagName:
		return xo.vertical
	case BorderHorizontalTagName:
		return xo.horizontal
	}

	return nil
}

func (xo *Border) NewChild(name string) Element {
	switch name {
	case BorderLeftTagName:
		xo.left = &BorderLeft{}
		return xo.left
	case BorderRightTagName:
		xo.right = &BorderRight{}
		return xo.right
	case BorderTopTagName:
		xo.top = &BorderTop{}
		return xo.top
	case BorderBottomTagName:
		xo.bottom = &BorderBottom{}
		return xo.bottom
	case BorderDiagonalTagName:
		xo.diagonal = &BorderDiagonal{}
		return xo.diagonal
	case BorderVerticalTagName:
		xo.vertical = &BorderVertical{}
		return xo.vertical
	case BorderHorizontalTagName:
		xo.horizontal = &BorderHorizontal{}
		return xo.horizontal
	}

	return nil
}

func (xo *Border) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Border) Left() *BorderLeft {
	return xo.left
}

func (xo *Border) NewLeft() *BorderLeft {
	cxo := &BorderLeft{nameSpace: xo.nameSpace}
	xo.left = cxo
	return cxo
}

func (xo *Border) DeleteLeft() {
	xo.left = nil
}

func (xo *Border) Right() *BorderRight {
	return xo.right
}

func (xo *Border) NewRight() *BorderRight {
	cxo := &BorderRight{nameSpace: xo.nameSpace}
	xo.right = cxo
	return cxo
}

func (xo *Border) DeleteRight() {
	xo.right = nil
}

func (xo *Border) Top() *BorderTop {
	return xo.top
}

func (xo *Border) NewTop() *BorderTop {
	cxo := &BorderTop{nameSpace: xo.nameSpace}
	xo.top = cxo
	return cxo
}

func (xo *Border) DeleteTop() {
	xo.top = nil
}

func (xo *Border) Bottom() *BorderBottom {
	return xo.bottom
}

func (xo *Border) NewBottom() *BorderBottom {
	cxo := &BorderBottom{nameSpace: xo.nameSpace}
	xo.bottom = cxo
	return cxo
}

func (xo *Border) DeleteBottom() {
	xo.bottom = nil
}

func (xo *Border) Diagonal() *BorderDiagonal {
	return xo.diagonal
}

func (xo *Border) NewDiagonal() *BorderDiagonal {
	cxo := &BorderDiagonal{nameSpace: xo.nameSpace}
	xo.diagonal = cxo
	return cxo
}

func (xo *Border) DeleteDiagonal() {
	xo.diagonal = nil
}

func (xo *Border) Vertical() *BorderVertical {
	return xo.vertical
}

func (xo *Border) NewVertical() *BorderVertical {
	cxo := &BorderVertical{nameSpace: xo.nameSpace}
	xo.vertical = cxo
	return cxo
}

func (xo *Border) DeleteVertical() {
	xo.vertical = nil
}

func (xo *Border) Horizontal() *BorderHorizontal {
	return xo.horizontal
}

func (xo *Border) NewHorizontal() *BorderHorizontal {
	cxo := &BorderHorizontal{nameSpace: xo.nameSpace}
	xo.horizontal = cxo
	return cxo
}

func (xo *Border) DeleteHorizontal() {
	xo.horizontal = nil
}

func (xo *BorderLeft) Name() string {
	return BorderLeftTagName
}

func (xo *BorderLeft) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderLeft) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderLeft) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderLeft) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderLeft) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderLeft) RemoveAttribute(name xml.Name) {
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

func (xo *BorderLeft) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderLeft) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderLeft) GetStyle() string {
	name := xml.Name{Local: BorderLeftStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderLeft) SetStyle(value string) {
	name := xml.Name{Local: BorderLeftStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderLeft) RemoveStyle() {
	name := xml.Name{Local: BorderLeftStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderLeft) HasCharData() bool {
	return false
}

func (xo *BorderLeft) CharData() string {
	return ""
}

func (xo *BorderLeft) SetCharData(charData string) {
}

func (xo *BorderLeft) HasChildren() bool {
	return true
}

func (xo *BorderLeft) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderLeft) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderLeft) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderLeft) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderLeft) Color() *Color {
	return xo.color
}

func (xo *BorderLeft) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderLeft) DeleteColor() {
	xo.color = nil
}

func (xo *BorderRight) Name() string {
	return BorderRightTagName
}

func (xo *BorderRight) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderRight) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderRight) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderRight) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderRight) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderRight) RemoveAttribute(name xml.Name) {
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

func (xo *BorderRight) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderRight) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderRight) GetStyle() string {
	name := xml.Name{Local: BorderRightStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderRight) SetStyle(value string) {
	name := xml.Name{Local: BorderRightStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderRight) RemoveStyle() {
	name := xml.Name{Local: BorderRightStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderRight) HasCharData() bool {
	return false
}

func (xo *BorderRight) CharData() string {
	return ""
}

func (xo *BorderRight) SetCharData(charData string) {
}

func (xo *BorderRight) HasChildren() bool {
	return true
}

func (xo *BorderRight) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderRight) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderRight) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderRight) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderRight) Color() *Color {
	return xo.color
}

func (xo *BorderRight) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderRight) DeleteColor() {
	xo.color = nil
}

func (xo *BorderTop) Name() string {
	return BorderTopTagName
}

func (xo *BorderTop) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderTop) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderTop) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderTop) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderTop) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderTop) RemoveAttribute(name xml.Name) {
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

func (xo *BorderTop) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderTop) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderTop) GetStyle() string {
	name := xml.Name{Local: BorderTopStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderTop) SetStyle(value string) {
	name := xml.Name{Local: BorderTopStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderTop) RemoveStyle() {
	name := xml.Name{Local: BorderTopStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderTop) HasCharData() bool {
	return false
}

func (xo *BorderTop) CharData() string {
	return ""
}

func (xo *BorderTop) SetCharData(charData string) {
}

func (xo *BorderTop) HasChildren() bool {
	return true
}

func (xo *BorderTop) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderTop) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderTop) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderTop) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderTop) Color() *Color {
	return xo.color
}

func (xo *BorderTop) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderTop) DeleteColor() {
	xo.color = nil
}

func (xo *BorderBottom) Name() string {
	return BorderBottomTagName
}

func (xo *BorderBottom) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderBottom) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderBottom) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderBottom) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderBottom) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderBottom) RemoveAttribute(name xml.Name) {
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

func (xo *BorderBottom) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderBottom) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderBottom) GetStyle() string {
	name := xml.Name{Local: BorderBottomStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderBottom) SetStyle(value string) {
	name := xml.Name{Local: BorderBottomStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderBottom) RemoveStyle() {
	name := xml.Name{Local: BorderBottomStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderBottom) HasCharData() bool {
	return false
}

func (xo *BorderBottom) CharData() string {
	return ""
}

func (xo *BorderBottom) SetCharData(charData string) {
}

func (xo *BorderBottom) HasChildren() bool {
	return true
}

func (xo *BorderBottom) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderBottom) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderBottom) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderBottom) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderBottom) Color() *Color {
	return xo.color
}

func (xo *BorderBottom) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderBottom) DeleteColor() {
	xo.color = nil
}

func (xo *BorderDiagonal) Name() string {
	return BorderDiagonalTagName
}

func (xo *BorderDiagonal) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderDiagonal) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderDiagonal) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderDiagonal) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderDiagonal) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderDiagonal) RemoveAttribute(name xml.Name) {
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

func (xo *BorderDiagonal) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderDiagonal) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderDiagonal) GetStyle() string {
	name := xml.Name{Local: BorderDiagonalStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderDiagonal) SetStyle(value string) {
	name := xml.Name{Local: BorderDiagonalStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderDiagonal) RemoveStyle() {
	name := xml.Name{Local: BorderDiagonalStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderDiagonal) HasCharData() bool {
	return false
}

func (xo *BorderDiagonal) CharData() string {
	return ""
}

func (xo *BorderDiagonal) SetCharData(charData string) {
}

func (xo *BorderDiagonal) HasChildren() bool {
	return true
}

func (xo *BorderDiagonal) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderDiagonal) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderDiagonal) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderDiagonal) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderDiagonal) Color() *Color {
	return xo.color
}

func (xo *BorderDiagonal) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderDiagonal) DeleteColor() {
	xo.color = nil
}

func (xo *BorderVertical) Name() string {
	return BorderVerticalTagName
}

func (xo *BorderVertical) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderVertical) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderVertical) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderVertical) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderVertical) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderVertical) RemoveAttribute(name xml.Name) {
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

func (xo *BorderVertical) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderVertical) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderVertical) GetStyle() string {
	name := xml.Name{Local: BorderVerticalStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderVertical) SetStyle(value string) {
	name := xml.Name{Local: BorderVerticalStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderVertical) RemoveStyle() {
	name := xml.Name{Local: BorderVerticalStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderVertical) HasCharData() bool {
	return false
}

func (xo *BorderVertical) CharData() string {
	return ""
}

func (xo *BorderVertical) SetCharData(charData string) {
}

func (xo *BorderVertical) HasChildren() bool {
	return true
}

func (xo *BorderVertical) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderVertical) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderVertical) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderVertical) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderVertical) Color() *Color {
	return xo.color
}

func (xo *BorderVertical) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderVertical) DeleteColor() {
	xo.color = nil
}

func (xo *BorderHorizontal) Name() string {
	return BorderHorizontalTagName
}

func (xo *BorderHorizontal) NameSpace() string {
	return xo.nameSpace
}

func (xo *BorderHorizontal) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.color; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *BorderHorizontal) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *BorderHorizontal) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *BorderHorizontal) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *BorderHorizontal) RemoveAttribute(name xml.Name) {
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

func (xo *BorderHorizontal) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *BorderHorizontal) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *BorderHorizontal) GetStyle() string {
	name := xml.Name{Local: BorderHorizontalStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *BorderHorizontal) SetStyle(value string) {
	name := xml.Name{Local: BorderHorizontalStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *BorderHorizontal) RemoveStyle() {
	name := xml.Name{Local: BorderHorizontalStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *BorderHorizontal) HasCharData() bool {
	return false
}

func (xo *BorderHorizontal) CharData() string {
	return ""
}

func (xo *BorderHorizontal) SetCharData(charData string) {
}

func (xo *BorderHorizontal) HasChildren() bool {
	return true
}

func (xo *BorderHorizontal) ReadNamedChildren() []*NamedChannel {
	name0 := ColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.color != nil {
			ch0 <- xo.color
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *BorderHorizontal) Child(name string) Element {
	switch name {
	case ColorTagName:
		return xo.color
	}

	return nil
}

func (xo *BorderHorizontal) NewChild(name string) Element {
	switch name {
	case ColorTagName:
		xo.color = &Color{}
		return xo.color
	}

	return nil
}

func (xo *BorderHorizontal) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *BorderHorizontal) Color() *Color {
	return xo.color
}

func (xo *BorderHorizontal) NewColor() *Color {
	cxo := &Color{nameSpace: xo.nameSpace}
	xo.color = cxo
	return cxo
}

func (xo *BorderHorizontal) DeleteColor() {
	xo.color = nil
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

func (xo *ThemeFont) Name() string {
	return ThemeFontTagName
}

func (xo *ThemeFont) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeFont) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeFont) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeFont) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeFont) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeFont) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeFont) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeFont) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeFont) GetScript() string {
	name := xml.Name{Local: ThemeFontScriptAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeFont) SetScript(value string) {
	name := xml.Name{Local: ThemeFontScriptAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeFont) RemoveScript() {
	name := xml.Name{Local: ThemeFontScriptAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeFont) GetTypeface() string {
	name := xml.Name{Local: ThemeFontTypefaceAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeFont) SetTypeface(value string) {
	name := xml.Name{Local: ThemeFontTypefaceAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeFont) RemoveTypeface() {
	name := xml.Name{Local: ThemeFontTypefaceAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeFont) HasCharData() bool {
	return false
}

func (xo *ThemeFont) CharData() string {
	return ""
}

func (xo *ThemeFont) SetCharData(charData string) {
}

func (xo *ThemeFont) HasChildren() bool {
	return false
}

func (xo *ThemeFont) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeFont) Child(name string) Element {
	return nil
}

func (xo *ThemeFont) NewChild(name string) Element {
	return nil
}

func (xo *ThemeFont) NewAsyncChild(name string) (Element, func()) {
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
