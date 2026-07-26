// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package xml

import (
	"bytes"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestEditorEdit(t *testing.T) {
	defaultNS := "name-space/default"
	prefixNS := "name-space/r"
	elem := &types.Worksheet{}
	elem.SetNameSpace(defaultNS, false)
	elem.SetNameSpaceAttribute(defaultNS)
	elem.SetNameSpacePrefixAttribute("r", prefixNS)
	elem.NewDimension().SetRef("B2:D3")
	elem.NewSheetData()
	elem.NewTableParts().SetCount("0")

	original := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default"><dimension ref="B2:C3"/><others/><sheetData><row r="3" spans="2:3"><c r="B3"><v>1</v></c><c r="C3"><v>2.5</v></c></row></sheetData></worksheet>`

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><dimension ref="B2:D3"/><others/><sheetData/><tableParts count="0"/></worksheet>`

	buf := &bytes.Buffer{}
	assert.Nil(t, NewEditor(bytes.NewBufferString(original), buf).Edit(elem))
	assert.Equal(t, expected, buf.String())

	rowCh := make(chan types.Element, 2)
	elem.SheetData().SetRowWriteCh(rowCh)
	row1 := &types.WorksheetSheetDataRow{}
	row1.SetNameSpace("name-space/default", false)
	row1.SetR("2")
	row1.SetSpans("2:4")
	c11 := row1.NewC()
	c11.SetR("B2")
	c11.SetT("s")
	c11.NewV().SetCharData("0")
	c12 := row1.NewC()
	c12.SetR("C2")
	c12.SetT("inlineStr")
	c12.NewIs().NewPlainText().SetCharData("Cell 2")
	c13 := row1.NewC()
	c13.SetR("D2")
	c13.SetT("inlineStr")
	is13 := c13.NewIs()
	run131 := is13.NewRichTextRun()
	run131.NewPlainText().SetCharData("Cell 3")
	run132 := is13.NewRichTextRun()
	run132.NewRPr().NewB()
	run132.NewPlainText().SetCharData(" - Total")
	row2 := &types.WorksheetSheetDataRow{}
	row2.SetNameSpace("name-space/default", false)
	row2.SetR("3")
	row2.SetSpans("2:4")
	c21 := row2.NewC()
	c21.SetR("B3")
	c21.NewV().SetCharData("1")
	c22 := row2.NewC()
	c22.SetR("C3")
	c22.NewV().SetCharData("2.5")
	c23 := row2.NewC()
	c23.SetR("D3")
	c23.SetT("str")
	c23.NewF().SetCharData("SUM(B3:C3)")
	c23.NewV().SetCharData("3.5")
	rowCh <- row1
	rowCh <- row2
	close(rowCh)

	tableParts := elem.NewTableParts()
	tableParts.SetCount("1")
	tableParts.NewTablePart().SetId(prefixNS, "rId2")

	original = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default"><dimension ref="B2:C3"/><others><other otherAttr="1"/></others><sheetData><row r="3" spans="2:3"><c r="B3"><v>1</v></c><c r="C3"><v>2.5</v></c></row></sheetData><tableParts count="2"><tablePart r:id="rId1"/><tablePart r:id="rId2"/></tableParts></worksheet>`

	expected = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><dimension ref="B2:D3"/><others><other otherAttr="1"/></others><sheetData><row r="2" spans="2:4"><c r="B2" t="s"><v>0</v></c><c r="C2" t="inlineStr"><is><t>Cell 2</t></is></c><c r="D2" t="inlineStr"><is><r><t>Cell 3</t></r><r><rPr><b/></rPr><t xml:space="preserve"> - Total</t></r></is></c></row><row r="3" spans="2:4"><c r="B3"><v>1</v></c><c r="C3"><v>2.5</v></c><c r="D3" t="str"><f>SUM(B3:C3)</f><v>3.5</v></c></row></sheetData><tableParts count="1"><tablePart r:id="rId2"/></tableParts></worksheet>`

	buf.Reset()
	assert.Nil(t, NewEditor(bytes.NewBufferString(original), buf).Edit(elem))
	assert.Equal(t, expected, buf.String())
}
