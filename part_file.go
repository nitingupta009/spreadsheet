package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"
	"os"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type partFile struct {
	zf         *zip.File
	xo         types.Element
	status     partFileStatus
	path       string
	tmpManager *tmpfile.Manager
}

type partFileStatus int

const (
	existingFile partFileStatus = iota
	addedFile
	deletedFile
)

func (pf *partFile) read() error {
	rc, err := pf.open()
	if err != nil {
		return err
	}

	if rc == nil {
		return nil
	}

	defer rc.Close()
	return xml.NewReader(rc).Read(pf.xo)
}

func (pf *partFile) readAsync(xo types.Element, names []string) error {
	rc, err := pf.open()
	if err != nil {
		return err
	}

	if rc == nil {
		return nil
	}

	defer rc.Close()
	return xml.NewReader(rc).ReadAsync(xo, names)
}

func (pf *partFile) writeTo(zw *zip.Writer) error {
	if pf.status == deletedFile {
		return nil
	}

	if tmpPath := pf.tmpManager.Get(pf); tmpPath != "" {
		return pf.copyTmp(zw, tmpPath)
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

func (pf *partFile) writeToTmp() error {
	rc, err := pf.open()
	if err != nil {
		return err
	}

	f, err := pf.tmpManager.NewFile()
	if err != nil {
		return err
	}

	if rc == nil {
		if err := xml.NewWriter(f).Write(pf.xo); err != nil {
			return err
		}
	} else {
		defer rc.Close()
		if err := xml.NewEditor(rc, f).Edit(pf.xo); err != nil {
			return err
		}
	}

	if err := f.Close(); err != nil {
		return err
	}

	pf.tmpManager.Set(pf, f.Name())
	return nil
}

func (pf *partFile) copyTmp(zw *zip.Writer, tmpPath string) error {
	rc, err := os.Open(tmpPath)
	if err != nil {
		return err
	}

	defer rc.Close()

	w, err := zw.Create(pf.path)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, rc)
	return err
}

func (pf *partFile) edit(zw *zip.Writer) error {
	if pf.zf == nil {
		return fmt.Errorf("missing underlying zip object for part file '%s'", pf.path)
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

func (pf *partFile) open() (io.ReadCloser, error) {
	if tmpPath := pf.tmpManager.Get(pf); tmpPath != "" {
		return os.Open(tmpPath)
	}

	if pf.zf != nil {
		return pf.zf.Open()
	}

	return nil, nil
}
