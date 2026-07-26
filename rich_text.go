// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

// RichText represents the styled text in a cell.
type RichText struct {
	xo richTextType
}

type richTextType interface {
	PlainText() *types.PlainText
	NewPlainText() *types.PlainText
	DeletePlainText()
	RichTextRuns() []*types.RichTextRun
	NewRichTextRun() *types.RichTextRun
	UpdateRichTextRuns([]*types.RichTextRun)
	RPhs() []*types.RPh
	NewRPh() *types.RPh
	UpdateRPhs([]*types.RPh)
	PhoneticPr() *types.PhoneticPr
	NewPhoneticPr() *types.PhoneticPr
	DeletePhoneticPr()
}

// RichTextRun represents a portion of text sharing the same style in rich text.
type RichTextRun struct {
	xo *types.RichTextRun
}

// PhoneticRun represents the alphabetical hints displayed on top of complex
// symbols to aid reading especially in east asian languages.
type PhoneticRun struct {
	xo *types.RPh
}

// PhoneticPr represents the shared properties of phonetic runs in a rich text.
type PhoneticPr struct {
	xo *types.PhoneticPr
}

// Color represents the text color properties of a text run.
type Color struct {
	xo *types.Color
}

// Underline represents the underline properties of a text run.
type Underline string

// VericalAlign represents the vertical alignment properties of a text run.
type VerticalAlign string

// FontScheme represents the font schemes of a text run.
type FontScheme string

// CharType represents the character types in Japanese text.
type CharType string

// Alignment represents the text alignment properties of a text run.
type Alignment string

// Underline can be one of these values.
const (
	UnderlineSingle           Underline = "single"
	UnderlineDouble           Underline = "double"
	UnderlineSingleAccounting Underline = "singleAccounting"
	UnderlineDoubleAccounting Underline = "doubleAccounting"
	UnderlineNone             Underline = "none"
)

// VerticalAlign can be one of these values.
const (
	VerticalAlignBaseline    VerticalAlign = "baseline"
	VerticalAlignSuperScript VerticalAlign = "superscript"
	VerticalAlignSubScript   VerticalAlign = "subscript"
)

// FontScheme can be one of these values.
const (
	FontSchemeNone  FontScheme = "none"
	FontSchemeMajor FontScheme = "major"
	FontSchemeMinor FontScheme = "minor"
)

// CharType can be one of these values.
const (
	CharTypeHalfWidthKatakana CharType = "halfwidthKatakana"
	CharTypeFullWidthKatakana CharType = "fullwidthKatakana"
	CharTypeHiragana          CharType = "Hiragana"
	CharTypeNoConversion      CharType = "noConversion"
)

// Alignment can be one of these values.
const (
	AlignmentNoControl   Alignment = "noControl"
	AlignmentLeft        Alignment = "left"
	AlignmentCenter      Alignment = "center"
	AlignmentDistributed Alignment = "distributed"
)

var (
	underlineValues     = [5]Underline{UnderlineSingle, UnderlineDouble, UnderlineSingleAccounting, UnderlineDoubleAccounting, UnderlineNone}
	verticalAlignValues = [3]VerticalAlign{VerticalAlignBaseline, VerticalAlignSuperScript, VerticalAlignSubScript}
	fontSchemeValues    = [3]FontScheme{FontSchemeNone, FontSchemeMajor, FontSchemeMinor}
	charTypeValues      = [4]CharType{CharTypeHalfWidthKatakana, CharTypeFullWidthKatakana, CharTypeHiragana, CharTypeNoConversion}
	alignmentValues     = [4]Alignment{AlignmentNoControl, AlignmentLeft, AlignmentCenter, AlignmentDistributed}
)

// Text returns the plain text value of the rich text.
func (rt *RichText) Text() string {
	if rt == nil || rt.xo == nil {
		return ""
	}

	if runs := rt.xo.RichTextRuns(); len(runs) > 0 {
		var builder strings.Builder
		for _, run := range runs {
			if pt := run.PlainText(); pt != nil {
				builder.WriteString(pt.CharData())
			}
		}

		return builder.String()
	}

	if pt := rt.xo.PlainText(); pt != nil {
		return pt.CharData()
	}

	return ""
}

