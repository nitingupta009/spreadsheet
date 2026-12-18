// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type calcChain struct {
	xo *types.CalcChain
}

const (
	ccPath          = "xl/calcChain.xml"
	ccContentType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.calcChain+xml"
	ccRelType       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/calcChain"
	ccRelTypeSuffix = "/relationships/calcChain"
)

func (wb *Workbook) newCalcChain() {
	cc := &calcChain{xo: &types.CalcChain{}}
	cc.xo.SetNameSpace(wb.xo.NameSpace(), false)
	cc.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	wb.cc = cc
	wb.rels.add(ccRelType, ccPath, false)
	wb.spr.cTypes.setOverride(ccPath, ccContentType, false)
	wb.spr.addZipItem(ccPath, cc.xo)
}

func (wb *Workbook) readCalcChain() error {
	relType := wb.rels.getTypeWithSuffix(ccRelTypeSuffix)
	if relType == "" {
		return fmt.Errorf("calcChain type not found in workbook relationship")
	}

	ccPath := wb.rels.getTargetForType(relType)
	if ccPath == "" {
		return fmt.Errorf("calcChain path not found in workbook relationship")
	}

	zi := wb.spr.getZipItem(ccPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", ccPath)
	}

	xo := &types.CalcChain{}
	zi.xo = xo
	zi.path = ccPath
	if err := zi.read(); err != nil {
		return err
	}

	cc := &calcChain{xo: xo}
	wb.cc = cc
	wb.spr.cTypes.setOverride(ccPath, ccContentType, false)
	return nil
}

func (cc *calcChain) deleteWorksheet(sheetIndex int) {
	cells := cc.xo.Cs()
	var newCells []*types.CalcChainC
	for i := 0; i < len(cells); i++ {
		iAttr := cells[i].GetI()
		if iAttr == "" {
			continue
		}

		var iAttrInt int
		if _, err := fmt.Sscan(iAttr, &iAttrInt); err != nil {
			continue
		}

		if newCells == nil && iAttrInt == sheetIndex {
			newCells = append(make([]*types.CalcChainC, 0, i), cells[:i]...)
			continue
		}

		if newCells != nil && iAttrInt != sheetIndex {
			newCells = append(newCells, cells[i:]...)
			break
		}
	}

	if newCells != nil {
		cc.xo.UpdateCs(newCells)
	}
}
