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

func (xo *Relationships) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *Relationships) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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

func (xo *Relationships) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: xo.nameSpace, Local: RelationshipsRelationshipTagName},
	}
}

func (xo *Relationships) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.relationships {
			ch <- cxo
		}

		close(ch)
	}()

	return ch
}

func (xo *Relationships) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: RelationshipsRelationshipTagName}:
		go func() {
			for _, cxo := range xo.relationships {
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

func (xo *Relationships) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: RelationshipsRelationshipTagName}:
		cxo := &RelationshipsRelationship{}
		xo.relationships = append(xo.relationships, cxo)
		return cxo
	default:
		return nil
	}
}

func (xo *Relationships) Relationships() []*RelationshipsRelationship {
	return xo.relationships
}

func (xo *Relationships) AddRelationship(cxo *RelationshipsRelationship) {
	xo.relationships = append(xo.relationships, cxo)
}

func (xo *RelationshipsRelationship) Name() string {
	return RelationshipsRelationshipTagName
}

func (xo *RelationshipsRelationship) NameSpace() string {
	return xo.nameSpace
}

func (xo *RelationshipsRelationship) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *RelationshipsRelationship) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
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

func (xo *RelationshipsRelationship) GetType() string {
	name := xml.Name{Local: RelationshipsRelationshipTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetType(value string) {
	name := xml.Name{Local: RelationshipsRelationshipTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RelationshipsRelationship) GetTarget() string {
	name := xml.Name{Local: RelationshipsRelationshipTargetAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetTarget(value string) {
	name := xml.Name{Local: RelationshipsRelationshipTargetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *RelationshipsRelationship) GetTargetMode() string {
	name := xml.Name{Local: RelationshipsRelationshipTargetModeAttrName}
	return xo.GetAttribute(name)
}

func (xo *RelationshipsRelationship) SetTargetMode(value string) {
	name := xml.Name{Local: RelationshipsRelationshipTargetModeAttrName}
	xo.SetAttribute(name, value)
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

func (xo *RelationshipsRelationship) ChildrenNames() []xml.Name {
	return nil
}

func (xo *RelationshipsRelationship) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (xo *RelationshipsRelationship) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func (xo *RelationshipsRelationship) NewChild(name xml.Name) Element {
	switch name {
	default:
		return nil
	}
}
