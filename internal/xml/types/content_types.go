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

func (xo *ContentTypes) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.defaults {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.overrides {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *ContentTypes) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *ContentTypes) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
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

func (xo *ContentTypes) ReadNamedChildren() []*NamedChannel {
	name0 := ContentTypesDefaultTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.defaults {
			ch0 <- cxo
		}
	}()

	name1 := ContentTypesOverrideTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.overrides {
			ch1 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *ContentTypes) Child(name string) Element {
	switch name {
	case ContentTypesDefaultTagName:
		if len(xo.defaults) > 0 {
			return xo.defaults[0]
		}
	case ContentTypesOverrideTagName:
		if len(xo.overrides) > 0 {
			return xo.overrides[0]
		}
	}

	return nil
}

func (xo *ContentTypes) NewChild(name string) Element {
	switch name {
	case ContentTypesDefaultTagName:
		cxo := &ContentTypesDefault{}
		xo.defaults = append(xo.defaults, cxo)
		return cxo
	case ContentTypesOverrideTagName:
		cxo := &ContentTypesOverride{}
		xo.overrides = append(xo.overrides, cxo)
		return cxo
	}

	return nil
}

func (xo *ContentTypes) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ContentTypes) Defaults() []*ContentTypesDefault {
	return xo.defaults
}

func (xo *ContentTypes) NewDefault() *ContentTypesDefault {
	cxo := &ContentTypesDefault{nameSpace: xo.nameSpace}
	xo.defaults = append(xo.defaults, cxo)
	return cxo
}

func (xo *ContentTypes) UpdateDefaults(cxos []*ContentTypesDefault) {
	xo.defaults = cxos
}

func (xo *ContentTypes) DeleteDefault(i int) {
	xo.defaults = append(xo.defaults[:i], xo.defaults[i+1:]...)
}

func (xo *ContentTypes) Overrides() []*ContentTypesOverride {
	return xo.overrides
}

func (xo *ContentTypes) NewOverride() *ContentTypesOverride {
	cxo := &ContentTypesOverride{nameSpace: xo.nameSpace}
	xo.overrides = append(xo.overrides, cxo)
	return cxo
}

func (xo *ContentTypes) UpdateOverrides(cxos []*ContentTypesOverride) {
	xo.overrides = cxos
}

func (xo *ContentTypes) DeleteOverride(i int) {
	xo.overrides = append(xo.overrides[:i], xo.overrides[i+1:]...)
}

func (xo *ContentTypesDefault) Name() string {
	return ContentTypesDefaultTagName
}

func (xo *ContentTypesDefault) NameSpace() string {
	return xo.nameSpace
}

func (xo *ContentTypesDefault) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ContentTypesDefault) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *ContentTypesDefault) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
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

func (xo *ContentTypesDefault) RemoveExtension() {
	name := xml.Name{Local: ContentTypesDefaultExtensionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ContentTypesDefault) GetContentType() string {
	name := xml.Name{Local: ContentTypesDefaultContentTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ContentTypesDefault) SetContentType(value string) {
	name := xml.Name{Local: ContentTypesDefaultContentTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ContentTypesDefault) RemoveContentType() {
	name := xml.Name{Local: ContentTypesDefaultContentTypeAttrName}
	xo.RemoveAttribute(name)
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

func (xo *ContentTypesDefault) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ContentTypesDefault) Child(name string) Element {
	return nil
}

func (xo *ContentTypesDefault) NewChild(name string) Element {
	return nil
}

func (xo *ContentTypesDefault) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *ContentTypesOverride) Name() string {
	return ContentTypesOverrideTagName
}

func (xo *ContentTypesOverride) NameSpace() string {
	return xo.nameSpace
}

func (xo *ContentTypesOverride) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *ContentTypesOverride) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *ContentTypesOverride) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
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

func (xo *ContentTypesOverride) RemovePartName() {
	name := xml.Name{Local: ContentTypesOverridePartNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *ContentTypesOverride) GetContentType() string {
	name := xml.Name{Local: ContentTypesOverrideContentTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *ContentTypesOverride) SetContentType(value string) {
	name := xml.Name{Local: ContentTypesOverrideContentTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *ContentTypesOverride) RemoveContentType() {
	name := xml.Name{Local: ContentTypesOverrideContentTypeAttrName}
	xo.RemoveAttribute(name)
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

func (xo *ContentTypesOverride) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *ContentTypesOverride) Child(name string) Element {
	return nil
}

func (xo *ContentTypesOverride) NewChild(name string) Element {
	return nil
}

func (xo *ContentTypesOverride) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
