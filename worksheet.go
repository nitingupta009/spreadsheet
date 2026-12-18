// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

// Worksheet represents a single worksheet in the workbook.
type Worksheet struct {
	wb        *Workbook
	zi        *zipItem
	xo        *types.Worksheet
	rels      *relationships
	sheet     *types.WorkbookSheetsSheet
	cellRange *CellRange
}

// WorksheetState represents the visibility state of the worksheet.
type WorksheetState string

const (
	wsPathFormat        = "xl/worksheets/sheet%d.xml"
	wsContentType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	wsContentTypeSuffix = ".worksheet+xml"
	wsRelType           = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet"
	wsRelTypeSuffix     = "/relationships/worksheet"
)

// WorksheetState can be one these values.
const (
	WorksheetStateVisible    WorksheetState = "visible"
	WorksheetStateHidden     WorksheetState = "hidden"
	WorksheetStateVeryHidden WorksheetState = "veryHidden"
)

var worksheetStateValues = []WorksheetState{WorksheetStateVisible, WorksheetStateHidden, WorksheetStateVeryHidden}

func (wb *Workbook) newWorksheet(name string) {
	ws := &Worksheet{wb: wb, xo: &types.Worksheet{}, cellRange: NewCellRangeFromString("A1")}
	ws.xo.SetNameSpace(wb.xo.NameSpace(), false)
	ws.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	ws.xo.NewDimension().SetRef("A1")
	ws.xo.NewSheetData()

	relType := wb.rels.getTypeWithSuffix(wsRelTypeSuffix)
	if relType == "" {
		relType = wsRelType
	}

	wsPath := wb.nextSheetPath()
	rId := wb.rels.add(relType, wsPath, false)
	ws.sheet = wb.xo.Sheets().NewSheet()
	ws.sheet.SetName(name)
	ws.sheet.SetSheetId(fmt.Sprintf("%d", wb.nextSheetId()))
	ws.sheet.SetId(relsSrcNameSpace, rId)

	wb.wsSlice = append(wb.wsSlice, ws)
	wb.wsMap[name] = ws

	cType := wb.spr.cTypes.getContentTypeWithSuffix(wsContentTypeSuffix)
	if cType == "" {
		cType = wsContentType
	}

	wb.spr.cTypes.setOverride(wsPath, cType, false)
	ws.zi = wb.spr.addZipItem(wsPath, ws.xo)
}

func (wb *Workbook) readWorksheet(sheet *types.WorkbookSheetsSheet, wsPath string) error {
	zi := wb.spr.getZipItem(wsPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", wsPath)
	}

	xo := &types.Worksheet{}
	zi.xo = xo
	zi.path = wsPath
	if err := zi.read(); err != nil {
		return err
	}

	ws := &Worksheet{wb: wb, zi: zi, xo: xo, sheet: sheet}
	dimension := xo.Dimension()
	if dimension == nil {
		dimension = xo.NewDimension()
	}

	ws.cellRange = NewCellRangeFromString(dimension.GetRef())
	if ws.cellRange == nil {
		ws.cellRange = NewCellRangeFromString("A1")
		dimension.SetRef("A1")
	}

	if xo.SheetData() == nil {
		xo.NewSheetData()
	}

	rels, err := wb.spr.readRels(wsPath)
	if err != nil {
		return err
	}

	ws.rels = rels
	wb.wsSlice = append(wb.wsSlice, ws)
	wb.wsMap[sheet.GetName()] = ws
	cType := wb.spr.cTypes.getContentTypeWithSuffix(wsContentTypeSuffix)
	if cType == "" {
		cType = wsContentType
	}

	wb.spr.cTypes.setOverride(wsPath, cType, false)
	return nil
}

func (ws *Worksheet) delete() {
	ws.wb.spr.deleteZipItem(ws.zi)

	sheets := ws.wb.xo.Sheets().Sheets()
	for i := 0; i < len(sheets); i++ {
		if sheets[i] == ws.sheet {
			sheets = append(sheets[:i], sheets[i+1:]...)
			ws.wb.xo.Sheets().UpdateSheets(sheets)
			if cc := ws.wb.getCc(); cc != nil {
				cc.deleteWorksheet(i)
			}

			break
		}
	}

	ws.wb.rels.remove(ws.sheet.GetId(relsSrcNameSpace))
	delete(ws.wb.wsMap, ws.sheet.GetName())
	for i := 0; i < len(ws.wb.wsSlice); i++ {
		if ws.wb.wsSlice[i] == ws {
			ws.wb.wsSlice = append(ws.wb.wsSlice[:i], ws.wb.wsSlice[i+1:]...)
			break
		}
	}

	if ws.rels != nil {
		ws.rels.delete()
	}
}

// Name returns the name of the worksheet.
func (ws *Worksheet) Name() string {
	if ws == nil || ws.sheet == nil {
		return ""
	}

	return ws.sheet.GetName()
}

// State returns the state of the worksheet.
func (ws *Worksheet) State() WorksheetState {
	if ws == nil || ws.sheet == nil {
		return WorksheetStateVisible
	}

	return WorksheetState(ws.sheet.GetState()).clean()
}

// SetState sets the worksheet to the given state.
func (ws *Worksheet) SetState(state WorksheetState) {
	if ws == nil || ws.sheet == nil {
		return
	}

	if state != state.clean() {
		return
	}

	ws.sheet.SetState(string(state))
}

func (ws *Worksheet) setDimension(cellRange *CellRange) {
	if cellRange == nil {
		cellRange = NewCellRangeFromString("A1")
	}

	ws.cellRange = cellRange
	ws.xo.Dimension().SetRef(cellRange.String())
}

func (state WorksheetState) clean() WorksheetState {
	for _, v := range worksheetStateValues {
		if state == v {
			return state
		}
	}

	return WorksheetStateVisible
}
