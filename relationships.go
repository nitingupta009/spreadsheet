package spreadsheet

import (
	"fmt"
	"path"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type relationships struct {
	xo        *types.Relationships
	maxId     int
	writePath string
}

const (
	pkgRelsPath            = "_rels/.rels"
	relsDir                = "_rels"
	relsExt                = ".rels"
	relsContentType        = "application/vnd.openxmlformats-package.relationships+xml"
	relsNameSpace          = "http://schemas.openxmlformats.org/package/2006/relationships"
	relsTargetModeExternal = "External"
	relsIdFormat           = "rId%d"
)

func (spr *Spreadsheet) newPkgRels() error {
	rels := &relationships{xo: &types.Relationships{}, writePath: pkgRelsPath}
	rels.xo.SetNameSpace(relsNameSpace)
	rels.xo.SetNameSpaceAttribute(relsNameSpace)
	spr.rels = rels
	if err := spr.cTypes.addDefault(relsExt, relsContentType); err != nil {
		return err
	}

	return spr.addPartFile(pkgRelsPath, rels)
}

func (spr *Spreadsheet) newRels(filePath string) (*relationships, error) {
	rels := &relationships{xo: &types.Relationships{}, writePath: buildRelsPath(filePath)}
	rels.xo.SetNameSpace(spr.rels.xo.NameSpace())
	rels.xo.SetNameSpaceAttribute(spr.rels.xo.NameSpace())
	if err := spr.addPartFile(rels.writePath, rels); err != nil {
		return nil, err
	}

	return rels, nil
}

func (spr *Spreadsheet) readPkgRels() error {
	rels, err := spr.readRelsFile(pkgRelsPath)
	if err != nil {
		return err
	}

	spr.rels = rels
	return nil
}

func (spr *Spreadsheet) readRels(filePath string) (*relationships, error) {
	relsPath := buildRelsPath(filePath)
	return spr.readRelsFile(relsPath)
}

func (spr *Spreadsheet) readRelsFile(relsPath string) (*relationships, error) {
	pf := spr.getPartFile(relsPath)
	if pf == nil {
		return nil, fmt.Errorf("'%s' not found", relsPath)
	}

	if pf.zf == nil {
		return nil, fmt.Errorf("missing underlying object for relationships '%s'", relsPath)
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return nil, err
	}

	defer zfr.Close()

	rels := &relationships{xo: &types.Relationships{}, writePath: relsPath}
	if err := xml.NewReader(zfr).Read(rels.xo); err != nil {
		return nil, err
	}

	rels.setMaxId()
	pf.writable = rels
	return rels, nil
}

func (rels *relationships) setMaxId() {
	for _, rel := range rels.xo.Relationships() {
		var id int
		if n, err := fmt.Sscanf(rel.GetId(), relsIdFormat, &id); n == 1 && err == nil {
			if rels.maxId < id {
				rels.maxId = id
			}
		}
	}
}

func (rels *relationships) add(rType, target string, targetMode bool) (string, error) {
	for _, rel := range rels.xo.Relationships() {
		if rel.GetTarget() == target {
			return "", fmt.Errorf("relationship item '%s' already exists", target)
		}
	}

	rel := &types.RelationshipsRelationship{}
	rel.SetNameSpace(rels.xo.NameSpace())
	id := rels.nextId()
	rel.SetId(id)
	rel.SetType(rType)
	rel.SetTarget(target)
	if targetMode {
		rel.SetTargetMode(types.RelationshipsRelationshipTargetModeExternal)
	}

	rels.xo.AddRelationship(rel)
	return id, nil
}

func (rels *relationships) getTargetsForType(rType string) []string {
	var targets []string
	for _, rel := range rels.xo.Relationships() {
		if rel.GetType() == rType {
			targets = append(targets, rel.GetTarget())
		}
	}

	return targets
}

func (rels *relationships) nextId() string {
	rels.maxId = rels.maxId + 1
	return fmt.Sprintf(relsIdFormat, rels.maxId)
}

func (rels *relationships) outPath() string {
	return rels.writePath
}

func (rels *relationships) xmlObject() types.Element {
	return rels.xo
}

func buildRelsPath(filePath string) string {
	dirPath := path.Dir(filePath)
	relsName := path.Base(filePath) + relsExt
	return path.Join(dirPath, relsDir, relsName)
}
