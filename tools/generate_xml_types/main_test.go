package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWriteContent(t *testing.T) {
	buf := loadConfig()
	config := decodeConfig(buf)

	buf.Reset()
	writeContent(buf, config)
	assertContent(t, buf.String())
}

func loadConfig() *bytes.Buffer {
	return bytes.NewBufferString(`<elements>
  <element tag="test">
    <attribute name="attr1"/>
    <element tag="item1" multiple="1">
      <attribute name="attr2"/>
      <attribute name="attr3">
        <value>value1</value>
        <value>value2</value>
        <value>value3</value>
      </attribute>
      <attribute name="attr4" namespace="1"/>
    </element>
    <element tag="item2" shared="1"/>
    <element tag="item3">
      <element tag="subItem" multiple="1" chardata="1"/>
    </element>
  </element>
  <element name="OtherTest" tag="test2"/>
</elements>
`)
}

func assertContent(t *testing.T, got string) {
	expected := `package types

import (
	"encoding/xml"
)

type Test struct {
	nameSpace string
	attrs []*xml.Attr
	item1s []*TestItem1
	item2 *Item2
	item3 *TestItem3
}

type TestItem1 struct {
	nameSpace string
	attrs []*xml.Attr
}

type TestItem3 struct {
	nameSpace string
	attrs []*xml.Attr
	subItems []*TestItem3SubItem
}

type TestItem3SubItem struct {
	nameSpace string
	attrs []*xml.Attr
	charData string
}

type OtherTest struct {
	nameSpace string
	attrs []*xml.Attr
}

const (
	TestTagName = "test"
	TestAttr1AttrName = "attr1"
	TestItem1TagName = "item1"
	TestItem1Attr2AttrName = "attr2"
	TestItem1Attr3AttrName = "attr3"
	TestItem1Attr3Value1 = "value1"
	TestItem1Attr3Value2 = "value2"
	TestItem1Attr3Value3 = "value3"
	TestItem1Attr4AttrName = "attr4"
	TestItem3TagName = "item3"
	TestItem3SubItemTagName = "subItem"
	OtherTestTagName = "test2"
)

func (xo *Test) Name() string {
	return TestTagName
}

func (xo *Test) NameSpace() string {
	return xo.nameSpace
}

func (xo *Test) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *Test) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *Test) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Test) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Test) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Test) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Test) GetAttr1() string {
	name := xml.Name{Local: TestAttr1AttrName}
	return xo.GetAttribute(name)
}

func (xo *Test) SetAttr1(value string) {
	name := xml.Name{Local: TestAttr1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *Test) HasCharData() bool {
	return false
}

func (xo *Test) CharData() string {
	return ""
}

func(xo *Test) SetCharData(charData string) {
}

func (xo *Test) HasChildren() bool {
	return true
}

func (xo *Test) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.item1s {
			ch <- cxo
		}

		if xo.item2 != nil {
			ch <- xo.item2
		}

		if xo.item3 != nil {
			ch <- xo.item3
		}

		close(ch)
	}()

	return ch
}

func (xo *Test) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: TestItem1TagName}
	ch0 := make(chan Element)
	go func() {
		for _, cxo := range xo.item1s {
			ch0 <- cxo
		}

		close(ch0)
	}()

	name1 := xml.Name{Space: xo.nameSpace, Local: Item2TagName}
	ch1 := make(chan Element)
	go func() {
		if xo.item2 != nil {
			ch1 <- xo.item2
		}

		close(ch1)
	}()

	name2 := xml.Name{Space: xo.nameSpace, Local: TestItem3TagName}
	ch2 := make(chan Element)
	go func() {
		if xo.item3 != nil {
			ch2 <- xo.item3
		}

		close(ch2)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
		NamedChannel{Name: name1, Channel: ch1},
		NamedChannel{Name: name2, Channel: ch2},
	}
}

func (xo *Test) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: TestItem1TagName}:
		cxo := &TestItem1{}
		xo.item1s = append(xo.item1s, cxo)
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: Item2TagName}:
		cxo := &Item2{}
		xo.item2 = cxo
		return cxo
	case xml.Name{Space: xo.nameSpace, Local: TestItem3TagName}:
		cxo := &TestItem3{}
		xo.item3 = cxo
		return cxo
	default:
		return nil
	}
}

func (xo *Test) Item1s() []*TestItem1 {
	return xo.item1s
}

func (xo *Test) NewItem1() *TestItem1 {
	cxo := &TestItem1{nameSpace: xo.nameSpace}
	xo.item1s = append(xo.item1s, cxo)
	return cxo
}

func (xo *Test) Item2() *Item2 {
	return xo.item2
}

func (xo *Test) NewItem2() *Item2 {
	cxo := &Item2{nameSpace: xo.nameSpace}
	xo.item2 = cxo
	return cxo
}

func (xo *Test) Item3() *TestItem3 {
	return xo.item3
}

func (xo *Test) NewItem3() *TestItem3 {
	cxo := &TestItem3{nameSpace: xo.nameSpace}
	xo.item3 = cxo
	return cxo
}

func (xo *TestItem1) Name() string {
	return TestItem1TagName
}

func (xo *TestItem1) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem1) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem1) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *TestItem1) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *TestItem1) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *TestItem1) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *TestItem1) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *TestItem1) GetAttr2() string {
	name := xml.Name{Local: TestItem1Attr2AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr2(value string) {
	name := xml.Name{Local: TestItem1Attr2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) GetAttr3() string {
	name := xml.Name{Local: TestItem1Attr3AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr3(value string) {
	name := xml.Name{Local: TestItem1Attr3AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) GetAttr4(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr4AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr4(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr4AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) HasCharData() bool {
	return false
}

func (xo *TestItem1) CharData() string {
	return ""
}

func(xo *TestItem1) SetCharData(charData string) {
}

func (xo *TestItem1) HasChildren() bool {
	return false
}

func (xo *TestItem1) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *TestItem1) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *TestItem1) NewChild(name xml.Name) Element {
	return nil
}

func (xo *TestItem3) Name() string {
	return TestItem3TagName
}

func (xo *TestItem3) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem3) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem3) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *TestItem3) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *TestItem3) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *TestItem3) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *TestItem3) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *TestItem3) HasCharData() bool {
	return false
}

func (xo *TestItem3) CharData() string {
	return ""
}

func(xo *TestItem3) SetCharData(charData string) {
}

func (xo *TestItem3) HasChildren() bool {
	return true
}

func (xo *TestItem3) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cxo := range xo.subItems {
			ch <- cxo
		}

		close(ch)
	}()

	return ch
}

func (xo *TestItem3) StreamNamedChildren() []NamedChannel {
	name0 := xml.Name{Space: xo.nameSpace, Local: TestItem3SubItemTagName}
	ch0 := make(chan Element)
	go func() {
		for _, cxo := range xo.subItems {
			ch0 <- cxo
		}

		close(ch0)
	}()

	return []NamedChannel{
		NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *TestItem3) NewChild(name xml.Name) Element {
	switch name {
	case xml.Name{Space: xo.nameSpace, Local: TestItem3SubItemTagName}:
		cxo := &TestItem3SubItem{}
		xo.subItems = append(xo.subItems, cxo)
		return cxo
	default:
		return nil
	}
}

func (xo *TestItem3) SubItems() []*TestItem3SubItem {
	return xo.subItems
}

func (xo *TestItem3) NewSubItem() *TestItem3SubItem {
	cxo := &TestItem3SubItem{nameSpace: xo.nameSpace}
	xo.subItems = append(xo.subItems, cxo)
	return cxo
}

func (xo *TestItem3SubItem) Name() string {
	return TestItem3SubItemTagName
}

func (xo *TestItem3SubItem) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem3SubItem) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem3SubItem) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *TestItem3SubItem) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *TestItem3SubItem) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *TestItem3SubItem) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *TestItem3SubItem) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *TestItem3SubItem) HasCharData() bool {
	return true
}

func (xo *TestItem3SubItem) CharData() string {
	return xo.charData
}

func(xo *TestItem3SubItem) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *TestItem3SubItem) HasChildren() bool {
	return false
}

func (xo *TestItem3SubItem) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *TestItem3SubItem) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *TestItem3SubItem) NewChild(name xml.Name) Element {
	return nil
}

func (xo *OtherTest) Name() string {
	return OtherTestTagName
}

func (xo *OtherTest) NameSpace() string {
	return xo.nameSpace
}

func (xo *OtherTest) SetNameSpace(nameSpace string) {
	xo.nameSpace = nameSpace
}

func (xo *OtherTest) Attributes() []xml.Attr {
	attrs := make([]xml.Attr, len(xo.attrs))
	for i, attr := range xo.attrs {
		attrs[i] = *attr
	}

	return attrs
}

func (xo *OtherTest) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *OtherTest) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *OtherTest) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *OtherTest) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *OtherTest) HasCharData() bool {
	return false
}

func (xo *OtherTest) CharData() string {
	return ""
}

func(xo *OtherTest) SetCharData(charData string) {
}

func (xo *OtherTest) HasChildren() bool {
	return false
}

func (xo *OtherTest) StreamChildren() <-chan Element {
	ch := make(chan Element)
	close(ch)
	return ch
}

func (xo *OtherTest) StreamNamedChildren() []NamedChannel {
	return nil
}

func (xo *OtherTest) NewChild(name xml.Name) Element {
	return nil
}
`

	assert.Equal(t, expected, got)
}
