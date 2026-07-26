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

func TestTheme(t *testing.T) {
	spr := &Spreadsheet{
		zipItemMap: map[string]*zipItem{},
		cTypes:     &contentTypes{xo: &types.ContentTypes{}},
		tmpManager: tmpfile.NewManager(),
	}

	defer spr.tmpManager.CleanAll()

	wb := &Workbook{spr: spr, xo: &types.Workbook{}, wsMap: map[string]*Worksheet{}}
	wb.rels = &relationships{xo: &types.Relationships{}}

	wb.newTheme("Test")
	assert.Len(t, wb.rels.xo.Relationships(), 1)
	assert.NotNil(t, spr.zipItemMap[themePath])
	assert.Len(t, spr.cTypes.xo.Overrides(), 1)
}
