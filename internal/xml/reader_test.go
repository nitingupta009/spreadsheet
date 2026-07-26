// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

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
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><dimension ref="B2:D3"/><sheetData><row r="2" spans="2:4"><c r="B2" t="s"><v>0</v></c><c r="C2" t="inlineStr"><is><t>Cell 2</t></is></c><c r="D2" t="inlineStr"><is><r><t>Cell 3</t></r><r><rPr><b/></rPr><t xml:space="preserve"> - Total</t></r></is></c></row><row r="3" spans="2:4"><c r="B3"><v>1</v></c><c r="C3"><v>2.5</v></c><c r="D3" t="str"><f>SUM(B3:C3)</f><v>3.5</v></c></row></sheetData><tableParts count="2"><tablePart r:id="rId1"/><tablePart r:id="rId2"/></tableParts></worksheet>`)

	elem := &types.Worksheet{}
	assert.Nil(t, NewReader(r).Read(elem))
	assert.Equal(t, "name-space/default", elem.NameSpace())
	assert.Len(t, elem.Attributes(), 2)
	assert.Equal(t, "name-space/default", elem.GetAttribute(xml.Name{Local: "xmlns"}))
	assert.Equal(t, "name-space/r", elem.GetAttribute(xml.Name{Space: "xmlns", Local: "r"}))

	dimension := elem.Dimension()
	assert.Equal(t, "name-space/default", dimension.NameSpace())
	assert.Equal(t, "B2:D3", dimension.GetRef())

	sheetData := elem.SheetData()
	assert.Equal(t, "name-space/default", sheetData.NameSpace())

	tableParts := elem.TableParts()
	assert.Equal(t, "name-space/default", tableParts.NameSpace())
	assert.Equal(t, "2", tableParts.GetCount())

	tablePartList := tableParts.TableParts()
	assert.Len(t, tablePartList, 2)
	assert.Equal(t, "name-space/default", tablePartList[0].NameSpace())
	assert.Equal(t, "rId1", tablePartList[0].GetId("name-space/r"))
	assert.Equal(t, "name-space/default", tablePartList[1].NameSpace())
	assert.Equal(t, "rId2", tablePartList[1].GetId("name-space/r"))
}

func TestReaderReadAsync(t *testing.T) {
	r := strings.NewReader(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><dimension ref="B2:D3"/><sheetData><row r="2" spans="2:4"><c r="B2" t="s"><v>0</v></c><c r="C2" t="inlineStr"><is><t>Cell 2</t></is></c><c r="D2" t="inlineStr"><is><r><t>Cell 3</t></r><r><rPr><b/></rPr><t xml:space="preserve"> - Total</t></r></is></c></row><row r="3" spans="2:4"><c r="B3"><v>1</v></c><c r="C3"><v>2.5</v></c><c r="D3" t="str"><f>SUM(B3:C3)</f><v>3.5</v></c></row></sheetData><tableParts count="2"><tablePart r:id="rId1"/><tablePart r:id="rId2"/></tableParts></worksheet>`)

	elem := &types.Worksheet{}
	rowCh := make(chan *types.WorksheetSheetDataRow, 2)
	elem.NewSheetData().SetRowReadCh(rowCh)
	assert.Nil(t, NewReader(r).ReadAsync(elem, []string{"sheetData", "row"}))

	row1, ok := <-rowCh
	assert.True(t, ok)
	assert.NotNil(t, row1)
	assert.Equal(t, "2", row1.GetR())
	assert.Equal(t, "2:4", row1.GetSpans())

	c1s := row1.Cs()
	assert.Len(t, c1s, 3)
	assert.Equal(t, "B2", c1s[0].GetR())
	assert.Equal(t, "s", c1s[0].GetT())
	assert.Equal(t, "0", c1s[0].V().CharData())
	assert.Equal(t, "C2", c1s[1].GetR())
	assert.Equal(t, "inlineStr", c1s[1].GetT())
	assert.Equal(t, "Cell 2", c1s[1].Is().PlainText().CharData())
	assert.Equal(t, "D2", c1s[2].GetR())
	assert.Equal(t, "inlineStr", c1s[2].GetT())

	runs := c1s[2].Is().RichTextRuns()
	assert.Len(t, runs, 2)
	assert.Equal(t, "Cell 3", runs[0].PlainText().CharData())
	assert.NotNil(t, runs[1].RPr().B())
	assert.Len(t, runs[1].PlainText().Attributes(), 0)
	assert.Equal(t, " - Total", runs[1].PlainText().CharData())

	row2, ok := <-rowCh
	assert.True(t, ok)
	assert.NotNil(t, row2)
	assert.Equal(t, "3", row2.GetR())
	assert.Equal(t, "2:4", row1.GetSpans())

	c2s := row2.Cs()
	assert.Len(t, c2s, 3)
	assert.Equal(t, "B3", c2s[0].GetR())
	assert.Equal(t, "1", c2s[0].V().CharData())
	assert.Equal(t, "C3", c2s[1].GetR())
	assert.Equal(t, "2.5", c2s[1].V().CharData())
	assert.Equal(t, "D3", c2s[2].GetR())
	assert.Equal(t, "str", c2s[2].GetT())
	assert.Equal(t, "SUM(B3:C3)", c2s[2].F().CharData())
	assert.Equal(t, "3.5", c2s[2].V().CharData())
}
