package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type workbook struct {
	xo        *types.Workbook
	rels      *relationships
	writePath string
}

const (
	wbPath          = "xl/workbook.xml"
	wbContentType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	wbRelType       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	wbRelTypeSuffix = "/relationships/officeDocument"
	wbNameSpace     = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
)

func (spr *Spreadsheet) newWorkbook() {
	wb := &workbook{xo: &types.Workbook{}, writePath: wbPath}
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

	wb := &workbook{xo: &types.Workbook{}, writePath: wbPath}
	if err := xml.NewReader(zfr).Read(wb.xo); err != nil {
		return err
	}

	rels, err := spr.readRels(wbPath)
	if err != nil {
		return err
	}

	wb.rels = rels
	spr.wb = wb
	spr.cTypes.setOverride(wbPath, wbContentType, false)
	pf.writable = wb
	return nil
}

func (wb *workbook) outPath() string {
	return wb.writePath
}

func (wb *workbook) xmlObject() types.Element {
	return wb.xo
}
