package spreadsheet

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type relationships struct {
	xo      *types.Relationships
	maxId   int
	dirPath string
	path    string
}

const (
	pkgRelsPath         = "_rels/.rels"
	relsDir             = "_rels"
	relsExt             = ".rels"
	relsContentType     = "application/vnd.openxmlformats-package.relationships+xml"
	relsNameSpace       = "http://schemas.openxmlformats.org/package/2006/relationships"
	relsNameSpacePrefix = "r"
	relsIdFormat        = "rId%d"
)

func (spr *Spreadsheet) newPkgRels() {
	rels := &relationships{xo: &types.Relationships{}, path: pkgRelsPath}
	rels.xo.SetNameSpace(relsNameSpace)
	rels.xo.SetNameSpaceAttribute(relsNameSpace)
	spr.rels = rels
	spr.cTypes.setDefault(relsExt, relsContentType, false)
	spr.addPartFile(pkgRelsPath, rels)
}

func (spr *Spreadsheet) newRels(filePath string) *relationships {
	dirPath, relsPath := buildRelsPath(filePath)
	rels := &relationships{xo: &types.Relationships{}, dirPath: dirPath, path: relsPath}
	rels.xo.SetNameSpace(spr.rels.xo.NameSpace())
	rels.xo.SetNameSpaceAttribute(spr.rels.xo.NameSpace())
	spr.addPartFile(relsPath, rels)
	return rels
}

func (spr *Spreadsheet) readPkgRels() error {
	pf := spr.getPartFile(pkgRelsPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", pkgRelsPath)
	}

	rels := &relationships{xo: &types.Relationships{}, dirPath: "", path: pkgRelsPath}
	if err := rels.read(pf); err != nil {
		return err
	}

	spr.rels = rels
	spr.cTypes.setDefault(relsExt, relsContentType, false)
	return nil
}

func (spr *Spreadsheet) readRels(filePath string) (*relationships, error) {
	dirPath, relsPath := buildRelsPath(filePath)
	pf := spr.getPartFile(relsPath)
	if pf == nil {
		return nil, nil
	}

	rels := &relationships{xo: &types.Relationships{}, dirPath: dirPath, path: relsPath}
	if err := rels.read(pf); err != nil {
		return nil, err
	}

	return rels, nil
}

func (rels *relationships) read(pf *partFile) error {
	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for relationships '%s'", rels.path)
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	if err := xml.NewReader(zfr).Read(rels.xo); err != nil {
		return err
	}

	rels.setMaxId()
	pf.writable = rels
	return nil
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

func (rels *relationships) add(rType, target string, targetMode bool) string {
	id := rels.nextId()
	target = rels.getRelativeTarget(target)

	rel := &types.RelationshipsRelationship{}
	rel.SetNameSpace(rels.xo.NameSpace())
	rel.SetId(id)
	rel.SetType(rType)
	rel.SetTarget(target)
	if targetMode {
		rel.SetTargetMode(types.RelationshipsRelationshipTargetModeExternal)
	}

	rels.xo.AddRelationship(rel)
	return id
}

func (rels *relationships) getTypeWithSuffix(suffix string) string {
	for _, rel := range rels.xo.Relationships() {
		if rType := rel.GetType(); strings.HasSuffix(rType, suffix) {
			return rType
		}
	}

	return ""
}

func (rels *relationships) getTargetForType(rType string) string {
	for _, rel := range rels.xo.Relationships() {
		if rel.GetType() == rType {
			return rels.cleanTarget(rel.GetTarget())
		}
	}

	return ""
}

func (rels *relationships) getTargetForId(id string) string {
	for _, rel := range rels.xo.Relationships() {
		if rel.GetId() == id {
			return rels.cleanTarget(rel.GetTarget())
		}
	}

	return ""
}

func (rels *relationships) nextId() string {
	rels.maxId += 1
	return fmt.Sprintf(relsIdFormat, rels.maxId)
}

func (rels *relationships) cleanTarget(target string) string {
	target = path.Clean(target)
	if path.IsAbs(target) {
		return target[1:]
	}

	return path.Join(rels.dirPath, target)
}

func (rels *relationships) getRelativeTarget(target string) string {
	if relativeTarget, err := filepath.Rel(rels.dirPath, target); err == nil {
		return filepath.ToSlash(relativeTarget)
	}

	return target
}

func (rels *relationships) writePath() string {
	return rels.path
}

func (rels *relationships) xmlObject() types.Element {
	return rels.xo
}

func buildRelsPath(filePath string) (string, string) {
	dirPath := path.Dir(filePath)
	relsName := path.Base(filePath) + relsExt
	return dirPath, path.Join(dirPath, relsDir, relsName)
}
