// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type sharedStrings struct {
	xo *types.Sst
}

const (
	sstPath          = "xl/sharedStrings.xml"
	sstContentType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"
	sstRelType       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings"
	sstRelTypeSuffix = "/relationships/sharedStrings"
)

func (wb *Workbook) newSharedStrings() {
	sst := &sharedStrings{xo: &types.Sst{}}
	sst.xo.SetNameSpace(wb.xo.NameSpace(), false)
	sst.xo.SetNameSpaceAttribute(wb.xo.NameSpace())
	wb.sst = sst
	wb.rels.add(sstRelType, sstPath, false)
	wb.spr.cTypes.setOverride(sstPath, sstContentType, false)
	wb.spr.addZipItem(sstPath, sst.xo)
}

func (wb *Workbook) readSharedStrings() error {
	relType := wb.rels.getTypeWithSuffix(sstRelTypeSuffix)
	if relType == "" {
		return fmt.Errorf("sharedStrings type not found in workbook relationship")
	}

	sstPath := wb.rels.getTargetForType(relType)
	if sstPath == "" {
		return fmt.Errorf("sharedStrings path not found in workbook relationship")
	}

	zi := wb.spr.getZipItem(sstPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", sstPath)
	}

	xo := &types.Sst{}
	zi.xo = xo
	zi.path = sstPath
	if err := zi.read(); err != nil {
		return err
	}

	sst := &sharedStrings{xo: xo}
	wb.sst = sst
	wb.spr.cTypes.setOverride(sstPath, sstContentType, false)
	return nil
}

func (sst *sharedStrings) getRichTextAt(index int) *RichText {
	if sis := sst.xo.Sis(); index >= 0 && index < len(sis) {
		return &RichText{xo: sis[index]}
	}

	return nil
}
