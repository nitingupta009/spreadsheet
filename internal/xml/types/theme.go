package types

import (
	"encoding/xml"
)

type Theme struct {
	nameSpace         string
	attrs             []*xml.Attr
	themeElements     *ThemeThemeElements
	objectDefaults    *ThemeObjectDefaults
	extraClrSchemeLst *ThemeExtraClrSchemeLst
	custClrLst        *ThemeCustClrLst
	extLst            *ExtLst
}

type ThemeThemeElements struct {
	nameSpace  string
	attrs      []*xml.Attr
	clrScheme  *ThemeThemeElementsClrScheme
	fontScheme *ThemeThemeElementsFontScheme
	fmtScheme  *ThemeThemeElementsFmtScheme
	extLst     *ExtLst
}

type ThemeThemeElementsClrScheme struct {
	nameSpace string
	attrs     []*xml.Attr
	dk1       *ThemeThemeElementsClrSchemeDk1
	lt1       *ThemeThemeElementsClrSchemeLt1
	dk2       *ThemeThemeElementsClrSchemeDk2
	lt2       *ThemeThemeElementsClrSchemeLt2
	accent1   *ThemeThemeElementsClrSchemeAccent1
	accent2   *ThemeThemeElementsClrSchemeAccent2
	accent3   *ThemeThemeElementsClrSchemeAccent3
	accent4   *ThemeThemeElementsClrSchemeAccent4
	accent5   *ThemeThemeElementsClrSchemeAccent5
	accent6   *ThemeThemeElementsClrSchemeAccent6
	hlink     *ThemeThemeElementsClrSchemeHlink
	folHlink  *ThemeThemeElementsClrSchemeFolHlink
	extLst    *ExtLst
}

type ThemeThemeElementsClrSchemeDk1 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeLt1 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeDk2 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeLt2 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeAccent1 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeAccent2 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeAccent3 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeAccent4 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeAccent5 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeAccent6 struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeHlink struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsClrSchemeFolHlink struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFontScheme struct {
	nameSpace string
	attrs     []*xml.Attr
	majorFont *ThemeThemeElementsFontSchemeMajorFont
	minorFont *ThemeThemeElementsFontSchemeMinorFont
	extLst    *ExtLst
}

type ThemeThemeElementsFontSchemeMajorFont struct {
	nameSpace  string
	attrs      []*xml.Attr
	latin      *Latin
	ea         *Ea
	cs         *Cs
	themeFonts []*ThemeFont
	extLst     *ExtLst
}

type ThemeThemeElementsFontSchemeMinorFont struct {
	nameSpace  string
	attrs      []*xml.Attr
	latin      *Latin
	ea         *Ea
	cs         *Cs
	themeFonts []*ThemeFont
	extLst     *ExtLst
}

type ThemeThemeElementsFmtScheme struct {
	nameSpace      string
	attrs          []*xml.Attr
	fillStyleLst   *ThemeThemeElementsFmtSchemeFillStyleLst
	lnStyleLst     *ThemeThemeElementsFmtSchemeLnStyleLst
	effectStyleLst *ThemeThemeElementsFmtSchemeEffectStyleLst
	bgFillStyleLst *ThemeThemeElementsFmtSchemeBgFillStyleLst
}

type ThemeThemeElementsFmtSchemeFillStyleLst struct {
	nameSpace  string
	attrs      []*xml.Attr
	noFills    []*ThemeThemeElementsFmtSchemeFillStyleLstNoFill
	solidFills []*SolidFill
	gradFills  []*GradFill
	blipFills  []*ThemeThemeElementsFmtSchemeFillStyleLstBlipFill
	pattFills  []*PattFill
	grpFills   []*ThemeThemeElementsFmtSchemeFillStyleLstGrpFill
}

type ThemeThemeElementsFmtSchemeFillStyleLstNoFill struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFill struct {
	nameSpace string
	attrs     []*xml.Attr
	blip      *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip
	srcRect   *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect
	tile      *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile
	stretch   *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip struct {
	nameSpace    string
	attrs        []*xml.Attr
	alphaBiLevel *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel
	alphaCeiling *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling
	alphaFloor   *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor
	alphaInv     *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv
	alphaMod     *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod
	alphaModFix  *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix
	alphaRepl    *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl
	biLevel      *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel
	blur         *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur
	clrChange    *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange
	clrRepl      *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl
	duotone      *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone
	grayscl      *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl
	hsl          *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl
	lum          *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum
	tint         *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint
	extLst       *ExtLst
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange struct {
	nameSpace string
	attrs     []*xml.Attr
	clrFrom   *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom
	clrTo     *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone struct {
	nameSpace  string
	attrs      []*xml.Attr
	scrgbClrs  []*ScrgbClr
	srgbClrs   []*SrgbClr
	hslClrs    []*HslClr
	sysClrs    []*SysClr
	schemeClrs []*SchemeClr
	prstClrs   []*PrstClr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch struct {
	nameSpace string
	attrs     []*xml.Attr
	fillRect  *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect
}

type ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeFillStyleLstGrpFill struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLst struct {
	nameSpace string
	attrs     []*xml.Attr
	lns       []*ThemeThemeElementsFmtSchemeLnStyleLstLn
}

type ThemeThemeElementsFmtSchemeLnStyleLstLn struct {
	nameSpace string
	attrs     []*xml.Attr
	noFill    *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill
	solidFill *SolidFill
	gradFill  *GradFill
	pattFill  *PattFill
	prstDash  *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash
	custDash  *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash
	round     *ThemeThemeElementsFmtSchemeLnStyleLstLnRound
	bevel     *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel
	miter     *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter
	headEnd   *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd
	tailEnd   *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd
	extLst    *ExtLst
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash struct {
	nameSpace string
	attrs     []*xml.Attr
	dss       []*ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnRound struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnBevel struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnMiter struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeEffectStyleLst struct {
	nameSpace    string
	attrs        []*xml.Attr
	effectStyles []*ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle struct {
	nameSpace string
	attrs     []*xml.Attr
	effectLst *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst
	effectDag *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag
	scene3d   *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d
	sp3d      *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst struct {
	nameSpace  string
	attrs      []*xml.Attr
	blur       *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur
	glow       *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow
	innerShdw  *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw
	outerShdw  *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw
	prstShdw   *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw
	reflection *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection
	softEdge   *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLst struct {
	nameSpace  string
	attrs      []*xml.Attr
	noFills    []*ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill
	solidFills []*SolidFill
	gradFills  []*GradFill
	blipFills  []*ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill
	pattFills  []*PattFill
	grpFills   []*ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill struct {
	nameSpace string
	attrs     []*xml.Attr
	blip      *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip
	srcRect   *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect
	tile      *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile
	stretch   *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip struct {
	nameSpace    string
	attrs        []*xml.Attr
	alphaBiLevel *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel
	alphaCeiling *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling
	alphaFloor   *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor
	alphaInv     *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv
	alphaMod     *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod
	alphaModFix  *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix
	alphaRepl    *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl
	biLevel      *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel
	blur         *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur
	clrChange    *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange
	clrRepl      *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl
	duotone      *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone
	grayscl      *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl
	hsl          *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl
	lum          *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum
	tint         *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint
	extLst       *ExtLst
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange struct {
	nameSpace string
	attrs     []*xml.Attr
	clrFrom   *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom
	clrTo     *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl struct {
	nameSpace string
	attrs     []*xml.Attr
	scrgbClr  *ScrgbClr
	srgbClr   *SrgbClr
	hslClr    *HslClr
	sysClr    *SysClr
	schemeClr *SchemeClr
	prstClr   *PrstClr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone struct {
	nameSpace  string
	attrs      []*xml.Attr
	scrgbClrs  []*ScrgbClr
	srgbClrs   []*SrgbClr
	hslClrs    []*HslClr
	sysClrs    []*SysClr
	schemeClrs []*SchemeClr
	prstClrs   []*PrstClr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch struct {
	nameSpace string
	attrs     []*xml.Attr
	fillRect  *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeObjectDefaults struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeExtraClrSchemeLst struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ThemeCustClrLst struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	ThemeTagName                                                                                = "theme"
	ThemeNameAttrName                                                                           = "name"
	ThemeThemeElementsTagName                                                                   = "themeElements"
	ThemeThemeElementsClrSchemeTagName                                                          = "clrScheme"
	ThemeThemeElementsClrSchemeNameAttrName                                                     = "name"
	ThemeThemeElementsClrSchemeDk1TagName                                                       = "dk1"
	ThemeThemeElementsClrSchemeLt1TagName                                                       = "lt1"
	ThemeThemeElementsClrSchemeDk2TagName                                                       = "dk2"
	ThemeThemeElementsClrSchemeLt2TagName                                                       = "lt2"
	ThemeThemeElementsClrSchemeAccent1TagName                                                   = "accent1"
	ThemeThemeElementsClrSchemeAccent2TagName                                                   = "accent2"
	ThemeThemeElementsClrSchemeAccent3TagName                                                   = "accent3"
	ThemeThemeElementsClrSchemeAccent4TagName                                                   = "accent4"
	ThemeThemeElementsClrSchemeAccent5TagName                                                   = "accent5"
	ThemeThemeElementsClrSchemeAccent6TagName                                                   = "accent6"
	ThemeThemeElementsClrSchemeHlinkTagName                                                     = "hlink"
	ThemeThemeElementsClrSchemeFolHlinkTagName                                                  = "folHlink"
	ThemeThemeElementsFontSchemeTagName                                                         = "fontScheme"
	ThemeThemeElementsFontSchemeNameAttrName                                                    = "name"
	ThemeThemeElementsFontSchemeMajorFontTagName                                                = "majorFont"
	ThemeThemeElementsFontSchemeMinorFontTagName                                                = "minorFont"
	ThemeThemeElementsFmtSchemeTagName                                                          = "fmtScheme"
	ThemeThemeElementsFmtSchemeNameAttrName                                                     = "name"
	ThemeThemeElementsFmtSchemeFillStyleLstTagName                                              = "fillStyleLst"
	ThemeThemeElementsFmtSchemeFillStyleLstNoFillTagName                                        = "noFill"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTagName                                      = "blipFill"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillDpiAttrName                                  = "dpi"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillRotWithShapeAttrName                         = "rotWithShape"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTagName                                  = "blip"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipEmbedAttrName                            = "embed"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLinkAttrName                             = "link"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipCstateAttrName                           = "cstate"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelTagName                      = "alphaBiLevel"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName               = "thresh"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeilingTagName                      = "alphaCeiling"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloorTagName                        = "alphaFloor"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInvTagName                          = "alphaInv"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModTagName                          = "alphaMod"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixTagName                       = "alphaModFix"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixAmtAttrName                   = "amt"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplTagName                         = "alphaRepl"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplAAttrName                       = "a"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelTagName                           = "biLevel"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelThreshAttrName                    = "thresh"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurTagName                              = "blur"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurRadAttrName                          = "rad"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurGrowAttrName                         = "grow"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeTagName                         = "clrChange"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeUseAAttrName                    = "useA"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFromTagName                  = "clrFrom"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrToTagName                    = "clrTo"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrReplTagName                           = "clrRepl"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotoneTagName                           = "duotone"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGraysclTagName                           = "grayscl"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslTagName                               = "hsl"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslHueAttrName                           = "hue"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslSatAttrName                           = "sat"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslLumAttrName                           = "lum"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumTagName                               = "lum"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumBrightAttrName                        = "bright"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumContrastAttrName                      = "contrast"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintTagName                              = "tint"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintHueAttrName                          = "hue"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintAmtAttrName                          = "amt"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTagName                               = "srcRect"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectLAttrName                             = "l"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTAttrName                             = "t"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectRAttrName                             = "r"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectBAttrName                             = "b"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTagName                                  = "tile"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTxAttrName                               = "tx"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTyAttrName                               = "ty"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSxAttrName                               = "sx"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSyAttrName                               = "sy"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileFlipAttrName                             = "flip"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileAlgnAttrName                             = "algn"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchTagName                               = "stretch"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTagName                       = "fillRect"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectLAttrName                     = "l"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTAttrName                     = "t"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectRAttrName                     = "r"
	ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectBAttrName                     = "b"
	ThemeThemeElementsFmtSchemeFillStyleLstGrpFillTagName                                       = "grpFill"
	ThemeThemeElementsFmtSchemeLnStyleLstTagName                                                = "lnStyleLst"
	ThemeThemeElementsFmtSchemeLnStyleLstLnTagName                                              = "ln"
	ThemeThemeElementsFmtSchemeLnStyleLstLnWAttrName                                            = "w"
	ThemeThemeElementsFmtSchemeLnStyleLstLnCapAttrName                                          = "cap"
	ThemeThemeElementsFmtSchemeLnStyleLstLnCmpdAttrName                                         = "cmpd"
	ThemeThemeElementsFmtSchemeLnStyleLstLnAlgnAttrName                                         = "algn"
	ThemeThemeElementsFmtSchemeLnStyleLstLnNoFillTagName                                        = "noFill"
	ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashTagName                                      = "prstDash"
	ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashValAttrName                                  = "val"
	ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashTagName                                      = "custDash"
	ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsTagName                                    = "ds"
	ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsDAttrName                                  = "d"
	ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsSpAttrName                                 = "sp"
	ThemeThemeElementsFmtSchemeLnStyleLstLnRoundTagName                                         = "round"
	ThemeThemeElementsFmtSchemeLnStyleLstLnBevelTagName                                         = "bevel"
	ThemeThemeElementsFmtSchemeLnStyleLstLnMiterTagName                                         = "miter"
	ThemeThemeElementsFmtSchemeLnStyleLstLnMiterLimAttrName                                     = "lim"
	ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTagName                                       = "headEnd"
	ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTypeAttrName                                  = "type"
	ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndWAttrName                                     = "w"
	ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndLenAttrName                                   = "len"
	ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTagName                                       = "tailEnd"
	ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTypeAttrName                                  = "type"
	ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndWAttrName                                     = "w"
	ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndLenAttrName                                   = "len"
	ThemeThemeElementsFmtSchemeEffectStyleLstTagName                                            = "effectStyleLst"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleTagName                                 = "effectStyle"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstTagName                        = "effectLst"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurTagName                    = "blur"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurRadAttrName                = "rad"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurGrowAttrName               = "grow"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowTagName                    = "glow"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowRadAttrName                = "rad"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwTagName               = "innerShdw"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwBlurRadAttrName       = "blurRad"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDistAttrName          = "dist"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDirAttrName           = "dir"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwTagName               = "outerShdw"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwBlurRadAttrName       = "blurRad"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDistAttrName          = "dist"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDirAttrName           = "dir"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSxAttrName            = "sx"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSyAttrName            = "sy"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKxAttrName            = "kx"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKyAttrName            = "ky"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwAlgnAttrName          = "algn"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwRotWithShapeAttrName  = "rotWithShape"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwTagName                = "prstShdw"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwPrstAttrName           = "prst"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDistAttrName           = "dist"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDirAttrName            = "dir"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionTagName              = "reflection"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionBlurRadAttrName      = "blurRad"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStAAttrName          = "stA"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStPosAttrName        = "stPos"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndAAttrName         = "endA"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndPosAttrName       = "endPos"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDistAttrName         = "dist"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDirAttrName          = "dir"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionFadeDirAttrName      = "fadeDir"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSxAttrName           = "sx"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSyAttrName           = "sy"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKxAttrName           = "kx"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKyAttrName           = "ky"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionAlgnAttrName         = "algn"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionRotWithShapeAttrName = "rotWithShape"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeTagName                = "softEdge"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeRadAttrName            = "rad"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTagName                        = "effectDag"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTypeAttrName                   = "type"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagNameAttrName                   = "name"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3dTagName                          = "scene3d"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dTagName                             = "sp3d"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dZAttrName                           = "z"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dExtrusionHAttrName                  = "extrusionH"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dContourWAttrName                    = "contourW"
	ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dPrstMaterialAttrName                = "prstMaterial"
	ThemeThemeElementsFmtSchemeBgFillStyleLstTagName                                            = "bgFillStyleLst"
	ThemeThemeElementsFmtSchemeBgFillStyleLstNoFillTagName                                      = "noFill"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTagName                                    = "blipFill"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillDpiAttrName                                = "dpi"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillRotWithShapeAttrName                       = "rotWithShape"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTagName                                = "blip"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipEmbedAttrName                          = "embed"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLinkAttrName                           = "link"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipCstateAttrName                         = "cstate"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelTagName                    = "alphaBiLevel"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName             = "thresh"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeilingTagName                    = "alphaCeiling"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloorTagName                      = "alphaFloor"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInvTagName                        = "alphaInv"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModTagName                        = "alphaMod"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixTagName                     = "alphaModFix"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixAmtAttrName                 = "amt"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplTagName                       = "alphaRepl"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplAAttrName                     = "a"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelTagName                         = "biLevel"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelThreshAttrName                  = "thresh"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurTagName                            = "blur"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurRadAttrName                        = "rad"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurGrowAttrName                       = "grow"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeTagName                       = "clrChange"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeUseAAttrName                  = "useA"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFromTagName                = "clrFrom"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrToTagName                  = "clrTo"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrReplTagName                         = "clrRepl"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotoneTagName                         = "duotone"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGraysclTagName                         = "grayscl"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslTagName                             = "hsl"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslHueAttrName                         = "hue"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslSatAttrName                         = "sat"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslLumAttrName                         = "lum"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumTagName                             = "lum"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumBrightAttrName                      = "bright"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumContrastAttrName                    = "contrast"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintTagName                            = "tint"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintHueAttrName                        = "hue"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintAmtAttrName                        = "amt"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTagName                             = "srcRect"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectLAttrName                           = "l"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTAttrName                           = "t"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectRAttrName                           = "r"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectBAttrName                           = "b"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTagName                                = "tile"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTxAttrName                             = "tx"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTyAttrName                             = "ty"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSxAttrName                             = "sx"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSyAttrName                             = "sy"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileFlipAttrName                           = "flip"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileAlgnAttrName                           = "algn"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchTagName                             = "stretch"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTagName                     = "fillRect"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectLAttrName                   = "l"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTAttrName                   = "t"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectRAttrName                   = "r"
	ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectBAttrName                   = "b"
	ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFillTagName                                     = "grpFill"
	ThemeObjectDefaultsTagName                                                                  = "objectDefaults"
	ThemeExtraClrSchemeLstTagName                                                               = "extraClrSchemeLst"
	ThemeCustClrLstTagName                                                                      = "custClrLst"
)

func (xo *Theme) Name() string {
	return ThemeTagName
}

func (xo *Theme) NameSpace() string {
	return xo.nameSpace
}

func (xo *Theme) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.themeElements; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.objectDefaults; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extraClrSchemeLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.custClrLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Theme) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Theme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Theme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Theme) RemoveAttribute(name xml.Name) {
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

func (xo *Theme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Theme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Theme) GetName() string {
	name := xml.Name{Local: ThemeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *Theme) SetName(value string) {
	name := xml.Name{Local: ThemeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Theme) RemoveName() {
	name := xml.Name{Local: ThemeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Theme) HasCharData() bool {
	return false
}

func (xo *Theme) CharData() string {
	return ""
}

func (xo *Theme) SetCharData(charData string) {
}

func (xo *Theme) HasChildren() bool {
	return true
}

func (xo *Theme) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.themeElements != nil {
			ch0 <- xo.themeElements
		}
	}()

	name1 := ThemeObjectDefaultsTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.objectDefaults != nil {
			ch1 <- xo.objectDefaults
		}
	}()

	name2 := ThemeExtraClrSchemeLstTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.extraClrSchemeLst != nil {
			ch2 <- xo.extraClrSchemeLst
		}
	}()

	name3 := ThemeCustClrLstTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.custClrLst != nil {
			ch3 <- xo.custClrLst
		}
	}()

	name4 := ExtLstTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.extLst != nil {
			ch4 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
	}
}

func (xo *Theme) Child(name string) Element {
	switch name {
	case ThemeThemeElementsTagName:
		return xo.themeElements
	case ThemeObjectDefaultsTagName:
		return xo.objectDefaults
	case ThemeExtraClrSchemeLstTagName:
		return xo.extraClrSchemeLst
	case ThemeCustClrLstTagName:
		return xo.custClrLst
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *Theme) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsTagName:
		xo.themeElements = &ThemeThemeElements{}
		return xo.themeElements
	case ThemeObjectDefaultsTagName:
		xo.objectDefaults = &ThemeObjectDefaults{}
		return xo.objectDefaults
	case ThemeExtraClrSchemeLstTagName:
		xo.extraClrSchemeLst = &ThemeExtraClrSchemeLst{}
		return xo.extraClrSchemeLst
	case ThemeCustClrLstTagName:
		xo.custClrLst = &ThemeCustClrLst{}
		return xo.custClrLst
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *Theme) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Theme) ThemeElements() *ThemeThemeElements {
	return xo.themeElements
}

func (xo *Theme) NewThemeElements() *ThemeThemeElements {
	cxo := &ThemeThemeElements{nameSpace: xo.nameSpace}
	xo.themeElements = cxo
	return cxo
}

func (xo *Theme) DeleteThemeElements() {
	xo.themeElements = nil
}

func (xo *Theme) ObjectDefaults() *ThemeObjectDefaults {
	return xo.objectDefaults
}

func (xo *Theme) NewObjectDefaults() *ThemeObjectDefaults {
	cxo := &ThemeObjectDefaults{nameSpace: xo.nameSpace}
	xo.objectDefaults = cxo
	return cxo
}

func (xo *Theme) DeleteObjectDefaults() {
	xo.objectDefaults = nil
}

func (xo *Theme) ExtraClrSchemeLst() *ThemeExtraClrSchemeLst {
	return xo.extraClrSchemeLst
}

func (xo *Theme) NewExtraClrSchemeLst() *ThemeExtraClrSchemeLst {
	cxo := &ThemeExtraClrSchemeLst{nameSpace: xo.nameSpace}
	xo.extraClrSchemeLst = cxo
	return cxo
}

func (xo *Theme) DeleteExtraClrSchemeLst() {
	xo.extraClrSchemeLst = nil
}

func (xo *Theme) CustClrLst() *ThemeCustClrLst {
	return xo.custClrLst
}

func (xo *Theme) NewCustClrLst() *ThemeCustClrLst {
	cxo := &ThemeCustClrLst{nameSpace: xo.nameSpace}
	xo.custClrLst = cxo
	return cxo
}

func (xo *Theme) DeleteCustClrLst() {
	xo.custClrLst = nil
}

func (xo *Theme) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *Theme) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *Theme) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElements) Name() string {
	return ThemeThemeElementsTagName
}

func (xo *ThemeThemeElements) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElements) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.clrScheme; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fontScheme; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fmtScheme; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElements) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElements) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElements) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElements) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElements) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElements) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElements) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElements) CharData() string {
	return ""
}

