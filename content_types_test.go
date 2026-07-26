// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/stretchr/testify/assert"
)

func TestContentTypes(t *testing.T) {
	spr := &Spreadsheet{zipItemMap: map[string]*zipItem{}, tmpManager: tmpfile.NewManager()}
	defer spr.tmpManager.CleanAll()

	spr.newContentTypes()
	assert.NotNil(t, spr.cTypes)
	assert.NotNil(t, spr.zipItemMap[cTypesPath])

	cTypes := spr.cTypes
	assert.Equal(t, cTypesNameSpace, cTypes.xo.NameSpace())
	assert.Len(t, cTypes.xo.Attributes(), 1)
	assert.Equal(t, cTypesNameSpace, cTypes.xo.Attributes()[0].Value)
	assert.Len(t, cTypes.xo.Defaults(), 1)
	assert.Equal(t, xmlExt[1:], cTypes.xo.Defaults()[0].GetExtension())
	assert.Len(t, cTypes.xo.Overrides(), 0)

	assert.Empty(t, cTypes.getContentTypeWithSuffix("/type-suffix"))

	cTypes.setDefault("ext", "default/type-suffix", false)
	assert.Equal(t, "application/xml", cTypes.getContentTypeWithSuffix("/xml"))
	assert.Equal(t, "default/type-suffix", cTypes.getContentTypeWithSuffix("/type-suffix"))

	cTypes.setDefault("ext", "default-2/type-suffix", false)
	assert.Equal(t, "default/type-suffix", cTypes.getContentTypeWithSuffix("/type-suffix"))

	cTypes.setDefault("ext", "default-2/type-suffix", true)
	assert.Equal(t, "default-2/type-suffix", cTypes.getContentTypeWithSuffix("/type-suffix"))

	cTypes.setOverride("xl/part.xml", "override/type-suffix", false)
	assert.Equal(t, "override/type-suffix", cTypes.getContentTypeWithSuffix("/type-suffix"))

	cTypes.setOverride("xl/part.xml", "override-2/type-suffix", false)
	assert.Equal(t, "override/type-suffix", cTypes.getContentTypeWithSuffix("/type-suffix"))

	cTypes.setOverride("xl/part.xml", "override-2/type-suffix", true)
	assert.Equal(t, "override-2/type-suffix", cTypes.getContentTypeWithSuffix("/type-suffix"))

	spr.cTypes = nil
	zi := spr.zipItemMap[cTypesPath]
	assert.Nil(t, zi.writeToTmp())
	assert.Nil(t, spr.readContentTypes())
	assert.NotNil(t, spr.cTypes)

	cTypes = spr.cTypes
	assert.Equal(t, cTypesNameSpace, cTypes.xo.NameSpace())
	assert.Len(t, cTypes.xo.Attributes(), 1)
	assert.Equal(t, cTypesNameSpace, cTypes.xo.Attributes()[0].Value)
	assert.Len(t, cTypes.xo.Defaults(), 2)
	assert.Len(t, cTypes.xo.Overrides(), 1)
}
