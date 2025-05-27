package types

import (
	"encoding/xml"
)

type Relationships struct {
	nameSpace     string
	attrs         []*xml.Attr
	relationships []*RelationshipsRelationship
}

type RelationshipsRelationship struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	RelationshipsTagName                        = "Relationships"
	RelationshipsRelationshipTagName            = "Relationship"
	RelationshipsRelationshipIdAttrName         = "Id"
	RelationshipsRelationshipTypeAttrName       = "Type"
	RelationshipsRelationshipTargetAttrName     = "Target"
	RelationshipsRelationshipTargetModeAttrName = "TargetMode"
	RelationshipsRelationshipTargetModeInternal = "Internal"
	RelationshipsRelationshipTargetModeExternal = "External"
)

func (xo *Relationships) Name() string {
	return RelationshipsTagName
}

func (xo *Relationships) NameSpace() string {
	return xo.nameSpace
}

func (xo *Relationships) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.relationships {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Relationships) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Relationships) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Relationships) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Relationships) RemoveAttribute(name xml.Name) {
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

func (xo *Relationships) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Relationships) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Relationships) HasCharData() bool {
	return false
}

func (xo *Relationships) CharData() string {
	return ""
}

func (xo *Relationships) SetCharData(charData string) {
}

func (xo *Relationships) HasChildren() bool {
	return true
}

func (xo *Relationships) ReadNamedChildren() []*NamedChannel {
	name0 := RelationshipsRelationshipTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.relationships {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *Relationships) Child(name string) Element {
	switch name {
	case RelationshipsRelationshipTagName:
		if len(xo.relationships) > 0 {
			return xo.relationships[0]
		}
	}

	return nil
}

func (xo *Relationships) NewChild(name string) Element {
	switch name {
	case RelationshipsRelationshipTagName:
		cxo := &RelationshipsRelationship{}
		xo.relationships = append(xo.relationships, cxo)
		return cxo
	}

	return nil
}

func (xo *Relationships) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Relationships) Relationships() []*RelationshipsRelationship {
	return xo.relationships
}

func (xo *Relationships) NewRelationship() *RelationshipsRelationship {
	cxo := &RelationshipsRelationship{nameSpace: xo.nameSpace}
	xo.relationships = append(xo.relationships, cxo)
	return cxo
}

func (xo *Relationships) UpdateRelationships(cxos []*RelationshipsRelationship) {
	xo.relationships = cxos
}

func (xo *Relationships) DeleteRelationship(i int) {
	xo.relationships = append(xo.relationships[:i], xo.relationships[i+1:]...)
}

func (xo *RelationshipsRelationship) Name() string {
	return RelationshipsRelationshipTagName
}

func (xo *RelationshipsRelationship) NameSpace() string {
	return xo.nameSpace
}

func (xo *RelationshipsRelationship) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *RelationshipsRelationship) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *RelationshipsRelationship) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *RelationshipsRelationship) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *RelationshipsRelationship) RemoveAttribute(name xml.Name) {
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

func (xo *RelationshipsRelationship) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *RelationshipsRelationship) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *RelationshipsRelationship) GetId() string {
	name := xml.Name{Local: RelationshipsRelationshipIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetId(value string) {
	name := xml.Name{Local: RelationshipsRelationshipIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RelationshipsRelationship) RemoveId() {
	name := xml.Name{Local: RelationshipsRelationshipIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RelationshipsRelationship) GetType() string {
	name := xml.Name{Local: RelationshipsRelationshipTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetType(value string) {
	name := xml.Name{Local: RelationshipsRelationshipTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RelationshipsRelationship) RemoveType() {
	name := xml.Name{Local: RelationshipsRelationshipTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RelationshipsRelationship) GetTarget() string {
	name := xml.Name{Local: RelationshipsRelationshipTargetAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetTarget(value string) {
	name := xml.Name{Local: RelationshipsRelationshipTargetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RelationshipsRelationship) RemoveTarget() {
	name := xml.Name{Local: RelationshipsRelationshipTargetAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RelationshipsRelationship) GetTargetMode() string {
	name := xml.Name{Local: RelationshipsRelationshipTargetModeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetTargetMode(value string) {
	name := xml.Name{Local: RelationshipsRelationshipTargetModeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RelationshipsRelationship) RemoveTargetMode() {
	name := xml.Name{Local: RelationshipsRelationshipTargetModeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *RelationshipsRelationship) HasCharData() bool {
	return false
}

func (xo *RelationshipsRelationship) CharData() string {
	return ""
}

func (xo *RelationshipsRelationship) SetCharData(charData string) {
}

func (xo *RelationshipsRelationship) HasChildren() bool {
	return false
}

func (xo *RelationshipsRelationship) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *RelationshipsRelationship) Child(name string) Element {
	return nil
}

func (xo *RelationshipsRelationship) NewChild(name string) Element {
	return nil
}

func (xo *RelationshipsRelationship) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