func (xo *ThemeThemeElements) SetCharData(charData string) {
}

func (xo *ThemeThemeElements) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElements) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsClrSchemeTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.clrScheme != nil {
			ch0 <- xo.clrScheme
		}
	}()

	name1 := ThemeThemeElementsFontSchemeTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.fontScheme != nil {
			ch1 <- xo.fontScheme
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.fmtScheme != nil {
			ch2 <- xo.fmtScheme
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

func (xo *ThemeThemeElements) Child(name string) Element {
	switch name {
	case ThemeThemeElementsClrSchemeTagName:
		return xo.clrScheme
	case ThemeThemeElementsFontSchemeTagName:
		return xo.fontScheme
	case ThemeThemeElementsFmtSchemeTagName:
		return xo.fmtScheme
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElements) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsClrSchemeTagName:
		xo.clrScheme = &ThemeThemeElementsClrScheme{}
		return xo.clrScheme
	case ThemeThemeElementsFontSchemeTagName:
		xo.fontScheme = &ThemeThemeElementsFontScheme{}
		return xo.fontScheme
	case ThemeThemeElementsFmtSchemeTagName:
		xo.fmtScheme = &ThemeThemeElementsFmtScheme{}
		return xo.fmtScheme
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElements) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElements) ClrScheme() *ThemeThemeElementsClrScheme {
	return xo.clrScheme
}

func (xo *ThemeThemeElements) NewClrScheme() *ThemeThemeElementsClrScheme {
	cxo := &ThemeThemeElementsClrScheme{nameSpace: xo.nameSpace}
	xo.clrScheme = cxo
	return cxo
}

func (xo *ThemeThemeElements) DeleteClrScheme() {
	xo.clrScheme = nil
}

func (xo *ThemeThemeElements) FontScheme() *ThemeThemeElementsFontScheme {
	return xo.fontScheme
}

func (xo *ThemeThemeElements) NewFontScheme() *ThemeThemeElementsFontScheme {
	cxo := &ThemeThemeElementsFontScheme{nameSpace: xo.nameSpace}
	xo.fontScheme = cxo
	return cxo
}

func (xo *ThemeThemeElements) DeleteFontScheme() {
	xo.fontScheme = nil
}

func (xo *ThemeThemeElements) FmtScheme() *ThemeThemeElementsFmtScheme {
	return xo.fmtScheme
}

func (xo *ThemeThemeElements) NewFmtScheme() *ThemeThemeElementsFmtScheme {
	cxo := &ThemeThemeElementsFmtScheme{nameSpace: xo.nameSpace}
	xo.fmtScheme = cxo
	return cxo
}

func (xo *ThemeThemeElements) DeleteFmtScheme() {
	xo.fmtScheme = nil
}

func (xo *ThemeThemeElements) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElements) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElements) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsClrScheme) Name() string {
	return ThemeThemeElementsClrSchemeTagName
}

func (xo *ThemeThemeElementsClrScheme) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrScheme) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.dk1; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lt1; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.dk2; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lt2; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.accent1; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.accent2; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.accent3; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.accent4; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.accent5; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.accent6; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hlink; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.folHlink; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsClrScheme) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrScheme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrScheme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrScheme) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrScheme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrScheme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrScheme) GetName() string {
	name := xml.Name{Local: ThemeThemeElementsClrSchemeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsClrScheme) SetName(value string) {
	name := xml.Name{Local: ThemeThemeElementsClrSchemeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsClrScheme) RemoveName() {
	name := xml.Name{Local: ThemeThemeElementsClrSchemeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsClrScheme) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrScheme) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrScheme) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrScheme) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrScheme) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsClrSchemeDk1TagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.dk1 != nil {
			ch0 <- xo.dk1
		}
	}()

	name1 := ThemeThemeElementsClrSchemeLt1TagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.lt1 != nil {
			ch1 <- xo.lt1
		}
	}()

	name2 := ThemeThemeElementsClrSchemeDk2TagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.dk2 != nil {
			ch2 <- xo.dk2
		}
	}()

	name3 := ThemeThemeElementsClrSchemeLt2TagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.lt2 != nil {
			ch3 <- xo.lt2
		}
	}()

	name4 := ThemeThemeElementsClrSchemeAccent1TagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.accent1 != nil {
			ch4 <- xo.accent1
		}
	}()

	name5 := ThemeThemeElementsClrSchemeAccent2TagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.accent2 != nil {
			ch5 <- xo.accent2
		}
	}()

	name6 := ThemeThemeElementsClrSchemeAccent3TagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.accent3 != nil {
			ch6 <- xo.accent3
		}
	}()

	name7 := ThemeThemeElementsClrSchemeAccent4TagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.accent4 != nil {
			ch7 <- xo.accent4
		}
	}()

	name8 := ThemeThemeElementsClrSchemeAccent5TagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.accent5 != nil {
			ch8 <- xo.accent5
		}
	}()

	name9 := ThemeThemeElementsClrSchemeAccent6TagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.accent6 != nil {
			ch9 <- xo.accent6
		}
	}()

	name10 := ThemeThemeElementsClrSchemeHlinkTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.hlink != nil {
			ch10 <- xo.hlink
		}
	}()

	name11 := ThemeThemeElementsClrSchemeFolHlinkTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.folHlink != nil {
			ch11 <- xo.folHlink
		}
	}()

	name12 := ExtLstTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.extLst != nil {
			ch12 <- xo.extLst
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
	}
}

