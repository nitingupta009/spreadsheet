package spreadsheet

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpreadsheetNew(t *testing.T) {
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
	row := rw.NewRow()
	cell1 := row.NewCell()
	rt1 := cell1.NewRichText()
	rt1.SetPlainText("Cell1")
	cell2 := row.NewCell()
	rt2 := cell2.NewRichText()
	rtr := rt2.NewRichTextRun()
	rtr.SetText("Cell2")
	rtr.SetBold(true)
	rtr2 := rt2.NewRichTextRun()
	rtr2.SetText(" - test")
	assert.Equal(t, 1, row.Number())
	assert.Equal(t, "A1", cell1.Ref().String())
	assert.Equal(t, "Cell1", cell1.Text())
	assert.Equal(t, "B1", cell2.Ref().String())
	assert.Equal(t, "Cell2 - test", cell2.Text())

	assert.Nil(t, rw.WriteRow(row))
	assert.Nil(t, rw.Close())
	assert.Nil(t, spr.SaveAndClose())

	spr, err = Open(f.Name())
	assert.Nil(t, err)
	wb = spr.Workbook()
	ws = wb.Worksheet("test_sheet")
	assert.NotNil(t, ws)

	rr := ws.NewRowReader()
	rCh := rr.Read()
	row, ok := <-rCh
	assert.Nil(t, rr.Error())
	assert.True(t, ok)
	assert.NotNil(t, row)
	assert.Equal(t, 1, row.Number())

	cells := row.Cells()
	assert.Len(t, cells, 2)
	assert.Equal(t, "A1", cells[0].Ref().String())
	assert.Equal(t, "Cell1", cells[0].Text())
	assert.Equal(t, "B1", cells[1].Ref().String())
	assert.Equal(t, "Cell2 - test", cells[1].Text())

	rtrs := cells[1].RichText().RichTextRuns()
	assert.Len(t, rtrs, 2)
	assert.Equal(t, "Cell2", rtrs[0].Text())
	assert.True(t, rtrs[0].Bold())
	assert.Equal(t, " - test", rtrs[1].Text())
	assert.False(t, rtrs[1].Bold())

	_, ok = <-rCh
	assert.Nil(t, rr.Error())
	assert.False(t, ok)

	assert.Nil(t, spr.Close())
}
