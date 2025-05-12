package spreadsheet

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type RichText struct {
	xo *types.RichText
}

type Color struct {
	xo *types.RichTextRPrColor
}

type Underline string
type VerticalAlign string
type FontScheme string

const (
	UnderlineSingle           Underline = "single"
	UnderlineDouble           Underline = "double"
	UnderlineSingleAccounting Underline = "singleAccounting"
	UnderlineDoubleAccounting Underline = "doubleAccounting"
	UnderlineNone             Underline = "none"
)

const (
	VerticalAlignBaseline    VerticalAlign = "baseline"
	VerticalAlignSuperScript VerticalAlign = "superscript"
	VerticalAlignSubScript   VerticalAlign = "subscript"
)

const (
	FontSchemeNone  FontScheme = "none"
	FontSchemeMajor FontScheme = "major"
	FontSchemeMinor FontScheme = "minor"
)

var (
	underlineValues     = [5]Underline{UnderlineSingle, UnderlineDouble, UnderlineSingleAccounting, UnderlineDoubleAccounting, UnderlineNone}
	verticalAlignValues = [3]VerticalAlign{VerticalAlignBaseline, VerticalAlignSuperScript, VerticalAlignSubScript}
	fontSchemeValues    = [3]FontScheme{FontSchemeNone, FontSchemeMajor, FontSchemeMinor}
)

func NewRichText(str string) *RichText {
	rt := &RichText{xo: &types.RichText{}}
	pt := rt.xo.NewPlainText()
	pt.SetCharData(str)
	return rt
}

func (rt *RichText) hash() string {
	h := fnv.New128a()
	if fontName := rt.FontName(); fontName != "" {
		fmt.Fprintf(h, "%s", fontName)
	}

	if charset, ok := rt.Charset(); ok {
		fmt.Fprintf(h, "%d", charset)
	}

	if fontFamily, ok := rt.FontFamily(); ok {
		fmt.Fprintf(h, "%d", fontFamily)
	}

	if rt.Bold() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rt.Italic() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rt.Strike() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rt.Outline() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rt.Shadow() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rt.Condense() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rt.Extend() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if color := rt.Color(); color != nil {
		fmt.Fprintf(h, "%s", color.hash())
	}

	if fontSize := rt.FontSize(); fontSize > 0.0 {
		fmt.Fprintf(h, "%g", fontSize)
	}

	if underline := rt.Underline(); underline != UnderlineNone {
		fmt.Fprintf(h, "%s", underline)
	}

	if verticalAlign := rt.VerticalAlign(); verticalAlign != VerticalAlignBaseline {
		fmt.Fprintf(h, "%s", verticalAlign)
	}

	if fontScheme := rt.FontScheme(); fontScheme != FontSchemeNone {
		fmt.Fprintf(h, "%s", fontScheme)
	}

	return string(h.Sum(nil))
}

func (rt *RichText) FontName() string {
	if rt == nil || rt.xo == nil {
		return ""
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if rFont := rPr.RFont(); rFont != nil {
			return rFont.GetVal()
		}
	}

	return ""
}

func (rt *RichText) SetFontName(fontName string) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && fontName == "" {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if fontName == "" {
		rPr.DeleteRFont()
		return
	}

	rFont := rPr.RFont()
	if rFont == nil {
		rFont = rPr.NewRFont()
	}

	rFont.SetVal(fontName)
}

func (rt *RichText) Charset() (uint8, bool) {
	if rt == nil || rt.xo == nil {
		return 0, false
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if charset := rPr.Charset(); charset != nil {
			if val := charset.GetVal(); val != "" {
				var value uint8
				if n, err := fmt.Sscanf(val, "%d", &value); n == 1 && err == nil {
					return value, true
				}
			}
		}
	}

	return 0, false
}

func (rt *RichText) SetCharset(value uint8, remove bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && remove {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if remove {
		rPr.DeleteCharset()
		return
	}

	charset := rPr.Charset()
	if charset == nil {
		charset = rPr.NewCharset()
	}

	charset.SetVal(fmt.Sprintf("%d", value))
}

func (rt *RichText) FontFamily() (uint8, bool) {
	if rt == nil || rt.xo == nil {
		return 0, false
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if family := rPr.Family(); family != nil {
			if val := family.GetVal(); val != "" {
				var value uint8
				if n, err := fmt.Sscanf(val, "%d", &value); n == 1 && err == nil {
					return value, true
				}
			}
		}
	}

	return 0, false
}

func (rt *RichText) SetFontFamily(value uint8, remove bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && remove {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if remove {
		rPr.DeleteFamily()
		return
	}

	family := rPr.Family()
	if family == nil {
		family = rPr.NewFamily()
	}

	family.SetVal(fmt.Sprintf("%d", value))
}

func (rt *RichText) Bold() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	b := rPr.B()
	if b == nil {
		return false
	}

	if val := b.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetBold(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteB()
		return
	}

	b := rPr.B()
	if b == nil {
		b = rPr.NewB()
	}

	b.RemoveVal()
}

func (rt *RichText) Italic() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	i := rPr.I()
	if i == nil {
		return false
	}

	if val := i.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetItalic(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteI()
		return
	}

	i := rPr.I()
	if i == nil {
		i = rPr.NewI()
	}

	i.RemoveVal()
}

