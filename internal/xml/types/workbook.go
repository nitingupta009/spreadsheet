package types

import (
	"encoding/xml"
	"io"
)

type Workbook struct {
	XMLName xml.Name    `xml:"workbook"`
	Attrs   []*xml.Attr `xml:",any,attr"`
}

const (
	WorkbookTagName = "workbook"
)

func NewWorkbook(nameSpace string, setXMLNSAttr bool) *Workbook {
	obj := &Workbook{XMLName: xml.Name{Space: nameSpace, Local: WorkbookTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *Workbook) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *Workbook) Name() xml.Name {
	return obj.XMLName
}

func (obj *Workbook) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *Workbook) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *Workbook) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *Workbook) HasChardata() bool {
	return false
}

func (obj *Workbook) Chardata() string {
	return ""
}

func (obj *Workbook) HasChildren() bool {
	return false
}

func (obj *Workbook) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}
