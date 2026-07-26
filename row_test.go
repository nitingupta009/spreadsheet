// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"io"
	"os"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestRow(t *testing.T) {
	ws := &Worksheet{wb: &Workbook{sst: &sharedStrings{xo: &types.Sst{}}}}
	row := ws.newRow(2)
	assert.NotNil(t, row)
	assert.Equal(t, 2, row.Number())
	assert.Nil(t, row.Cells())

	row.buildCells(1)
	assert.Len(t, row.Cells(), 1)

	row.cells = nil
	row.xo.NewC().SetR("B2")
	row.buildCells(1)
	assert.Len(t, row.Cells(), 2)
}

func TestRowReader(t *testing.T) {
	wb := &Workbook{sst: &sharedStrings{xo: &types.Sst{}}}
	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}}
	ws.zi = &zipItem{xo: ws.xo, tmpManager: tmpfile.NewManager()}
	defer ws.zi.tmpManager.CleanAll()

	f, err := ws.zi.tmpManager.NewFile()
	assert.Nil(t, err)
	ws.zi.tmpManager.Set(ws.zi, f.Name())

	_, err = f.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><sheetData><row r="2"><c r="B2"><v>test</v></c></row></sheetData></worksheet>`)

	assert.Nil(t, err)
	assert.Nil(t, f.Close())

	rr := ws.NewRowReader()
	row, err := rr.ReadRow()
	assert.Nil(t, err)
	assert.NotNil(t, row)
	assert.Equal(t, 1, row.Number())
	assert.Len(t, row.Cells(), 0)

	row, err = rr.ReadRow()
	assert.Nil(t, err)
	assert.NotNil(t, row)
	assert.Equal(t, 2, row.Number())
	assert.Len(t, row.Cells(), 2)
	assert.Nil(t, row.Cells()[0].xo.V())
	assert.Equal(t, "test", row.Cells()[1].xo.V().CharData())

	row, err = rr.ReadRow()
	assert.Equal(t, io.EOF, err)
	assert.Nil(t, row)
	assert.Nil(t, rr.Close())

	rr = ws.NewRowReader()
	assert.Nil(t, rr.Close())
}

func TestRowWriter(t *testing.T) {
	wb := &Workbook{sst: &sharedStrings{xo: &types.Sst{}}}
	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}}
	ws.xo.SetNameSpace("name-space/default", false)
	ws.xo.SetNameSpaceAttribute("name-space/default")
	ws.xo.SetNameSpacePrefixAttribute("r", "name-space/r")
	ws.xo.NewDimension().SetRef("A1")
	ws.xo.NewSheetData()
	ws.zi = &zipItem{xo: ws.xo, tmpManager: tmpfile.NewManager()}
	defer ws.zi.tmpManager.CleanAll()

	rw := ws.NewRowWriter()
	assert.Nil(t, rw.WriteRow(rw.NewRow()))

	row := rw.NewRow()
	c := row.xo.NewC()
	c.SetR("B2")
	c.NewV().SetCharData("test")
	row.buildCells(2)
	assert.Nil(t, rw.WriteRow(row))
	assert.Nil(t, rw.Close())

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><dimension ref="A1"/><sheetData><row r="2"><c r="B2"><v>test</v></c></row></sheetData></worksheet>`

	actual, err := os.ReadFile(ws.zi.tmpManager.Get(ws.zi))
	assert.Nil(t, err)
	assert.Equal(t, expected, string(actual))
}
