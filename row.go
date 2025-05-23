package spreadsheet

import (
	"fmt"
	"io"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Row struct {
	sst   *sharedStrings
	xo    *types.WorksheetSheetDataRow
	cells []*Cell
}

type RowReader struct {
	ws          *Worksheet
	rowCh       chan *types.WorksheetSheetDataRow
	resultCh    chan error
	row         *Row
	prevRowNum  int
	lastCellRef *CellRef
	err         error
}

type RowWriter struct {
	ws         *Worksheet
	rowCh      chan types.Element
	resultCh   chan error
	prevRowNum int
	cellRange  *CellRange
	err        error
}

func (ws *Worksheet) newRow(rowNum int) *Row {
	row := &Row{sst: ws.wb.getSst(), xo: &types.WorksheetSheetDataRow{}}
	row.xo.SetR(fmt.Sprintf("%d", rowNum))
	return row
}

func (ws *Worksheet) NewRowReader() *RowReader {
	if ws == nil || ws.xo == nil {
		return nil
	}

	var lastCellRef *CellRef
	if cellRange := ws.cellRange; cellRange != nil {
		if cellRef := cellRange.last; cellRef != nil {
			lastCellRef = NewCellRef(cellRef.rowNum, cellRef.colNum, false, false)
		}
	}

	rr := &RowReader{
		ws:          ws,
		rowCh:       make(chan *types.WorksheetSheetDataRow),
		resultCh:    make(chan error),
		lastCellRef: lastCellRef,
	}

	go rr.read()
	return rr
}

func (ws *Worksheet) NewRowWriter() *RowWriter {
	if ws == nil || ws.xo == nil {
		return nil
	}

	rw := &RowWriter{ws: ws, rowCh: make(chan types.Element), resultCh: make(chan error)}
	go rw.write()
	return rw
}

func (row *Row) Number() int {
	if row == nil || row.xo == nil {
		return 0
	}

	var n int
	if _, err := fmt.Sscan(row.xo.GetR(), &n); err != nil {
		return 0
	}

	return n
}

func (row *Row) Cells() []*Cell {
	return row.cells
}

func (row *Row) buildCells(lastColNum int) {
	rowNum := row.Number()
	if lastColNum <= 0 {
		if spans := row.xo.GetSpans(); spans != "" {
			var first, last int
			if n, err := fmt.Sscanf(spans, "%d:%d", &first, &last); n == 2 && err == nil {
				lastColNum = last
			}
		}
	}

	cs := row.xo.Cs()
	if lastColNum < len(cs) {
		lastColNum = len(cs)
	}

	row.cells = make([]*Cell, 0, lastColNum)
	for _, c := range cs {
		cellRef := NewCellRefFromString(c.GetR())
		if cellRef == nil {
			cellRef = NewCellRef(rowNum, len(row.cells)+1, false, false)
			c.SetR(cellRef.String())
		}

		for i := len(row.cells); i < cellRef.colNum-1; i++ {
			row.cells = append(row.cells, row.newCell(rowNum, i+1))
		}

		row.cells = append(row.cells, &Cell{row: row, xo: c, r: cellRef})
	}

	for i := len(row.cells); i < lastColNum; i++ {
		row.cells = append(row.cells, row.newCell(rowNum, i+1))
	}
}

func (row *Row) newCell(rowNum, colNum int) *Cell {
	cellRef := NewCellRef(rowNum, colNum, false, false)
	cell := &Cell{row: row, xo: &types.WorksheetSheetDataRowC{}, r: cellRef}
	cell.xo.SetR(cellRef.String())
	return cell
}

func (rr *RowReader) ReadRow() (*Row, error) {
	if rr == nil || rr.ws == nil {
		return nil, fmt.Errorf("malformed row reader")
	}

	if rr.err != nil {
		return nil, rr.err
	}

	if rr.row == nil {
		select {
		case xo := <-rr.rowCh:
			rr.row = &Row{sst: rr.ws.wb.getSst(), xo: xo}
			rr.row.buildCells(rr.lastCellRef.ColNum())
		case err := <-rr.resultCh:
			if err != nil {
				rr.err = err
				return nil, err
			}
		}
	}

	rowNum := rr.prevRowNum + 1
	if row := rr.row; row != nil {
		rr.prevRowNum = rowNum
		if rowNum < row.Number() {
			return rr.ws.newRow(rowNum), nil
		}

		rr.row = nil
		return row, nil
	}

	if rowNum < rr.lastCellRef.RowNum() {
		rr.prevRowNum = rowNum
		return rr.ws.newRow(rowNum), nil
	}

	return nil, io.EOF
}

func (rr *RowReader) Close() error {
	if rr == nil || rr.ws == nil {
		return nil
	}

	for {
		select {
		case <-rr.rowCh:
			continue
		case <-rr.resultCh:
			return nil
		}
	}
}

func (rr *RowReader) read() {
	defer close(rr.resultCh)

	rc, err := rr.ws.pf.open()
	if err != nil {
		rr.resultCh <- err
		return
	}

	if rc == nil {
		return
	}

	defer rc.Close()

	xo := &types.Worksheet{}
	xo.NewSheetData().SetRowReadCh(rr.rowCh)
	names := []string{types.WorksheetSheetDataTagName, types.WorksheetSheetDataRowTagName}
	rr.resultCh <- xml.NewReader(rc).ReadAsync(xo, names)
}

func (rw *RowWriter) NewRow() *Row {
	if rw == nil || rw.ws == nil {
		return nil
	}

	return rw.ws.newRow(rw.prevRowNum + 1)
}

func (rw *RowWriter) WriteRow(row *Row) error {
	if rw == nil || rw.ws == nil {
		return fmt.Errorf("malformed row writer")
	}

	if rw.err != nil {
		return rw.err
	}

	if row == nil || row.xo == nil {
		return fmt.Errorf("malformed row")
	}

	rowNum := rw.prevRowNum + 1
	rw.prevRowNum = rowNum

	var colStart, colEnd int
	var cs []*types.WorksheetSheetDataRowC
	for i, cell := range row.Cells() {
		if cell.isEmpty() {
			continue
		}

		colEnd = i + 1
		if colStart < 1 {
			colStart = colEnd
		}

		cs = append(cs, cell.xo)
	}

	if colEnd <= 0 {
		return nil
	}

	if rw.cellRange == nil {
		rw.cellRange = NewCellRange(NewCellRef(rowNum, colStart, false, false), NewCellRef(rowNum, colEnd, false, false))
	}

	if rw.cellRange.first.colNum > colStart {
		rw.cellRange.first.colNum = colStart
	}

	rw.cellRange.last.rowNum = rowNum
	if rw.cellRange.last.colNum < colEnd {
		rw.cellRange.last.colNum = colEnd
	}

	row.xo.UpdateCs(cs)
	row.xo.SetR(fmt.Sprintf("%d", rowNum))
	row.xo.SetNameSpace(rw.ws.xo.NameSpace(), true)

	select {
	case rw.rowCh <- row.xo:
		return nil
	case err := <-rw.resultCh:
		rw.err = err
		return err
	}
}

func (rw *RowWriter) Close() error {
	if rw == nil || rw.ws == nil {
		return nil
	}

	close(rw.rowCh)
	return <-rw.resultCh
}

func (rw *RowWriter) write() {
	defer close(rw.resultCh)

	pf := rw.ws.pf
	rc, err := pf.open()
	if err != nil {
		rw.resultCh <- err
		return
	}

	tmpManager := rw.ws.wb.spr.tmpManager
	f, err := tmpManager.NewFile()
	if err != nil {
		rw.resultCh <- err
		return
	}

	sheetData := rw.ws.xo.SheetData()
	sheetData.SetRowWriteCh(rw.rowCh)
	defer sheetData.SetRowWriteCh(nil)

	if rc == nil {
		if err := xml.NewWriter(f).Write(rw.ws.xo); err != nil {
			rw.resultCh <- err
			return
		}
	} else {
		defer rc.Close()

		if err := xml.NewEditor(rc, f).Edit(rw.ws.xo); err != nil {
			rw.resultCh <- err
			return
		}
	}

	if err := f.Close(); err != nil {
		rw.resultCh <- err
	}

	rw.ws.setDimension(rw.cellRange)
	pf.tmpPath = f.Name()
	tmpManager.Set(pf.path, f.Name())
	rw.resultCh <- nil
}
