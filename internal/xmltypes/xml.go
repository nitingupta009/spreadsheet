package xmltypes

import (
	"encoding/xml"
)

type Element interface {
	Name() xml.Name
	Attributes() []*xml.Attr
	HasChardata() bool
	Chardata() string
	HasChildren() bool
	StreamChildren() <-chan Element
}

const (
	XMLNSAttrName = "xmlns"
)
