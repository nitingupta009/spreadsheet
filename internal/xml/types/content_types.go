package types

import (
	"encoding/xml"
	"io"
)

type ContentTypes struct {
	XMLName   xml.Name                `xml:"Types"`
	Attrs     []*xml.Attr             `xml:",any,attr"`
	Defaults  []*ContentTypesDefault  `xml:"Default"`
	Overrides []*ContentTypesOverride `xml:"Override"`
}

type ContentTypesDefault struct {
	XMLName xml.Name    `xml:"Default"`
	Attrs   []*xml.Attr `xml:",any,attr"`
}

type ContentTypesOverride struct {
	XMLName xml.Name    `xml:"Override"`
	Attrs   []*xml.Attr `xml:",any,attr"`
}

const (
	ContentTypesTagName                     = "Types"
	ContentTypesDefaultTagName              = "Default"
	ContentTypesDefaultExtensionAttrName    = "Extension"
	ContentTypesDefaultContentTypeAttrName  = "ContentType"
	ContentTypesOverrideTagName             = "Override"
	ContentTypesOverridePartNameAttrName    = "PartName"
	ContentTypesOverrideContentTypeAttrName = "ContentType"
)

func NewContentTypes(nameSpace string, setXMLNSAttr bool) *ContentTypes {
	obj := &ContentTypes{XMLName: xml.Name{Space: nameSpace, Local: ContentTypesTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *ContentTypes) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *ContentTypes) Name() xml.Name {
	return obj.XMLName
}

func (obj *ContentTypes) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *ContentTypes) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *ContentTypes) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *ContentTypes) HasCharData() bool {
	return false
}

func (obj *ContentTypes) CharData() string {
	return ""
}

func (obj *ContentTypes) HasChildren() bool {
	return true
}

func (obj *ContentTypes) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: obj.XMLName.Space, Local: ContentTypesDefaultTagName},
		xml.Name{Space: obj.XMLName.Space, Local: ContentTypesOverrideTagName},
	}
}

func (obj *ContentTypes) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cObj := range obj.Defaults {
			ch <- cObj
		}

		for _, cObj := range obj.Overrides {
			ch <- cObj
		}

		close(ch)
	}()

	return ch
}

func (obj *ContentTypes) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	case ContentTypesDefaultTagName:
		go func() {
			for _, cObj := range obj.Defaults {
				ch <- cObj
			}

			close(ch)
		}()

	case ContentTypesOverrideTagName:
		go func() {
			for _, cObj := range obj.Overrides {
				ch <- cObj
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

func NewContentTypesDefault(nameSpace string, setXMLNSAttr bool) *ContentTypesDefault {
	obj := &ContentTypesDefault{XMLName: xml.Name{Space: nameSpace, Local: ContentTypesDefaultTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *ContentTypesDefault) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *ContentTypesDefault) Name() xml.Name {
	return obj.XMLName
}

func (obj *ContentTypesDefault) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *ContentTypesDefault) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *ContentTypesDefault) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *ContentTypesDefault) GetExtension() string {
	name := xml.Name{Space: "", Local: ContentTypesDefaultExtensionAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *ContentTypesDefault) SetExtension(value string) {
	name := xml.Name{Space: "", Local: ContentTypesDefaultExtensionAttrName}
	obj.SetAttribute(name, value)
}

func (obj *ContentTypesDefault) GetContentType() string {
	name := xml.Name{Space: "", Local: ContentTypesDefaultContentTypeAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *ContentTypesDefault) SetContentType(value string) {
	name := xml.Name{Space: "", Local: ContentTypesDefaultContentTypeAttrName}
	obj.SetAttribute(name, value)
}

func (obj *ContentTypesDefault) HasCharData() bool {
	return false
}

func (obj *ContentTypesDefault) CharData() string {
	return ""
}

func (obj *ContentTypesDefault) HasChildren() bool {
	return false
}

func (obj *ContentTypesDefault) ChildrenNames() []xml.Name {
	return []xml.Name{}
}

func (obj *ContentTypesDefault) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (obj *ContentTypesDefault) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func NewContentTypesOverride(nameSpace string, setXMLNSAttr bool) *ContentTypesOverride {
	obj := &ContentTypesOverride{XMLName: xml.Name{Space: nameSpace, Local: ContentTypesOverrideTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *ContentTypesOverride) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *ContentTypesOverride) Name() xml.Name {
	return obj.XMLName
}

func (obj *ContentTypesOverride) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *ContentTypesOverride) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *ContentTypesOverride) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *ContentTypesOverride) GetPartName() string {
	name := xml.Name{Space: "", Local: ContentTypesOverridePartNameAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *ContentTypesOverride) SetPartName(value string) {
	name := xml.Name{Space: "", Local: ContentTypesOverridePartNameAttrName}
	obj.SetAttribute(name, value)
}

func (obj *ContentTypesOverride) GetContentType() string {
	name := xml.Name{Space: "", Local: ContentTypesOverrideContentTypeAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *ContentTypesOverride) SetContentType(value string) {
	name := xml.Name{Space: "", Local: ContentTypesOverrideContentTypeAttrName}
	obj.SetAttribute(name, value)
}

func (obj *ContentTypesOverride) HasCharData() bool {
	return false
}

func (obj *ContentTypesOverride) CharData() string {
	return ""
}

func (obj *ContentTypesOverride) HasChildren() bool {
	return false
}

func (obj *ContentTypesOverride) ChildrenNames() []xml.Name {
	return []xml.Name{}
}

func (obj *ContentTypesOverride) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (obj *ContentTypesOverride) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}
