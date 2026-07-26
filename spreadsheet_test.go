// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpreadsheet(t *testing.T) {
	f, err := os.CreateTemp(".", "*.xlsx")
	assert.Nil(t, err)
	assert.Nil(t, f.Close())
	defer os.Remove(f.Name())

	spr := New()
	spr.SetSavePath(f.Name())
	wb := spr.Workbook()
	ws, err := wb.NewWorksheet("test_sheet")
	assert.Nil(t, err)
	assert.NotNil(t, ws)
	assert.Equal(t, "test_sheet", ws.Name())

	rw := ws.NewRowWriter()
	row1 := rw.NewRow()
	cell1 := row1.NewCell()
	cell1.SetPlainText("Cell1")
	cell2 := row1.NewCell()
	rt := cell2.NewRichText()
	rtr1 := rt.NewRichTextRun()
	rtr1.SetText("Cell2")
	rtr1.SetBold(true)
	rtr2 := rt.NewRichTextRun()
	rtr2.SetText(" - test")
	assert.Equal(t, 1, row1.Number())
	assert.Equal(t, "A1", cell1.Ref().String())
	assert.Equal(t, "Cell1", cell1.String())
	assert.Equal(t, "B1", cell2.Ref().String())
	assert.Equal(t, "Cell2 - test", cell2.String())
	assert.Nil(t, rw.WriteRow(row1))

	row2 := rw.NewRow()
	cell3 := row2.NewCell()
	cell3.SetIntValue(10)
	cell4 := row2.NewCell()
	cell4.SetFloatValue(20.5)
	assert.Equal(t, 2, row2.Number())
	assert.Equal(t, "A2", cell3.Ref().String())
	assert.Equal(t, "10", cell3.String())
	assert.Equal(t, "B2", cell4.Ref().String())
	assert.Equal(t, "20.5", cell4.String())
	assert.Nil(t, rw.WriteRow(row2))
	assert.Nil(t, rw.Close())
	assert.Nil(t, spr.SaveAndClose())

	spr, err = Open(f.Name())
	assert.Nil(t, err)
	wb = spr.Workbook()
	ws = wb.Worksheet("test_sheet")
	assert.NotNil(t, ws)

	rr := ws.NewRowReader()
	row1, err = rr.ReadRow()
	assert.Nil(t, err)
	assert.NotNil(t, row1)
	assert.Equal(t, 1, row1.Number())

	cells := row1.Cells()
	assert.Len(t, cells, 2)
	assert.Equal(t, "A1", cells[0].Ref().String())
	assert.Equal(t, "Cell1", cells[0].String())
	assert.Equal(t, "B1", cells[1].Ref().String())
	assert.Equal(t, "Cell2 - test", cells[1].String())

	rtrs := cells[1].RichText().RichTextRuns()
	assert.Len(t, rtrs, 2)
	assert.Equal(t, "Cell2", rtrs[0].Text())
	assert.True(t, rtrs[0].Bold())
	assert.Equal(t, " - test", rtrs[1].Text())
	assert.False(t, rtrs[1].Bold())

	row2, err = rr.ReadRow()
	assert.Nil(t, err)
	assert.NotNil(t, row2)
	assert.Equal(t, 2, row2.Number())

	cells2 := row2.Cells()
	assert.Len(t, cells2, 2)
	assert.Equal(t, "A2", cells2[0].Ref().String())
	assert.Equal(t, "10", cells2[0].String())
	assert.Equal(t, "B2", cells2[1].Ref().String())
	assert.Equal(t, "20.5", cells2[1].String())

	_, err = rr.ReadRow()
	assert.Equal(t, io.EOF, err)
	assert.Nil(t, spr.Close())
}
