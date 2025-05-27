package types

import (
	"encoding/xml"
)

type Sst struct {
	nameSpace string
	attrs     []*xml.Attr
	sis       []*SstSi
	extLst    *ExtLst
}

type SstSi struct {
	nameSpace    string
	attrs        []*xml.Attr
	plainText    *PlainText
	richTextRuns []*RichTextRun
	rPhs         []*RPh
	phoneticPr   *PhoneticPr
}

const (
	SstTagName             = "sst"
	SstCountAttrName       = "count"
	SstUniqueCountAttrName = "uniqueCount"
	SstSiTagName           = "si"
)

func (xo *Sst) Name() string {
	return SstTagName
}

func (xo *Sst) NameSpace() string {
	return xo.nameSpace
}

func (xo *Sst) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.sis {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Sst) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Sst) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Sst) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Sst) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *Sst) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Sst) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Sst) GetCount() string {
	name := xml.Name{Local: SstCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *Sst) SetCount(value string) {
	name := xml.Name{Local: SstCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Sst) RemoveCount() {
	name := xml.Name{Local: SstCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Sst) GetUniqueCount() string {
	name := xml.Name{Local: SstUniqueCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *Sst) SetUniqueCount(value string) {
	name := xml.Name{Local: SstUniqueCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *Sst) RemoveUniqueCount() {
	name := xml.Name{Local: SstUniqueCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *Sst) HasCharData() bool {
	return false
}

func (xo *Sst) CharData() string {
	return ""
}

func (xo *Sst) SetCharData(charData string) {
}

func (xo *Sst) HasChildren() bool {
	return true
}

func (xo *Sst) ReadNamedChildren() []*NamedChannel {
	name0 := SstSiTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.sis {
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

func (xo *Sst) Child(name string) Element {
	switch name {
	case SstSiTagName:
		if len(xo.sis) > 0 {
			return xo.sis[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *Sst) NewChild(name string) Element {
	switch name {
	case SstSiTagName:
		cxo := &SstSi{}
		xo.sis = append(xo.sis, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *Sst) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Sst) Sis() []*SstSi {
	return xo.sis
}

func (xo *Sst) NewSi() *SstSi {
	cxo := &SstSi{nameSpace: xo.nameSpace}
	xo.sis = append(xo.sis, cxo)
	return cxo
}

func (xo *Sst) UpdateSis(cxos []*SstSi) {
	xo.sis = cxos
}

func (xo *Sst) DeleteSi(i int) {
	xo.sis = append(xo.sis[:i], xo.sis[i+1:]...)
}

func (xo *Sst) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *Sst) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *Sst) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *SstSi) Name() string {
	return SstSiTagName
}

func (xo *SstSi) NameSpace() string {
	return xo.nameSpace
}

func (xo *SstSi) SetNameSpace(nameSpace string, recursive bool) {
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

func (xo *SstSi) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *SstSi) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *SstSi) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *SstSi) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *SstSi) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *SstSi) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *SstSi) HasCharData() bool {
	return false
}

func (xo *SstSi) CharData() string {
	return ""
}

func (xo *SstSi) SetCharData(charData string) {
}

func (xo *SstSi) HasChildren() bool {
	return true
}

func (xo *SstSi) ReadNamedChildren() []*NamedChannel {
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

func (xo *SstSi) Child(name string) Element {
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

func (xo *SstSi) NewChild(name string) Element {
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

func (xo *SstSi) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *SstSi) PlainText() *PlainText {
	return xo.plainText
}

func (xo *SstSi) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *SstSi) DeletePlainText() {
	xo.plainText = nil
}

func (xo *SstSi) RichTextRuns() []*RichTextRun {
	return xo.richTextRuns
}

func (xo *SstSi) NewRichTextRun() *RichTextRun {
	cxo := &RichTextRun{nameSpace: xo.nameSpace}
	xo.richTextRuns = append(xo.richTextRuns, cxo)
	return cxo
}

func (xo *SstSi) UpdateRichTextRuns(cxos []*RichTextRun) {
	xo.richTextRuns = cxos
}

func (xo *SstSi) DeleteRichTextRun(i int) {
	xo.richTextRuns = append(xo.richTextRuns[:i], xo.richTextRuns[i+1:]...)
}

func (xo *SstSi) RPhs() []*RPh {
	return xo.rPhs
}

func (xo *SstSi) NewRPh() *RPh {
	cxo := &RPh{nameSpace: xo.nameSpace}
	xo.rPhs = append(xo.rPhs, cxo)
	return cxo
}

func (xo *SstSi) UpdateRPhs(cxos []*RPh) {
	xo.rPhs = cxos
}

func (xo *SstSi) DeleteRPh(i int) {
	xo.rPhs = append(xo.rPhs[:i], xo.rPhs[i+1:]...)
}

func (xo *SstSi) PhoneticPr() *PhoneticPr {
	return xo.phoneticPr
}

func (xo *SstSi) NewPhoneticPr() *PhoneticPr {
	cxo := &PhoneticPr{nameSpace: xo.nameSpace}
	xo.phoneticPr = cxo
	return cxo
}

func (xo *SstSi) DeletePhoneticPr() {
	xo.phoneticPr = nil
}
