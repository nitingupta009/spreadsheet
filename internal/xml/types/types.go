package types

import (
	"encoding/xml"
)

type Element interface {
	Name() string
	NameSpace() string
	SetNameSpace(string, bool)
	Attributes() []*xml.Attr
	SetAttribute(xml.Name, string)
	HasCharData() bool
	CharData() string
	SetCharData(string)
	HasChildren() bool
	ReadNamedChildren() []*NamedChannel
	Child(string) Element
	NewChild(string) Element
	NewAsyncChild(string) (Element, func())
}

type NamedChannel struct {
	Name    string
	Channel <-chan Element
}

const (
	XMLNSAttrName = "xmlns"
)
