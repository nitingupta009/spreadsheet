// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestWorksheet(t *testing.T) {
	spr := &Spreadsheet{
		zipItemMap: map[string]*zipItem{},
		cTypes:     &contentTypes{xo: &types.ContentTypes{}},
		tmpManager: tmpfile.NewManager(),
	}

	defer spr.tmpManager.CleanAll()

	wb := &Workbook{spr: spr, xo: &types.Workbook{}, wsMap: map[string]*Worksheet{}}
	wb.xo.SetNameSpace("namespace/workbook", false)
	wb.xo.NewSheets()
	wb.rels = &relationships{xo: &types.Relationships{}}
	wb.getCc()
	wb.getSst()

	wb.newWorksheet("test sheet")
	assert.Len(t, wb.wsSlice, 1)
	assert.NotNil(t, wb.wsSlice[0])
	assert.NotNil(t, wb.wsMap["test sheet"])
	assert.Len(t, wb.xo.Sheets().Sheets(), 1)
	assert.Len(t, wb.rels.xo.Relationships(), 3)
	assert.NotNil(t, spr.zipItemMap["xl/worksheets/sheet1.xml"])
	assert.Len(t, spr.cTypes.xo.Overrides(), 3)

	ws := wb.wsSlice[0]
	assert.NotNil(t, ws.zi)
	assert.Equal(t, "namespace/workbook", ws.xo.NameSpace())
	assert.Len(t, ws.xo.Attributes(), 1)
	assert.Equal(t, "namespace/workbook", ws.xo.Attributes()[0].Value)
	assert.Equal(t, "A1", ws.xo.Dimension().GetRef())
	assert.NotNil(t, ws.sheet)
	assert.Equal(t, "1", ws.sheet.GetSheetId())
	assert.Equal(t, "test sheet", ws.Name())
	assert.Equal(t, "visible", string(ws.State()))

	ws.SetState("hidden")
	wb.wsSlice = nil
	wb.wsMap = map[string]*Worksheet{}
	assert.Nil(t, ws.zi.writeToTmp())
	assert.Nil(t, wb.readWorksheet(ws.sheet, "xl/worksheets/sheet1.xml"))
	assert.Len(t, wb.wsSlice, 1)
	assert.NotNil(t, wb.wsSlice[0])
	assert.NotNil(t, wb.wsMap["test sheet"])

	ws = wb.wsSlice[0]
	assert.NotNil(t, ws.zi)
	assert.Equal(t, "namespace/workbook", ws.xo.NameSpace())
	assert.Len(t, ws.xo.Attributes(), 1)
	assert.Equal(t, "namespace/workbook", ws.xo.Attributes()[0].Value)
	assert.Equal(t, "A1", ws.xo.Dimension().GetRef())
	assert.NotNil(t, ws.sheet)
	assert.Equal(t, "1", ws.sheet.GetSheetId())
	assert.Equal(t, "test sheet", ws.Name())
	assert.Equal(t, "hidden", string(ws.State()))

	ws.delete()
	assert.Nil(t, spr.zipItemMap["xl/worksheets/sheet1.xml"])
	assert.Len(t, wb.wsSlice, 0)
	assert.Nil(t, wb.wsMap["test sheet"])
	assert.Len(t, wb.xo.Sheets().Sheets(), 0)
	assert.Len(t, wb.rels.xo.Relationships(), 2)
}
