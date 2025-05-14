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
	ws, err := wb.AddWorksheet("test_sheet")
	assert.Nil(t, err)
	assert.NotNil(t, ws)
	assert.Equal(t, "test_sheet", ws.Name())

	rw := ws.NewRowWriter()
	row := rw.NewRow()
	cell1 := row.NewCell()
	cell2 := row.NewCell()
	assert.Equal(t, 1, row.Number())
	assert.Equal(t, "A1", cell1.Ref().String())
	assert.Equal(t, "B1", cell2.Ref().String())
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

	_, ok = <-rCh
	assert.Nil(t, rr.Error())
	assert.False(t, ok)

	assert.Nil(t, spr.Close())
}
