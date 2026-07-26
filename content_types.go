// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"
	"path"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type contentTypes struct {
	xo *types.ContentTypes
}

const (
	cTypesPath      = "[Content_Types].xml"
	cTypesNameSpace = "http://schemas.openxmlformats.org/package/2006/content-types"
	xmlExt          = ".xml"
	xmlContentType  = "application/xml"
)

func (spr *Spreadsheet) newContentTypes() {
	cTypes := &contentTypes{xo: &types.ContentTypes{}}
	cTypes.xo.SetNameSpace(cTypesNameSpace, false)
	cTypes.xo.SetNameSpaceAttribute(cTypesNameSpace)
	cTypes.setDefault(xmlExt, xmlContentType, false)
	spr.cTypes = cTypes
	spr.addZipItem(cTypesPath, cTypes.xo)
}

func (spr *Spreadsheet) readContentTypes() error {
	zi := spr.getZipItem(cTypesPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", cTypesPath)
	}

	xo := &types.ContentTypes{}
	zi.xo = xo
	zi.path = cTypesPath
	if err := zi.read(); err != nil {
		return err
	}

	cTypes := &contentTypes{xo: xo}
	cTypes.setDefault(xmlExt, xmlContentType, false)
	spr.cTypes = cTypes
	return nil
}

func (cTypes *contentTypes) getContentTypeWithSuffix(suffix string) string {
	for _, override := range cTypes.xo.Overrides() {
		if cType := override.GetContentType(); strings.HasSuffix(cType, suffix) {
			return cType
		}
	}

	for _, dflt := range cTypes.xo.Defaults() {
		if cType := dflt.GetContentType(); strings.HasSuffix(cType, suffix) {
			return cType
		}
	}

	return ""
}

func (cTypes *contentTypes) setDefault(extension, contentType string, force bool) {
	if extension[:1] == "." {
		extension = extension[1:]
	}

	for _, dflt := range cTypes.xo.Defaults() {
		if dflt.GetExtension() == extension {
			if force {
				dflt.SetContentType(contentType)
			}

			return
		}
	}

	dflt := cTypes.xo.NewDefault()
	dflt.SetExtension(extension)
	dflt.SetContentType(contentType)
}

func (cTypes *contentTypes) setOverride(partName, contentType string, force bool) {
	if !path.IsAbs(partName) {
		partName = path.Join("/", partName)
	}

	for _, override := range cTypes.xo.Overrides() {
		if override.GetPartName() == partName {
			if force {
				override.SetContentType(contentType)
			}

			return
		}
	}

	override := cTypes.xo.NewOverride()
	override.SetPartName(partName)
	override.SetContentType(contentType)
}