func (xo *ThemeThemeElementsClrScheme) Child(name string) Element {
	switch name {
	case ThemeThemeElementsClrSchemeDk1TagName:
		return xo.dk1
	case ThemeThemeElementsClrSchemeLt1TagName:
		return xo.lt1
	case ThemeThemeElementsClrSchemeDk2TagName:
		return xo.dk2
	case ThemeThemeElementsClrSchemeLt2TagName:
		return xo.lt2
	case ThemeThemeElementsClrSchemeAccent1TagName:
		return xo.accent1
	case ThemeThemeElementsClrSchemeAccent2TagName:
		return xo.accent2
	case ThemeThemeElementsClrSchemeAccent3TagName:
		return xo.accent3
	case ThemeThemeElementsClrSchemeAccent4TagName:
		return xo.accent4
	case ThemeThemeElementsClrSchemeAccent5TagName:
		return xo.accent5
	case ThemeThemeElementsClrSchemeAccent6TagName:
		return xo.accent6
	case ThemeThemeElementsClrSchemeHlinkTagName:
		return xo.hlink
	case ThemeThemeElementsClrSchemeFolHlinkTagName:
		return xo.folHlink
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsClrScheme) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsClrSchemeDk1TagName:
		xo.dk1 = &ThemeThemeElementsClrSchemeDk1{}
		return xo.dk1
	case ThemeThemeElementsClrSchemeLt1TagName:
		xo.lt1 = &ThemeThemeElementsClrSchemeLt1{}
		return xo.lt1
	case ThemeThemeElementsClrSchemeDk2TagName:
		xo.dk2 = &ThemeThemeElementsClrSchemeDk2{}
		return xo.dk2
	case ThemeThemeElementsClrSchemeLt2TagName:
		xo.lt2 = &ThemeThemeElementsClrSchemeLt2{}
		return xo.lt2
	case ThemeThemeElementsClrSchemeAccent1TagName:
		xo.accent1 = &ThemeThemeElementsClrSchemeAccent1{}
		return xo.accent1
	case ThemeThemeElementsClrSchemeAccent2TagName:
		xo.accent2 = &ThemeThemeElementsClrSchemeAccent2{}
		return xo.accent2
	case ThemeThemeElementsClrSchemeAccent3TagName:
		xo.accent3 = &ThemeThemeElementsClrSchemeAccent3{}
		return xo.accent3
	case ThemeThemeElementsClrSchemeAccent4TagName:
		xo.accent4 = &ThemeThemeElementsClrSchemeAccent4{}
		return xo.accent4
	case ThemeThemeElementsClrSchemeAccent5TagName:
		xo.accent5 = &ThemeThemeElementsClrSchemeAccent5{}
		return xo.accent5
	case ThemeThemeElementsClrSchemeAccent6TagName:
		xo.accent6 = &ThemeThemeElementsClrSchemeAccent6{}
		return xo.accent6
	case ThemeThemeElementsClrSchemeHlinkTagName:
		xo.hlink = &ThemeThemeElementsClrSchemeHlink{}
		return xo.hlink
	case ThemeThemeElementsClrSchemeFolHlinkTagName:
		xo.folHlink = &ThemeThemeElementsClrSchemeFolHlink{}
		return xo.folHlink
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsClrScheme) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrScheme) Dk1() *ThemeThemeElementsClrSchemeDk1 {
	return xo.dk1
}

func (xo *ThemeThemeElementsClrScheme) NewDk1() *ThemeThemeElementsClrSchemeDk1 {
	cxo := &ThemeThemeElementsClrSchemeDk1{nameSpace: xo.nameSpace}
	xo.dk1 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteDk1() {
	xo.dk1 = nil
}

func (xo *ThemeThemeElementsClrScheme) Lt1() *ThemeThemeElementsClrSchemeLt1 {
	return xo.lt1
}

func (xo *ThemeThemeElementsClrScheme) NewLt1() *ThemeThemeElementsClrSchemeLt1 {
	cxo := &ThemeThemeElementsClrSchemeLt1{nameSpace: xo.nameSpace}
	xo.lt1 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteLt1() {
	xo.lt1 = nil
}

func (xo *ThemeThemeElementsClrScheme) Dk2() *ThemeThemeElementsClrSchemeDk2 {
	return xo.dk2
}

func (xo *ThemeThemeElementsClrScheme) NewDk2() *ThemeThemeElementsClrSchemeDk2 {
	cxo := &ThemeThemeElementsClrSchemeDk2{nameSpace: xo.nameSpace}
	xo.dk2 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteDk2() {
	xo.dk2 = nil
}

func (xo *ThemeThemeElementsClrScheme) Lt2() *ThemeThemeElementsClrSchemeLt2 {
	return xo.lt2
}

func (xo *ThemeThemeElementsClrScheme) NewLt2() *ThemeThemeElementsClrSchemeLt2 {
	cxo := &ThemeThemeElementsClrSchemeLt2{nameSpace: xo.nameSpace}
	xo.lt2 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteLt2() {
	xo.lt2 = nil
}

func (xo *ThemeThemeElementsClrScheme) Accent1() *ThemeThemeElementsClrSchemeAccent1 {
	return xo.accent1
}

func (xo *ThemeThemeElementsClrScheme) NewAccent1() *ThemeThemeElementsClrSchemeAccent1 {
	cxo := &ThemeThemeElementsClrSchemeAccent1{nameSpace: xo.nameSpace}
	xo.accent1 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteAccent1() {
	xo.accent1 = nil
}

func (xo *ThemeThemeElementsClrScheme) Accent2() *ThemeThemeElementsClrSchemeAccent2 {
	return xo.accent2
}

func (xo *ThemeThemeElementsClrScheme) NewAccent2() *ThemeThemeElementsClrSchemeAccent2 {
	cxo := &ThemeThemeElementsClrSchemeAccent2{nameSpace: xo.nameSpace}
	xo.accent2 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteAccent2() {
	xo.accent2 = nil
}

func (xo *ThemeThemeElementsClrScheme) Accent3() *ThemeThemeElementsClrSchemeAccent3 {
	return xo.accent3
}

func (xo *ThemeThemeElementsClrScheme) NewAccent3() *ThemeThemeElementsClrSchemeAccent3 {
	cxo := &ThemeThemeElementsClrSchemeAccent3{nameSpace: xo.nameSpace}
	xo.accent3 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteAccent3() {
	xo.accent3 = nil
}

func (xo *ThemeThemeElementsClrScheme) Accent4() *ThemeThemeElementsClrSchemeAccent4 {
	return xo.accent4
}

func (xo *ThemeThemeElementsClrScheme) NewAccent4() *ThemeThemeElementsClrSchemeAccent4 {
	cxo := &ThemeThemeElementsClrSchemeAccent4{nameSpace: xo.nameSpace}
	xo.accent4 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteAccent4() {
	xo.accent4 = nil
}

func (xo *ThemeThemeElementsClrScheme) Accent5() *ThemeThemeElementsClrSchemeAccent5 {
	return xo.accent5
}

func (xo *ThemeThemeElementsClrScheme) NewAccent5() *ThemeThemeElementsClrSchemeAccent5 {
	cxo := &ThemeThemeElementsClrSchemeAccent5{nameSpace: xo.nameSpace}
	xo.accent5 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteAccent5() {
	xo.accent5 = nil
}

func (xo *ThemeThemeElementsClrScheme) Accent6() *ThemeThemeElementsClrSchemeAccent6 {
	return xo.accent6
}

func (xo *ThemeThemeElementsClrScheme) NewAccent6() *ThemeThemeElementsClrSchemeAccent6 {
	cxo := &ThemeThemeElementsClrSchemeAccent6{nameSpace: xo.nameSpace}
	xo.accent6 = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteAccent6() {
	xo.accent6 = nil
}

func (xo *ThemeThemeElementsClrScheme) Hlink() *ThemeThemeElementsClrSchemeHlink {
	return xo.hlink
}

func (xo *ThemeThemeElementsClrScheme) NewHlink() *ThemeThemeElementsClrSchemeHlink {
	cxo := &ThemeThemeElementsClrSchemeHlink{nameSpace: xo.nameSpace}
	xo.hlink = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteHlink() {
	xo.hlink = nil
}

func (xo *ThemeThemeElementsClrScheme) FolHlink() *ThemeThemeElementsClrSchemeFolHlink {
	return xo.folHlink
}

func (xo *ThemeThemeElementsClrScheme) NewFolHlink() *ThemeThemeElementsClrSchemeFolHlink {
	cxo := &ThemeThemeElementsClrSchemeFolHlink{nameSpace: xo.nameSpace}
	xo.folHlink = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteFolHlink() {
	xo.folHlink = nil
}

func (xo *ThemeThemeElementsClrScheme) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsClrScheme) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrScheme) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) Name() string {
	return ThemeThemeElementsClrSchemeDk1TagName
}

func (xo *ThemeThemeElementsClrSchemeDk1) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeDk1) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeDk1) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeDk1) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeDk1) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeDk1) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeDk1) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeDk1) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeDk1) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeDk1) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeDk1) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeDk1) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeDk1) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeDk1) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeDk1) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeDk1) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeDk1) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk1) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeDk1) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk1) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeDk1) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk1) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeDk1) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk1) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeDk1) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk1) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk1) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeDk1) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk1) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) Name() string {
	return ThemeThemeElementsClrSchemeLt1TagName
}

func (xo *ThemeThemeElementsClrSchemeLt1) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeLt1) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeLt1) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeLt1) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeLt1) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeLt1) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeLt1) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeLt1) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeLt1) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeLt1) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeLt1) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeLt1) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeLt1) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeLt1) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeLt1) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeLt1) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeLt1) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt1) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeLt1) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt1) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeLt1) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt1) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeLt1) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt1) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeLt1) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt1) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt1) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeLt1) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt1) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) Name() string {
	return ThemeThemeElementsClrSchemeDk2TagName
}

func (xo *ThemeThemeElementsClrSchemeDk2) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeDk2) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeDk2) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeDk2) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeDk2) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeDk2) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeDk2) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeDk2) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeDk2) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeDk2) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeDk2) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeDk2) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeDk2) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeDk2) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeDk2) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeDk2) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeDk2) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk2) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeDk2) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk2) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeDk2) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk2) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeDk2) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk2) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeDk2) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk2) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeDk2) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeDk2) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeDk2) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) Name() string {
	return ThemeThemeElementsClrSchemeLt2TagName
}

func (xo *ThemeThemeElementsClrSchemeLt2) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeLt2) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeLt2) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeLt2) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeLt2) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeLt2) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeLt2) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeLt2) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeLt2) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeLt2) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeLt2) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeLt2) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeLt2) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeLt2) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeLt2) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeLt2) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeLt2) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt2) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeLt2) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt2) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeLt2) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt2) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeLt2) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt2) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeLt2) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt2) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeLt2) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeLt2) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeLt2) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) Name() string {
	return ThemeThemeElementsClrSchemeAccent1TagName
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeAccent1) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeAccent1) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeAccent1) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeAccent1) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent1) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeAccent1) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeAccent1) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeAccent1) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeAccent1) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent1) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent1) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent1) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent1) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent1) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent1) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent1) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent1) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeAccent1) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent1) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) Name() string {
	return ThemeThemeElementsClrSchemeAccent2TagName
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeAccent2) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeAccent2) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeAccent2) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeAccent2) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent2) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeAccent2) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeAccent2) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeAccent2) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeAccent2) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent2) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent2) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent2) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent2) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent2) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent2) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent2) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent2) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeAccent2) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent2) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) Name() string {
	return ThemeThemeElementsClrSchemeAccent3TagName
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeAccent3) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeAccent3) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeAccent3) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeAccent3) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent3) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeAccent3) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeAccent3) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeAccent3) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeAccent3) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent3) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent3) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent3) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent3) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent3) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent3) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent3) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent3) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeAccent3) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent3) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) Name() string {
	return ThemeThemeElementsClrSchemeAccent4TagName
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeAccent4) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeAccent4) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeAccent4) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeAccent4) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent4) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeAccent4) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeAccent4) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeAccent4) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeAccent4) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent4) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent4) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent4) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent4) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent4) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent4) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent4) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent4) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeAccent4) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent4) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) Name() string {
	return ThemeThemeElementsClrSchemeAccent5TagName
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeAccent5) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeAccent5) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeAccent5) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeAccent5) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent5) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeAccent5) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeAccent5) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeAccent5) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeAccent5) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent5) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent5) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent5) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent5) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent5) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent5) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent5) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent5) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeAccent5) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent5) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) Name() string {
	return ThemeThemeElementsClrSchemeAccent6TagName
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeAccent6) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeAccent6) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeAccent6) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeAccent6) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeAccent6) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeAccent6) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeAccent6) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeAccent6) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeAccent6) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent6) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeAccent6) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent6) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent6) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent6) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent6) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent6) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeAccent6) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeAccent6) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeAccent6) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) Name() string {
	return ThemeThemeElementsClrSchemeHlinkTagName
}

func (xo *ThemeThemeElementsClrSchemeHlink) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeHlink) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeHlink) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeHlink) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeHlink) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeHlink) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeHlink) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeHlink) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeHlink) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeHlink) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeHlink) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeHlink) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeHlink) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeHlink) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeHlink) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeHlink) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeHlink) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeHlink) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeHlink) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeHlink) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeHlink) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeHlink) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeHlink) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeHlink) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeHlink) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeHlink) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeHlink) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeHlink) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeHlink) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) Name() string {
	return ThemeThemeElementsClrSchemeFolHlinkTagName
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsClrSchemeFolHlink) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsClrSchemeFolHlink) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsClrSchemeFolHlink) Child(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsClrSchemeFolHlink) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFontScheme) Name() string {
	return ThemeThemeElementsFontSchemeTagName
}

func (xo *ThemeThemeElementsFontScheme) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFontScheme) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.majorFont; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.minorFont; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFontScheme) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFontScheme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFontScheme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFontScheme) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFontScheme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFontScheme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFontScheme) GetName() string {
	name := xml.Name{Local: ThemeThemeElementsFontSchemeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFontScheme) SetName(value string) {
	name := xml.Name{Local: ThemeThemeElementsFontSchemeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFontScheme) RemoveName() {
	name := xml.Name{Local: ThemeThemeElementsFontSchemeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFontScheme) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFontScheme) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFontScheme) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFontScheme) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFontScheme) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFontSchemeMajorFontTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.majorFont != nil {
			ch0 <- xo.majorFont
		}
	}()

	name1 := ThemeThemeElementsFontSchemeMinorFontTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.minorFont != nil {
			ch1 <- xo.minorFont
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

func (xo *ThemeThemeElementsFontScheme) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFontSchemeMajorFontTagName:
		return xo.majorFont
	case ThemeThemeElementsFontSchemeMinorFontTagName:
		return xo.minorFont
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFontScheme) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFontSchemeMajorFontTagName:
		xo.majorFont = &ThemeThemeElementsFontSchemeMajorFont{}
		return xo.majorFont
	case ThemeThemeElementsFontSchemeMinorFontTagName:
		xo.minorFont = &ThemeThemeElementsFontSchemeMinorFont{}
		return xo.minorFont
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFontScheme) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFontScheme) MajorFont() *ThemeThemeElementsFontSchemeMajorFont {
	return xo.majorFont
}

