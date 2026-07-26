// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"archive/zip"
	"io"
	"os"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestZipItem(t *testing.T) {
	xo := &types.Worksheet{}
	xo.SetNameSpace("name-space/default", false)
	xo.SetNameSpaceAttribute("name-space/default")
	xo.SetNameSpacePrefixAttribute("r", "name-space/r")
	xo.NewSheetData()

	zi := &zipItem{xo: xo, path: "worksheet.xml", tmpManager: tmpfile.NewManager()}
	defer zi.tmpManager.CleanAll()

	f, err := zi.tmpManager.NewFile()
	assert.Nil(t, err)

	zw := zip.NewWriter(f)
	assert.Nil(t, zi.writeTo(zw))
	assert.Nil(t, zw.Close())
	assert.Nil(t, f.Close())

	zr, err := zip.OpenReader(f.Name())
	assert.Nil(t, err)
	defer zr.Close()

	zf := zr.File[0]
	rc, err := zf.Open()
	assert.Nil(t, err)

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><sheetData/></worksheet>`

	actual, err := io.ReadAll(rc)
	assert.Nil(t, err)
	assert.Equal(t, expected, string(actual))
	assert.Nil(t, rc.Close())

	xo = &types.Worksheet{}
	zi.xo = xo
	zi.zf = zf
	assert.Nil(t, zi.read())
	assert.Equal(t, "name-space/default", xo.NameSpace())
	assert.Len(t, xo.Attributes(), 2)
	assert.Equal(t, "name-space/default", xo.Attributes()[0].Value)
	assert.Equal(t, "name-space/r", xo.Attributes()[1].Value)
	assert.NotNil(t, xo.SheetData())

	rowWriteCh := make(chan types.Element, 1)
	xo.SheetData().SetRowWriteCh(rowWriteCh)
	row := &types.WorksheetSheetDataRow{}
	row.SetNameSpace("name-space/default", false)
	row.SetR("2")
	rowWriteCh <- row
	close(rowWriteCh)
	assert.Nil(t, zi.writeToTmp())

	expected = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="name-space/default" xmlns:r="name-space/r"><sheetData><row r="2"/></sheetData></worksheet>`

	actual, err = os.ReadFile(zi.tmpManager.Get(zi))
	assert.Nil(t, err)
	assert.Equal(t, expected, string(actual))

	rowReadCh := make(chan *types.WorksheetSheetDataRow, 1)
	xo.SheetData().SetRowReadCh(rowReadCh)
	assert.Nil(t, zi.readAsync(xo, []string{"sheetData", "row"}))

	row, ok := <-rowReadCh
	assert.True(t, ok)
	assert.NotNil(t, row)
	assert.Equal(t, "name-space/default", row.NameSpace())
	assert.Equal(t, "2", row.GetR())

	f2, err := zi.tmpManager.NewFile()
	assert.Nil(t, err)

	zw2 := zip.NewWriter(f2)
	assert.Nil(t, zi.writeTo(zw2))
	assert.Nil(t, zw2.Close())
	assert.Nil(t, f2.Close())

	zr2, err := zip.OpenReader(f2.Name())
	assert.Nil(t, err)
	defer zr2.Close()

	rc, err = zr2.File[0].Open()
	assert.Nil(t, err)

	actual, err = io.ReadAll(rc)
	assert.Nil(t, err)
	assert.Equal(t, expected, string(actual))
}
