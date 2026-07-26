// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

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
    <element tag="item1" multiple="1" async="1">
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
	item1ReadCh chan *TestItem1
	item1WriteCh chan Element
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

func (xo *Test) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.item2; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.item3; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Test) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *Test) RemoveAttribute(name xml.Name) {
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

func (xo *Test) RemoveAttr1() {
	name := xml.Name{Local: TestAttr1AttrName}
	xo.RemoveAttribute(name)
}

func (xo *Test) HasCharData() bool {
	return false
}

func (xo *Test) CharData() string {
	return ""
}

func (xo *Test) SetCharData(charData string) {
}

func (xo *Test) HasChildren() bool {
	return true
}

func (xo *Test) ReadNamedChildren() []*NamedChannel {
	name0 := TestItem1TagName
	ch0 := xo.item1WriteCh
	if ch0 == nil {
		ch0 = make(chan Element)
		close(ch0)
	}

	name1 := Item2TagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.item2 != nil {
			ch1 <- xo.item2
		}
	}()

	name2 := TestItem3TagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.item3 != nil {
			ch2 <- xo.item3
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
	}
}

func (xo *Test) Child(name string) Element {
	switch name {
	case Item2TagName:
		return xo.item2
	case TestItem3TagName:
		return xo.item3
	}

	return nil
}

func (xo *Test) NewChild(name string) Element {
	switch name {
	case Item2TagName:
		xo.item2 = &Item2{}
		return xo.item2
	case TestItem3TagName:
		xo.item3 = &TestItem3{}
		return xo.item3
	}

	return nil
}

func (xo *Test) NewAsyncChild(name string) (Element, func()) {
	switch name {
	case TestItem1TagName:
		if xo.item1ReadCh != nil {
			cxo := &TestItem1{}
			return cxo, func() { xo.item1ReadCh <- cxo }
		}
	}

	return nil, nil
}

func (xo *Test) SetItem1ReadCh(ch chan *TestItem1) {
	xo.item1ReadCh = ch
}

func (xo *Test) SetItem1WriteCh(ch chan Element) {
	xo.item1WriteCh = ch
}

func (xo *Test) Item2() *Item2 {
	return xo.item2
}

func (xo *Test) NewItem2() *Item2 {
	cxo := &Item2{nameSpace: xo.nameSpace}
	xo.item2 = cxo
	return cxo
}

func (xo *Test) DeleteItem2() {
	xo.item2 = nil
}

func (xo *Test) Item3() *TestItem3 {
	return xo.item3
}

func (xo *Test) NewItem3() *TestItem3 {
	cxo := &TestItem3{nameSpace: xo.nameSpace}
	xo.item3 = cxo
	return cxo
}

func (xo *Test) DeleteItem3() {
	xo.item3 = nil
}

func (xo *TestItem1) Name() string {
	return TestItem1TagName
}

func (xo *TestItem1) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem1) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem1) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *TestItem1) RemoveAttribute(name xml.Name) {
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

func (xo *TestItem1) RemoveAttr2() {
	name := xml.Name{Local: TestItem1Attr2AttrName}
	xo.RemoveAttribute(name)
}

func (xo *TestItem1) GetAttr3() string {
	name := xml.Name{Local: TestItem1Attr3AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr3(value string) {
	name := xml.Name{Local: TestItem1Attr3AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) RemoveAttr3() {
	name := xml.Name{Local: TestItem1Attr3AttrName}
	xo.RemoveAttribute(name)
}

func (xo *TestItem1) GetAttr4(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr4AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr4(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr4AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) RemoveAttr4(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr4AttrName}
	xo.RemoveAttribute(name)
}

func (xo *TestItem1) HasCharData() bool {
	return false
}

func (xo *TestItem1) CharData() string {
	return ""
}

func (xo *TestItem1) SetCharData(charData string) {
}

func (xo *TestItem1) HasChildren() bool {
	return false
}

func (xo *TestItem1) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *TestItem1) Child(name string) Element {
	return nil
}

func (xo *TestItem1) NewChild(name string) Element {
	return nil
}

func (xo *TestItem1) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *TestItem3) Name() string {
	return TestItem3TagName
}

func (xo *TestItem3) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem3) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.subItems {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *TestItem3) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *TestItem3) RemoveAttribute(name xml.Name) {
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

func (xo *TestItem3) SetCharData(charData string) {
}

func (xo *TestItem3) HasChildren() bool {
	return true
}

func (xo *TestItem3) ReadNamedChildren() []*NamedChannel {
	name0 := TestItem3SubItemTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.subItems {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *TestItem3) Child(name string) Element {
	switch name {
	case TestItem3SubItemTagName:
		if len(xo.subItems) > 0 {
			return xo.subItems[0]
		}
	}

	return nil
}

func (xo *TestItem3) NewChild(name string) Element {
	switch name {
	case TestItem3SubItemTagName:
		cxo := &TestItem3SubItem{}
		xo.subItems = append(xo.subItems, cxo)
		return cxo
	}

	return nil
}

func (xo *TestItem3) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *TestItem3) SubItems() []*TestItem3SubItem {
	return xo.subItems
}

func (xo *TestItem3) NewSubItem() *TestItem3SubItem {
	cxo := &TestItem3SubItem{nameSpace: xo.nameSpace}
	xo.subItems = append(xo.subItems, cxo)
	return cxo
}

func (xo *TestItem3) UpdateSubItems(cxos []*TestItem3SubItem) {
	xo.subItems = cxos
}

func (xo *TestItem3SubItem) Name() string {
	return TestItem3SubItemTagName
}

func (xo *TestItem3SubItem) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem3SubItem) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem3SubItem) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *TestItem3SubItem) RemoveAttribute(name xml.Name) {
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

func (xo *TestItem3SubItem) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *TestItem3SubItem) HasChildren() bool {
	return false
}

func (xo *TestItem3SubItem) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *TestItem3SubItem) Child(name string) Element {
	return nil
}

func (xo *TestItem3SubItem) NewChild(name string) Element {
	return nil
}

func (xo *TestItem3SubItem) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *OtherTest) Name() string {
	return OtherTestTagName
}

func (xo *OtherTest) NameSpace() string {
	return xo.nameSpace
}

func (xo *OtherTest) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *OtherTest) Attributes() []*xml.Attr {
	return xo.attrs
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

func (xo *OtherTest) RemoveAttribute(name xml.Name) {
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

func (xo *OtherTest) SetCharData(charData string) {
}

func (xo *OtherTest) HasChildren() bool {
	return false
}

func (xo *OtherTest) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *OtherTest) Child(name string) Element {
	return nil
}

func (xo *OtherTest) NewChild(name string) Element {
	return nil
}

func (xo *OtherTest) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
`

	assert.Equal(t, expected, got)
}
