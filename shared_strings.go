package spreadsheet

import (
	"fmt"
	"hash/fnv"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type sharedStrings struct {
	wb    *Workbook
	xo    *types.Sst
	siMap map[string]int
}

const (
	sstPath          = "xl/sharedStrings.xml"
	sstContentType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"
	sstRelType       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings"
	sstRelTypeSuffix = "/relationships/sharedStrings"
	sstNameSpace     = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
)

func (wb *Workbook) newSharedStrings() {
	sst := &sharedStrings{wb: wb, xo: &types.Sst{}, siMap: map[string]int{}}
	sst.xo.SetNameSpace(sstNameSpace)
	sst.xo.SetNameSpaceAttribute(sstNameSpace)
	wb.sst = sst
	wb.rels.add(sstRelType, sstPath, false)
	wb.spr.cTypes.setOverride(sstPath, sstContentType, false)
	wb.spr.addPartFile(sstPath, sst.xo)
}

func (wb *Workbook) readSharedStrings() error {
	relType := wb.rels.getTypeWithSuffix(sstRelTypeSuffix)
	if relType == "" {
		return nil
	}

	sstPath := wb.rels.getTargetForType(relType)
	if sstPath == "" {
		return fmt.Errorf("sharedStrings path not found in workbook relationship")
	}

	pf := wb.spr.getPartFile(sstPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", sstPath)
	}

	rc, err := pf.open()
	if err != nil {
		return err
	}

	if rc == nil {
		return fmt.Errorf("missing underlying object for sharedStrings '%s'", sstPath)
	}

	defer rc.Close()

	sst := &sharedStrings{wb: wb, xo: &types.Sst{}}
	if err := xml.NewReader(rc).Read(sst.xo); err != nil {
		return err
	}

	sst.buildSIMap()
	wb.sst = sst
	wb.spr.cTypes.setOverride(sstPath, sstContentType, false)
	pf.xo = sst.xo
	pf.path = sstPath
	return nil
}

func (sst *sharedStrings) buildSIMap() {
	sst.siMap = make(map[string]int, sst.getUniqueCount())
	for i, si := range sst.xo.Sis() {
		siHash := sst.hash(si)
		sst.siMap[siHash] = i
	}
}

func (sst *sharedStrings) getUniqueCount() int {
	if uniqueCountStr := sst.xo.GetUniqueCount(); uniqueCountStr != "" {
		var uniqueCount int
		if n, err := fmt.Sscanf(uniqueCountStr, "%d", &uniqueCount); n == 1 && err == nil {
			return uniqueCount
		}
	}

	return 0
}

func (sst *sharedStrings) hash(si *types.SstSi) string {
	h := fnv.New128a()
	if plainText := si.PlainText(); plainText != nil {
		fmt.Fprintf(h, "%s", plainText.CharData())
	}

	for _, richText := range si.RichTexts() {
		rt := &RichText{xo: richText}
		fmt.Fprintf(h, "%s", rt.hash())
	}

	return string(h.Sum(nil))
}
