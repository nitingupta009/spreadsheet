package types

import (
	"encoding/xml"
)

type CalcChain struct {
	nameSpace string
	attrs     []*xml.Attr
	cs        []*CalcChainC
	extLst    *ExtLst
}

type CalcChainC struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	CalcChainTagName    = "calcChain"
	CalcChainCTagName   = "c"
	CalcChainCRAttrName = "r"
	CalcChainCIAttrName = "i"
	CalcChainCSAttrName = "s"
	CalcChainCLAttrName = "l"
	CalcChainCTAttrName = "t"
	CalcChainCAAttrName = "a"
)

func (xo *CalcChain) Name() string {
	return CalcChainTagName
}

func (xo *CalcChain) NameSpace() string {
	return xo.nameSpace
}

func (xo *CalcChain) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.cs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *CalcChain) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CalcChain) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CalcChain) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CalcChain) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CalcChain) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CalcChain) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CalcChain) HasCharData() bool {
	return false
}

func (xo *CalcChain) CharData() string {
	return ""
}

func (xo *CalcChain) SetCharData(charData string) {
}

func (xo *CalcChain) HasChildren() bool {
	return true
}

func (xo *CalcChain) ReadNamedChildren() []*NamedChannel {
	name0 := CalcChainCTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.cs {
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

func (xo *CalcChain) Child(name string) Element {
	switch name {
	case CalcChainCTagName:
		if len(xo.cs) > 0 {
			return xo.cs[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *CalcChain) NewChild(name string) Element {
	switch name {
	case CalcChainCTagName:
		cxo := &CalcChainC{}
		xo.cs = append(xo.cs, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *CalcChain) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CalcChain) Cs() []*CalcChainC {
	return xo.cs
}

func (xo *CalcChain) NewC() *CalcChainC {
	cxo := &CalcChainC{nameSpace: xo.nameSpace}
	xo.cs = append(xo.cs, cxo)
	return cxo
}

func (xo *CalcChain) UpdateCs(cxos []*CalcChainC) {
	xo.cs = cxos
}

func (xo *CalcChain) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *CalcChain) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *CalcChain) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *CalcChainC) Name() string {
	return CalcChainCTagName
}

func (xo *CalcChainC) NameSpace() string {
	return xo.nameSpace
}

func (xo *CalcChainC) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CalcChainC) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CalcChainC) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CalcChainC) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CalcChainC) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CalcChainC) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CalcChainC) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CalcChainC) GetR() string {
	name := xml.Name{Local: CalcChainCRAttrName}
	return xo.GetAttribute(name)
}

func (xo *CalcChainC) SetR(value string) {
	name := xml.Name{Local: CalcChainCRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CalcChainC) RemoveR() {
	name := xml.Name{Local: CalcChainCRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CalcChainC) GetI() string {
	name := xml.Name{Local: CalcChainCIAttrName}
	return xo.GetAttribute(name)
}

func (xo *CalcChainC) SetI(value string) {
	name := xml.Name{Local: CalcChainCIAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CalcChainC) RemoveI() {
	name := xml.Name{Local: CalcChainCIAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CalcChainC) GetS() string {
	name := xml.Name{Local: CalcChainCSAttrName}
	return xo.GetAttribute(name)
}

func (xo *CalcChainC) SetS(value string) {
	name := xml.Name{Local: CalcChainCSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CalcChainC) RemoveS() {
	name := xml.Name{Local: CalcChainCSAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CalcChainC) GetL() string {
	name := xml.Name{Local: CalcChainCLAttrName}
	return xo.GetAttribute(name)
}

func (xo *CalcChainC) SetL(value string) {
	name := xml.Name{Local: CalcChainCLAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CalcChainC) RemoveL() {
	name := xml.Name{Local: CalcChainCLAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CalcChainC) GetT() string {
	name := xml.Name{Local: CalcChainCTAttrName}
	return xo.GetAttribute(name)
}

func (xo *CalcChainC) SetT(value string) {
	name := xml.Name{Local: CalcChainCTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CalcChainC) RemoveT() {
	name := xml.Name{Local: CalcChainCTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CalcChainC) GetA() string {
	name := xml.Name{Local: CalcChainCAAttrName}
	return xo.GetAttribute(name)
}

func (xo *CalcChainC) SetA(value string) {
	name := xml.Name{Local: CalcChainCAAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CalcChainC) RemoveA() {
	name := xml.Name{Local: CalcChainCAAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CalcChainC) HasCharData() bool {
	return false
}

func (xo *CalcChainC) CharData() string {
	return ""
}

func (xo *CalcChainC) SetCharData(charData string) {
}

func (xo *CalcChainC) HasChildren() bool {
	return false
}

func (xo *CalcChainC) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CalcChainC) Child(name string) Element {
	return nil
}

func (xo *CalcChainC) NewChild(name string) Element {
	return nil
}

func (xo *CalcChainC) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