// SetPlainText sets the given string to the rich text and strips all styles.
func (rt *RichText) SetPlainText(str string) {
	if rt == nil || rt.xo == nil {
		return
	}

	rt.xo.UpdateRichTextRuns(nil)
	pt := rt.xo.PlainText()
	if pt == nil {
		pt = rt.xo.NewPlainText()
	}

	pt.SetCharData(str)
}

// RichTextRuns returns the text runs with unique styles for the rich text.
func (rt *RichText) RichTextRuns() []*RichTextRun {
	if rt == nil || rt.xo == nil {
		return nil
	}

	runs := rt.xo.RichTextRuns()
	rtrs := make([]*RichTextRun, len(runs))
	for i := 0; i < len(runs); i++ {
		rtrs[i] = &RichTextRun{xo: runs[i]}
	}

	return rtrs
}

// NewRichTextRun appends a new text run to the rich text and returns it.
func (rt *RichText) NewRichTextRun() *RichTextRun {
	if rt == nil || rt.xo == nil {
		return nil
	}

	rt.xo.DeletePlainText()
	return &RichTextRun{xo: rt.xo.NewRichTextRun()}
}

// RemoveRichTextRuns removes all text runs and sets the rich text to blank.
func (rt *RichText) RemoveRichTextRuns() {
	rt.SetPlainText("")
}

// PhoneticRuns returns the phonetic runs in the rich text.
func (rt *RichText) PhoneticRuns() []*PhoneticRun {
	if rt == nil || rt.xo == nil {
		return nil
	}

	runs := rt.xo.RPhs()
	phrs := make([]*PhoneticRun, len(runs))
	for i := 0; i < len(runs); i++ {
		phrs[i] = &PhoneticRun{xo: runs[i]}
	}

	return phrs
}

// NewPhoneticRun appends a new phonetic run to the rich text and returns it.
func (rt *RichText) NewPhoneticRun(start, end uint, str string) *PhoneticRun {
	if rt == nil || rt.xo == nil {
		return nil
	}

	if end <= start || str == "" {
		return nil
	}

	var prevEnd uint
	if runs := rt.xo.RPhs(); len(runs) > 0 {
		if eb := runs[len(runs)-1].GetEb(); eb != "" {
			var value uint
			if n, err := fmt.Sscanf(eb, "%d", &value); n == 1 && err == nil {
				prevEnd = value
			}
		}
	}

	if start < prevEnd {
		return nil
	}

	if chars := []rune(rt.Text()); int(end) > len(chars) {
		return nil
	}

	phr := &PhoneticRun{xo: rt.xo.NewRPh()}
	phr.xo.SetSb(fmt.Sprintf("%d", start))
	phr.xo.SetEb(fmt.Sprintf("%d", end))
	pt := phr.xo.NewPlainText()
	pt.SetCharData(str)
	return phr
}

// RemovePhoneticRuns removes all phonetic runs from the rich text.
func (rt *RichText) RemovePhoneticRuns() {
	if rt == nil || rt.xo == nil {
		return
	}

	rt.xo.UpdateRPhs(nil)
}

// PhoneticPr returns the phonetic properties of the rich text.
func (rt *RichText) PhoneticPr() *PhoneticPr {
	if rt == nil || rt.xo == nil {
		return nil
	}

	if phoneticPr := rt.xo.PhoneticPr(); phoneticPr != nil {
		return &PhoneticPr{xo: phoneticPr}
	}

	return nil
}

// NewPhoneticPr sets the phonetic properties to a new value and returns it.
func (rt *RichText) NewPhoneticPr() *PhoneticPr {
	if rt == nil || rt.xo == nil {
		return nil
	}

	phpr := &PhoneticPr{xo: rt.xo.NewPhoneticPr()}
	phpr.SetFontId(0)
	return phpr
}

// RemovePhoneticPr removes the phonetic properties from the rich text.
func (rt *RichText) RemovePhoneticPr() {
	if rt == nil || rt.xo == nil {
		return
	}

	rt.xo.DeletePhoneticPr()
}