func (rt *RichText) Strike() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	strike := rPr.Strike()
	if strike == nil {
		return false
	}

	if val := strike.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetStrike(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteStrike()
		return
	}

	strike := rPr.Strike()
	if strike == nil {
		strike = rPr.NewStrike()
	}

	strike.RemoveVal()
}

func (rt *RichText) Outline() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	outline := rPr.Outline()
	if outline == nil {
		return false
	}

	if val := outline.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetOutline(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteOutline()
		return
	}

	outline := rPr.Outline()
	if outline == nil {
		outline = rPr.NewOutline()
	}

	outline.RemoveVal()
}

func (rt *RichText) Shadow() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	shadow := rPr.Shadow()
	if shadow == nil {
		return false
	}

	if val := shadow.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetShadow(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteShadow()
		return
	}

	shadow := rPr.Shadow()
	if shadow == nil {
		shadow = rPr.NewShadow()
	}

	shadow.RemoveVal()
}

func (rt *RichText) Condense() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	condense := rPr.Condense()
	if condense == nil {
		return false
	}

	if val := condense.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetCondense(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteCondense()
		return
	}

	condense := rPr.Condense()
	if condense == nil {
		condense = rPr.NewCondense()
	}

	condense.RemoveVal()
}

func (rt *RichText) Extend() bool {
	if rt == nil || rt.xo == nil {
		return false
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return false
	}

	extend := rPr.Extend()
	if extend == nil {
		return false
	}

	if val := extend.GetVal(); val == "0" || val == "false" {
		return false
	}

	return true
}

func (rt *RichText) SetExtend(value bool) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if !value {
		rPr.DeleteExtend()
		return
	}

	extend := rPr.Extend()
	if extend == nil {
		extend = rPr.NewExtend()
	}

	extend.RemoveVal()
}

func (rt *RichText) Color() *Color {
	if rt == nil || rt.xo == nil {
		return nil
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if color := rPr.Color(); color != nil {
			return &Color{xo: color}
		}
	}

	return nil
}

