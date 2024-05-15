package types

import (
	"encoding/xml"
)

type Worksheet struct {
	nameSpace  string
	attrs      []*xml.Attr
	dimension  *WorksheetDimension
	tableParts *WorksheetTableParts
}

type WorksheetDimension struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetTableParts struct {
	nameSpace  string
	attrs      []*xml.Attr
	tableParts []*WorksheetTablePartsTablePart
}

type WorksheetTablePartsTablePart struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	WorksheetTagName                       = "worksheet"
	WorksheetDimensionTagName              = "dimension"
	WorksheetDimensionRefAttrName          = "ref"
	WorksheetTablePartsTagName             = "tableParts"
	WorksheetTablePartsCountAttrName       = "count"
	WorksheetTablePartsTablePartTagName    = "tablePart"
	WorksheetTablePartsTablePartIdAttrName = "id"
)

func (xo *Worksheet) Name() string {
	return WorksheetTagName
}

func (xo *Worksheet) NameSpace() string {
	return xo.nameSpace
}

func (xo *Worksheet) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *Worksheet) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *Worksheet) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Worksheet) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Worksheet) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Worksheet) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Worksheet) HasCharData() bool {
	return false
}

func (xo *Worksheet) CharData() string {
	return ""
}

func (xo *Worksheet) SetCharData(charData string) {
}

func (xo *Worksheet) HasChildren() bool {
	return true
}

func (xo *Worksheet) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: xo.nameSpace, Local: WorksheetDimensionTagName},
		xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTagName},
	}
}

func (xo *Worksheet) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if xo.dimension != nil {
			ch <- xo.dimension
		}

		if xo.tableParts != nil {
			ch <- xo.tableParts
		}

		close(ch)
	}()

	return ch
}

func (xo *Worksheet) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: WorksheetDimensionTagName}:
		go func() {
			if xo.dimension != nil {
				ch <- xo.dimension
			}

			close(ch)
		}()

	case xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTagName}:
		go func() {
			if xo.tableParts != nil {
				ch <- xo.tableParts
			}

			close(ch)
		}()

	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *Worksheet) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: WorksheetDimensionTagName}:
		cxo := &WorksheetDimension{}
		xo.dimension = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTagName}:
		cxo := &WorksheetTableParts{}
		xo.tableParts = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *Worksheet) Dimension() *WorksheetDimension {
	return xo.dimension
}

func (xo *Worksheet) SetDimension(cxo *WorksheetDimension) {
	xo.dimension = cxo
}

func (xo *Worksheet) TableParts() *WorksheetTableParts {
	return xo.tableParts
}

func (xo *Worksheet) SetTableParts(cxo *WorksheetTableParts) {
	xo.tableParts = cxo
}

func (xo *WorksheetDimension) Name() string {
	return WorksheetDimensionTagName
}

func (xo *WorksheetDimension) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetDimension) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetDimension) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *WorksheetDimension) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetDimension) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetDimension) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetDimension) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetDimension) GetRef() string {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetDimension) SetRef(value string) {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetDimension) HasCharData() bool {
	return false
}

func (xo *WorksheetDimension) CharData() string {
	return ""
}

func (xo *WorksheetDimension) SetCharData(charData string) {
}

func (xo *WorksheetDimension) HasChildren() bool {
	return false
}

func (xo *WorksheetDimension) ChildrenNames() []xml.Name {
	return nil
}

func (xo *WorksheetDimension) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (xo *WorksheetDimension) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *WorksheetDimension) NewChild(name xml.Name) Element {
	switch name {
	default:
		return nil
	}
}

func (xo *WorksheetTableParts) Name() string {
	return WorksheetTablePartsTagName
}

func (xo *WorksheetTableParts) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTableParts) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetTableParts) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *WorksheetTableParts) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetTableParts) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetTableParts) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetTableParts) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetTableParts) GetCount() string {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetTableParts) SetCount(value string) {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetTableParts) HasCharData() bool {
	return false
}

func (xo *WorksheetTableParts) CharData() string {
	return ""
}

func (xo *WorksheetTableParts) SetCharData(charData string) {
}

func (xo *WorksheetTableParts) HasChildren() bool {
	return true
}

func (xo *WorksheetTableParts) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTablePartTagName},
	}
}

func (xo *WorksheetTableParts) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.tableParts {
			ch <- cxo
		}

		close(ch)
	}()

	return ch
}

func (xo *WorksheetTableParts) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTablePartTagName}:
		go func() {
			for _, cxo := range xo.tableParts {
				ch <- cxo
			}

			close(ch)
		}()

	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *WorksheetTableParts) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: WorksheetTablePartsTablePartTagName}:
		cxo := &WorksheetTablePartsTablePart{}
		xo.tableParts = append(xo.tableParts, cxo)
		return cxo
	default:
		return nil
	}
}

func (xo *WorksheetTableParts) TableParts() []*WorksheetTablePartsTablePart {
	return xo.tableParts
}

func (xo *WorksheetTableParts) AddTablePart(cxo *WorksheetTablePartsTablePart) {
	xo.tableParts = append(xo.tableParts, cxo)
}

func (xo *WorksheetTablePartsTablePart) Name() string {
	return WorksheetTablePartsTablePartTagName
}

func (xo *WorksheetTablePartsTablePart) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTablePartsTablePart) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetTablePartsTablePart) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *WorksheetTablePartsTablePart) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetTablePartsTablePart) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetTablePartsTablePart) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetTablePartsTablePart) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetTablePartsTablePart) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetTablePartsTablePart) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetTablePartsTablePart) HasCharData() bool {
	return false
}

func (xo *WorksheetTablePartsTablePart) CharData() string {
	return ""
}

func (xo *WorksheetTablePartsTablePart) SetCharData(charData string) {
}

func (xo *WorksheetTablePartsTablePart) HasChildren() bool {
	return false
}

func (xo *WorksheetTablePartsTablePart) ChildrenNames() []xml.Name {
	return nil
}

func (xo *WorksheetTablePartsTablePart) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (xo *WorksheetTablePartsTablePart) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *WorksheetTablePartsTablePart) NewChild(name xml.Name) Element {
	switch name {
	default:
		return nil
	}
}
