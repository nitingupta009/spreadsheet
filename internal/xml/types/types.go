package types

import (
	"encoding/xml"
)

type Element interface {
	Name() string
	NameSpace() string
	SetNameSpace(string, bool)
	Attributes() []xml.Attr
	SetAttribute(xml.Name, string)
	HasCharData() bool
	CharData() string
	SetCharData(string)
	HasChildren() bool
	ReadNamedChildren() []*NamedChannel
	NewChild(xml.Name) Element
}

type NamedChannel struct {
	Name    xml.Name
	Channel <-chan Element
}

const (
	XMLNSAttrName = "xmlns"
)
