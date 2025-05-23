package xml

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestReaderRead(t *testing.T) {
	r := strings.NewReader(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<test xmlns="name-space" xmlns:r="name-space/r"><item0 attr="Attribute"><subItem1 subAttr="SubAttribute1"/><subItem2 subAttr="SubAttribute2"/></item0><item1 attr0="Attribute0" attr1="Attribute1" r:attr3="Attribute3"><subItem>Text 1</subItem><subItem>Text 2</subItem><subItemX>SubValueX</subItemX></item1><itemX>ValueX</itemX><item2 attr4="Attribute4" attr5="Value2"/></test>`)

	elem := &types.Test{}
	err := NewReader(r).Read(elem)
	assert.Nil(t, err)
	assert.Equal(t, "test", elem.Name())
	assert.Equal(t, "name-space", elem.NameSpace())

	attrs := elem.Attributes()
	assert.Len(t, attrs, 2)
	assert.Equal(t, xml.Name{Local: "xmlns"}, attrs[0].Name)
	assert.Equal(t, "name-space", attrs[0].Value)
	assert.Equal(t, xml.Name{Space: "xmlns", Local: "r"}, attrs[1].Name)
	assert.Equal(t, "name-space/r", attrs[1].Value)

	item1 := elem.Item1()
	assert.Equal(t, "item1", item1.Name())
	assert.Equal(t, "name-space", item1.NameSpace())

	attrs = item1.Attributes()
	assert.Len(t, attrs, 3)
	assert.Equal(t, xml.Name{Local: "attr0"}, attrs[0].Name)
	assert.Equal(t, "Attribute0", attrs[0].Value)
	assert.Equal(t, xml.Name{Local: "attr1"}, attrs[1].Name)
	assert.Equal(t, "Attribute1", attrs[1].Value)
	assert.Equal(t, xml.Name{Space: "name-space/r", Local: "attr3"}, attrs[2].Name)
	assert.Equal(t, "Attribute3", attrs[2].Value)
	assert.Equal(t, "Attribute0", item1.GetAttribute(xml.Name{Local: "attr0"}))
	assert.Equal(t, "Attribute1", item1.GetAttribute(xml.Name{Local: "attr1"}))
	assert.Equal(t, "", item1.GetAttribute(xml.Name{Local: "attr2"}))
	assert.Equal(t, "", item1.GetAttribute(xml.Name{Local: "attr3"}))
	assert.Equal(t, "Attribute3", item1.GetAttribute(xml.Name{Space: "name-space/r", Local: "attr3"}))
	assert.Equal(t, "Attribute1", item1.GetAttr1())
	assert.Equal(t, "", item1.GetAttr2())
	assert.Equal(t, "Attribute3", item1.GetAttr3("name-space/r"))

	subItems := item1.SubItems()
	assert.Len(t, subItems, 2)
	assert.Equal(t, "subItem", subItems[0].Name())
	assert.Equal(t, "name-space", subItems[0].NameSpace())
	assert.Len(t, subItems[0].Attributes(), 0)
	assert.Equal(t, "Text 1", subItems[0].CharData())
	assert.Equal(t, "subItem", subItems[1].Name())
	assert.Equal(t, "name-space", subItems[1].NameSpace())
	assert.Len(t, subItems[1].Attributes(), 0)
	assert.Equal(t, "Text 2", subItems[1].CharData())

	item2 := elem.Item2()
	assert.Equal(t, "item2", item2.Name())
	assert.Equal(t, "name-space", item2.NameSpace())

	attrs = item2.Attributes()
	assert.Len(t, attrs, 2)
	assert.Equal(t, xml.Name{Local: "attr4"}, attrs[0].Name)
	assert.Equal(t, "Attribute4", attrs[0].Value)
	assert.Equal(t, xml.Name{Local: "attr5"}, attrs[1].Name)
	assert.Equal(t, "Value2", attrs[1].Value)
	assert.Equal(t, "Attribute4", item2.GetAttribute(xml.Name{Local: "attr4"}))
	assert.Equal(t, "Value2", item2.GetAttribute(xml.Name{Local: "attr5"}))
	assert.Equal(t, "Attribute4", item2.GetAttr4())
	assert.Equal(t, "Value2", item2.GetAttr5())
}

func TestReadAsync(t *testing.T) {
	r := strings.NewReader(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<test xmlns="name-space" xmlns:r="name-space/r"><item0 attr="Attribute"><subItem1 subAttr="SubAttribute1"/><subItem2 subAttr="SubAttribute2"/></item0><item1 attr0="Attribute0" attr1="Attribute1" r:attr3="Attribute3"><subItem>Text 1</subItem><subItem>Text 2</subItem><subItemX>SubValueX</subItemX></item1><itemX>ValueX</itemX><item2 attr4="Attribute4" attr5="Value2"/></test>`)

	assert.Nil(t, NewReader(r).ReadAsync(&types.Test{}, []string{"item1"}))

	r = strings.NewReader(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space" xmlns:r="name-space/r"><dimension ref="A2:C5"/><sheetData><row r="1"/><row r="3"/></sheetData></worksheet>`)

	rowCh := make(chan *types.WorksheetSheetDataRow)
	resultCh := make(chan error)
	elem := &types.Worksheet{}
	elem.NewSheetData().SetRowReadCh(rowCh)
	go func() {
		resultCh <- NewReader(r).ReadAsync(elem, []string{"sheetData", "row"})
		close(resultCh)
	}()

	row1, ok := <-rowCh
	assert.True(t, ok)
	assert.NotNil(t, row1)
	assert.Equal(t, "1", row1.GetR())

	row2, ok := <-rowCh
	assert.True(t, ok)
	assert.NotNil(t, row2)
	assert.Equal(t, "3", row2.GetR())

	err, ok := <-resultCh
	assert.True(t, ok)
	assert.Nil(t, err)
}
