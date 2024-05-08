package types

import (
	"encoding/xml"
	"io"
)

type Relationships struct {
	XMLName       xml.Name                     `xml:"Relationships"`
	Attrs         []*xml.Attr                  `xml:",any,attr"`
	Relationships []*RelationshipsRelationship `xml:"Relationship"`
}

type RelationshipsRelationship struct {
	XMLName xml.Name    `xml:"Relationship"`
	Attrs   []*xml.Attr `xml:",any,attr"`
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

func NewRelationships(nameSpace string, setXMLNSAttr bool) *Relationships {
	obj := &Relationships{XMLName: xml.Name{Space: nameSpace, Local: RelationshipsTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *Relationships) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *Relationships) Name() xml.Name {
	return obj.XMLName
}

func (obj *Relationships) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *Relationships) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *Relationships) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *Relationships) HasCharData() bool {
	return false
}

func (obj *Relationships) CharData() string {
	return ""
}

func (obj *Relationships) HasChildren() bool {
	return true
}

func (obj *Relationships) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: obj.XMLName.Space, Local: RelationshipsRelationshipTagName},
	}
}

func (obj *Relationships) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cObj := range obj.Relationships {
			ch <- cObj
		}

		close(ch)
	}()

	return ch
}

func (obj *Relationships) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	case RelationshipsRelationshipTagName:
		go func() {
			for _, cObj := range obj.Relationships {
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

func NewRelationshipsRelationship(nameSpace string, setXMLNSAttr bool) *RelationshipsRelationship {
	obj := &RelationshipsRelationship{XMLName: xml.Name{Space: nameSpace, Local: RelationshipsRelationshipTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *RelationshipsRelationship) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *RelationshipsRelationship) Name() xml.Name {
	return obj.XMLName
}

func (obj *RelationshipsRelationship) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *RelationshipsRelationship) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *RelationshipsRelationship) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *RelationshipsRelationship) GetId() string {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipIdAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *RelationshipsRelationship) SetId(value string) {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipIdAttrName}
	obj.SetAttribute(name, value)
}

func (obj *RelationshipsRelationship) GetType() string {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipTypeAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *RelationshipsRelationship) SetType(value string) {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipTypeAttrName}
	obj.SetAttribute(name, value)
}

func (obj *RelationshipsRelationship) GetTarget() string {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipTargetAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *RelationshipsRelationship) SetTarget(value string) {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipTargetAttrName}
	obj.SetAttribute(name, value)
}

func (obj *RelationshipsRelationship) GetTargetMode() string {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipTargetModeAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *RelationshipsRelationship) SetTargetMode(value string) {
	name := xml.Name{Space: "", Local: RelationshipsRelationshipTargetModeAttrName}
	obj.SetAttribute(name, value)
}

func (obj *RelationshipsRelationship) HasCharData() bool {
	return false
}

func (obj *RelationshipsRelationship) CharData() string {
	return ""
}

func (obj *RelationshipsRelationship) HasChildren() bool {
	return false
}

func (obj *RelationshipsRelationship) ChildrenNames() []xml.Name {
	return []xml.Name{}
}

func (obj *RelationshipsRelationship) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (obj *RelationshipsRelationship) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}
