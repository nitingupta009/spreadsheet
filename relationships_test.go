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

func TestRelationships(t *testing.T) {
	spr := &Spreadsheet{zipItemMap: map[string]*zipItem{}, cTypes: &contentTypes{xo: &types.ContentTypes{}}, tmpManager: tmpfile.NewManager()}
	defer spr.tmpManager.CleanAll()

	spr.newPkgRels()
	assert.NotNil(t, spr.rels)
	assert.NotNil(t, spr.zipItemMap[pkgRelsPath])
	assert.Len(t, spr.cTypes.xo.Defaults(), 1)
	assert.Equal(t, relsExt[1:], spr.cTypes.xo.Defaults()[0].GetExtension())
	assert.Equal(t, relsNameSpace, spr.rels.xo.NameSpace())
	assert.Len(t, spr.rels.xo.Attributes(), 1)
	assert.Equal(t, relsNameSpace, spr.rels.xo.Attributes()[0].Value)

	spr.rels = nil
	zi := spr.zipItemMap[pkgRelsPath]
	assert.Nil(t, zi.writeToTmp())
	assert.Nil(t, spr.readPkgRels())
	assert.NotNil(t, spr.rels)
	assert.Equal(t, relsNameSpace, spr.rels.xo.NameSpace())
	assert.Len(t, spr.rels.xo.Attributes(), 1)
	assert.Equal(t, relsNameSpace, spr.rels.xo.Attributes()[0].Value)

	rels := spr.newRels("xl/worksheets/sheet1.xml")
	assert.NotNil(t, rels)
	assert.NotNil(t, spr.zipItemMap["xl/worksheets/_rels/sheet1.xml.rels"])
	assert.Equal(t, relsNameSpace, rels.xo.NameSpace())
	assert.Len(t, rels.xo.Attributes(), 1)
	assert.Equal(t, relsNameSpace, rels.xo.Attributes()[0].Value)

	rels.xo.NewRelationship().SetId("rId3")
	rels.setMaxId()
	assert.Equal(t, 3, rels.maxId)
	assert.Equal(t, "rId4", rels.add("rels/table", "xl/tables/table1.xml", false))
	assert.Equal(t, 4, rels.maxId)
	assert.Equal(t, "rels/table", rels.getTypeWithSuffix("/table"))
	assert.Equal(t, "xl/tables/table1.xml", rels.getTargetForType("rels/table"))
	assert.Equal(t, "xl/tables/table1.xml", rels.getTargetForId("rId4"))
	assert.Equal(t, "rId5", rels.add("rels/table", "/xl/tables/table2.xml", false))
	assert.Equal(t, "xl/tables/table2.xml", rels.getTargetForId("rId5"))

	zi = spr.zipItemMap["xl/worksheets/_rels/sheet1.xml.rels"]
	assert.Nil(t, zi.writeToTmp())

	rels, err := spr.readRels("xl/worksheets/sheet1.xml")
	assert.Nil(t, err)
	assert.NotNil(t, rels)
	assert.Equal(t, 5, rels.maxId)
	assert.Len(t, rels.xo.Relationships(), 3)
	rels.remove("rId4")
	assert.Empty(t, rels.getTargetForId("rId4"))
	assert.Len(t, rels.xo.Relationships(), 2)

	rels.delete()
	assert.Nil(t, spr.zipItemMap["xl/worksheets/_rels/sheet1.xml.rels"])
}
