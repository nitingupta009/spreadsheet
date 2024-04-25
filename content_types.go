package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"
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

func (spr *Spreadsheet) newContentTypes() error {
	cTypes := &contentTypes{xo: types.NewContentTypes(cTypesNameSpace, true)}
	if err := cTypes.addDefault(xml.Ext, xml.ContentType); err != nil {
		return err
	}

	spr.cTypes = cTypes
	return spr.addPartFile(cTypesPath, cTypes)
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
	if err := cTypes.decode(zfr); err != nil {
		return err
	}

	spr.cTypes = cTypes
	pf.w = cTypes
	return nil
}

func (cTypes *contentTypes) decode(r io.Reader) error {
	return cTypes.xo.Decode(r)
}

func (cTypes *contentTypes) addDefault(extension, contentType string) error {
	if extension[:1] == "." {
		extension = extension[1:]
	}

	if extension == pieceExt[1:] {
		return fmt.Errorf("unsupported extension '%s' for content types", pieceExt)
	}

	for _, dflt := range cTypes.xo.Defaults {
		if dflt.GetExtension() == extension {
			return fmt.Errorf("extension '%s' already exists in content types", extension)
		}
	}

	dflt := types.NewContentTypesDefault(cTypes.xo.Name().Space, false)
	dflt.SetExtension(extension)
	dflt.SetContentType(contentType)

	cTypes.xo.Defaults = append(cTypes.xo.Defaults, dflt)
	return nil
}

func (cTypes *contentTypes) addOverride(partName, contentType string) error {
	if !path.IsAbs(partName) {
		partName = path.Join("/", partName)
	}

	if path.Ext(partName) == pieceExt {
		return fmt.Errorf("unsupported partName '%s' with extension '%s' for content types", partName, pieceExt)
	}

	for _, override := range cTypes.xo.Overrides {
		if override.GetPartName() == partName {
			return fmt.Errorf("partName '%s' already exists in content types", partName)
		}
	}

	override := types.NewContentTypesOverride(cTypes.xo.Name().Space, false)
	override.SetPartName(partName)
	override.SetContentType(contentType)

	cTypes.xo.Overrides = append(cTypes.xo.Overrides, override)
	return nil
}

func (cTypes *contentTypes) WriteTo(zw *zip.Writer) error {
	w, err := zw.Create(cTypesPath)
	if err != nil {
		return err
	}

	return cTypes.writeTo(w)
}

func (cTypes *contentTypes) writeTo(w io.Writer) error {
	xw := xml.NewWriter(w)
	if err := xw.WriteProcInst(); err != nil {
		return err
	}

	return xw.WriteElem(cTypes.xo)
}
