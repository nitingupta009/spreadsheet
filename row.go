package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Row struct {
	ws         *Worksheet
	xo         *types.WorksheetSheetDataRow
	lastColNum int
}

type RowReader struct {
	ws  *Worksheet
	err error
}

func (ws *Worksheet) NewRow(rowNum int) *Row {
	row := &Row{ws: ws, xo: &types.WorksheetSheetDataRow{}}
	row.xo.SetNameSpace(ws.xo.NameSpace())
	row.xo.SetR(fmt.Sprintf("%d", rowNum))
	return row
}

func (ws *Worksheet) NewRowReader() *RowReader {
	return &RowReader{ws: ws}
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

func (row *Row) nextColNum() int {
	row.lastColNum += 1
	return row.lastColNum
}

func (rr *RowReader) Read() <-chan *Row {
	ch := make(chan *Row)
	go rr.read(ch)
	return ch
}

func (rr *RowReader) Error() error {
	return rr.err
}

func (rr *RowReader) read(ch chan<- *Row) {
	defer close(ch)

	if rr == nil || rr.ws == nil || rr.ws.pf == nil {
		rr.err = fmt.Errorf("malformed row reader")
		return
	}

	rc, err := rr.ws.pf.open()
	if err != nil {
		rr.err = err
		return
	}

	if rc == nil {
		return
	}

	defer rc.Close()

	xr := xml.NewReader(rc)
	lastRowNum := 0
	for rowXO := range xr.ReadRows() {
		row := &Row{ws: rr.ws, xo: rowXO}
		rowNum := row.Number()
		for n := lastRowNum + 1; n < rowNum; n++ {
			ch <- rr.ws.NewRow(n)
		}

		ch <- row
		if rowNum > lastRowNum {
			lastRowNum = rowNum
		}
	}

	if err := xr.Error(); err != nil {
		rr.err = err
		return
	}

	if rr.ws.cellRange != nil && rr.ws.cellRange.last != nil {
		rowNum := rr.ws.cellRange.last.rowNum
		for n := lastRowNum + 1; n < rowNum; n++ {
			ch <- rr.ws.NewRow(n)
		}
	}
}
