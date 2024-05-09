package types

import (
	"encoding/xml"
)

type Element interface {
	Name() string
	NameSpace() string
	SetNameSpace(string)
	Attributes() []xml.Attr
	GetAttribute(xml.Name) string
	SetAttribute(xml.Name, string)
	HasCharData() bool
	CharData() string
	SetCharData(string)
	HasChildren() bool
	ChildrenNames() []xml.Name
	StreamChildren() <-chan Element
	StreamChildrenWithName(xml.Name) <-chan Element
	NewChild(xml.Name) Element
}

const (
	XMLNSAttrName = "xmlns"
)
