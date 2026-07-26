// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestCell(t *testing.T) {
	row := &Row{sst: &sharedStrings{}, xo: &types.WorksheetSheetDataRow{}}
	row.xo.SetR("2")
	cell := row.NewCell()
	assert.NotNil(t, cell)
	assert.Equal(t, "A2", cell.Ref().String())
	assert.Equal(t, CellTypeNumber, cell.Type())
	assert.True(t, cell.isEmpty())

	cell.SetBoolValue(true)
	boolValue, ok := cell.GetBoolValue()
	assert.True(t, ok)
	assert.True(t, boolValue)
	assert.Equal(t, CellTypeBool, cell.Type())
	assert.False(t, cell.isEmpty())
	assert.Equal(t, "1", cell.String())

	cell.SetIntValue(3)
	intValue, ok := cell.GetIntValue()
	assert.True(t, ok)
	assert.Equal(t, 3, intValue)
	assert.Equal(t, CellTypeNumber, cell.Type())
	assert.False(t, cell.isEmpty())
	assert.Equal(t, "3", cell.String())

	cell.SetFloatValue(1.6)
	floatValue, ok := cell.GetFloatValue()
	assert.True(t, ok)
	assert.Equal(t, 1.6, floatValue)
	assert.Equal(t, CellTypeNumber, cell.Type())
	assert.False(t, cell.isEmpty())
	assert.Equal(t, "1.6", cell.String())

	cell.SetPlainText("plain text")
	stringValue, ok := cell.GetTextValue()
	assert.True(t, ok)
	assert.Equal(t, "plain text", stringValue)
	assert.Equal(t, CellTypeInlineStr, cell.Type())
	assert.False(t, cell.isEmpty())
	assert.Equal(t, "plain text", cell.String())

	cell.NewRichText()
	assert.NotNil(t, cell.RichText())
	assert.Equal(t, CellTypeInlineStr, cell.Type())
	assert.False(t, cell.isEmpty())
}

func TestCellRange(t *testing.T) {
	assert.Equal(t, "A1", NewCellRange(NewCellRefFromString("A1"), nil).String())
	assert.Equal(t, "A1:B2", NewCellRange(NewCellRefFromString("A1"), NewCellRefFromString("B2")).String())
	assert.Equal(t, "A1:B2", NewCellRange(NewCellRefFromString("B2"), NewCellRefFromString("A1")).String())
	assert.Equal(t, "A1", NewCellRangeFromString("A1").String())
	assert.Equal(t, "A1:B2", NewCellRangeFromString("A1:B2").String())
	assert.Equal(t, "A1:B2", NewCellRangeFromString("B2:A1").String())
}

func TestCellRef(t *testing.T) {
	assert.Equal(t, "BC5", NewCellRef(5, 55, false, false).String())
	assert.Equal(t, "BC$5", NewCellRef(5, 55, true, false).String())
	assert.Equal(t, "$BC5", NewCellRef(5, 55, false, true).String())
	assert.Equal(t, "$BC$5", NewCellRef(5, 55, true, true).String())
	assert.Equal(t, "BC5", NewCellRefFromString("BC5").String())
	assert.Equal(t, "BC$5", NewCellRefFromString("BC$5").String())
	assert.Equal(t, "$BC5", NewCellRefFromString("$BC5").String())
	assert.Equal(t, "$BC$5", NewCellRefFromString("$BC$5").String())
}
