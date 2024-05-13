package xml

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestWriterWrite(t *testing.T) {
	defaultNS := "name-space"
	prefixNS := "name-space/r"
	elem := &types.Test{}
	elem.SetNameSpace(defaultNS)
	elem.SetNameSpaceAttribute(defaultNS)
	elem.SetAttribute(xml.Name{Space: "xmlns", Local: "r"}, prefixNS)

	item1 := &types.TestItem1{}
	item1.SetNameSpace(defaultNS)
	item1.SetAttribute(xml.Name{Local: "attr0"}, "Attribute0")
	item1.SetAttr1("Attribute1")
	item1.SetAttr3(prefixNS, "Attribute3")
	elem.SetItem1(item1)

	subItem1 := &types.TestItem1SubItem{}
	subItem1.SetNameSpace(defaultNS)
	subItem1.SetCharData("Text 1")
	item1.AddSubItem(subItem1)

	subItem2 := &types.TestItem1SubItem{}
	subItem2.SetNameSpace(defaultNS)
	subItem2.SetCharData("Text 2")
	item1.AddSubItem(subItem2)

	item2 := &types.TestItem2{}
	item2.SetNameSpace(defaultNS)
	item2.SetAttr4("Attribute4")
	item2.SetAttr5("Value3")
	elem.SetItem2(item2)

	buf := &bytes.Buffer{}
	err := NewWriter(buf).Write(elem)
	assert.Nil(t, err)
	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<test xmlns="name-space" xmlns:r="name-space/r"><item1 attr0="Attribute0" attr1="Attribute1" r:attr3="Attribute3"><subItem>Text 1</subItem><subItem>Text 2</subItem></item1><item2 attr4="Attribute4" attr5="Value3"/></test>`

	assert.Equal(t, expected, buf.String())
}
