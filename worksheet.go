package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Worksheet struct {
	wb        *Workbook
	xo        *types.Worksheet
	rels      *relationships
	sheet     *types.WorkbookSheetsSheet
	pf        *partFile
	cellRange *CellRange
}

const (
	wsPathFormat        = "xl/worksheets/sheet%d.xml"
	wsContentType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	wsContentTypeSuffix = ".worksheet+xml"
	wsRelType           = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet"
	wsRelTypeSuffix     = "/relationships/worksheet"
)

func (wb *Workbook) newWorksheet(name string) {
	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}, cellRange: NewCellRangeFromString("A1")}
	ws.xo.SetNameSpace(wb.xo.NameSpace(), false)
	ws.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	ws.xo.NewDimension().SetRef("A1")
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

	rc, err := pf.open()
	if err != nil {
		return err
	}

	if rc == nil {
		return fmt.Errorf("missing underlying object for worksheet '%s'", wsPath)
	}

	defer rc.Close()

	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}, sheet: sheet, pf: pf}
	if err := xml.NewReader(rc).Read(ws.xo); err != nil {
		return err
	}

	dimension := ws.xo.Dimension()
	if dimension == nil {
		dimension = ws.xo.NewDimension()
	}

	ws.cellRange = NewCellRangeFromString(dimension.GetRef())
	if ws.cellRange == nil {
		ws.cellRange = NewCellRangeFromString("A1")
		dimension.SetRef("A1")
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

func (ws *Worksheet) setDimension(cellRange *CellRange) {
	if cellRange == nil {
		cellRange = NewCellRangeFromString("A1")
	}

	ws.cellRange = cellRange
	ws.xo.Dimension().SetRef(cellRange.String())
}
