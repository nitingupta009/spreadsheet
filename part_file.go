package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"
	"os"

	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type partFile struct {
	zf      *zip.File
	xo      types.Element
	status  partFileStatus
	path    string
	tmpPath string
}

type partFileStatus int

const (
	existingFile partFileStatus = iota
	addedFile
	deletedFile
)

func (pf *partFile) open() (io.ReadCloser, error) {
	if pf.tmpPath != "" {
		return os.Open(pf.tmpPath)
	}

	if pf.zf != nil {
		return pf.zf.Open()
	}

	return nil, nil
}

func (pf *partFile) writeTo(zw *zip.Writer) error {
	if pf.status == deletedFile {
		return nil
	}

	if pf.tmpPath != "" {
		r, err := os.Open(pf.tmpPath)
		if err != nil {
			return err
		}

		defer r.Close()

		w, err := zw.Create(pf.path)
		if err != nil {
			return err
		}

		_, err = io.Copy(w, r)
		return err
	}

	switch pf.status {
	case existingFile:
		return pf.edit(zw)
	case addedFile:
		return pf.write(zw)
	default:
		return fmt.Errorf("unexpected error for part file '%s'", pf.path)
	}
}

func (pf *partFile) edit(zw *zip.Writer) error {
	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for part file '%s'", pf.path)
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
