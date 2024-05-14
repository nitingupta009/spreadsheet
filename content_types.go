package spreadsheet

import (
	"fmt"
	"path"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type contentTypes struct {
	xo *types.ContentTypes
}

const (
	cTypesPath      = "[Content_Types].xml"
	cTypesNameSpace = "http://schemas.openxmlformats.org/package/2006/content-types"
	pieceExt        = ".piece"
)

func (spr *Spreadsheet) newContentTypes() {
	cTypes := &contentTypes{xo: &types.ContentTypes{}}
	cTypes.xo.SetNameSpace(cTypesNameSpace)
	cTypes.xo.SetNameSpaceAttribute(cTypesNameSpace)
	cTypes.setDefault(xml.Ext, xml.ContentType, false)
	spr.cTypes = cTypes
	spr.addPartFile(cTypesPath, cTypes)
}

func (spr *Spreadsheet) readContentTypes() error {
	pf := spr.getPartFile(cTypesPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", cTypesPath)
	}

	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for content types")
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	cTypes := &contentTypes{xo: &types.ContentTypes{}}
	if err := xml.NewReader(zfr).Read(cTypes.xo); err != nil {
		return err
	}

	cTypes.setDefault(xml.Ext, xml.ContentType, false)
	spr.cTypes = cTypes
	pf.writable = cTypes
	return nil
}

func (cTypes *contentTypes) getDefault(extension string) string {
	if extension[:1] == "." {
		extension = extension[1:]
	}

	for _dflt := range cTypes.xo.Defaults() {
		if dflt.GetExtension() == extension {
			return dflt.GetContentType()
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

	dflt := &types.ContentTypesDefault{}
	dflt.SetExtension(extension)
	dflt.SetContentType(contentType)
	cTypes.xo.AddDefault(dflt)
}

func (cTypes *contentTypes) getOverride(partName string) string {
	if !path.IsAbs(partName) {
		partName = path.Join("/", partName)
	}

	for _, override := range cTypes.xo.Overrides() {
		if override.GetPartName() == partName {
			return override.GetContentType()
		}
	}

	return ""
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

	override := &types.ContentTypesOverride{}
	override.SetPartName(partName)
	override.SetContentType(contentType)
	cTypes.xo.AddOverride(override)
}

func (cTypes *contentTypes) outPath() string {
	return cTypesPath
}

func (cTypes *contentTypes) xmlObject() types.Element {
	return cTypes.xo
}
