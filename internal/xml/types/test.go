package types

import (
	"encoding/xml"
)

type Test struct {
	nameSpace string
	attrs     []*xml.Attr
	item1     *TestItem1
	item2     *TestItem2
}

type TestItem1 struct {
	nameSpace string
	attrs     []*xml.Attr
	subItems  []*TestItem1SubItem
}

type TestItem1SubItem struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type TestItem2 struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	TestTagName             = "test"
	TestItem1TagName        = "item1"
	TestItem1Attr1AttrName  = "attr1"
	TestItem1Attr2AttrName  = "attr2"
	TestItem1Attr3AttrName  = "attr3"
	TestItem1SubItemTagName = "subItem"
	TestItem2TagName        = "item2"
	TestItem2Attr4AttrName  = "attr4"
	TestItem2Attr5AttrName  = "attr5"
	TestItem2Attr5Value1    = "value1"
	TestItem2Attr5Value2    = "value2"
	TestItem2Attr5Value3    = "value3"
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

	if cxo := xo.item1; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.item2; cxo != nil {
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
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.item1 != nil {
			ch0 <- xo.item1
		}
	}()

	name1 := TestItem2TagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.item2 != nil {
			ch1 <- xo.item2
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *Test) Child(name string) Element {
	switch name {
	case TestItem1TagName:
		return xo.item1
	case TestItem2TagName:
		return xo.item2
	}

	return nil
}

func (xo *Test) NewChild(name string) Element {
	switch name {
	case TestItem1TagName:
		xo.item1 = &TestItem1{}
		return xo.item1
	case TestItem2TagName:
		xo.item2 = &TestItem2{}
		return xo.item2
	}

	return nil
}

func (xo *Test) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Test) Item1() *TestItem1 {
	return xo.item1
}

func (xo *Test) NewItem1() *TestItem1 {
	cxo := &TestItem1{nameSpace: xo.nameSpace}
	xo.item1 = cxo
	return cxo
}

func (xo *Test) DeleteItem1() {
	xo.item1 = nil
}

func (xo *Test) Item2() *TestItem2 {
	return xo.item2
}

func (xo *Test) NewItem2() *TestItem2 {
	cxo := &TestItem2{nameSpace: xo.nameSpace}
	xo.item2 = cxo
	return cxo
}

func (xo *Test) DeleteItem2() {
	xo.item2 = nil
}

func (xo *TestItem1) Name() string {
	return TestItem1TagName
}

func (xo *TestItem1) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem1) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.subItems {
		cxo.SetNameSpace(nameSpace, recursive)
	}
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

func (xo *TestItem1) GetAttr1() string {
	name := xml.Name{Local: TestItem1Attr1AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr1(value string) {
	name := xml.Name{Local: TestItem1Attr1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) RemoveAttr1() {
	name := xml.Name{Local: TestItem1Attr1AttrName}
	xo.RemoveAttribute(name)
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

func (xo *TestItem1) GetAttr3(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr3AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem1) SetAttr3(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr3AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem1) RemoveAttr3(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: TestItem1Attr3AttrName}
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
	return true
}

func (xo *TestItem1) ReadNamedChildren() []*NamedChannel {
	name0 := TestItem1SubItemTagName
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

func (xo *TestItem1) Child(name string) Element {
	switch name {
	case TestItem1SubItemTagName:
		if len(xo.subItems) > 0 {
			return xo.subItems[0]
		}
	}

	return nil
}

func (xo *TestItem1) NewChild(name string) Element {
	switch name {
	case TestItem1SubItemTagName:
		cxo := &TestItem1SubItem{}
		xo.subItems = append(xo.subItems, cxo)
		return cxo
	}

	return nil
}

func (xo *TestItem1) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *TestItem1) SubItems() []*TestItem1SubItem {
	return xo.subItems
}

func (xo *TestItem1) NewSubItem() *TestItem1SubItem {
	cxo := &TestItem1SubItem{nameSpace: xo.nameSpace}
	xo.subItems = append(xo.subItems, cxo)
	return cxo
}

func (xo *TestItem1) UpdateSubItems(cxos []*TestItem1SubItem) {
	xo.subItems = cxos
}

func (xo *TestItem1) DeleteSubItem(i int) {
	xo.subItems = append(xo.subItems[:i], xo.subItems[i+1:]...)
}

func (xo *TestItem1SubItem) Name() string {
	return TestItem1SubItemTagName
}

func (xo *TestItem1SubItem) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem1SubItem) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem1SubItem) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *TestItem1SubItem) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *TestItem1SubItem) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *TestItem1SubItem) RemoveAttribute(name xml.Name) {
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

func (xo *TestItem1SubItem) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *TestItem1SubItem) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *TestItem1SubItem) HasCharData() bool {
	return true
}

func (xo *TestItem1SubItem) CharData() string {
	return xo.charData
}

func (xo *TestItem1SubItem) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *TestItem1SubItem) HasChildren() bool {
	return false
}

func (xo *TestItem1SubItem) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *TestItem1SubItem) Child(name string) Element {
	return nil
}

func (xo *TestItem1SubItem) NewChild(name string) Element {
	return nil
}

func (xo *TestItem1SubItem) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *TestItem2) Name() string {
	return TestItem2TagName
}

func (xo *TestItem2) NameSpace() string {
	return xo.nameSpace
}

func (xo *TestItem2) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *TestItem2) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *TestItem2) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *TestItem2) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *TestItem2) RemoveAttribute(name xml.Name) {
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

func (xo *TestItem2) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *TestItem2) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *TestItem2) GetAttr4() string {
	name := xml.Name{Local: TestItem2Attr4AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem2) SetAttr4(value string) {
	name := xml.Name{Local: TestItem2Attr4AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem2) RemoveAttr4() {
	name := xml.Name{Local: TestItem2Attr4AttrName}
	xo.RemoveAttribute(name)
}

func (xo *TestItem2) GetAttr5() string {
	name := xml.Name{Local: TestItem2Attr5AttrName}
	return xo.GetAttribute(name)
}

func (xo *TestItem2) SetAttr5(value string) {
	name := xml.Name{Local: TestItem2Attr5AttrName}
	xo.SetAttribute(name, value)
}

func (xo *TestItem2) RemoveAttr5() {
	name := xml.Name{Local: TestItem2Attr5AttrName}
	xo.RemoveAttribute(name)
}

func (xo *TestItem2) HasCharData() bool {
	return false
}

func (xo *TestItem2) CharData() string {
	return ""
}

func (xo *TestItem2) SetCharData(charData string) {
}

func (xo *TestItem2) HasChildren() bool {
	return false
}

func (xo *TestItem2) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *TestItem2) Child(name string) Element {
	return nil
}

func (xo *TestItem2) NewChild(name string) Element {
	return nil
}

func (xo *TestItem2) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