func (rt *RichText) NewColor() *Color {
	if rt == nil || rt.xo == nil {
		return nil
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	return &Color{xo: rPr.NewColor()}
}

func (rt *RichText) RemoveColor() {
	if rt == nil || rt.xo == nil {
		return
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		rPr.DeleteColor()
	}
}

func (rt *RichText) FontSize() float64 {
	if rt == nil || rt.xo == nil {
		return 0.0
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if sz := rPr.Sz(); sz != nil {
			if val := sz.GetVal(); val != "" {
				var value float64
				if n, err := fmt.Sscanf(val, "%g", &value); n == 1 && err == nil {
					return value
				}
			}
		}
	}

	return 0.0
}

func (rt *RichText) SetFontSize(value float64) {
	if rt == nil || rt.xo == nil {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil || value <= 0.0 {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if value <= 0.0 {
		rPr.DeleteSz()
		return
	}

	sz := rPr.Sz()
	if sz == nil {
		sz = rPr.NewSz()
	}

	sz.SetVal(fmt.Sprintf("%g", value))
}

func (rt *RichText) Underline() Underline {
	if rt == nil || rt.xo == nil {
		return UnderlineNone
	}

	rPr := rt.xo.RPr()
	if rPr == nil {
		return UnderlineNone
	}

	u := rPr.U()
	if u == nil {
		return UnderlineNone
	}

	return Underline(u.GetVal()).clean()
}

func (rt *RichText) SetUnderline(value Underline) {
	if rt == nil || rt.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && value == UnderlineNone {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if value == UnderlineNone {
		rPr.DeleteU()
		return
	}

	u := rPr.U()
	if u == nil {
		u = rPr.NewU()
	}

	if value == UnderlineSingle {
		u.RemoveVal()
		return
	}

	u.SetVal(string(value))
}

func (rt *RichText) VerticalAlign() VerticalAlign {
	if rt == nil || rt.xo == nil {
		return VerticalAlignBaseline
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if vertAlign := rPr.VertAlign(); vertAlign != nil {
			return VerticalAlign(vertAlign.GetVal()).clean()
		}
	}

	return VerticalAlignBaseline
}

func (rt *RichText) SetVericalAlign(value VerticalAlign) {
	if rt == nil || rt.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && value == VerticalAlignBaseline {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if value == VerticalAlignBaseline {
		rPr.DeleteVertAlign()
		return
	}

	vertAlign := rPr.VertAlign()
	if vertAlign == nil {
		vertAlign = rPr.NewVertAlign()
	}

	vertAlign.SetVal(string(value))
}

func (rt *RichText) FontScheme() FontScheme {
	if rt == nil || rt.xo == nil {
		return FontSchemeNone
	}

	if rPr := rt.xo.RPr(); rPr != nil {
		if scheme := rPr.Scheme(); scheme != nil {
			return FontScheme(scheme.GetVal()).clean()
		}
	}

	return FontSchemeNone
}

func (rt *RichText) SetFontScheme(value FontScheme) {
	if rt == nil || rt.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	rPr := rt.xo.RPr()
	if rPr == nil && value == FontSchemeNone {
		return
	}

	if rPr == nil {
		rPr = rt.xo.NewRPr()
	}

	if value == FontSchemeNone {
		rPr.DeleteScheme()
		return
	}

	scheme := rPr.Scheme()
	if scheme == nil {
		scheme = rPr.NewScheme()
	}

	scheme.SetVal(string(value))
}

func (color *Color) hash() string {
	h := fnv.New32a()
	if auto, ok := color.Auto(); ok {
		if auto {
			fmt.Fprintf(h, "%d", 1)
		} else {
			fmt.Fprintf(h, "%d", 0)
		}
	}

	if index, ok := color.Index(); ok {
		fmt.Fprintf(h, "%d", index)
	}

	if rgb, ok := color.RGB(); ok {
		fmt.Fprintf(h, "%d", rgb)
	}

	if theme, ok := color.Theme(); ok {
		fmt.Fprintf(h, "%d", theme)
	}

	if tint := color.Tint(); tint != 0.0 {
		fmt.Fprintf(h, "%g", tint)
	}

	return string(h.Sum(nil))
}

func (color *Color) Auto() (bool, bool) {
	if color == nil || color.xo == nil {
		return false, false
	}

	auto := color.xo.GetAuto()
	if auto == "0" || auto == "false" {
		return false, true
	}

	if auto == "1" || auto == "true" {
		return true, true
	}

	return false, false
}

func (color *Color) SetAuto(auto, remove bool) {
	if color == nil || color.xo == nil {
		return
	}

	if remove {
		color.xo.RemoveAuto()
		return
	}

	if auto {
		color.xo.SetAuto("1")
		return
	}

	color.xo.SetAuto("0")
}

func (color *Color) Index() (uint, bool) {
	if color == nil || color.xo == nil {
		return 0, false
	}

	if indexed := color.xo.GetIndexed(); indexed != "" {
		var index uint
		if n, err := fmt.Sscanf(indexed, "%d", &index); n == 1 && err == nil {
			return index, true
		}
	}

	return 0, false
}

func (color *Color) SetIndex(index uint, remove bool) {
	if color == nil || color.xo == nil {
		return
	}

	if remove {
		color.xo.RemoveIndexed()
		return
	}

	color.xo.SetIndexed(fmt.Sprintf("%d", index))
}

func (color *Color) RGB() (uint16, bool) {
	if color == nil || color.xo == nil {
		return 0, false
	}

	if rgb := color.xo.GetRgb(); len(rgb) == 4 {
		var value uint16
		if n, err := fmt.Sscanf(strings.ToLower(rgb), "%x", &value); n == 1 && err == nil {
			return value, true
		}
	}

	return 0, false
}

func (color *Color) SetRGB(value uint16, remove bool) {
	if color == nil || color.xo == nil {
		return
	}

	if remove {
		color.xo.RemoveRgb()
		return
	}

	color.xo.SetRgb(fmt.Sprintf("%04x", value))
}

func (color *Color) Theme() (uint, bool) {
	if color == nil || color.xo == nil {
		return 0, false
	}

	if theme := color.xo.GetTheme(); theme != "" {
		var value uint
		if n, err := fmt.Sscanf(theme, "%d", &value); n == 1 && err == nil {
			return value, true
		}
	}

	return 0, false
}

func (color *Color) SetTheme(value uint, remove bool) {
	if color == nil || color.xo == nil {
		return
	}

	if remove {
		color.xo.RemoveTheme()
		return
	}

	color.xo.SetTheme(fmt.Sprintf("%d", value))
}

func (color *Color) Tint() float64 {
	if color == nil || color.xo == nil {
		return 0.0
	}

	if tint := color.xo.GetTint(); tint != "" {
		var value float64
		if n, err := fmt.Sscanf(tint, "%g", &value); n == 1 && err == nil {
			if value >= -1.0 && value <= 1.0 {
				return value
			}
		}
	}

	return 0.0
}

func (color *Color) SetTint(value float64) {
	if color == nil || color.xo == nil {
		return
	}

	if value < -1.0 || value > 1.0 {
		return
	}

	if value == 0.0 {
		color.xo.RemoveTint()
		return
	}

	color.xo.SetTint(fmt.Sprintf("%g", value))
}

func (value Underline) clean() Underline {
	for _, v := range underlineValues {
		if value == v {
			return value
		}
	}

	return UnderlineSingle
}

func (value VerticalAlign) clean() VerticalAlign {
	for _, v := range verticalAlignValues {
		if value == v {
			return value
		}
	}

	return VerticalAlignBaseline
}

func (value FontScheme) clean() FontScheme {
	for _, v := range fontSchemeValues {
		if value == v {
			return value
		}
	}

	return FontSchemeNone
}