func (rt *RichText) copyFrom(rtFrom *RichText) {
	rt.xo.DeletePlainText()
	if ptFrom := rtFrom.xo.PlainText(); ptFrom != nil {
		pt := rt.xo.NewPlainText()
		pt.SetCharData(ptFrom.CharData())
	}

	rt.xo.UpdateRichTextRuns(nil)
	for _, rtrFrom := range rtFrom.RichTextRuns() {
		rtr := rt.NewRichTextRun()
		rtr.copyFrom(rtrFrom)
	}

	rt.RemovePhoneticRuns()
	for _, phrFrom := range rtFrom.PhoneticRuns() {
		rt.NewPhoneticRun(phrFrom.Start(), phrFrom.End(), phrFrom.Text())
	}

	rt.RemovePhoneticPr()
	if phprFrom := rtFrom.PhoneticPr(); phprFrom != nil {
		phpr := rt.NewPhoneticPr()
		phpr.copyFrom(phprFrom)
	}
}

func (rt *RichText) hash() string {
	h := fnv.New128a()
	if pt := rt.xo.PlainText(); pt != nil {
		fmt.Fprintf(h, "%s", pt.CharData())
	}

	for _, rtr := range rt.RichTextRuns() {
		fmt.Fprintf(h, "%s", rtr.hash())
	}

	for _, phr := range rt.PhoneticRuns() {
		fmt.Fprintf(h, "%s", phr.hash())
	}

	if phpr := rt.PhoneticPr(); phpr != nil {
		fmt.Fprintf(h, "%s", phpr.hash())
	}

	return string(h.Sum(nil))
}

// Text returns the text value of the text run.
func (rtr *RichTextRun) Text() string {
	if rtr == nil || rtr.xo == nil {
		return ""
	}

	if t := rtr.xo.PlainText(); t != nil {
		return t.CharData()
	}

	return ""
}

// SetText sets the text value of the text run.
func (rtr *RichTextRun) SetText(str string) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	t := rtr.xo.PlainText()
	if t == nil {
		t = rtr.xo.NewPlainText()
	}

	t.SetCharData(str)
}

// FontName returns the name of the text run font.
func (rtr *RichTextRun) FontName() string {
	if rtr == nil || rtr.xo == nil {
		return ""
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
		if rFont := rPr.RFont(); rFont != nil {
			return rFont.GetVal()
		}
	}

	return ""
}

