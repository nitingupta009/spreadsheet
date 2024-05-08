package types

import (
	"encoding/xml"
)

type Element interface {
	Name() xml.Name
	Attributes() []*xml.Attr
	HasCharData() bool
	CharData() string
	HasChildren() bool
	ChildrenNames() []xml.Name
	StreamChildren() <-chan Element
	StreamChildrenWithName(xml.Name) <-chan Element
}

const (
	XMLNSAttrName = "xmlns"
)
