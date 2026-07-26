// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package xml

import (
	"encoding/xml"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestHasNSAttr(t *testing.T) {
	assert.False(t, HasNSAttr(nil))
	assert.False(t, HasNSAttr([]*xml.Attr{&xml.Attr{Name: xml.Name{Local: "name"}}}))
	assert.False(t, HasNSAttr([]*xml.Attr{&xml.Attr{Name: xml.Name{Space: "space", Local: "name"}}}))
	assert.True(t, HasNSAttr([]*xml.Attr{&xml.Attr{Name: xml.Name{Local: types.XMLNSAttrName}}}))
	assert.False(t, HasNSAttr([]*xml.Attr{&xml.Attr{Name: xml.Name{Space: "space", Local: types.XMLNSAttrName}}}))
	assert.True(t, HasNSAttr([]*xml.Attr{&xml.Attr{Name: xml.Name{Space: types.XMLNSAttrName, Local: "name"}}}))
}

func TestNameSpaceGroups(t *testing.T) {
	nsGroups := NewNameSpaceGroups()
	assert.Len(t, nsGroups.groups, 1)

	nsGroup := nsGroups.groups[0]
	assert.Equal(t, "", nsGroup.defaultNS)
	assert.Len(t, nsGroup.nsPrefixMap, 2)
	assert.Equal(t, xmlDefaultNSPrefix, nsGroup.nsPrefixMap[xmlDefaultNS])
	assert.Equal(t, types.XMLNSAttrName, nsGroup.nsPrefixMap[types.XMLNSAttrName])

	attrs := []*xml.Attr{
		&xml.Attr{Name: xml.Name{Local: types.XMLNSAttrName}, Value: "name-space/default"},
		&xml.Attr{Name: xml.Name{Space: types.XMLNSAttrName, Local: "test1"}, Value: "name-space/test1"},
		&xml.Attr{Name: xml.Name{Space: types.XMLNSAttrName, Local: "test2"}, Value: "name-space/test2"},
	}

	nsGroups.Push(attrs)
	assert.Len(t, nsGroups.groups, 2)

	nsGroup = nsGroups.groups[1]
	assert.Equal(t, "name-space/default", nsGroup.defaultNS)
	assert.Len(t, nsGroup.nsPrefixMap, 4)
	assert.Equal(t, xmlDefaultNSPrefix, nsGroup.nsPrefixMap[xmlDefaultNS])
	assert.Equal(t, types.XMLNSAttrName, nsGroup.nsPrefixMap[types.XMLNSAttrName])
	assert.Equal(t, "test1", nsGroup.nsPrefixMap["name-space/test1"])
	assert.Equal(t, "test2", nsGroup.nsPrefixMap["name-space/test2"])

	name, err := nsGroups.EncodeName(xml.Name{Local: "test"})
	assert.Nil(t, err)
	assert.Equal(t, "test", name)

	name, err = nsGroups.EncodeName(xml.Name{Space: xmlDefaultNS, Local: "test"})
	assert.Nil(t, err)
	assert.Equal(t, "xml:test", name)

	name, err = nsGroups.EncodeName(xml.Name{Space: types.XMLNSAttrName, Local: "test"})
	assert.Nil(t, err)
	assert.Equal(t, "xmlns:test", name)

	name, err = nsGroups.EncodeName(xml.Name{Space: "name-space/test1", Local: "test"})
	assert.Nil(t, err)
	assert.Equal(t, "test1:test", name)

	name, err = nsGroups.EncodeName(xml.Name{Space: "name-space/test2", Local: "test"})
	assert.Nil(t, err)
	assert.Equal(t, "test2:test", name)

	_, err = nsGroups.EncodeName(xml.Name{Space: "name-space/test3", Local: "test"})
	assert.EqualError(t, err, "undeclared namespace 'name-space/test3'")

	attrStr, err := nsGroups.EncodeAttributes(nil)
	assert.Nil(t, err)
	assert.Equal(t, "", attrStr)

	attrStr, err = nsGroups.EncodeAttributes(attrs)
	assert.Nil(t, err)
	assert.Equal(t, ` xmlns="name-space/default" xmlns:test1="name-space/test1" xmlns:test2="name-space/test2"`, attrStr)

	attr := &xml.Attr{Name: xml.Name{Space: xmlDefaultNS, Local: xmlSpaceAttrName}, Value: xmlSpacePreserve}
	attrStr, err = nsGroups.EncodeAttributes([]*xml.Attr{attr})
	assert.Nil(t, err)
	assert.Equal(t, ` xml:space="preserve"`, attrStr)

	attr = &xml.Attr{Name: xml.Name{Space: "name-space/test3", Local: "test"}}
	_, err = nsGroups.EncodeAttributes([]*xml.Attr{attr})
	assert.EqualError(t, err, "undeclared namespace 'name-space/test3'")

	nsGroups.Pop()
	assert.Len(t, nsGroups.groups, 1)

	nsGroup = nsGroups.groups[0]
	assert.Equal(t, "", nsGroup.defaultNS)
	assert.Len(t, nsGroup.nsPrefixMap, 2)

	nsGroups.Pop()
	assert.Len(t, nsGroups.groups, 1)
}
