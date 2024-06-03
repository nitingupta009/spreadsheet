package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type workbook struct {
	spr               *Spreadsheet
	xo                *types.Workbook
	rels              *relationships
	wsMap             map[string]*worksheet
	maxSheetId        int
	maxSheetPathIndex int
	path              string
}

const (
	wbPath          = "xl/workbook.xml"
	wbContentType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	wbRelType       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	wbRelTypeSuffix = "/relationships/officeDocument"
	wbNameSpace     = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
)

func (spr *Spreadsheet) newWorkbook() {
	wb := &workbook{spr: spr, xo: &types.Workbook{}, wsMap: map[string]*worksheet{}, path: wbPath}
	wb.xo.SetNameSpace(wbNameSpace)
	wb.xo.SetNameSpaceAttribute(wbNameSpace)
	wb.xo.SetNameSpacePrefixAttribute(relsNameSpacePrefix, spr.rels.xo.NameSpace())
	wb.rels = spr.newRels(wbPath)
	spr.wb = wb
	spr.rels.add(wbRelType, wbPath, false)
	spr.cTypes.setOverride(wbPath, wbContentType, false)
	spr.addPartFile(wbPath, wb)
}

func (spr *Spreadsheet) readWorkbook() error {
	relType := spr.rels.getTypeWithSuffix(wbRelTypeSuffix)
	if relType == "" {
		return fmt.Errorf("workbook type not found in package relationship")
	}

	wbPath := spr.rels.getTargetForType(relType)
	if wbPath == "" {
		return fmt.Errorf("workbook path not found in package relationship")
	}

	pf := spr.getPartFile(wbPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", wbPath)
	}

	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for workbook")
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	wb := &workbook{spr: spr, xo: &types.Workbook{}, wsMap: map[string]*worksheet{}, path: wbPath}
	if err := xml.NewReader(zfr).Read(wb.xo); err != nil {
		return err
	}

	rels, err := spr.readRels(wbPath)
	if err != nil {
		return err
	}

	if rels == nil {
		return fmt.Errorf("workbook relationships not found")
	}

	wb.rels = rels
	if err := wb.readWorksheets(); err != nil {
		return err
	}

	spr.wb = wb
	spr.cTypes.setOverride(wbPath, wbContentType, false)
	pf.writable = wb
	return nil
}

func (wb *workbook) readWorksheets() error {
	sheets := wb.xo.Sheets()
	if sheets == nil {
		return nil
	}

	for i, sheet := range sheets.Sheets() {
		rId := sheet.GetId(wb.rels.xo.NameSpace())
		wsPath := wb.rels.getTargetForId(rId)
		if wsPath == "" {
			continue
		}

		if err := wb.readWorksheet(sheet.GetName(), wsPath, i); err != nil {
			return err
		}

		var sheetId int
		if n, err := fmt.Sscanf(sheet.GetSheetId(), "%d", &sheetId); n == 1 && err == nil {
			if sheetId > wb.maxSheetId {
				wb.maxSheetId = sheetId
			}
		}

		var sheetPathIndex int
		if n, err := fmt.Sscanf(wsPath, wsPathFormat, &sheetPathIndex); n == 1 && err == nil {
			if sheetPathIndex > wb.maxSheetPathIndex {
				wb.maxSheetPathIndex = sheetPathIndex
			}
		}
	}

	return nil
}

func (wb *workbook) nextSheetId() int {
	wb.maxSheetId += 1
	return wb.maxSheetId
}

func (wb *workbook) nextSheetPath() string {
	wb.maxSheetPathIndex += 1
	return fmt.Sprintf(wsPathFormat, wb.maxSheetPathIndex)
}

func (wb *workbook) writePath() string {
	return wb.path
}

func (wb *workbook) xmlObject() types.Element {
	return wb.xo
}
