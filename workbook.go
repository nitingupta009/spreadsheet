// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"
	"io"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

// Workbook represents the spreadsheet workbook. It provides methods to manage
// the worksheets of the spreadsheet.
type Workbook struct {
	spr               *Spreadsheet
	xo                *types.Workbook
	rels              *relationships
	cc                *calcChain
	sst               *sharedStrings
	wsSlice           []*Worksheet
	wsMap             map[string]*Worksheet
	maxSheetId        int
	maxSheetPathIndex int
}

const (
	wbPath          = "xl/workbook.xml"
	wbContentType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	wbRelType       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	wbRelTypeSuffix = "/relationships/officeDocument"
	wbNameSpace     = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
)

func (spr *Spreadsheet) newWorkbook() {
	wb := &Workbook{spr: spr, xo: &types.Workbook{}, wsMap: map[string]*Worksheet{}}
	wb.xo.SetNameSpace(wbNameSpace, false)
	wb.xo.SetNameSpaceAttribute(wbNameSpace)
	wb.xo.SetNameSpacePrefixAttribute(relsSrcNameSpacePrefix, relsSrcNameSpace)
	wb.xo.NewSheets()

	spr.wb = wb
	spr.rels.add(wbRelType, wbPath, false)
	spr.cTypes.setOverride(wbPath, wbContentType, false)
	spr.addZipItem(wbPath, wb.xo)
	wb.rels = spr.newRels(wbPath)
	wb.newTheme("Default")
	wb.newStyles()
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

	zi := spr.getZipItem(wbPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", wbPath)
	}

	xo := &types.Workbook{}
	zi.xo = xo
	zi.path = wbPath
	if err := zi.read(); err != nil {
		return err
	}

	wb := &Workbook{spr: spr, xo: xo, wsMap: map[string]*Worksheet{}}
	if xo.Sheets() == nil {
		xo.NewSheets()
	}

	spr.wb = wb
	spr.cTypes.setOverride(wbPath, wbContentType, false)
	rels, err := spr.readRels(wbPath)
	if err != nil {
		return err
	}

	if rels == nil {
		return fmt.Errorf("workbook relationships not found")
	}

	wb.rels = rels
	return wb.readWorksheets()
}

