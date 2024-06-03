package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type worksheet struct {
	wb         *workbook
	xo         *types.Worksheet
	rels       *relationships
	sheetIndex int
	path       string
}

const (
	wsPathFormat        = "xl/worksheets/sheet%d.xml"
	wsContentType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	wsContentTypeSuffix = ".worksheet+xml"
	wsRelType           = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet"
	wsRelTypeSuffix     = "/relationships/worksheet"
)

func (wb *workbook) newWorksheet(name string) {
	ws := &worksheet{wb: wb, xo: &types.Worksheet{}, path: wb.nextSheetPath()}
	ws.xo.SetNameSpace(wb.xo.NameSpace())
	ws.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	wb.wsMap[name] = ws

	relType := wb.rels.getTypeWithSuffix(wsRelTypeSuffix)
	if relType == "" {
		relType = wsRelType
	}

	rId := wb.rels.add(relType, ws.path, false)
	sheets := wb.xo.Sheets()
	if sheets == nil {
		sheets = &types.WorkbookSheets{}
		wb.xo.SetSheets(sheets)
	}

	sheet := &types.WorkbookSheetsSheet{}
	sheet.SetName(name)
	sheet.SetSheetId(fmt.Sprintf("%d", wb.nextSheetId()))
	sheet.SetId(wb.rels.xo.NameSpace(), rId)
	sheets.AddSheet(sheet)
	ws.sheetIndex = len(sheets.Sheets()) - 1

	cType := wb.spr.cTypes.getContentTypeWithSuffix(wsContentTypeSuffix)
	if cType == "" {
		cType = wsContentType
	}

	wb.spr.cTypes.setOverride(ws.path, cType, false)
	wb.spr.addPartFile(ws.path, ws)
}

func (wb *workbook) readWorksheet(name, wsPath string, sheetIndex int) error {
	pf := wb.spr.getPartFile(wsPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", wsPath)
	}

	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for worksheet")
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	ws := &worksheet{wb: wb, xo: &types.Worksheet{}, sheetIndex: sheetIndex, path: wsPath}
	if err := xml.NewReader(zfr).Read(ws.xo); err != nil {
		return err
	}

	rels, err := wb.spr.readRels(wsPath)
	if err != nil {
		return err
	}

	ws.rels = rels
	wb.wsMap[name] = ws
	cType := wb.spr.cTypes.getContentTypeWithSuffix(wsContentTypeSuffix)
	if cType == "" {
		cType = wsContentType
	}

	wb.spr.cTypes.setOverride(wsPath, cType, false)
	pf.writable = ws
	return nil
}

func (ws *worksheet) writePath() string {
	return ws.path
}

func (ws *worksheet) xmlObject() types.Element {
	return ws.xo
}
