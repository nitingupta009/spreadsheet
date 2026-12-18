package spreadsheet

import (
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"github.com/stretchr/testify/assert"
)

func TestCalcChain(t *testing.T) {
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

	wb.newCalcChain()
	assert.NotNil(t, wb.cc)
	assert.Len(t, wb.rels.xo.Relationships(), 1)
	assert.NotNil(t, spr.zipItemMap[ccPath])
	assert.Len(t, spr.cTypes.xo.Overrides(), 1)

	cc := wb.cc
	assert.Equal(t, "namespace/workbook", cc.xo.NameSpace())
	assert.Len(t, cc.xo.Attributes(), 1)
	assert.Equal(t, "namespace/workbook", cc.xo.Attributes()[0].Value)

	c1 := cc.xo.NewC()
	c1.SetI("1")
	c1.SetR("B2")
	cc.xo.NewC().SetR("B3")
	cc.xo.NewC().SetR("B4")

	wb.cc = nil
	zi := spr.zipItemMap[ccPath]
	assert.Nil(t, zi.writeToTmp())
	assert.Nil(t, wb.readCalcChain())
	assert.NotNil(t, wb.cc)

	cc = wb.cc
	assert.Equal(t, "namespace/workbook", cc.xo.NameSpace())
	assert.Len(t, cc.xo.Attributes(), 1)
	assert.Equal(t, "namespace/workbook", cc.xo.Attributes()[0].Value)
	assert.Len(t, cc.xo.Cs(), 3)
	assert.Equal(t, "1", cc.xo.Cs()[0].GetI())
	assert.Equal(t, "B2", cc.xo.Cs()[0].GetR())
	assert.Empty(t, cc.xo.Cs()[1].GetI())
	assert.Equal(t, "B3", cc.xo.Cs()[1].GetR())
	assert.Empty(t, cc.xo.Cs()[2].GetI())
	assert.Equal(t, "B4", cc.xo.Cs()[2].GetR())
}

func TestCalcChainDeleteWorksheet(t *testing.T) {
	cc := &calcChain{xo: &types.CalcChain{}}
	cc.xo.NewC().SetI("1")
	cc.xo.NewC()
	cc.xo.NewC()
	cc.xo.NewC().SetI("2")
	cc.xo.NewC()
	cc.xo.NewC()
	cc.xo.NewC()
	cc.xo.NewC()
	cc.xo.NewC().SetI("3")
	cc.xo.NewC()

	cells := cc.xo.Cs()
	cc.deleteWorksheet(0)
	assert.Len(t, cc.xo.Cs(), 10)

	cc.deleteWorksheet(1)
	assert.Len(t, cc.xo.Cs(), 7)

	cc.xo.UpdateCs(cells)
	cc.deleteWorksheet(2)
	assert.Len(t, cc.xo.Cs(), 5)

	cc.xo.UpdateCs(cells)
	cc.deleteWorksheet(3)
	assert.Len(t, cc.xo.Cs(), 8)
}
