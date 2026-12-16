// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type relationships struct {
	spr     *Spreadsheet
	zi      *zipItem
	xo      *types.Relationships
	maxId   int
	dirPath string
}

const (
	pkgRelsPath            = "_rels/.rels"
	relsDir                = "_rels"
	relsExt                = ".rels"
	relsContentType        = "application/vnd.openxmlformats-package.relationships+xml"
	relsNameSpace          = "http://schemas.openxmlformats.org/package/2006/relationships"
	relsSrcNameSpace       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	relsSrcNameSpacePrefix = "r"
	relsIdFormat           = "rId%d"
	relsTargetModeExternal = "External"
)

func (spr *Spreadsheet) newPkgRels() {
	rels := &relationships{spr: spr, xo: &types.Relationships{}}
	rels.xo.SetNameSpace(relsNameSpace, false)
	rels.xo.SetNameSpaceAttribute(relsNameSpace)
	spr.rels = rels
	spr.cTypes.setDefault(relsExt, relsContentType, false)
	rels.zi = spr.addZipItem(pkgRelsPath, rels.xo)
}

func (spr *Spreadsheet) newRels(filePath string) *relationships {
	dirPath, relsPath := buildRelsPath(filePath)
	rels := &relationships{spr: spr, xo: &types.Relationships{}, dirPath: dirPath}
	rels.xo.SetNameSpace(spr.rels.xo.NameSpace(), false)
	rels.xo.SetNameSpaceAttribute(spr.rels.xo.NameSpace())
	rels.zi = spr.addZipItem(relsPath, rels.xo)
	return rels
}

func (spr *Spreadsheet) readPkgRels() error {
	zi := spr.getZipItem(pkgRelsPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", pkgRelsPath)
	}

	xo := &types.Relationships{}
	zi.xo = xo
	zi.path = pkgRelsPath
	if err := zi.read(); err != nil {
		return err
	}

	rels := &relationships{spr: spr, zi: zi, xo: xo, dirPath: ""}
	rels.setMaxId()
	spr.rels = rels
	spr.cTypes.setDefault(relsExt, relsContentType, false)
	return nil
}

func (spr *Spreadsheet) readRels(filePath string) (*relationships, error) {
	dirPath, relsPath := buildRelsPath(filePath)
	zi := spr.getZipItem(relsPath)
	if zi == nil {
		return nil, nil
	}

	xo := &types.Relationships{}
	zi.xo = xo
	zi.path = relsPath
	if err := zi.read(); err != nil {
		return nil, err
	}

	rels := &relationships{spr: spr, zi: zi, xo: xo, dirPath: dirPath}
	rels.setMaxId()
	return rels, nil
}

func (rels *relationships) delete() {
	rels.spr.deleteZipItem(rels.zi)
}

func (rels *relationships) setMaxId() {
	for _, rel := range rels.xo.Relationships() {
		var id int
		if n, err := fmt.Sscanf(rel.GetId(), relsIdFormat, &id); n == 1 && err == nil {
			if id > rels.maxId {
				rels.maxId = id
			}
		}
	}
}

func (rels *relationships) add(rType, target string, targetMode bool) string {
	id := rels.nextId()
	target = rels.getRelativeTarget(target)

	rel := rels.xo.NewRelationship()
	rel.SetId(id)
	rel.SetType(rType)
	rel.SetTarget(target)
	if targetMode {
		rel.SetTargetMode(relsTargetModeExternal)
	}

	return id
}

func (rels *relationships) remove(id string) {
	records := rels.xo.Relationships()
	for i := 0; i < len(records); i++ {
		if records[i].GetId() == id {
			records = append(records[:i], records[i+1:]...)
			rels.xo.UpdateRelationships(records)
			return
		}
	}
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

func buildRelsPath(filePath string) (string, string) {
	dirPath := path.Dir(filePath)
	relsName := path.Base(filePath) + relsExt
	return dirPath, path.Join(dirPath, relsDir, relsName)
}