func (xo *ThemeThemeElementsFontScheme) NewMajorFont() *ThemeThemeElementsFontSchemeMajorFont {
	cxo := &ThemeThemeElementsFontSchemeMajorFont{nameSpace: xo.nameSpace}
	xo.majorFont = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontScheme) DeleteMajorFont() {
	xo.majorFont = nil
}

func (xo *ThemeThemeElementsFontScheme) MinorFont() *ThemeThemeElementsFontSchemeMinorFont {
	return xo.minorFont
}

func (xo *ThemeThemeElementsFontScheme) NewMinorFont() *ThemeThemeElementsFontSchemeMinorFont {
	cxo := &ThemeThemeElementsFontSchemeMinorFont{nameSpace: xo.nameSpace}
	xo.minorFont = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontScheme) DeleteMinorFont() {
	xo.minorFont = nil
}

func (xo *ThemeThemeElementsFontScheme) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsFontScheme) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontScheme) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) Name() string {
	return ThemeThemeElementsFontSchemeMajorFontTagName
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.latin; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.ea; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.cs; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.themeFonts {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFontSchemeMajorFont) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) ReadNamedChildren() []*NamedChannel {
	name0 := LatinTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.latin != nil {
			ch0 <- xo.latin
		}
	}()

	name1 := EaTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.ea != nil {
			ch1 <- xo.ea
		}
	}()

	name2 := CsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.cs != nil {
			ch2 <- xo.cs
		}
	}()

	name3 := ThemeFontTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		for _, cxo := range xo.themeFonts {
			ch3 <- cxo
		}
	}()

	name4 := ExtLstTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.extLst != nil {
			ch4 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
	}
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) Child(name string) Element {
	switch name {
	case LatinTagName:
		return xo.latin
	case EaTagName:
		return xo.ea
	case CsTagName:
		return xo.cs
	case ThemeFontTagName:
		if len(xo.themeFonts) > 0 {
			return xo.themeFonts[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewChild(name string) Element {
	switch name {
	case LatinTagName:
		xo.latin = &Latin{}
		return xo.latin
	case EaTagName:
		xo.ea = &Ea{}
		return xo.ea
	case CsTagName:
		xo.cs = &Cs{}
		return xo.cs
	case ThemeFontTagName:
		cxo := &ThemeFont{}
		xo.themeFonts = append(xo.themeFonts, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) Latin() *Latin {
	return xo.latin
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewLatin() *Latin {
	cxo := &Latin{nameSpace: xo.nameSpace}
	xo.latin = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) DeleteLatin() {
	xo.latin = nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) Ea() *Ea {
	return xo.ea
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewEa() *Ea {
	cxo := &Ea{nameSpace: xo.nameSpace}
	xo.ea = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) DeleteEa() {
	xo.ea = nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) Cs() *Cs {
	return xo.cs
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewCs() *Cs {
	cxo := &Cs{nameSpace: xo.nameSpace}
	xo.cs = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) DeleteCs() {
	xo.cs = nil
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) ThemeFonts() []*ThemeFont {
	return xo.themeFonts
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewThemeFont() *ThemeFont {
	cxo := &ThemeFont{nameSpace: xo.nameSpace}
	xo.themeFonts = append(xo.themeFonts, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) UpdateThemeFonts(cxos []*ThemeFont) {
	xo.themeFonts = cxos
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMajorFont) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) Name() string {
	return ThemeThemeElementsFontSchemeMinorFontTagName
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.latin; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.ea; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.cs; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.themeFonts {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFontSchemeMinorFont) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) ReadNamedChildren() []*NamedChannel {
	name0 := LatinTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.latin != nil {
			ch0 <- xo.latin
		}
	}()

	name1 := EaTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.ea != nil {
			ch1 <- xo.ea
		}
	}()

	name2 := CsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.cs != nil {
			ch2 <- xo.cs
		}
	}()

	name3 := ThemeFontTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		for _, cxo := range xo.themeFonts {
			ch3 <- cxo
		}
	}()

	name4 := ExtLstTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.extLst != nil {
			ch4 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
	}
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) Child(name string) Element {
	switch name {
	case LatinTagName:
		return xo.latin
	case EaTagName:
		return xo.ea
	case CsTagName:
		return xo.cs
	case ThemeFontTagName:
		if len(xo.themeFonts) > 0 {
			return xo.themeFonts[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewChild(name string) Element {
	switch name {
	case LatinTagName:
		xo.latin = &Latin{}
		return xo.latin
	case EaTagName:
		xo.ea = &Ea{}
		return xo.ea
	case CsTagName:
		xo.cs = &Cs{}
		return xo.cs
	case ThemeFontTagName:
		cxo := &ThemeFont{}
		xo.themeFonts = append(xo.themeFonts, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) Latin() *Latin {
	return xo.latin
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewLatin() *Latin {
	cxo := &Latin{nameSpace: xo.nameSpace}
	xo.latin = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) DeleteLatin() {
	xo.latin = nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) Ea() *Ea {
	return xo.ea
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewEa() *Ea {
	cxo := &Ea{nameSpace: xo.nameSpace}
	xo.ea = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) DeleteEa() {
	xo.ea = nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) Cs() *Cs {
	return xo.cs
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewCs() *Cs {
	cxo := &Cs{nameSpace: xo.nameSpace}
	xo.cs = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) DeleteCs() {
	xo.cs = nil
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) ThemeFonts() []*ThemeFont {
	return xo.themeFonts
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewThemeFont() *ThemeFont {
	cxo := &ThemeFont{nameSpace: xo.nameSpace}
	xo.themeFonts = append(xo.themeFonts, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) UpdateThemeFonts(cxos []*ThemeFont) {
	xo.themeFonts = cxos
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFontSchemeMinorFont) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsFmtScheme) Name() string {
	return ThemeThemeElementsFmtSchemeTagName
}

func (xo *ThemeThemeElementsFmtScheme) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtScheme) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.fillStyleLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lnStyleLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.effectStyleLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.bgFillStyleLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtScheme) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtScheme) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtScheme) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtScheme) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtScheme) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtScheme) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtScheme) GetName() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtScheme) SetName(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtScheme) RemoveName() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtScheme) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtScheme) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtScheme) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtScheme) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtScheme) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeFillStyleLstTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fillStyleLst != nil {
			ch0 <- xo.fillStyleLst
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeLnStyleLstTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.lnStyleLst != nil {
			ch1 <- xo.lnStyleLst
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeEffectStyleLstTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.effectStyleLst != nil {
			ch2 <- xo.effectStyleLst
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeBgFillStyleLstTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.bgFillStyleLst != nil {
			ch3 <- xo.bgFillStyleLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *ThemeThemeElementsFmtScheme) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstTagName:
		return xo.fillStyleLst
	case ThemeThemeElementsFmtSchemeLnStyleLstTagName:
		return xo.lnStyleLst
	case ThemeThemeElementsFmtSchemeEffectStyleLstTagName:
		return xo.effectStyleLst
	case ThemeThemeElementsFmtSchemeBgFillStyleLstTagName:
		return xo.bgFillStyleLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtScheme) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstTagName:
		xo.fillStyleLst = &ThemeThemeElementsFmtSchemeFillStyleLst{}
		return xo.fillStyleLst
	case ThemeThemeElementsFmtSchemeLnStyleLstTagName:
		xo.lnStyleLst = &ThemeThemeElementsFmtSchemeLnStyleLst{}
		return xo.lnStyleLst
	case ThemeThemeElementsFmtSchemeEffectStyleLstTagName:
		xo.effectStyleLst = &ThemeThemeElementsFmtSchemeEffectStyleLst{}
		return xo.effectStyleLst
	case ThemeThemeElementsFmtSchemeBgFillStyleLstTagName:
		xo.bgFillStyleLst = &ThemeThemeElementsFmtSchemeBgFillStyleLst{}
		return xo.bgFillStyleLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtScheme) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtScheme) FillStyleLst() *ThemeThemeElementsFmtSchemeFillStyleLst {
	return xo.fillStyleLst
}

func (xo *ThemeThemeElementsFmtScheme) NewFillStyleLst() *ThemeThemeElementsFmtSchemeFillStyleLst {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLst{nameSpace: xo.nameSpace}
	xo.fillStyleLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtScheme) DeleteFillStyleLst() {
	xo.fillStyleLst = nil
}

func (xo *ThemeThemeElementsFmtScheme) LnStyleLst() *ThemeThemeElementsFmtSchemeLnStyleLst {
	return xo.lnStyleLst
}

func (xo *ThemeThemeElementsFmtScheme) NewLnStyleLst() *ThemeThemeElementsFmtSchemeLnStyleLst {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLst{nameSpace: xo.nameSpace}
	xo.lnStyleLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtScheme) DeleteLnStyleLst() {
	xo.lnStyleLst = nil
}

func (xo *ThemeThemeElementsFmtScheme) EffectStyleLst() *ThemeThemeElementsFmtSchemeEffectStyleLst {
	return xo.effectStyleLst
}

func (xo *ThemeThemeElementsFmtScheme) NewEffectStyleLst() *ThemeThemeElementsFmtSchemeEffectStyleLst {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLst{nameSpace: xo.nameSpace}
	xo.effectStyleLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtScheme) DeleteEffectStyleLst() {
	xo.effectStyleLst = nil
}

func (xo *ThemeThemeElementsFmtScheme) BgFillStyleLst() *ThemeThemeElementsFmtSchemeBgFillStyleLst {
	return xo.bgFillStyleLst
}

func (xo *ThemeThemeElementsFmtScheme) NewBgFillStyleLst() *ThemeThemeElementsFmtSchemeBgFillStyleLst {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLst{nameSpace: xo.nameSpace}
	xo.bgFillStyleLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtScheme) DeleteBgFillStyleLst() {
	xo.bgFillStyleLst = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.noFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.solidFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.gradFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.blipFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.pattFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.grpFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeFillStyleLstNoFillTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.noFills {
			ch0 <- cxo
		}
	}()

	name1 := SolidFillTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.solidFills {
			ch1 <- cxo
		}
	}()

	name2 := GradFillTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.gradFills {
			ch2 <- cxo
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		for _, cxo := range xo.blipFills {
			ch3 <- cxo
		}
	}()

	name4 := PattFillTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		for _, cxo := range xo.pattFills {
			ch4 <- cxo
		}
	}()

	name5 := ThemeThemeElementsFmtSchemeFillStyleLstGrpFillTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		for _, cxo := range xo.grpFills {
			ch5 <- cxo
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstNoFillTagName:
		if len(xo.noFills) > 0 {
			return xo.noFills[0]
		}
	case SolidFillTagName:
		if len(xo.solidFills) > 0 {
			return xo.solidFills[0]
		}
	case GradFillTagName:
		if len(xo.gradFills) > 0 {
			return xo.gradFills[0]
		}
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTagName:
		if len(xo.blipFills) > 0 {
			return xo.blipFills[0]
		}
	case PattFillTagName:
		if len(xo.pattFills) > 0 {
			return xo.pattFills[0]
		}
	case ThemeThemeElementsFmtSchemeFillStyleLstGrpFillTagName:
		if len(xo.grpFills) > 0 {
			return xo.grpFills[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstNoFillTagName:
		cxo := &ThemeThemeElementsFmtSchemeFillStyleLstNoFill{}
		xo.noFills = append(xo.noFills, cxo)
		return cxo
	case SolidFillTagName:
		cxo := &SolidFill{}
		xo.solidFills = append(xo.solidFills, cxo)
		return cxo
	case GradFillTagName:
		cxo := &GradFill{}
		xo.gradFills = append(xo.gradFills, cxo)
		return cxo
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTagName:
		cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFill{}
		xo.blipFills = append(xo.blipFills, cxo)
		return cxo
	case PattFillTagName:
		cxo := &PattFill{}
		xo.pattFills = append(xo.pattFills, cxo)
		return cxo
	case ThemeThemeElementsFmtSchemeFillStyleLstGrpFillTagName:
		cxo := &ThemeThemeElementsFmtSchemeFillStyleLstGrpFill{}
		xo.grpFills = append(xo.grpFills, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NoFills() []*ThemeThemeElementsFmtSchemeFillStyleLstNoFill {
	return xo.noFills
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewNoFill() *ThemeThemeElementsFmtSchemeFillStyleLstNoFill {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstNoFill{nameSpace: xo.nameSpace}
	xo.noFills = append(xo.noFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) UpdateNoFills(cxos []*ThemeThemeElementsFmtSchemeFillStyleLstNoFill) {
	xo.noFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) SolidFills() []*SolidFill {
	return xo.solidFills
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewSolidFill() *SolidFill {
	cxo := &SolidFill{nameSpace: xo.nameSpace}
	xo.solidFills = append(xo.solidFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) UpdateSolidFills(cxos []*SolidFill) {
	xo.solidFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) GradFills() []*GradFill {
	return xo.gradFills
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewGradFill() *GradFill {
	cxo := &GradFill{nameSpace: xo.nameSpace}
	xo.gradFills = append(xo.gradFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) UpdateGradFills(cxos []*GradFill) {
	xo.gradFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) BlipFills() []*ThemeThemeElementsFmtSchemeFillStyleLstBlipFill {
	return xo.blipFills
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewBlipFill() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFill{nameSpace: xo.nameSpace}
	xo.blipFills = append(xo.blipFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) UpdateBlipFills(cxos []*ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) {
	xo.blipFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) PattFills() []*PattFill {
	return xo.pattFills
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewPattFill() *PattFill {
	cxo := &PattFill{nameSpace: xo.nameSpace}
	xo.pattFills = append(xo.pattFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) UpdatePattFills(cxos []*PattFill) {
	xo.pattFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) GrpFills() []*ThemeThemeElementsFmtSchemeFillStyleLstGrpFill {
	return xo.grpFills
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) NewGrpFill() *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstGrpFill{nameSpace: xo.nameSpace}
	xo.grpFills = append(xo.grpFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLst) UpdateGrpFills(cxos []*ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) {
	xo.grpFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstNoFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstNoFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.blip; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.srcRect; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tile; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.stretch; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) GetDpi() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillDpiAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetDpi(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillDpiAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) RemoveDpi() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillDpiAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) GetRotWithShape() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillRotWithShapeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetRotWithShape(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillRotWithShapeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) RemoveRotWithShape() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillRotWithShapeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.blip != nil {
			ch0 <- xo.blip
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.srcRect != nil {
			ch1 <- xo.srcRect
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.tile != nil {
			ch2 <- xo.tile
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.stretch != nil {
			ch3 <- xo.stretch
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTagName:
		return xo.blip
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTagName:
		return xo.srcRect
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTagName:
		return xo.tile
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchTagName:
		return xo.stretch
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTagName:
		xo.blip = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip{}
		return xo.blip
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTagName:
		xo.srcRect = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect{}
		return xo.srcRect
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTagName:
		xo.tile = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile{}
		return xo.tile
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchTagName:
		xo.stretch = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch{}
		return xo.stretch
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) Blip() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip {
	return xo.blip
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NewBlip() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip{nameSpace: xo.nameSpace}
	xo.blip = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) DeleteBlip() {
	xo.blip = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) SrcRect() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect {
	return xo.srcRect
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NewSrcRect() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect{nameSpace: xo.nameSpace}
	xo.srcRect = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) DeleteSrcRect() {
	xo.srcRect = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) Tile() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile {
	return xo.tile
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NewTile() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile{nameSpace: xo.nameSpace}
	xo.tile = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) DeleteTile() {
	xo.tile = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) Stretch() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch {
	return xo.stretch
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) NewStretch() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch{nameSpace: xo.nameSpace}
	xo.stretch = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFill) DeleteStretch() {
	xo.stretch = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.alphaBiLevel; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaCeiling; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaFloor; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaInv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaModFix; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaRepl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.biLevel; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blur; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.clrChange; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.clrRepl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.duotone; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.grayscl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hsl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) GetEmbed(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipEmbedAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetEmbed(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipEmbedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) RemoveEmbed(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipEmbedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) GetLink(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLinkAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetLink(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLinkAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) RemoveLink(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLinkAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) GetCstate() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipCstateAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetCstate(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipCstateAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) RemoveCstate() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipCstateAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.alphaBiLevel != nil {
			ch0 <- xo.alphaBiLevel
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeilingTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.alphaCeiling != nil {
			ch1 <- xo.alphaCeiling
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloorTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.alphaFloor != nil {
			ch2 <- xo.alphaFloor
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.alphaInv != nil {
			ch3 <- xo.alphaInv
		}
	}()

	name4 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.alphaMod != nil {
			ch4 <- xo.alphaMod
		}
	}()

	name5 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alphaModFix != nil {
			ch5 <- xo.alphaModFix
		}
	}()

	name6 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaRepl != nil {
			ch6 <- xo.alphaRepl
		}
	}()

	name7 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.biLevel != nil {
			ch7 <- xo.biLevel
		}
	}()

	name8 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.blur != nil {
			ch8 <- xo.blur
		}
	}()

	name9 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.clrChange != nil {
			ch9 <- xo.clrChange
		}
	}()

	name10 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrReplTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.clrRepl != nil {
			ch10 <- xo.clrRepl
		}
	}()

	name11 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotoneTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.duotone != nil {
			ch11 <- xo.duotone
		}
	}()

	name12 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGraysclTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.grayscl != nil {
			ch12 <- xo.grayscl
		}
	}()

	name13 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.hsl != nil {
			ch13 <- xo.hsl
		}
	}()

	name14 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.tint != nil {
			ch15 <- xo.tint
		}
	}()

	name16 := ExtLstTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.extLst != nil {
			ch16 <- xo.extLst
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
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelTagName:
		return xo.alphaBiLevel
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeilingTagName:
		return xo.alphaCeiling
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloorTagName:
		return xo.alphaFloor
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInvTagName:
		return xo.alphaInv
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModTagName:
		return xo.alphaMod
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixTagName:
		return xo.alphaModFix
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplTagName:
		return xo.alphaRepl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelTagName:
		return xo.biLevel
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurTagName:
		return xo.blur
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeTagName:
		return xo.clrChange
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrReplTagName:
		return xo.clrRepl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotoneTagName:
		return xo.duotone
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGraysclTagName:
		return xo.grayscl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslTagName:
		return xo.hsl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumTagName:
		return xo.lum
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintTagName:
		return xo.tint
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelTagName:
		xo.alphaBiLevel = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel{}
		return xo.alphaBiLevel
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeilingTagName:
		xo.alphaCeiling = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling{}
		return xo.alphaCeiling
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloorTagName:
		xo.alphaFloor = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor{}
		return xo.alphaFloor
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInvTagName:
		xo.alphaInv = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv{}
		return xo.alphaInv
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModTagName:
		xo.alphaMod = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod{}
		return xo.alphaMod
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixTagName:
		xo.alphaModFix = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix{}
		return xo.alphaModFix
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplTagName:
		xo.alphaRepl = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl{}
		return xo.alphaRepl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelTagName:
		xo.biLevel = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel{}
		return xo.biLevel
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurTagName:
		xo.blur = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur{}
		return xo.blur
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeTagName:
		xo.clrChange = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange{}
		return xo.clrChange
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrReplTagName:
		xo.clrRepl = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl{}
		return xo.clrRepl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotoneTagName:
		xo.duotone = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone{}
		return xo.duotone
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGraysclTagName:
		xo.grayscl = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl{}
		return xo.grayscl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslTagName:
		xo.hsl = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl{}
		return xo.hsl
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumTagName:
		xo.lum = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum{}
		return xo.lum
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintTagName:
		xo.tint = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint{}
		return xo.tint
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaBiLevel() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel {
	return xo.alphaBiLevel
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaBiLevel() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel{nameSpace: xo.nameSpace}
	xo.alphaBiLevel = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaBiLevel() {
	xo.alphaBiLevel = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaCeiling() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling {
	return xo.alphaCeiling
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaCeiling() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling{nameSpace: xo.nameSpace}
	xo.alphaCeiling = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaCeiling() {
	xo.alphaCeiling = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaFloor() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor {
	return xo.alphaFloor
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaFloor() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor{nameSpace: xo.nameSpace}
	xo.alphaFloor = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaFloor() {
	xo.alphaFloor = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaInv() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv {
	return xo.alphaInv
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaInv() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv{nameSpace: xo.nameSpace}
	xo.alphaInv = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaInv() {
	xo.alphaInv = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaMod() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod {
	return xo.alphaMod
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaMod() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaModFix() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix {
	return xo.alphaModFix
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaModFix() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix{nameSpace: xo.nameSpace}
	xo.alphaModFix = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaModFix() {
	xo.alphaModFix = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) AlphaRepl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl {
	return xo.alphaRepl
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewAlphaRepl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl{nameSpace: xo.nameSpace}
	xo.alphaRepl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteAlphaRepl() {
	xo.alphaRepl = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) BiLevel() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel {
	return xo.biLevel
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewBiLevel() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel{nameSpace: xo.nameSpace}
	xo.biLevel = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteBiLevel() {
	xo.biLevel = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Blur() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur {
	return xo.blur
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewBlur() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur{nameSpace: xo.nameSpace}
	xo.blur = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteBlur() {
	xo.blur = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) ClrChange() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange {
	return xo.clrChange
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewClrChange() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange{nameSpace: xo.nameSpace}
	xo.clrChange = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteClrChange() {
	xo.clrChange = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) ClrRepl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl {
	return xo.clrRepl
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewClrRepl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl{nameSpace: xo.nameSpace}
	xo.clrRepl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteClrRepl() {
	xo.clrRepl = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Duotone() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone {
	return xo.duotone
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewDuotone() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone{nameSpace: xo.nameSpace}
	xo.duotone = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteDuotone() {
	xo.duotone = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Grayscl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl {
	return xo.grayscl
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewGrayscl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl{nameSpace: xo.nameSpace}
	xo.grayscl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteGrayscl() {
	xo.grayscl = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Hsl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl {
	return xo.hsl
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewHsl() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl{nameSpace: xo.nameSpace}
	xo.hsl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteHsl() {
	xo.hsl = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Lum() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum {
	return xo.lum
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewLum() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteLum() {
	xo.lum = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) Tint() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint {
	return xo.tint
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewTint() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteTint() {
	xo.tint = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlip) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) GetThresh() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) SetThresh(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) RemoveThresh() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaBiLevel) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeilingTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaCeiling) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloorTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaFloor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInvTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaInv) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) GetAmt() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixAmtAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) SetAmt(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixAmtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) RemoveAmt() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFixAmtAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaModFix) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) GetA() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplAAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) SetA(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) RemoveA() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaReplAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipAlphaRepl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) GetThresh() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelThreshAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) SetThresh(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelThreshAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) RemoveThresh() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevelThreshAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBiLevel) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) GetRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) RemoveRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) GetGrow() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurGrowAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetGrow(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurGrowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) RemoveGrow() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlurGrowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipBlur) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.clrFrom; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.clrTo; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) GetUseA() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeUseAAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) SetUseA(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeUseAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) RemoveUseA() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeUseAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFromTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.clrFrom != nil {
			ch0 <- xo.clrFrom
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrToTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.clrTo != nil {
			ch1 <- xo.clrTo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFromTagName:
		return xo.clrFrom
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrToTagName:
		return xo.clrTo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFromTagName:
		xo.clrFrom = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom{}
		return xo.clrFrom
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrToTagName:
		xo.clrTo = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo{}
		return xo.clrTo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) ClrFrom() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom {
	return xo.clrFrom
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) NewClrFrom() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom{nameSpace: xo.nameSpace}
	xo.clrFrom = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) DeleteClrFrom() {
	xo.clrFrom = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) ClrTo() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo {
	return xo.clrTo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) NewClrTo() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo{nameSpace: xo.nameSpace}
	xo.clrTo = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChange) DeleteClrTo() {
	xo.clrTo = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFromTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrFrom) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrToTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrChangeClrTo) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrReplTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipClrRepl) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotoneTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.scrgbClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.srgbClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.hslClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.sysClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.schemeClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.prstClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) ReadNamedChildren() []*NamedChannel {
	name0 := ScrgbClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.scrgbClrs {
			ch0 <- cxo
		}
	}()

	name1 := SrgbClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.srgbClrs {
			ch1 <- cxo
		}
	}()

	name2 := HslClrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.hslClrs {
			ch2 <- cxo
		}
	}()

	name3 := SysClrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		for _, cxo := range xo.sysClrs {
			ch3 <- cxo
		}
	}()

	name4 := SchemeClrTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		for _, cxo := range xo.schemeClrs {
			ch4 <- cxo
		}
	}()

	name5 := PrstClrTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		for _, cxo := range xo.prstClrs {
			ch5 <- cxo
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) Child(name string) Element {
	switch name {
	case ScrgbClrTagName:
		if len(xo.scrgbClrs) > 0 {
			return xo.scrgbClrs[0]
		}
	case SrgbClrTagName:
		if len(xo.srgbClrs) > 0 {
			return xo.srgbClrs[0]
		}
	case HslClrTagName:
		if len(xo.hslClrs) > 0 {
			return xo.hslClrs[0]
		}
	case SysClrTagName:
		if len(xo.sysClrs) > 0 {
			return xo.sysClrs[0]
		}
	case SchemeClrTagName:
		if len(xo.schemeClrs) > 0 {
			return xo.schemeClrs[0]
		}
	case PrstClrTagName:
		if len(xo.prstClrs) > 0 {
			return xo.prstClrs[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewChild(name string) Element {
	switch name {
	case ScrgbClrTagName:
		cxo := &ScrgbClr{}
		xo.scrgbClrs = append(xo.scrgbClrs, cxo)
		return cxo
	case SrgbClrTagName:
		cxo := &SrgbClr{}
		xo.srgbClrs = append(xo.srgbClrs, cxo)
		return cxo
	case HslClrTagName:
		cxo := &HslClr{}
		xo.hslClrs = append(xo.hslClrs, cxo)
		return cxo
	case SysClrTagName:
		cxo := &SysClr{}
		xo.sysClrs = append(xo.sysClrs, cxo)
		return cxo
	case SchemeClrTagName:
		cxo := &SchemeClr{}
		xo.schemeClrs = append(xo.schemeClrs, cxo)
		return cxo
	case PrstClrTagName:
		cxo := &PrstClr{}
		xo.prstClrs = append(xo.prstClrs, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) ScrgbClrs() []*ScrgbClr {
	return xo.scrgbClrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClrs = append(xo.scrgbClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) UpdateScrgbClrs(cxos []*ScrgbClr) {
	xo.scrgbClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SrgbClrs() []*SrgbClr {
	return xo.srgbClrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClrs = append(xo.srgbClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) UpdateSrgbClrs(cxos []*SrgbClr) {
	xo.srgbClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) HslClrs() []*HslClr {
	return xo.hslClrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClrs = append(xo.hslClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) UpdateHslClrs(cxos []*HslClr) {
	xo.hslClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SysClrs() []*SysClr {
	return xo.sysClrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClrs = append(xo.sysClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) UpdateSysClrs(cxos []*SysClr) {
	xo.sysClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) SchemeClrs() []*SchemeClr {
	return xo.schemeClrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClrs = append(xo.schemeClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) UpdateSchemeClrs(cxos []*SchemeClr) {
	xo.schemeClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) PrstClrs() []*PrstClr {
	return xo.prstClrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClrs = append(xo.prstClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipDuotone) UpdatePrstClrs(cxos []*PrstClr) {
	xo.prstClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGraysclTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipGrayscl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) GetHue() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslHueAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetHue(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslHueAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) RemoveHue() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslHueAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) GetSat() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslSatAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetSat(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslSatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) RemoveSat() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslSatAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) GetLum() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslLumAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetLum(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslLumAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) RemoveLum() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHslLumAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipHsl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) GetBright() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumBrightAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetBright(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumBrightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) RemoveBright() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumBrightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) GetContrast() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumContrastAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetContrast(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumContrastAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) RemoveContrast() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLumContrastAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipLum) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) GetHue() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintHueAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetHue(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintHueAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) RemoveHue() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintHueAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) GetAmt() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintAmtAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetAmt(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintAmtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) RemoveAmt() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTintAmtAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillBlipTint) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) GetL() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectLAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetL(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) RemoveL() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) GetT() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetT(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) RemoveT() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) GetR() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectRAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetR(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) RemoveR() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) GetB() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectBAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetB(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) RemoveB() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRectBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillSrcRect) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetTx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetTx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveTx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetTy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetTy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveTy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileTyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetSx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetSx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveSx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetSy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetSy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveSy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileSyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetFlip() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileFlipAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetFlip(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileFlipAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveFlip() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileFlipAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) GetAlgn() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileAlgnAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetAlgn(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileAlgnAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) RemoveAlgn() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTileAlgnAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillTile) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.fillRect; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fillRect != nil {
			ch0 <- xo.fillRect
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTagName:
		return xo.fillRect
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTagName:
		xo.fillRect = &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect{}
		return xo.fillRect
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) FillRect() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect {
	return xo.fillRect
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) NewFillRect() *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect {
	cxo := &ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect{nameSpace: xo.nameSpace}
	xo.fillRect = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretch) DeleteFillRect() {
	xo.fillRect = nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) GetL() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectLAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetL(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) RemoveL() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) GetT() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetT(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) RemoveT() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) GetR() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectRAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetR(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) RemoveR() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) GetB() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectBAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetB(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) RemoveB() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRectBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstBlipFillStretchFillRect) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) Name() string {
	return ThemeThemeElementsFmtSchemeFillStyleLstGrpFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeFillStyleLstGrpFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.lns {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeLnStyleLstLnTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.lns {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeLnStyleLstLnTagName:
		if len(xo.lns) > 0 {
			return xo.lns[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeLnStyleLstLnTagName:
		cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLn{}
		xo.lns = append(xo.lns, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) Lns() []*ThemeThemeElementsFmtSchemeLnStyleLstLn {
	return xo.lns
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) NewLn() *ThemeThemeElementsFmtSchemeLnStyleLstLn {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLn{nameSpace: xo.nameSpace}
	xo.lns = append(xo.lns, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLst) UpdateLns(cxos []*ThemeThemeElementsFmtSchemeLnStyleLstLn) {
	xo.lns = cxos
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.noFill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.solidFill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.gradFill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.pattFill; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.prstDash; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.custDash; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.round; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.bevel; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.miter; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.headEnd; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tailEnd; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) GetW() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnWAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetW(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnWAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) RemoveW() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnWAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) GetCap() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCapAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetCap(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCapAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) RemoveCap() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCapAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) GetCmpd() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCmpdAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetCmpd(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCmpdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) RemoveCmpd() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCmpdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) GetAlgn() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnAlgnAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetAlgn(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnAlgnAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) RemoveAlgn() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnAlgnAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeLnStyleLstLnNoFillTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.noFill != nil {
			ch0 <- xo.noFill
		}
	}()

	name1 := SolidFillTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.solidFill != nil {
			ch1 <- xo.solidFill
		}
	}()

	name2 := GradFillTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.gradFill != nil {
			ch2 <- xo.gradFill
		}
	}()

	name3 := PattFillTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.pattFill != nil {
			ch3 <- xo.pattFill
		}
	}()

	name4 := ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.prstDash != nil {
			ch4 <- xo.prstDash
		}
	}()

	name5 := ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.custDash != nil {
			ch5 <- xo.custDash
		}
	}()

	name6 := ThemeThemeElementsFmtSchemeLnStyleLstLnRoundTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.round != nil {
			ch6 <- xo.round
		}
	}()

	name7 := ThemeThemeElementsFmtSchemeLnStyleLstLnBevelTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.bevel != nil {
			ch7 <- xo.bevel
		}
	}()

	name8 := ThemeThemeElementsFmtSchemeLnStyleLstLnMiterTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.miter != nil {
			ch8 <- xo.miter
		}
	}()

	name9 := ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.headEnd != nil {
			ch9 <- xo.headEnd
		}
	}()

	name10 := ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.tailEnd != nil {
			ch10 <- xo.tailEnd
		}
	}()

	name11 := ExtLstTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.extLst != nil {
			ch11 <- xo.extLst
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
	}
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeLnStyleLstLnNoFillTagName:
		return xo.noFill
	case SolidFillTagName:
		return xo.solidFill
	case GradFillTagName:
		return xo.gradFill
	case PattFillTagName:
		return xo.pattFill
	case ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashTagName:
		return xo.prstDash
	case ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashTagName:
		return xo.custDash
	case ThemeThemeElementsFmtSchemeLnStyleLstLnRoundTagName:
		return xo.round
	case ThemeThemeElementsFmtSchemeLnStyleLstLnBevelTagName:
		return xo.bevel
	case ThemeThemeElementsFmtSchemeLnStyleLstLnMiterTagName:
		return xo.miter
	case ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTagName:
		return xo.headEnd
	case ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTagName:
		return xo.tailEnd
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeLnStyleLstLnNoFillTagName:
		xo.noFill = &ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill{}
		return xo.noFill
	case SolidFillTagName:
		xo.solidFill = &SolidFill{}
		return xo.solidFill
	case GradFillTagName:
		xo.gradFill = &GradFill{}
		return xo.gradFill
	case PattFillTagName:
		xo.pattFill = &PattFill{}
		return xo.pattFill
	case ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashTagName:
		xo.prstDash = &ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash{}
		return xo.prstDash
	case ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashTagName:
		xo.custDash = &ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash{}
		return xo.custDash
	case ThemeThemeElementsFmtSchemeLnStyleLstLnRoundTagName:
		xo.round = &ThemeThemeElementsFmtSchemeLnStyleLstLnRound{}
		return xo.round
	case ThemeThemeElementsFmtSchemeLnStyleLstLnBevelTagName:
		xo.bevel = &ThemeThemeElementsFmtSchemeLnStyleLstLnBevel{}
		return xo.bevel
	case ThemeThemeElementsFmtSchemeLnStyleLstLnMiterTagName:
		xo.miter = &ThemeThemeElementsFmtSchemeLnStyleLstLnMiter{}
		return xo.miter
	case ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTagName:
		xo.headEnd = &ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd{}
		return xo.headEnd
	case ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTagName:
		xo.tailEnd = &ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd{}
		return xo.tailEnd
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NoFill() *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill {
	return xo.noFill
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewNoFill() *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill{nameSpace: xo.nameSpace}
	xo.noFill = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteNoFill() {
	xo.noFill = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) SolidFill() *SolidFill {
	return xo.solidFill
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewSolidFill() *SolidFill {
	cxo := &SolidFill{nameSpace: xo.nameSpace}
	xo.solidFill = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteSolidFill() {
	xo.solidFill = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) GradFill() *GradFill {
	return xo.gradFill
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewGradFill() *GradFill {
	cxo := &GradFill{nameSpace: xo.nameSpace}
	xo.gradFill = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteGradFill() {
	xo.gradFill = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) PattFill() *PattFill {
	return xo.pattFill
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewPattFill() *PattFill {
	cxo := &PattFill{nameSpace: xo.nameSpace}
	xo.pattFill = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeletePattFill() {
	xo.pattFill = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) PrstDash() *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash {
	return xo.prstDash
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewPrstDash() *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash{nameSpace: xo.nameSpace}
	xo.prstDash = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeletePrstDash() {
	xo.prstDash = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) CustDash() *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash {
	return xo.custDash
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewCustDash() *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash{nameSpace: xo.nameSpace}
	xo.custDash = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteCustDash() {
	xo.custDash = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) Round() *ThemeThemeElementsFmtSchemeLnStyleLstLnRound {
	return xo.round
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewRound() *ThemeThemeElementsFmtSchemeLnStyleLstLnRound {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnRound{nameSpace: xo.nameSpace}
	xo.round = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteRound() {
	xo.round = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) Bevel() *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel {
	return xo.bevel
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewBevel() *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnBevel{nameSpace: xo.nameSpace}
	xo.bevel = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteBevel() {
	xo.bevel = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) Miter() *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter {
	return xo.miter
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewMiter() *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnMiter{nameSpace: xo.nameSpace}
	xo.miter = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteMiter() {
	xo.miter = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) HeadEnd() *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd {
	return xo.headEnd
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewHeadEnd() *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd{nameSpace: xo.nameSpace}
	xo.headEnd = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteHeadEnd() {
	xo.headEnd = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) TailEnd() *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd {
	return xo.tailEnd
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewTailEnd() *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd{nameSpace: xo.nameSpace}
	xo.tailEnd = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteTailEnd() {
	xo.tailEnd = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLn) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnNoFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnNoFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) GetVal() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashValAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) SetVal(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashValAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) RemoveVal() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDashValAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnPrstDash) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.dss {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.dss {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsTagName:
		if len(xo.dss) > 0 {
			return xo.dss[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsTagName:
		cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs{}
		xo.dss = append(xo.dss, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) Dss() []*ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs {
	return xo.dss
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) NewDs() *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs {
	cxo := &ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs{nameSpace: xo.nameSpace}
	xo.dss = append(xo.dss, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDash) UpdateDss(cxos []*ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) {
	xo.dss = cxos
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) GetD() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsDAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetD(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsDAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) RemoveD() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsDAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) GetSp() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsSpAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetSp(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsSpAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) RemoveSp() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDsSpAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnCustDashDs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnRoundTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnRound) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnBevelTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnBevel) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnMiterTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) GetLim() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnMiterLimAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) SetLim(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnMiterLimAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) RemoveLim() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnMiterLimAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnMiter) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) GetType() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetType(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) RemoveType() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) GetW() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndWAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetW(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndWAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) RemoveW() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndWAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) GetLen() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndLenAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetLen(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndLenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) RemoveLen() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEndLenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnHeadEnd) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) Name() string {
	return ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTagName
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) GetType() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetType(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) RemoveType() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) GetW() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndWAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetW(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndWAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) RemoveW() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndWAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) GetLen() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndLenAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetLen(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndLenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) RemoveLen() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeLnStyleLstLnTailEndLenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeLnStyleLstLnTailEnd) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.effectStyles {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.effectStyles {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleTagName:
		if len(xo.effectStyles) > 0 {
			return xo.effectStyles[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleTagName:
		cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle{}
		xo.effectStyles = append(xo.effectStyles, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) EffectStyles() []*ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle {
	return xo.effectStyles
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) NewEffectStyle() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle{nameSpace: xo.nameSpace}
	xo.effectStyles = append(xo.effectStyles, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLst) UpdateEffectStyles(cxos []*ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) {
	xo.effectStyles = cxos
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.effectLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.effectDag; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.scene3d; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sp3d; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.effectLst != nil {
			ch0 <- xo.effectLst
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.effectDag != nil {
			ch1 <- xo.effectDag
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3dTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.scene3d != nil {
			ch2 <- xo.scene3d
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.sp3d != nil {
			ch3 <- xo.sp3d
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstTagName:
		return xo.effectLst
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTagName:
		return xo.effectDag
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3dTagName:
		return xo.scene3d
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dTagName:
		return xo.sp3d
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstTagName:
		xo.effectLst = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst{}
		return xo.effectLst
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTagName:
		xo.effectDag = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag{}
		return xo.effectDag
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3dTagName:
		xo.scene3d = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d{}
		return xo.scene3d
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dTagName:
		xo.sp3d = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d{}
		return xo.sp3d
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) EffectLst() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst {
	return xo.effectLst
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NewEffectLst() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst{nameSpace: xo.nameSpace}
	xo.effectLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) DeleteEffectLst() {
	xo.effectLst = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) EffectDag() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag {
	return xo.effectDag
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NewEffectDag() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag{nameSpace: xo.nameSpace}
	xo.effectDag = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) DeleteEffectDag() {
	xo.effectDag = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) Scene3d() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d {
	return xo.scene3d
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NewScene3d() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d{nameSpace: xo.nameSpace}
	xo.scene3d = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) DeleteScene3d() {
	xo.scene3d = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) Sp3d() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d {
	return xo.sp3d
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) NewSp3d() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d{nameSpace: xo.nameSpace}
	xo.sp3d = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyle) DeleteSp3d() {
	xo.sp3d = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.blur; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.glow; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.innerShdw; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.outerShdw; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.prstShdw; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.reflection; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.softEdge; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.blur != nil {
			ch0 <- xo.blur
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.glow != nil {
			ch1 <- xo.glow
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.innerShdw != nil {
			ch2 <- xo.innerShdw
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.outerShdw != nil {
			ch3 <- xo.outerShdw
		}
	}()

	name4 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.prstShdw != nil {
			ch4 <- xo.prstShdw
		}
	}()

	name5 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.reflection != nil {
			ch5 <- xo.reflection
		}
	}()

	name6 := ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.softEdge != nil {
			ch6 <- xo.softEdge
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurTagName:
		return xo.blur
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowTagName:
		return xo.glow
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwTagName:
		return xo.innerShdw
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwTagName:
		return xo.outerShdw
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwTagName:
		return xo.prstShdw
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionTagName:
		return xo.reflection
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeTagName:
		return xo.softEdge
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurTagName:
		xo.blur = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur{}
		return xo.blur
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowTagName:
		xo.glow = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow{}
		return xo.glow
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwTagName:
		xo.innerShdw = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw{}
		return xo.innerShdw
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwTagName:
		xo.outerShdw = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw{}
		return xo.outerShdw
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwTagName:
		xo.prstShdw = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw{}
		return xo.prstShdw
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionTagName:
		xo.reflection = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection{}
		return xo.reflection
	case ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeTagName:
		xo.softEdge = &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge{}
		return xo.softEdge
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) Blur() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur {
	return xo.blur
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewBlur() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur{nameSpace: xo.nameSpace}
	xo.blur = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeleteBlur() {
	xo.blur = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) Glow() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow {
	return xo.glow
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewGlow() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow{nameSpace: xo.nameSpace}
	xo.glow = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeleteGlow() {
	xo.glow = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) InnerShdw() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw {
	return xo.innerShdw
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewInnerShdw() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw{nameSpace: xo.nameSpace}
	xo.innerShdw = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeleteInnerShdw() {
	xo.innerShdw = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) OuterShdw() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw {
	return xo.outerShdw
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewOuterShdw() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw{nameSpace: xo.nameSpace}
	xo.outerShdw = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeleteOuterShdw() {
	xo.outerShdw = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) PrstShdw() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw {
	return xo.prstShdw
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewPrstShdw() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw{nameSpace: xo.nameSpace}
	xo.prstShdw = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeletePrstShdw() {
	xo.prstShdw = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) Reflection() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection {
	return xo.reflection
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewReflection() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection{nameSpace: xo.nameSpace}
	xo.reflection = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeleteReflection() {
	xo.reflection = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) SoftEdge() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge {
	return xo.softEdge
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) NewSoftEdge() *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge {
	cxo := &ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge{nameSpace: xo.nameSpace}
	xo.softEdge = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLst) DeleteSoftEdge() {
	xo.softEdge = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) GetRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) RemoveRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) GetGrow() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurGrowAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetGrow(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurGrowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) RemoveGrow() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlurGrowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstBlur) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) GetRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SetRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) RemoveRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlowRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstGlow) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) GetBlurRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwBlurRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetBlurRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwBlurRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) RemoveBlurRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwBlurRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) GetDist() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDistAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetDist(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDistAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) RemoveDist() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDistAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) GetDir() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDirAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetDir(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDirAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) RemoveDir() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdwDirAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstInnerShdw) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetBlurRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwBlurRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetBlurRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwBlurRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveBlurRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwBlurRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetDist() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDistAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetDist(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDistAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveDist() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDistAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetDir() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDirAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetDir(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDirAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveDir() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwDirAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetSx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetSx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveSx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetSy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetSy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveSy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwSyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetKx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetKx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveKx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetKy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetKy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveKy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwKyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetAlgn() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwAlgnAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetAlgn(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwAlgnAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveAlgn() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwAlgnAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) GetRotWithShape() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwRotWithShapeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetRotWithShape(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwRotWithShapeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) RemoveRotWithShape() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdwRotWithShapeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstOuterShdw) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) GetPrst() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwPrstAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetPrst(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwPrstAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) RemovePrst() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwPrstAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) GetDist() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDistAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetDist(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDistAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) RemoveDist() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDistAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) GetDir() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDirAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetDir(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDirAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) RemoveDir() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdwDirAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstPrstShdw) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetBlurRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionBlurRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetBlurRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionBlurRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveBlurRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionBlurRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetStA() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStAAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetStA(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveStA() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetStPos() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStPosAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetStPos(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStPosAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveStPos() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionStPosAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetEndA() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndAAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetEndA(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveEndA() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetEndPos() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndPosAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetEndPos(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndPosAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveEndPos() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionEndPosAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetDist() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDistAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetDist(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDistAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveDist() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDistAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetDir() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDirAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetDir(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDirAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveDir() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionDirAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetFadeDir() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionFadeDirAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetFadeDir(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionFadeDirAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveFadeDir() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionFadeDirAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetSx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetSx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveSx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetSy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetSy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveSy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionSyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetKx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetKx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveKx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetKy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetKy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveKy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionKyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetAlgn() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionAlgnAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetAlgn(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionAlgnAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveAlgn() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionAlgnAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) GetRotWithShape() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionRotWithShapeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetRotWithShape(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionRotWithShapeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) RemoveRotWithShape() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflectionRotWithShapeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstReflection) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) GetRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) SetRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) RemoveRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdgeRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectLstSoftEdge) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) GetType() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetType(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) RemoveType() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) GetName() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetName(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) RemoveName() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDagNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleEffectDag) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3dTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleScene3d) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) Name() string {
	return ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dTagName
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) GetZ() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dZAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetZ(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dZAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) RemoveZ() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dZAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) GetExtrusionH() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dExtrusionHAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetExtrusionH(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dExtrusionHAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) RemoveExtrusionH() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dExtrusionHAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) GetContourW() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dContourWAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetContourW(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dContourWAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) RemoveContourW() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dContourWAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) GetPrstMaterial() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dPrstMaterialAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetPrstMaterial(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dPrstMaterialAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) RemovePrstMaterial() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3dPrstMaterialAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeEffectStyleLstEffectStyleSp3d) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.noFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.solidFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.gradFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.blipFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.pattFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.grpFills {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeBgFillStyleLstNoFillTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.noFills {
			ch0 <- cxo
		}
	}()

	name1 := SolidFillTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.solidFills {
			ch1 <- cxo
		}
	}()

	name2 := GradFillTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.gradFills {
			ch2 <- cxo
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		for _, cxo := range xo.blipFills {
			ch3 <- cxo
		}
	}()

	name4 := PattFillTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		for _, cxo := range xo.pattFills {
			ch4 <- cxo
		}
	}()

	name5 := ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFillTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		for _, cxo := range xo.grpFills {
			ch5 <- cxo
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstNoFillTagName:
		if len(xo.noFills) > 0 {
			return xo.noFills[0]
		}
	case SolidFillTagName:
		if len(xo.solidFills) > 0 {
			return xo.solidFills[0]
		}
	case GradFillTagName:
		if len(xo.gradFills) > 0 {
			return xo.gradFills[0]
		}
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTagName:
		if len(xo.blipFills) > 0 {
			return xo.blipFills[0]
		}
	case PattFillTagName:
		if len(xo.pattFills) > 0 {
			return xo.pattFills[0]
		}
	case ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFillTagName:
		if len(xo.grpFills) > 0 {
			return xo.grpFills[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstNoFillTagName:
		cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill{}
		xo.noFills = append(xo.noFills, cxo)
		return cxo
	case SolidFillTagName:
		cxo := &SolidFill{}
		xo.solidFills = append(xo.solidFills, cxo)
		return cxo
	case GradFillTagName:
		cxo := &GradFill{}
		xo.gradFills = append(xo.gradFills, cxo)
		return cxo
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTagName:
		cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill{}
		xo.blipFills = append(xo.blipFills, cxo)
		return cxo
	case PattFillTagName:
		cxo := &PattFill{}
		xo.pattFills = append(xo.pattFills, cxo)
		return cxo
	case ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFillTagName:
		cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill{}
		xo.grpFills = append(xo.grpFills, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NoFills() []*ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill {
	return xo.noFills
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewNoFill() *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill{nameSpace: xo.nameSpace}
	xo.noFills = append(xo.noFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) UpdateNoFills(cxos []*ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) {
	xo.noFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) SolidFills() []*SolidFill {
	return xo.solidFills
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewSolidFill() *SolidFill {
	cxo := &SolidFill{nameSpace: xo.nameSpace}
	xo.solidFills = append(xo.solidFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) UpdateSolidFills(cxos []*SolidFill) {
	xo.solidFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) GradFills() []*GradFill {
	return xo.gradFills
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewGradFill() *GradFill {
	cxo := &GradFill{nameSpace: xo.nameSpace}
	xo.gradFills = append(xo.gradFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) UpdateGradFills(cxos []*GradFill) {
	xo.gradFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) BlipFills() []*ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill {
	return xo.blipFills
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewBlipFill() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill{nameSpace: xo.nameSpace}
	xo.blipFills = append(xo.blipFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) UpdateBlipFills(cxos []*ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) {
	xo.blipFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) PattFills() []*PattFill {
	return xo.pattFills
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewPattFill() *PattFill {
	cxo := &PattFill{nameSpace: xo.nameSpace}
	xo.pattFills = append(xo.pattFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) UpdatePattFills(cxos []*PattFill) {
	xo.pattFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) GrpFills() []*ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill {
	return xo.grpFills
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) NewGrpFill() *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill{nameSpace: xo.nameSpace}
	xo.grpFills = append(xo.grpFills, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLst) UpdateGrpFills(cxos []*ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) {
	xo.grpFills = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstNoFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstNoFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.blip; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.srcRect; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tile; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.stretch; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) GetDpi() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillDpiAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetDpi(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillDpiAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) RemoveDpi() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillDpiAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) GetRotWithShape() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillRotWithShapeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetRotWithShape(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillRotWithShapeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) RemoveRotWithShape() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillRotWithShapeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.blip != nil {
			ch0 <- xo.blip
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.srcRect != nil {
			ch1 <- xo.srcRect
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.tile != nil {
			ch2 <- xo.tile
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.stretch != nil {
			ch3 <- xo.stretch
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTagName:
		return xo.blip
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTagName:
		return xo.srcRect
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTagName:
		return xo.tile
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchTagName:
		return xo.stretch
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTagName:
		xo.blip = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip{}
		return xo.blip
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTagName:
		xo.srcRect = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect{}
		return xo.srcRect
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTagName:
		xo.tile = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile{}
		return xo.tile
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchTagName:
		xo.stretch = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch{}
		return xo.stretch
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) Blip() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip {
	return xo.blip
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NewBlip() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip{nameSpace: xo.nameSpace}
	xo.blip = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) DeleteBlip() {
	xo.blip = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) SrcRect() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect {
	return xo.srcRect
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NewSrcRect() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect{nameSpace: xo.nameSpace}
	xo.srcRect = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) DeleteSrcRect() {
	xo.srcRect = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) Tile() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile {
	return xo.tile
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NewTile() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile{nameSpace: xo.nameSpace}
	xo.tile = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) DeleteTile() {
	xo.tile = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) Stretch() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch {
	return xo.stretch
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) NewStretch() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch{nameSpace: xo.nameSpace}
	xo.stretch = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFill) DeleteStretch() {
	xo.stretch = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.alphaBiLevel; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaCeiling; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaFloor; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaInv; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaMod; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaModFix; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.alphaRepl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.biLevel; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.blur; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.clrChange; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.clrRepl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.duotone; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.grayscl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.hsl; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lum; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tint; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) GetEmbed(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipEmbedAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetEmbed(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipEmbedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) RemoveEmbed(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipEmbedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) GetLink(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLinkAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetLink(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLinkAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) RemoveLink(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLinkAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) GetCstate() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipCstateAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetCstate(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipCstateAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) RemoveCstate() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipCstateAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.alphaBiLevel != nil {
			ch0 <- xo.alphaBiLevel
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeilingTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.alphaCeiling != nil {
			ch1 <- xo.alphaCeiling
		}
	}()

	name2 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloorTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.alphaFloor != nil {
			ch2 <- xo.alphaFloor
		}
	}()

	name3 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInvTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.alphaInv != nil {
			ch3 <- xo.alphaInv
		}
	}()

	name4 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.alphaMod != nil {
			ch4 <- xo.alphaMod
		}
	}()

	name5 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.alphaModFix != nil {
			ch5 <- xo.alphaModFix
		}
	}()

	name6 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.alphaRepl != nil {
			ch6 <- xo.alphaRepl
		}
	}()

	name7 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.biLevel != nil {
			ch7 <- xo.biLevel
		}
	}()

	name8 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.blur != nil {
			ch8 <- xo.blur
		}
	}()

	name9 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.clrChange != nil {
			ch9 <- xo.clrChange
		}
	}()

	name10 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrReplTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.clrRepl != nil {
			ch10 <- xo.clrRepl
		}
	}()

	name11 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotoneTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.duotone != nil {
			ch11 <- xo.duotone
		}
	}()

	name12 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGraysclTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.grayscl != nil {
			ch12 <- xo.grayscl
		}
	}()

	name13 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.hsl != nil {
			ch13 <- xo.hsl
		}
	}()

	name14 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.lum != nil {
			ch14 <- xo.lum
		}
	}()

	name15 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.tint != nil {
			ch15 <- xo.tint
		}
	}()

	name16 := ExtLstTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.extLst != nil {
			ch16 <- xo.extLst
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
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelTagName:
		return xo.alphaBiLevel
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeilingTagName:
		return xo.alphaCeiling
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloorTagName:
		return xo.alphaFloor
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInvTagName:
		return xo.alphaInv
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModTagName:
		return xo.alphaMod
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixTagName:
		return xo.alphaModFix
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplTagName:
		return xo.alphaRepl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelTagName:
		return xo.biLevel
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurTagName:
		return xo.blur
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeTagName:
		return xo.clrChange
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrReplTagName:
		return xo.clrRepl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotoneTagName:
		return xo.duotone
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGraysclTagName:
		return xo.grayscl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslTagName:
		return xo.hsl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumTagName:
		return xo.lum
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintTagName:
		return xo.tint
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelTagName:
		xo.alphaBiLevel = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel{}
		return xo.alphaBiLevel
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeilingTagName:
		xo.alphaCeiling = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling{}
		return xo.alphaCeiling
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloorTagName:
		xo.alphaFloor = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor{}
		return xo.alphaFloor
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInvTagName:
		xo.alphaInv = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv{}
		return xo.alphaInv
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModTagName:
		xo.alphaMod = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod{}
		return xo.alphaMod
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixTagName:
		xo.alphaModFix = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix{}
		return xo.alphaModFix
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplTagName:
		xo.alphaRepl = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl{}
		return xo.alphaRepl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelTagName:
		xo.biLevel = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel{}
		return xo.biLevel
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurTagName:
		xo.blur = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur{}
		return xo.blur
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeTagName:
		xo.clrChange = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange{}
		return xo.clrChange
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrReplTagName:
		xo.clrRepl = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl{}
		return xo.clrRepl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotoneTagName:
		xo.duotone = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone{}
		return xo.duotone
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGraysclTagName:
		xo.grayscl = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl{}
		return xo.grayscl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslTagName:
		xo.hsl = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl{}
		return xo.hsl
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumTagName:
		xo.lum = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum{}
		return xo.lum
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintTagName:
		xo.tint = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint{}
		return xo.tint
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaBiLevel() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel {
	return xo.alphaBiLevel
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaBiLevel() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel{nameSpace: xo.nameSpace}
	xo.alphaBiLevel = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaBiLevel() {
	xo.alphaBiLevel = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaCeiling() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling {
	return xo.alphaCeiling
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaCeiling() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling{nameSpace: xo.nameSpace}
	xo.alphaCeiling = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaCeiling() {
	xo.alphaCeiling = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaFloor() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor {
	return xo.alphaFloor
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaFloor() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor{nameSpace: xo.nameSpace}
	xo.alphaFloor = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaFloor() {
	xo.alphaFloor = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaInv() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv {
	return xo.alphaInv
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaInv() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv{nameSpace: xo.nameSpace}
	xo.alphaInv = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaInv() {
	xo.alphaInv = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaMod() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod {
	return xo.alphaMod
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaMod() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod{nameSpace: xo.nameSpace}
	xo.alphaMod = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaMod() {
	xo.alphaMod = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaModFix() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix {
	return xo.alphaModFix
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaModFix() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix{nameSpace: xo.nameSpace}
	xo.alphaModFix = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaModFix() {
	xo.alphaModFix = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) AlphaRepl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl {
	return xo.alphaRepl
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewAlphaRepl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl{nameSpace: xo.nameSpace}
	xo.alphaRepl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteAlphaRepl() {
	xo.alphaRepl = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) BiLevel() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel {
	return xo.biLevel
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewBiLevel() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel{nameSpace: xo.nameSpace}
	xo.biLevel = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteBiLevel() {
	xo.biLevel = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Blur() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur {
	return xo.blur
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewBlur() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur{nameSpace: xo.nameSpace}
	xo.blur = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteBlur() {
	xo.blur = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) ClrChange() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange {
	return xo.clrChange
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewClrChange() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange{nameSpace: xo.nameSpace}
	xo.clrChange = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteClrChange() {
	xo.clrChange = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) ClrRepl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl {
	return xo.clrRepl
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewClrRepl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl{nameSpace: xo.nameSpace}
	xo.clrRepl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteClrRepl() {
	xo.clrRepl = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Duotone() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone {
	return xo.duotone
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewDuotone() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone{nameSpace: xo.nameSpace}
	xo.duotone = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteDuotone() {
	xo.duotone = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Grayscl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl {
	return xo.grayscl
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewGrayscl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl{nameSpace: xo.nameSpace}
	xo.grayscl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteGrayscl() {
	xo.grayscl = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Hsl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl {
	return xo.hsl
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewHsl() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl{nameSpace: xo.nameSpace}
	xo.hsl = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteHsl() {
	xo.hsl = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Lum() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum {
	return xo.lum
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewLum() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum{nameSpace: xo.nameSpace}
	xo.lum = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteLum() {
	xo.lum = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) Tint() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint {
	return xo.tint
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewTint() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint{nameSpace: xo.nameSpace}
	xo.tint = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteTint() {
	xo.tint = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlip) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) GetThresh() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) SetThresh(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) RemoveThresh() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevelThreshAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaBiLevel) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeilingTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaCeiling) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloorTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaFloor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInvTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaInv) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaMod) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) GetAmt() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixAmtAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) SetAmt(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixAmtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) RemoveAmt() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFixAmtAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaModFix) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) GetA() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplAAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) SetA(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) RemoveA() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaReplAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipAlphaRepl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) GetThresh() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelThreshAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) SetThresh(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelThreshAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) RemoveThresh() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevelThreshAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBiLevel) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) GetRad() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurRadAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetRad(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurRadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) RemoveRad() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurRadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) GetGrow() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurGrowAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetGrow(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurGrowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) RemoveGrow() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlurGrowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipBlur) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.clrFrom; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.clrTo; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) GetUseA() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeUseAAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) SetUseA(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeUseAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) RemoveUseA() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeUseAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFromTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.clrFrom != nil {
			ch0 <- xo.clrFrom
		}
	}()

	name1 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrToTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.clrTo != nil {
			ch1 <- xo.clrTo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFromTagName:
		return xo.clrFrom
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrToTagName:
		return xo.clrTo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFromTagName:
		xo.clrFrom = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom{}
		return xo.clrFrom
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrToTagName:
		xo.clrTo = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo{}
		return xo.clrTo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) ClrFrom() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom {
	return xo.clrFrom
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) NewClrFrom() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom{nameSpace: xo.nameSpace}
	xo.clrFrom = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) DeleteClrFrom() {
	xo.clrFrom = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) ClrTo() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo {
	return xo.clrTo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) NewClrTo() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo{nameSpace: xo.nameSpace}
	xo.clrTo = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChange) DeleteClrTo() {
	xo.clrTo = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFromTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrFrom) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrToTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrChangeClrTo) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrReplTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) ReadNamedChildren() []*NamedChannel {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) Child(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewChild(name string) Element {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) ScrgbClr() *ScrgbClr {
	return xo.scrgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) DeleteScrgbClr() {
	xo.scrgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SrgbClr() *SrgbClr {
	return xo.srgbClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) DeleteSrgbClr() {
	xo.srgbClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) HslClr() *HslClr {
	return xo.hslClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) DeleteHslClr() {
	xo.hslClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SysClr() *SysClr {
	return xo.sysClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) DeleteSysClr() {
	xo.sysClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) SchemeClr() *SchemeClr {
	return xo.schemeClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) DeleteSchemeClr() {
	xo.schemeClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) PrstClr() *PrstClr {
	return xo.prstClr
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClr = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipClrRepl) DeletePrstClr() {
	xo.prstClr = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotoneTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.scrgbClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.srgbClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.hslClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.sysClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.schemeClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.prstClrs {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) ReadNamedChildren() []*NamedChannel {
	name0 := ScrgbClrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.scrgbClrs {
			ch0 <- cxo
		}
	}()

	name1 := SrgbClrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.srgbClrs {
			ch1 <- cxo
		}
	}()

	name2 := HslClrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.hslClrs {
			ch2 <- cxo
		}
	}()

	name3 := SysClrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		for _, cxo := range xo.sysClrs {
			ch3 <- cxo
		}
	}()

	name4 := SchemeClrTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		for _, cxo := range xo.schemeClrs {
			ch4 <- cxo
		}
	}()

	name5 := PrstClrTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		for _, cxo := range xo.prstClrs {
			ch5 <- cxo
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) Child(name string) Element {
	switch name {
	case ScrgbClrTagName:
		if len(xo.scrgbClrs) > 0 {
			return xo.scrgbClrs[0]
		}
	case SrgbClrTagName:
		if len(xo.srgbClrs) > 0 {
			return xo.srgbClrs[0]
		}
	case HslClrTagName:
		if len(xo.hslClrs) > 0 {
			return xo.hslClrs[0]
		}
	case SysClrTagName:
		if len(xo.sysClrs) > 0 {
			return xo.sysClrs[0]
		}
	case SchemeClrTagName:
		if len(xo.schemeClrs) > 0 {
			return xo.schemeClrs[0]
		}
	case PrstClrTagName:
		if len(xo.prstClrs) > 0 {
			return xo.prstClrs[0]
		}
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewChild(name string) Element {
	switch name {
	case ScrgbClrTagName:
		cxo := &ScrgbClr{}
		xo.scrgbClrs = append(xo.scrgbClrs, cxo)
		return cxo
	case SrgbClrTagName:
		cxo := &SrgbClr{}
		xo.srgbClrs = append(xo.srgbClrs, cxo)
		return cxo
	case HslClrTagName:
		cxo := &HslClr{}
		xo.hslClrs = append(xo.hslClrs, cxo)
		return cxo
	case SysClrTagName:
		cxo := &SysClr{}
		xo.sysClrs = append(xo.sysClrs, cxo)
		return cxo
	case SchemeClrTagName:
		cxo := &SchemeClr{}
		xo.schemeClrs = append(xo.schemeClrs, cxo)
		return cxo
	case PrstClrTagName:
		cxo := &PrstClr{}
		xo.prstClrs = append(xo.prstClrs, cxo)
		return cxo
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) ScrgbClrs() []*ScrgbClr {
	return xo.scrgbClrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewScrgbClr() *ScrgbClr {
	cxo := &ScrgbClr{nameSpace: xo.nameSpace}
	xo.scrgbClrs = append(xo.scrgbClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) UpdateScrgbClrs(cxos []*ScrgbClr) {
	xo.scrgbClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SrgbClrs() []*SrgbClr {
	return xo.srgbClrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewSrgbClr() *SrgbClr {
	cxo := &SrgbClr{nameSpace: xo.nameSpace}
	xo.srgbClrs = append(xo.srgbClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) UpdateSrgbClrs(cxos []*SrgbClr) {
	xo.srgbClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) HslClrs() []*HslClr {
	return xo.hslClrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewHslClr() *HslClr {
	cxo := &HslClr{nameSpace: xo.nameSpace}
	xo.hslClrs = append(xo.hslClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) UpdateHslClrs(cxos []*HslClr) {
	xo.hslClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SysClrs() []*SysClr {
	return xo.sysClrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewSysClr() *SysClr {
	cxo := &SysClr{nameSpace: xo.nameSpace}
	xo.sysClrs = append(xo.sysClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) UpdateSysClrs(cxos []*SysClr) {
	xo.sysClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) SchemeClrs() []*SchemeClr {
	return xo.schemeClrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewSchemeClr() *SchemeClr {
	cxo := &SchemeClr{nameSpace: xo.nameSpace}
	xo.schemeClrs = append(xo.schemeClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) UpdateSchemeClrs(cxos []*SchemeClr) {
	xo.schemeClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) PrstClrs() []*PrstClr {
	return xo.prstClrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) NewPrstClr() *PrstClr {
	cxo := &PrstClr{nameSpace: xo.nameSpace}
	xo.prstClrs = append(xo.prstClrs, cxo)
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipDuotone) UpdatePrstClrs(cxos []*PrstClr) {
	xo.prstClrs = cxos
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGraysclTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipGrayscl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) GetHue() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslHueAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetHue(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslHueAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) RemoveHue() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslHueAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) GetSat() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslSatAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetSat(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslSatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) RemoveSat() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslSatAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) GetLum() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslLumAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetLum(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslLumAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) RemoveLum() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHslLumAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipHsl) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) GetBright() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumBrightAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetBright(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumBrightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) RemoveBright() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumBrightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) GetContrast() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumContrastAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetContrast(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumContrastAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) RemoveContrast() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLumContrastAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipLum) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) GetHue() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintHueAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetHue(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintHueAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) RemoveHue() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintHueAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) GetAmt() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintAmtAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetAmt(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintAmtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) RemoveAmt() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTintAmtAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillBlipTint) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) GetL() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectLAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetL(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) RemoveL() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) GetT() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetT(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) RemoveT() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) GetR() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectRAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetR(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) RemoveR() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) GetB() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectBAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetB(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) RemoveB() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRectBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillSrcRect) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetTx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetTx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveTx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetTy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetTy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveTy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileTyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetSx() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSxAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetSx(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveSx() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetSy() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSyAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetSy(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveSy() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileSyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetFlip() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileFlipAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetFlip(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileFlipAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveFlip() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileFlipAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) GetAlgn() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileAlgnAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetAlgn(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileAlgnAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) RemoveAlgn() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTileAlgnAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillTile) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.fillRect; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) HasChildren() bool {
	return true
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) ReadNamedChildren() []*NamedChannel {
	name0 := ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fillRect != nil {
			ch0 <- xo.fillRect
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) Child(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTagName:
		return xo.fillRect
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) NewChild(name string) Element {
	switch name {
	case ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTagName:
		xo.fillRect = &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect{}
		return xo.fillRect
	}

	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) FillRect() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect {
	return xo.fillRect
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) NewFillRect() *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect {
	cxo := &ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect{nameSpace: xo.nameSpace}
	xo.fillRect = cxo
	return cxo
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretch) DeleteFillRect() {
	xo.fillRect = nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) GetL() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectLAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetL(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) RemoveL() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) GetT() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetT(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) RemoveT() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) GetR() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectRAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetR(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) RemoveR() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) GetB() string {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectBAttrName}
	return xo.GetAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetB(value string) {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectBAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) RemoveB() {
	name := xml.Name{Local: ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRectBAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstBlipFillStretchFillRect) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) Name() string {
	return ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFillTagName
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) HasCharData() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) CharData() string {
	return ""
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) SetCharData(charData string) {
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) HasChildren() bool {
	return false
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) Child(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) NewChild(name string) Element {
	return nil
}

func (xo *ThemeThemeElementsFmtSchemeBgFillStyleLstGrpFill) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeObjectDefaults) Name() string {
	return ThemeObjectDefaultsTagName
}

func (xo *ThemeObjectDefaults) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeObjectDefaults) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeObjectDefaults) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeObjectDefaults) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeObjectDefaults) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeObjectDefaults) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeObjectDefaults) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeObjectDefaults) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeObjectDefaults) HasCharData() bool {
	return false
}

