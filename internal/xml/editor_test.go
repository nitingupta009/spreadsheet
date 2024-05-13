package xml

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestEditorEdit(t *testing.T) {
	str := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<test xmlns="name-space" xmlns:r="name-space/r"><item0 attr="Attribute"><subItem1 subAttr="SubAttribute1"/><subItem2 subAttr="SubAttribute2"/></item0><item1 attr0="Attribute0" attr1="Attribute1" r:attr3="Attribute3"><subItem>Text 1</subItem><subItem>Text 2</subItem><subItemX>SubValueX</subItemX></item1><itemX>ValueX</itemX><item2 attr4="Attribute4" attr5="Value2"/></test>`

	elem := &types.Test{}
	err := NewReader(bytes.NewBufferString(str)).Read(elem)
	assert.Nil(t, err)

	item1 := elem.Item1()
	item1.SetAttribute(xml.Name{Local: "attrN"}, "AttributeN")
	item1.SetAttr3("name-space/r", "Attribute3New")

	newSubItem := &types.TestItem1SubItem{}
	newSubItem.SetNameSpace("name-space")
	newSubItem.SetCharData("New Text")
	item1.AddSubItem(newSubItem)

	item2 := &types.TestItem2{}
	item2.SetNameSpace("name-space")
	item2.SetAttr4("Attribute4New")
	elem.SetItem2(item2)

	buf := &bytes.Buffer{}
	err = NewEditor(bytes.NewBufferString(str), buf).Edit(elem)
	assert.Nil(t, err)
	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<test xmlns="name-space" xmlns:r="name-space/r"><item0 attr="Attribute"><subItem1 subAttr="SubAttribute1"/><subItem2 subAttr="SubAttribute2"/></item0><item1 attr0="Attribute0" attr1="Attribute1" r:attr3="Attribute3New" attrN="AttributeN"><subItem>Text 1</subItem><subItem>Text 2</subItem><subItem>New Text</subItem><subItemX>SubValueX</subItemX></item1><itemX>ValueX</itemX><item2 attr4="Attribute4New"/></test>`

	assert.Equal(t, expected, buf.String())

	newItem1 := &types.TestItem1{}
	newItem1.SetNameSpace("name-space")
	newItem1.SetAttr1("Attribute1")
	newItem1.SetAttr2("Attribute2")
	newItem1.SetAttr3("name-space/r", "Attribute3New")
	newItem1.AddSubItem(newSubItem)
	elem.SetItem1(newItem1)

	buf.Reset()
	err = NewEditor(bytes.NewBufferString(str), buf).Edit(elem)
	assert.Nil(t, err)
	expected = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<test xmlns="name-space" xmlns:r="name-space/r"><item0 attr="Attribute"><subItem1 subAttr="SubAttribute1"/><subItem2 subAttr="SubAttribute2"/></item0><item1 attr1="Attribute1" attr2="Attribute2" r:attr3="Attribute3New"><subItem>New Text</subItem><subItemX>SubValueX</subItemX></item1><itemX>ValueX</itemX><item2 attr4="Attribute4New"/></test>`

	assert.Equal(t, expected, buf.String())
}