func (wb *Workbook) readWorksheets() error {
	sheets := wb.xo.Sheets().Sheets()
	validSheets := make([]*types.WorkbookSheetsSheet, 0, len(sheets))
	for _, sheet := range sheets {
		rId := sheet.GetId(relsSrcNameSpace)
		wsPath := wb.rels.getTargetForId(rId)
		if wsPath == "" {
			continue
		}

		validSheets = append(validSheets, sheet)
		if err := wb.readWorksheet(sheet, wsPath); err != nil {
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

	wb.xo.Sheets().UpdateSheets(validSheets)
	return nil
}

// NewWorksheet adds a new worksheet of the given name to workbook and returns
// it.
func (wb *Workbook) NewWorksheet(name string) (*Worksheet, error) {
	if wb == nil || wb.xo == nil {
		return nil, fmt.Errorf("malformed workbook")
	}

	if ws, ok := wb.wsMap[name]; ok {
		return ws, fmt.Errorf("worksheet '%s' already exists", name)
	}

	wb.newWorksheet(name)
	return wb.wsMap[name], nil
}

// Worksheet returns the worksheet of the given name.
func (wb *Workbook) Worksheet(name string) *Worksheet {
	if wb == nil {
		return nil
	}

	return wb.wsMap[name]
}

// DeleteWorksheet deletes the worksheet of the given name if it exists.
func (wb *Workbook) DeleteWorksheet(name string) {
	if wb == nil || wb.xo == nil {
		return
	}

	if ws, ok := wb.wsMap[name]; ok {
		ws.delete()
	}
}

// WorksheetNames returns a slice of names for all worksheets in the workbook.
func (wb *Workbook) WorksheetNames() []string {
	if wb == nil || wb.xo == nil {
		return nil
	}

	names := make([]string, len(wb.wsSlice))
	for i, ws := range wb.wsSlice {
		names[i] = ws.sheet.GetName()
	}

	return names
}

func (wb *Workbook) nextSheetId() int {
	wb.maxSheetId += 1
	return wb.maxSheetId
}

func (wb *Workbook) nextSheetPath() string {
	wb.maxSheetPathIndex += 1
	return fmt.Sprintf(wsPathFormat, wb.maxSheetPathIndex)
}

func (wb *Workbook) getCc() *calcChain {
	if wb.cc != nil {
		return wb.cc
	}

	if err := wb.readCalcChain(); err != nil {
		wb.newCalcChain()
	}

	return wb.cc
}

func (wb *Workbook) getSst() *sharedStrings {
	if wb.sst != nil {
		return wb.sst
	}

	if err := wb.readSharedStrings(); err != nil {
		wb.newSharedStrings()
	}

	return wb.sst
}

func (wb *Workbook) rebuildSharedParts() error {
	var sstxo *types.Sst
	var siIndexMap map[string]int
	var uniqueCount, count int
	if wb.sst != nil {
		sstxo = &types.Sst{}
		sstxo.SetNameSpace(wb.sst.xo.NameSpace(), false)
		siIndexMap = make(map[string]int, len(wb.sst.xo.Sis()))
	}

	for _, ws := range wb.wsSlice {
		var spans string
		if ws.cellRange != nil && ws.cellRange.first != nil && ws.cellRange.last != nil {
			spans = fmt.Sprintf("%d:%d", ws.cellRange.first.colNum, ws.cellRange.last.colNum)
		}

		rr := ws.NewRowReader()
		defer rr.Close()

		rw := ws.NewRowWriter()
		for {
			row, err := rr.ReadRow()
			if err == io.EOF {
				break
			}

			if err != nil {
				return err
			}

			if spans != "" {
				row.xo.SetSpans(spans)
			}

			if wb.sst != nil {
				for _, cell := range row.Cells() {
					switch cell.Type() {
					case CellTypeInlineStr:
						if is := cell.xo.Is(); is != nil {
							rtFrom := &RichText{xo: is}
							hash := rtFrom.hash()
							index, ok := siIndexMap[hash]
							if !ok {
								rt := &RichText{xo: sstxo.NewSi()}
								rt.copyFrom(rtFrom)
								index = uniqueCount
								siIndexMap[hash] = index
								uniqueCount += 1
							}

							cell.xo.SetT(string(CellTypeSharedStr))
							cell.xo.DeleteIs()
							cell.xo.NewV().SetCharData(fmt.Sprintf("%d", index))
							count += 1
						}
					case CellTypeSharedStr:
						if v := cell.xo.V(); v != nil {
							if str := v.CharData(); str != "" {
								var index int
								if n, err := fmt.Sscanf(str, "%d", &index); n == 1 && err == nil {
									rtFrom := wb.sst.getRichTextAt(index)
									if rtFrom == nil {
										v.SetCharData("")
										continue
									}

									hash := rtFrom.hash()
									index, ok := siIndexMap[hash]
									if !ok {
										rt := &RichText{xo: sstxo.NewSi()}
										rt.copyFrom(rtFrom)
										index = uniqueCount
										siIndexMap[hash] = index
										uniqueCount += 1
									}

									v.SetCharData(fmt.Sprintf("%d", index))
									count += 1
								}
							}
						}
					}
				}
			}

			if err := rw.WriteRow(row); err != nil {
				return err
			}
		}

		if err := rw.Close(); err != nil {
			return err
		}
	}

	if wb.sst != nil {
		wb.sst.xo.UpdateSis(sstxo.Sis())
		wb.sst.xo.SetUniqueCount(fmt.Sprintf("%d", uniqueCount))
		wb.sst.xo.SetCount(fmt.Sprintf("%d", count))
	}

	return nil
}
