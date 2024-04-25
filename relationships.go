package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"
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
	rels := &relationships{
		xo:        types.NewRelationships(relsNameSpace, true),
		writePath: pkgRelsPath,
	}

	spr.rels = rels
	if err := spr.cTypes.addDefault(relsExt, relsContentType); err != nil {
		return err
	}

	return spr.addPartFile(pkgRelsPath, rels)
}

func (spr *Spreadsheet) newRels(filePath string) (*relationships, error) {
	rels := &relationships{
		xo:        types.NewRelationships(spr.rels.xo.Name().Space, true),
		writePath: buildRelsPath(filePath),
	}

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
	if err := rels.decode(zfr); err != nil {
		return nil, err
	}

	pf.w = rels
	return rels, nil
}

func (rels *relationships) decode(r io.Reader) error {
	if err := rels.xo.Decode(r); err != nil {
		return err
	}

	for _, rel := range rels.xo.Relationships {
		var id int
		if n, err := fmt.Sscanf(rel.GetId(), relsIdFormat, &id); n == 1 && err == nil {
			if rels.maxId < id {
				rels.maxId = id
			}
		}
	}

	return nil
}

func (rels *relationships) add(rType, target string, targetMode bool) (string, error) {
	for _, rel := range rels.xo.Relationships {
		if rel.GetTarget() == target {
			return "", fmt.Errorf("relationship item '%s' already exists", target)
		}
	}

	rel := types.NewRelationshipsRelationship(rels.xo.Name().Space, false)
	id := rels.nextId()
	rel.SetId(id)
	rel.SetType(rType)
	rel.SetTarget(target)
	if targetMode {
		rel.SetTargetMode(types.RelationshipsRelationshipTargetModeExternal)
	}

	rels.xo.Relationships = append(rels.xo.Relationships, rel)
	return id, nil
}

func (rels *relationships) getTargetsForType(rType string) []string {
	var targets []string
	for _, rel := range rels.xo.Relationships {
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

func (rels *relationships) WriteTo(zw *zip.Writer) error {
	w, err := zw.Create(rels.writePath)
	if err != nil {
		return err
	}

	return rels.writeTo(w)
}

func (rels *relationships) writeTo(w io.Writer) error {
	xw := xml.NewWriter(w)
	if err := xw.WriteProcInst(); err != nil {
		return err
	}

	return xw.WriteElem(rels.xo)
}

func buildRelsPath(filePath string) string {
	dirPath := path.Dir(filePath)
	relsName := path.Base(filePath) + relsExt
	return path.Join(dirPath, relsDir, relsName)
}
