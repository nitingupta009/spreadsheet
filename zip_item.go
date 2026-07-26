// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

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

type zipItem struct {
	zf         *zip.File
	xo         types.Element
	path       string
	tmpManager *tmpfile.Manager
	deleted    bool
}

func (zi *zipItem) read() error {
	rc, err := zi.open()
	if err != nil {
		return err
	}

	if rc == nil {
		return nil
	}

	defer rc.Close()
	return xml.NewReader(rc).Read(zi.xo)
}

func (zi *zipItem) readAsync(xo types.Element, names []string) error {
	rc, err := zi.open()
	if err != nil {
		return err
	}

	if rc == nil {
		return nil
	}

	defer rc.Close()
	return xml.NewReader(rc).ReadAsync(xo, names)
}

func (zi *zipItem) writeTo(zw *zip.Writer) error {
	if zi.deleted {
		return nil
	}

	if tmpPath := zi.tmpManager.Get(zi); tmpPath != "" {
		return zi.copyTmp(zw, tmpPath)
	}

	switch {
	case zi.zf != nil && zi.xo != nil:
		return zi.edit(zw)
	case zi.zf != nil:
		return zw.Copy(zi.zf)
	case zi.xo != nil:
		return zi.write(zw)
	default:
		return fmt.Errorf("unexpected error occurred while writing zip item '%s'", zi.path)
	}
}

func (zi *zipItem) writeToTmp() error {
	rc, err := zi.open()
	if err != nil {
		return err
	}

	f, err := zi.tmpManager.NewFile()
	if err != nil {
		return err
	}

	if rc == nil {
		if err := xml.NewWriter(f).Write(zi.xo); err != nil {
			return err
		}
	} else {
		defer rc.Close()
		if err := xml.NewEditor(rc, f).Edit(zi.xo); err != nil {
			return err
		}
	}

	if err := f.Close(); err != nil {
		return err
	}

	zi.tmpManager.Set(zi, f.Name())
	return nil
}

func (zi *zipItem) copyTmp(zw *zip.Writer, tmpPath string) error {
	rc, err := os.Open(tmpPath)
	if err != nil {
		return err
	}

	defer rc.Close()

	w, err := zw.Create(zi.path)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, rc)
	return err
}

func (zi *zipItem) edit(zw *zip.Writer) error {
	rc, err := zi.zf.Open()
	if err != nil {
		return err
	}

	defer rc.Close()

	w, err := zw.Create(zi.path)
	if err != nil {
		return err
	}

	return xml.NewEditor(rc, w).Edit(zi.xo)
}

func (zi *zipItem) write(zw *zip.Writer) error {
	w, err := zw.Create(zi.path)
	if err != nil {
		return err
	}

	return xml.NewWriter(w).Write(zi.xo)
}

func (zi *zipItem) open() (io.ReadCloser, error) {
	if tmpPath := zi.tmpManager.Get(zi); tmpPath != "" {
		return os.Open(tmpPath)
	}

	if zi.zf != nil {
		return zi.zf.Open()
	}

	return nil, nil
}