// SetFontName sets the text run font.
func (rtr *RichTextRun) SetFontName(fontName string) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && fontName == "" {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Charset returns the character set index of the text run, if set.
func (rtr *RichTextRun) Charset() (uint8, bool) {
	if rtr == nil || rtr.xo == nil {
		return 0, false
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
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

// SetCharset sets or removes the character set of the text run.
func (rtr *RichTextRun) SetCharset(value uint8, remove bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && remove {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// FontFamily returns the font family of the text run, if set.
func (rtr *RichTextRun) FontFamily() (uint8, bool) {
	if rtr == nil || rtr.xo == nil {
		return 0, false
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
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

// SetFontFamily sets or removes the font family of the text run.
func (rtr *RichTextRun) SetFontFamily(value uint8, remove bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && remove {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Bold returns whether bold is applied on the text run.
func (rtr *RichTextRun) Bold() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// SetBold sets the bold property of the text run.
func (rtr *RichTextRun) SetBold(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Italic returns whether italic is applied on the text run.
func (rtr *RichTextRun) Italic() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// SetItalic set the italic property of the text run.
func (rtr *RichTextRun) SetItalic(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Strike returns whether strike is applied to the text run.
func (rtr *RichTextRun) Strike() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// SetStrike sets the strike property of the text run.
func (rtr *RichTextRun) SetStrike(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Outline returns whether outline is applies to the text run.
func (rtr *RichTextRun) Outline() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// Outline sets the outline property of the text run.
func (rtr *RichTextRun) SetOutline(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Shadow returns whether shadow is applied to the text run.
func (rtr *RichTextRun) Shadow() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// SetShadow sets the shadow property of the text run.
func (rtr *RichTextRun) SetShadow(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Condense returns whether condense is applied to the text run.
func (rtr *RichTextRun) Condense() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// SetCondense sets the condense property of the text run.
func (rtr *RichTextRun) SetCondense(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Extend returns whether extend is applied to the text run.
func (rtr *RichTextRun) Extend() bool {
	if rtr == nil || rtr.xo == nil {
		return false
	}

	rPr := rtr.xo.RPr()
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

// SetExtend sets the extend property of the text run.
func (rtr *RichTextRun) SetExtend(value bool) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && !value {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Color returns the color applied to the text run.
func (rtr *RichTextRun) Color() *Color {
	if rtr == nil || rtr.xo == nil {
		return nil
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
		if color := rPr.Color(); color != nil {
			return &Color{xo: color}
		}
	}

	return nil
}

// NewColor sets a new color to the text run and returns it.
func (rtr *RichTextRun) NewColor() *Color {
	if rtr == nil || rtr.xo == nil {
		return nil
	}

	rPr := rtr.xo.RPr()
	if rPr == nil {
		rPr = rtr.xo.NewRPr()
	}

	return &Color{xo: rPr.NewColor()}
}

// RemoveColor removes the color of the text run.
func (rtr *RichTextRun) RemoveColor() {
	if rtr == nil || rtr.xo == nil {
		return
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
		rPr.DeleteColor()
	}
}

// FontSize returns the font size of the text run.
func (rtr *RichTextRun) FontSize() float64 {
	if rtr == nil || rtr.xo == nil {
		return 0.0
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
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

// SetFontSize sets the font size of the text run.
func (rtr *RichTextRun) SetFontSize(value float64) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil || value <= 0.0 {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// Underline returns the underline applied to the text run.
func (rtr *RichTextRun) Underline() Underline {
	if rtr == nil || rtr.xo == nil {
		return UnderlineNone
	}

	rPr := rtr.xo.RPr()
	if rPr == nil {
		return UnderlineNone
	}

	u := rPr.U()
	if u == nil {
		return UnderlineNone
	}

	return Underline(u.GetVal()).clean()
}

// SetUnderline sets the underline property of the text run.
func (rtr *RichTextRun) SetUnderline(value Underline) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && value == UnderlineNone {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// VerticalAlign returns the vertical alignment applied to the text run.
func (rtr *RichTextRun) VerticalAlign() VerticalAlign {
	if rtr == nil || rtr.xo == nil {
		return VerticalAlignBaseline
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
		if vertAlign := rPr.VertAlign(); vertAlign != nil {
			return VerticalAlign(vertAlign.GetVal()).clean()
		}
	}

	return VerticalAlignBaseline
}

// SetVerticalAlign sets the vertical alignment property of the text run.
func (rtr *RichTextRun) SetVerticalAlign(value VerticalAlign) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && value == VerticalAlignBaseline {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

// FontScheme returns the font scheme of the text run.
func (rtr *RichTextRun) FontScheme() FontScheme {
	if rtr == nil || rtr.xo == nil {
		return FontSchemeNone
	}

	if rPr := rtr.xo.RPr(); rPr != nil {
		if scheme := rPr.Scheme(); scheme != nil {
			return FontScheme(scheme.GetVal()).clean()
		}
	}

	return FontSchemeNone
}

// SetFontScheme sets the font scheme of text run.
func (rtr *RichTextRun) SetFontScheme(value FontScheme) {
	if rtr == nil || rtr.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	rPr := rtr.xo.RPr()
	if rPr == nil && value == FontSchemeNone {
		return
	}

	if rPr == nil {
		rPr = rtr.xo.NewRPr()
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

func (rtr *RichTextRun) copyFrom(rtrFrom *RichTextRun) {
	rtr.SetText(rtrFrom.Text())
	rtr.SetFontName(rtrFrom.FontName())
	if charset, ok := rtrFrom.Charset(); ok {
		rtr.SetCharset(charset, false)
	} else {
		rtr.SetCharset(0, true)
	}

	if family, ok := rtrFrom.FontFamily(); ok {
		rtr.SetFontFamily(family, false)
	} else {
		rtr.SetFontFamily(0, true)
	}

	rtr.SetBold(rtrFrom.Bold())
	rtr.SetItalic(rtrFrom.Italic())
	rtr.SetStrike(rtrFrom.Strike())
	rtr.SetOutline(rtrFrom.Outline())
	rtr.SetShadow(rtrFrom.Shadow())
	rtr.SetCondense(rtrFrom.Condense())
	rtr.SetExtend(rtrFrom.Extend())
	if colorFrom := rtrFrom.Color(); colorFrom != nil {
		color := rtr.NewColor()
		color.copyFrom(colorFrom)
	} else {
		rtr.RemoveColor()
	}

	rtr.SetFontSize(rtrFrom.FontSize())
	rtr.SetUnderline(rtrFrom.Underline())
	rtr.SetVerticalAlign(rtrFrom.VerticalAlign())
	rtr.SetFontScheme(rtrFrom.FontScheme())
}

func (rtr *RichTextRun) hash() string {
	h := fnv.New128a()
	if str := rtr.Text(); str != "" {
		fmt.Fprintf(h, "%s", str)
	}

	if fontName := rtr.FontName(); fontName != "" {
		fmt.Fprintf(h, "%s", fontName)
	}

	if charset, ok := rtr.Charset(); ok {
		fmt.Fprintf(h, "%d", charset)
	}

	if fontFamily, ok := rtr.FontFamily(); ok {
		fmt.Fprintf(h, "%d", fontFamily)
	}

	if rtr.Bold() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rtr.Italic() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rtr.Strike() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rtr.Outline() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rtr.Shadow() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rtr.Condense() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if rtr.Extend() {
		fmt.Fprintf(h, "%d", 1)
	} else {
		fmt.Fprintf(h, "%d", 0)
	}

	if color := rtr.Color(); color != nil {
		fmt.Fprintf(h, "%s", color.hash())
	}

	if fontSize := rtr.FontSize(); fontSize > 0.0 {
		fmt.Fprintf(h, "%g", fontSize)
	}

	if underline := rtr.Underline(); underline != UnderlineNone {
		fmt.Fprintf(h, "%s", underline)
	}

	if verticalAlign := rtr.VerticalAlign(); verticalAlign != VerticalAlignBaseline {
		fmt.Fprintf(h, "%s", verticalAlign)
	}

	if fontScheme := rtr.FontScheme(); fontScheme != FontSchemeNone {
		fmt.Fprintf(h, "%s", fontScheme)
	}

	return string(h.Sum(nil))
}

// Start returns the index of the byte at which the phonetic run starts.
func (phr *PhoneticRun) Start() uint {
	if phr == nil || phr.xo == nil {
		return 0
	}

	if sb := phr.xo.GetSb(); sb != "" {
		var value uint
		if n, err := fmt.Sscanf(sb, "%d", &value); n == 1 && err == nil {
			return value
		}
	}

	return 0
}

// End returns the index of the byte at which the phonetic run ends.
func (phr *PhoneticRun) End() uint {
	if phr == nil || phr.xo == nil {
		return 0
	}

	if eb := phr.xo.GetEb(); eb != "" {
		var value uint
		if n, err := fmt.Sscanf(eb, "%d", &value); n == 1 && err == nil {
			return value
		}
	}

	return 0
}

// Text returns the plain text value of the phonetic run.
func (phr *PhoneticRun) Text() string {
	if phr == nil || phr.xo == nil {
		return ""
	}

	if pt := phr.xo.PlainText(); pt != nil {
		return pt.CharData()
	}

	return ""
}

func (phr *PhoneticRun) hash() string {
	h := fnv.New32a()
	fmt.Fprintf(h, "%d", phr.Start())
	fmt.Fprintf(h, "%d", phr.End())
	fmt.Fprintf(h, "%s", phr.Text())
	return string(h.Sum(nil))
}

// FontId returns the font id applied to the phonetic properties.
func (phpr *PhoneticPr) FontId() uint {
	if phpr == nil || phpr.xo == nil {
		return 0
	}

	if fontId := phpr.xo.GetFontId(); fontId != "" {
		var value uint
		if n, err := fmt.Sscanf(fontId, "%d", &value); n == 1 && err == nil {
			return value
		}
	}

	return 0
}

// SetFontId sets the font id to the phonetic properties.
func (phpr *PhoneticPr) SetFontId(value uint) {
	if phpr == nil || phpr.xo == nil {
		return
	}

	phpr.xo.SetFontId(fmt.Sprintf("%d", value))
}

// CharType returns the character type applied to the phonetic properties.
func (phpr *PhoneticPr) CharType() CharType {
	if phpr == nil || phpr.xo == nil {
		return CharTypeFullWidthKatakana
	}

	return CharType(phpr.xo.GetType()).clean()
}

// SetCharType sets the given character type to the phonetic properties.
func (phpr *PhoneticPr) SetCharType(value CharType) {
	if phpr == nil || phpr.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	if value == CharTypeFullWidthKatakana {
		phpr.xo.RemoveType()
		return
	}

	phpr.xo.SetType(string(value))
}

// Alignment returns the alignment applied to the phonetic properties.
func (phpr *PhoneticPr) Alignment() Alignment {
	if phpr == nil || phpr.xo == nil {
		return AlignmentLeft
	}

	return Alignment(phpr.xo.GetAlignment()).clean()
}

// SetAlignment sets the given alignment property to phonetic properties.
func (phpr *PhoneticPr) SetAlignment(value Alignment) {
	if phpr == nil || phpr.xo == nil {
		return
	}

	if value != value.clean() {
		return
	}

	if value == AlignmentLeft {
		phpr.xo.RemoveAlignment()
		return
	}

	phpr.xo.SetAlignment(string(value))
}

func (phpr *PhoneticPr) copyFrom(phprFrom *PhoneticPr) {
	phpr.SetFontId(phprFrom.FontId())
	phpr.SetCharType(phprFrom.CharType())
	phpr.SetAlignment(phprFrom.Alignment())
}

func (phpr *PhoneticPr) hash() string {
	h := fnv.New32a()
	fmt.Fprintf(h, "%d", phpr.FontId())
	if charType := phpr.CharType(); charType != CharTypeFullWidthKatakana {
		fmt.Fprintf(h, "%s", phpr.CharType())
	}

	if alignment := phpr.Alignment(); alignment != AlignmentLeft {
		fmt.Fprintf(h, "%s", phpr.Alignment())
	}

	return string(h.Sum(nil))
}

// Auto returns whether the color is set to auto, if set.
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

// SetAuto sets or removes the auto property of the color.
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

// Index returns the index of the color, if set.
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

// SetIndex sets or removes the color index.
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

// RGB returns the rgb property of the color, if set.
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

// Set RGB sets or removes the rgb property of the color.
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

// Theme returns the color theme, if set.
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

// SetTheme sets or removes the color theme.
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

// Tint returns the color tint.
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

// SetTint sets the color tint.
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

func (color *Color) copyFrom(colorFrom *Color) {
	if auto, ok := colorFrom.Auto(); ok {
		color.SetAuto(auto, false)
	} else {
		color.SetAuto(false, true)
	}

	if index, ok := colorFrom.Index(); ok {
		color.SetIndex(index, false)
	} else {
		color.SetIndex(0, true)
	}

	if rgb, ok := colorFrom.RGB(); ok {
		color.SetRGB(rgb, false)
	} else {
		color.SetRGB(0, true)
	}

	if theme, ok := colorFrom.Theme(); ok {
		color.SetTheme(theme, false)
	} else {
		color.SetTheme(0, true)
	}

	color.SetTint(colorFrom.Tint())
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

func (value CharType) clean() CharType {
	for _, v := range charTypeValues {
		if value == v {
			return value
		}
	}

	return CharTypeFullWidthKatakana
}

func (value Alignment) clean() Alignment {
	for _, v := range alignmentValues {
		if value == v {
			return value
		}
	}

	return AlignmentLeft
}
