package types

import (
	"encoding/xml"
)

type Element interface {
	Name() string
	NameSpace() string
	SetNameSpace(string)
	Attributes() []xml.Attr
	SetAttribute(xml.Name, string)
	HasCharData() bool
	CharData() string
	SetCharData(string)
	HasChildren() bool
	StreamChildren() <-chan Element
	StreamNamedChildren() []NamedChannel
	NewChild(xml.Name) Element
}

type NamedChannel struct {
	Name    xml.Name
	Channel <-chan Element
}

const (
	XMLNSAttrName = "xmlns"
)
