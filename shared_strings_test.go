// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestSharedStrings(t *testing.T) {
	spr := &Spreadsheet{
		zipItemMap: map[string]*zipItem{},
		cTypes:     &contentTypes{xo: &types.ContentTypes{}},
		tmpManager: tmpfile.NewManager(),
	}

	defer spr.tmpManager.CleanAll()

	wb := &Workbook{spr: spr, xo: &types.Workbook{}, wsMap: map[string]*Worksheet{}}
	wb.xo.SetNameSpace("namespace/workbook", false)
	wb.xo.NewSheets()
	wb.rels = &relationships{xo: &types.Relationships{}}

	wb.newSharedStrings()
	assert.NotNil(t, wb.sst)
	assert.Len(t, wb.rels.xo.Relationships(), 1)
	assert.NotNil(t, spr.zipItemMap[sstPath])
	assert.Len(t, spr.cTypes.xo.Overrides(), 1)

	sst := wb.sst
	assert.Equal(t, "namespace/workbook", sst.xo.NameSpace())
	assert.Len(t, sst.xo.Attributes(), 1)
	assert.Equal(t, "namespace/workbook", sst.xo.Attributes()[0].Value)

	sst.xo.NewSi().NewPlainText().SetCharData("shared string 1")
	sst.xo.NewSi().NewRichTextRun().NewPlainText().SetCharData("shared string 2")
	sst.xo.SetUniqueCount("2")
	sst.xo.SetCount("5")

	wb.sst = nil
	zi := spr.zipItemMap[sstPath]
	assert.Nil(t, zi.writeToTmp())
	assert.Nil(t, wb.readSharedStrings())
	assert.NotNil(t, wb.sst)

	sst = wb.sst
	assert.Equal(t, "namespace/workbook", sst.xo.NameSpace())
	assert.Len(t, sst.xo.Attributes(), 3)
	assert.Equal(t, "namespace/workbook", sst.xo.Attributes()[0].Value)
	assert.Len(t, sst.xo.Sis(), 2)
	assert.Equal(t, "shared string 1", sst.xo.Sis()[0].PlainText().CharData())
	assert.Equal(t, "shared string 2", sst.xo.Sis()[1].RichTextRuns()[0].PlainText().CharData())
	assert.Equal(t, "2", sst.xo.GetUniqueCount())
	assert.Equal(t, "5", sst.xo.GetCount())
}
