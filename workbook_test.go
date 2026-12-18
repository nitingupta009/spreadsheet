// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"os"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestWorkbook(t *testing.T) {
	spr := &Spreadsheet{
		zipItemMap: map[string]*zipItem{},
		cTypes:     &contentTypes{xo: &types.ContentTypes{}},
		rels:       &relationships{xo: &types.Relationships{}},
		tmpManager: tmpfile.NewManager(),
	}

	defer spr.tmpManager.CleanAll()

	spr.rels.xo.SetNameSpace(relsNameSpace, false)
	_, wbRelsPath := buildRelsPath(wbPath)

	spr.newWorkbook()
	assert.NotNil(t, spr.wb)
	assert.NotNil(t, spr.wb.rels)
	assert.NotNil(t, spr.wb.getCc())
	assert.NotNil(t, spr.wb.getSst())
	assert.NotNil(t, spr.zipItemMap[wbPath])
	assert.NotNil(t, spr.zipItemMap[wbRelsPath])
	assert.NotNil(t, spr.zipItemMap[themePath])
	assert.NotNil(t, spr.zipItemMap[stylesPath])
	assert.NotNil(t, spr.zipItemMap[ccPath])
	assert.NotNil(t, spr.zipItemMap[sstPath])
	assert.Len(t, spr.cTypes.xo.Overrides(), 5)
	assert.Len(t, spr.rels.xo.Relationships(), 1)
	assert.Len(t, spr.wb.rels.xo.Relationships(), 4)

	wb := spr.wb
	assert.Equal(t, wbNameSpace, wb.xo.NameSpace())
	assert.Len(t, wb.xo.Attributes(), 2)
	assert.Equal(t, wbNameSpace, wb.xo.Attributes()[0].Value)
	assert.Equal(t, relsSrcNameSpace, wb.xo.Attributes()[1].Value)

	ws, err := wb.NewWorksheet("sheet1")
	assert.Nil(t, err)
	assert.NotNil(t, ws)

	ws2, err := wb.NewWorksheet("sheet2")
	assert.Nil(t, err)
	assert.NotNil(t, ws2)

	assert.Len(t, wb.xo.Sheets().Sheets(), 2)
	assert.Len(t, wb.rels.xo.Relationships(), 6)
	assert.Equal(t, ws, wb.Worksheet("sheet1"))
	assert.Equal(t, ws2, wb.Worksheet("sheet2"))
	assert.Equal(t, []string{"sheet1", "sheet2"}, wb.WorksheetNames())

	spr.wb = nil
	assert.Nil(t, spr.zipItemMap[wbPath].writeToTmp())
	assert.Nil(t, spr.zipItemMap[wbRelsPath].writeToTmp())
	assert.Nil(t, spr.readWorkbook())
	assert.NotNil(t, spr.wb)

	wb = spr.wb
	assert.NotNil(t, wb.rels)
	assert.Len(t, wb.rels.xo.Relationships(), 6)
	assert.Len(t, wb.xo.Sheets().Sheets(), 2)
	assert.NotNil(t, wb.Worksheet("sheet1"))
	assert.NotNil(t, wb.Worksheet("sheet2"))
	assert.Equal(t, []string{"sheet1", "sheet2"}, wb.WorksheetNames())

	wb.DeleteWorksheet("sheet1")
	assert.Len(t, wb.rels.xo.Relationships(), 5)
	assert.Len(t, wb.xo.Sheets().Sheets(), 1)
	assert.Nil(t, wb.Worksheet("sheet1"))
	assert.Equal(t, []string{"sheet2"}, wb.WorksheetNames())
}

func TestWorkbookRebuildSharedParts(t *testing.T) {
	wb := &Workbook{xo: &types.Workbook{}, wsMap: map[string]*Worksheet{}}
	wb.sst = &sharedStrings{xo: &types.Sst{}}
	wb.sst.xo.NewSi().NewPlainText().SetCharData("shared string 1")
	wb.sst.xo.NewSi().NewPlainText().SetCharData("shared string 2")
	wb.sst.xo.SetUniqueCount("2")
	wb.sst.xo.SetCount("2")

	ws1 := &Worksheet{wb: wb, xo: &types.Worksheet{}}
	ws1.xo.NewDimension().SetRef("A1")
	ws1.xo.NewSheetData()

	ws2 := &Worksheet{wb: wb, xo: &types.Worksheet{}}
	ws2.xo.NewDimension().SetRef("B1:B2")
	ws2.xo.NewSheetData()

	wb.wsSlice = []*Worksheet{ws1, ws2}
	wb.wsMap["sheet1"] = ws1
	wb.wsMap["sheet2"] = ws2

	tmpManager := tmpfile.NewManager()
	defer tmpManager.CleanAll()

	f1, err := tmpManager.NewFile()
	assert.Nil(t, err)

	_, err = f1.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet><dimension ref="A1"/><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>inline string 1</t></is></c></row></sheetData></worksheet>`)

	assert.Nil(t, err)
	assert.Nil(t, f1.Close())

	ws1.zi = &zipItem{xo: ws1.xo, tmpManager: tmpManager}
	tmpManager.Set(ws1.zi, f1.Name())

	f2, err := tmpManager.NewFile()
	assert.Nil(t, err)

	_, err = f2.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet><dimension ref="B1:B2"/><sheetData><row r="1"><c r="B1" t="s"><v>0</v></c></row><row r="2"><c r="B2" t="inlineStr"><is><t>inline string 2</t></is></c></row></sheetData></worksheet>`)

	assert.Nil(t, err)
	assert.Nil(t, f2.Close())

	ws2.zi = &zipItem{xo: ws2.xo, tmpManager: tmpManager}
	tmpManager.Set(ws2.zi, f2.Name())

	assert.Nil(t, wb.rebuildSharedParts())
	assert.Len(t, wb.sst.xo.Sis(), 3)
	assert.Equal(t, "inline string 1", wb.sst.xo.Sis()[0].PlainText().CharData())
	assert.Equal(t, "shared string 1", wb.sst.xo.Sis()[1].PlainText().CharData())
	assert.Equal(t, "inline string 2", wb.sst.xo.Sis()[2].PlainText().CharData())
	assert.Equal(t, "3", wb.sst.xo.GetUniqueCount())
	assert.Equal(t, "3", wb.sst.xo.GetCount())

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet><dimension ref="A1"/><sheetData><row r="1"><c r="A1" t="s"><v>0</v></c></row></sheetData></worksheet>`

	actual, err := os.ReadFile(tmpManager.Get(ws1.zi))
	assert.Nil(t, err)
	assert.Equal(t, expected, string(actual))

	expected = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet><dimension ref="B1:B2"/><sheetData><row r="1"><c r="B1" t="s"><v>1</v></c></row><row r="2"><c r="B2" t="s"><v>2</v></c></row></sheetData></worksheet>`

	actual, err = os.ReadFile(tmpManager.Get(ws2.zi))
	assert.Nil(t, err)
	assert.Equal(t, expected, string(actual))
}