func (xo *ThemeObjectDefaults) CharData() string {
	return ""
}

func (xo *ThemeObjectDefaults) SetCharData(charData string) {
}

func (xo *ThemeObjectDefaults) HasChildren() bool {
	return false
}

func (xo *ThemeObjectDefaults) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeObjectDefaults) Child(name string) Element {
	return nil
}

func (xo *ThemeObjectDefaults) NewChild(name string) Element {
	return nil
}

func (xo *ThemeObjectDefaults) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeExtraClrSchemeLst) Name() string {
	return ThemeExtraClrSchemeLstTagName
}

func (xo *ThemeExtraClrSchemeLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeExtraClrSchemeLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeExtraClrSchemeLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeExtraClrSchemeLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeExtraClrSchemeLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeExtraClrSchemeLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeExtraClrSchemeLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeExtraClrSchemeLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeExtraClrSchemeLst) HasCharData() bool {
	return false
}

func (xo *ThemeExtraClrSchemeLst) CharData() string {
	return ""
}

func (xo *ThemeExtraClrSchemeLst) SetCharData(charData string) {
}

func (xo *ThemeExtraClrSchemeLst) HasChildren() bool {
	return false
}

func (xo *ThemeExtraClrSchemeLst) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeExtraClrSchemeLst) Child(name string) Element {
	return nil
}

func (xo *ThemeExtraClrSchemeLst) NewChild(name string) Element {
	return nil
}

func (xo *ThemeExtraClrSchemeLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ThemeCustClrLst) Name() string {
	return ThemeCustClrLstTagName
}

func (xo *ThemeCustClrLst) NameSpace() string {
	return xo.nameSpace
}

func (xo *ThemeCustClrLst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ThemeCustClrLst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *ThemeCustClrLst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ThemeCustClrLst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ThemeCustClrLst) RemoveAttribute(name xml.Name) {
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

func (xo *ThemeCustClrLst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ThemeCustClrLst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ThemeCustClrLst) HasCharData() bool {
	return false
}

func (xo *ThemeCustClrLst) CharData() string {
	return ""
}

func (xo *ThemeCustClrLst) SetCharData(charData string) {
}

func (xo *ThemeCustClrLst) HasChildren() bool {
	return false
}

func (xo *ThemeCustClrLst) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ThemeCustClrLst) Child(name string) Element {
	return nil
}

func (xo *ThemeCustClrLst) NewChild(name string) Element {
	return nil
}

func (xo *ThemeCustClrLst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
