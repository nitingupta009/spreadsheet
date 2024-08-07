package spreadsheet

import (
	"archive/zip"
	"fmt"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type partFile struct {
	zf     *zip.File
	xo     types.Element
	status partFileStatus
	path   string
}

type partFileStatus int

const (
	existingFile partFileStatus = iota
	addedFile
	deletedFile
)

func (pf *partFile) WriteTo(zw *zip.Writer) error {
	switch pf.status {
	case existingFile:
		return pf.edit(zw)
	case addedFile:
		return pf.write(zw)
	case deletedFile:
		return nil
	default:
		return fmt.Errorf("unsupported part file status '%d' found", pf.status)
	}
}

func (pf *partFile) edit(zw *zip.Writer) error {
	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for part file")
	}

	if pf.xo == nil {
		return zw.Copy(pf.zf)
	}

	r, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer r.Close()

	w, err := zw.Create(pf.path)
	if err != nil {
		return err
	}

	return xml.NewEditor(r, w).Edit(pf.xo)
}

func (pf *partFile) write(zw *zip.Writer) error {
	if pf.xo == nil {
		return fmt.Errorf("missing underlying xml object for part file")
	}

	w, err := zw.Create(pf.path)
	if err != nil {
		return err
	}

	return xml.NewWriter(w).Write(pf.xo)
}
