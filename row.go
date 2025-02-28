package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Row struct {
	ws *Worksheet
	xo *types.Row
}

func (ws *Worksheet) newRow(rowNum int) *Row {
	row := &Row{ws: ws, xo: &types.Row{}}
	row.xo.SetNameSpace(ws.xo.NameSpace())
	row.xo.SetR(fmt.Sprintf("%d", rowNum))
	return row
}

func (row *Row) Number() int {
	if row.xo != nil {
		var n int
		if _, err := fmt.Sscan(row.xo.GetR(), &n); err == nil {
			return n
		}
	}

	return 0
}
