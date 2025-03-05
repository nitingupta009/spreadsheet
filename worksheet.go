package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Worksheet struct {
	wb         *Workbook
	xo         *types.Worksheet
	rels       *relationships
	sheet      *types.WorkbookSheetsSheet
	pf         *partFile
	cellRange  *CellRange
	lastRowNum int
}

type StreamRowResult struct {
	Row *Row
	Err error
}

const (
	wsPathFormat        = "xl/worksheets/sheet%d.xml"
	wsContentType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	wsContentTypeSuffix = ".worksheet+xml"
	wsRelType           = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet"
	wsRelTypeSuffix     = "/relationships/worksheet"
)

func (wb *Workbook) newWorksheet(name string) {
	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}}
	ws.xo.SetNameSpace(wb.xo.NameSpace())
	ws.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	ws.xo.NewSheetData()
	wb.wsMap[name] = ws

	relType := wb.rels.getTypeWithSuffix(wsRelTypeSuffix)
	if relType == "" {
		relType = wsRelType
	}

	wsPath := wb.nextSheetPath()
	rId := wb.rels.add(relType, wsPath, false)
	ws.sheet = wb.xo.Sheets().NewSheet()
	ws.sheet.SetName(name)
	ws.sheet.SetSheetId(fmt.Sprintf("%d", wb.nextSheetId()))
	ws.sheet.SetId(wb.rels.xo.NameSpace(), rId)

	cType := wb.spr.cTypes.getContentTypeWithSuffix(wsContentTypeSuffix)
	if cType == "" {
		cType = wsContentType
	}

	wb.spr.cTypes.setOverride(wsPath, cType, false)
	ws.pf = wb.spr.addPartFile(wsPath, ws.xo)
}

func (wb *Workbook) readWorksheet(sheet *types.WorkbookSheetsSheet, wsPath string) error {
	pf := wb.spr.getPartFile(wsPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", wsPath)
	}

	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for worksheet '%s'", wsPath)
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}, sheet: sheet, pf: pf}
	if err := xml.NewReader(zfr).Read(ws.xo); err != nil {
		return err
	}

	if dimension := ws.xo.Dimension(); dimension != nil {
		if ref := dimension.GetRef(); ref != "" {
			ws.cellRange = NewCellRangeFromString(ref)
		}
	}

	if ws.xo.SheetData() == nil {
		ws.xo.NewSheetData()
	}

	rels, err := wb.spr.readRels(wsPath)
	if err != nil {
		return err
	}

	ws.rels = rels
	wb.wsMap[sheet.GetName()] = ws
	cType := wb.spr.cTypes.getContentTypeWithSuffix(wsContentTypeSuffix)
	if cType == "" {
		cType = wsContentType
	}

	wb.spr.cTypes.setOverride(wsPath, cType, false)
	pf.xo = ws.xo
	pf.path = wsPath
	return nil
}

func (ws *Worksheet) Name() string {
	if ws == nil || ws.sheet == nil {
		return ""
	}

	return ws.sheet.GetName()
}

func (ws *Worksheet) nextRowNum() int {
	ws.lastRowNum += 1
	return ws.lastRowNum
}

func (ws *Worksheet) StreamRows() <-chan *StreamRowResult {
	ch := make(chan *StreamRowResult)
	go ws.streamRows(ch)
	return ch
}

func (ws *Worksheet) streamRows(ch chan<- *StreamRowResult) {
	defer close(ch)

	if ws.pf == nil {
		return
	}

	r, err := ws.pf.open()
	if err != nil {
		ch <- &StreamRowResult{Err: err}
		return
	}

	if r == nil {
		return
	}

	defer r.Close()

	lastRowNum := 0
	for readResult := range xml.NewReader(r).StreamRows() {
		if err := readResult.Err; err != nil {
			ch <- &StreamRowResult{Err: err}
			return
		}

		row := &Row{ws: ws, xo: readResult.Row}
		currRowNum := row.Number()
		for rowNum := lastRowNum + 1; rowNum < currRowNum; rowNum++ {
			ch <- &StreamRowResult{Row: ws.NewRow()}
		}

		ch <- &StreamRowResult{Row: row}
		lastRowNum = currRowNum
	}
}

func (ws *Worksheet) SetRows(rows []*Row) error {
	return nil
}
