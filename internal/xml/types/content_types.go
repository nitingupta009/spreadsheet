package types

import (
	"encoding/xml"
)

type ContentTypes struct {
	nameSpace string
	attrs     []*xml.Attr
	defaults  []*ContentTypesDefault
	overrides []*ContentTypesOverride
}

type ContentTypesDefault struct {
	nameSpace string
	attrs     []*xml.Attr
}

type ContentTypesOverride struct {
	nameSpace string
	attrs     []*xml.Attr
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

func (xo *ContentTypes) Name() string {
	return ContentTypesTagName
}

func (xo *ContentTypes) NameSpace() string {
	return xo.nameSpace
}

func (xo *ContentTypes) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *ContentTypes) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *ContentTypes) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ContentTypes) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ContentTypes) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ContentTypes) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ContentTypes) HasCharData() bool {
	return false
}

func (xo *ContentTypes) CharData() string {
	return ""
}

func (xo *ContentTypes) SetCharData(charData string) {
}

func (xo *ContentTypes) HasChildren() bool {
	return true
}

func (xo *ContentTypes) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: xo.nameSpace, Local: ContentTypesDefaultTagName},
		xml.Name{Space: xo.nameSpace, Local: ContentTypesOverrideTagName},
	}
}

func (xo *ContentTypes) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.defaults {
			ch <- cxo
		}

		for _, cxo := range xo.overrides {
			ch <- cxo
		}

		close(ch)
	}()

	return ch
}

func (xo *ContentTypes) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: ContentTypesDefaultTagName}:
		go func() {
			for _, cxo := range xo.defaults {
				ch <- cxo
			}

			close(ch)
		}()

	case xml.Name{Space: xo.nameSpace, Local: ContentTypesOverrideTagName}:
		go func() {
			for _, cxo := range xo.overrides {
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

func (xo *ContentTypes) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: ContentTypesDefaultTagName}:
		cxo := &ContentTypesDefault{}
		xo.defaults = append(xo.defaults, cxo)
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: ContentTypesOverrideTagName}:
		cxo := &ContentTypesOverride{}
		xo.overrides = append(xo.overrides, cxo)
		return cxo
	default:
		return nil
	}
}

func (xo *ContentTypes) Defaults() []*ContentTypesDefault {
	return xo.defaults
}

func (xo *ContentTypes) AddDefault(cxo *ContentTypesDefault) {
	xo.defaults = append(xo.defaults, cxo)
}

func (xo *ContentTypes) Overrides() []*ContentTypesOverride {
	return xo.overrides
}

func (xo *ContentTypes) AddOverride(cxo *ContentTypesOverride) {
	xo.overrides = append(xo.overrides, cxo)
}

func (xo *ContentTypesDefault) Name() string {
	return ContentTypesDefaultTagName
}

func (xo *ContentTypesDefault) NameSpace() string {
	return xo.nameSpace
}

func (xo *ContentTypesDefault) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *ContentTypesDefault) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *ContentTypesDefault) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ContentTypesDefault) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ContentTypesDefault) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ContentTypesDefault) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ContentTypesDefault) GetExtension() string {
	name := xml.Name{Local: ContentTypesDefaultExtensionAttrName}
	return xo.GetAttribute(name)
}

func (xo *ContentTypesDefault) SetExtension(value string) {
	name := xml.Name{Local: ContentTypesDefaultExtensionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ContentTypesDefault) GetContentType() string {
	name := xml.Name{Local: ContentTypesDefaultContentTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ContentTypesDefault) SetContentType(value string) {
	name := xml.Name{Local: ContentTypesDefaultContentTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ContentTypesDefault) HasCharData() bool {
	return false
}

func (xo *ContentTypesDefault) CharData() string {
	return ""
}

func (xo *ContentTypesDefault) SetCharData(charData string) {
}

func (xo *ContentTypesDefault) HasChildren() bool {
	return false
}

func (xo *ContentTypesDefault) ChildrenNames() []xml.Name {
	return nil
}

func (xo *ContentTypesDefault) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (xo *ContentTypesDefault) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *ContentTypesDefault) NewChild(name xml.Name) Element {
	switch name {
	default:
		return nil
	}
}

func (xo *ContentTypesOverride) Name() string {
	return ContentTypesOverrideTagName
}

func (xo *ContentTypesOverride) NameSpace() string {
	return xo.nameSpace
}

func (xo *ContentTypesOverride) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *ContentTypesOverride) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *ContentTypesOverride) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *ContentTypesOverride) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *ContentTypesOverride) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *ContentTypesOverride) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *ContentTypesOverride) GetPartName() string {
	name := xml.Name{Local: ContentTypesOverridePartNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *ContentTypesOverride) SetPartName(value string) {
	name := xml.Name{Local: ContentTypesOverridePartNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ContentTypesOverride) GetContentType() string {
	name := xml.Name{Local: ContentTypesOverrideContentTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ContentTypesOverride) SetContentType(value string) {
	name := xml.Name{Local: ContentTypesOverrideContentTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ContentTypesOverride) HasCharData() bool {
	return false
}

func (xo *ContentTypesOverride) CharData() string {
	return ""
}

func (xo *ContentTypesOverride) SetCharData(charData string) {
}

func (xo *ContentTypesOverride) HasChildren() bool {
	return false
}

func (xo *ContentTypesOverride) ChildrenNames() []xml.Name {
	return nil
}

func (xo *ContentTypesOverride) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (xo *ContentTypesOverride) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *ContentTypesOverride) NewChild(name xml.Name) Element {
	switch name {
	default:
		return nil
	}
}
