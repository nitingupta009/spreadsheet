// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

// Package spreadsheet provides functions to read, create and edit spreadsheets
// including excel files.
package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

// Spreadsheet represents an opened spreadsheet file. It provides methods to
// manage the workbook and core properties of the spreadsheet.
type Spreadsheet struct {
	path       string
	zr         *zip.ReadCloser
	zipItems   []*zipItem
	zipItemMap map[string]*zipItem
	cTypes     *contentTypes
	rels       *relationships
	wb         *Workbook
	cp         *CoreProperties
	tmpManager *tmpfile.Manager
}

// New opens a new spreadsheet file and returns it. The file should be closed
// after use to clean up any temporary data generated to manage modifications.
//
// The file can be saved to disk and closed by calling the SaveAndClose method.
// The path to which the file is saved must be set by calling SetSavePath method
// before SaveAndClose is called.
//
// The file can be closed without saving to disk by calling Close method.
func New() *Spreadsheet {
	spr := &Spreadsheet{zipItemMap: map[string]*zipItem{}, tmpManager: tmpfile.NewManager()}
	spr.newContentTypes()
	spr.newPkgRels()
	spr.newWorkbook()
	return spr
}

// Open opens an existing spreadsheet at the given path and returns it. The file
// should be closed after use to clean up any temporary data generated to manage
// modifications.
//
// The file can be saved to disk and closed by calling SaveAndClose method. By
// default, the file is saved its current path but the path can be changed by
// calling SetSavePath method before SaveAndClose is called.
//
// The file can be closed without saving to disk by Close method.
func Open(filePath string) (*Spreadsheet, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, err
	}

	spr := &Spreadsheet{path: filePath, zr: zr, tmpManager: tmpfile.NewManager()}
	spr.zipItems = make([]*zipItem, len(zr.File))
	spr.zipItemMap = make(map[string]*zipItem, len(zr.File))
	for i, zf := range zr.File {
		zi := &zipItem{zf: zf, tmpManager: spr.tmpManager}
		spr.zipItems[i] = zi
		spr.zipItemMap[zf.Name] = zi
	}

	if err := spr.readContentTypes(); err != nil {
		return nil, err
	}

	if err := spr.readPkgRels(); err != nil {
		return nil, err
	}

	if err := spr.readWorkbook(); err != nil {
		return nil, err
	}

	return spr, nil
}

// Workbook returns the workbook of the spreadsheet.
func (spr *Spreadsheet) Workbook() *Workbook {
	if spr == nil {
		return nil
	}

	return spr.wb
}

// CoreProperties returns the core properties of the spreadsheet.
func (spr *Spreadsheet) CoreProperties() *CoreProperties {
	if spr == nil || spr.wb == nil {
		return nil
	}

	if spr.cp != nil {
		return spr.cp
	}

	if err := spr.readCoreProperties(); err != nil {
		spr.newCoreProperties()
	}

	return spr.cp
}

// SavePath returns the path of the spreadsheet file where it is expected to be
// saved by the SaveAndClose method.
func (spr *Spreadsheet) SavePath() string {
	if spr == nil {
		return ""
	}

	return spr.path
}

// SetSavePath sets or modifies the path to which a spreadsheet file is saved by
// SaveAndClose method.
func (spr *Spreadsheet) SetSavePath(savePath string) {
	if spr == nil {
		return
	}

	spr.path = savePath
}

// SaveAndClose saves the spreadsheet file to disk and closes it. It also
// cleans up any temporary data generated to manage modifications.
func (spr *Spreadsheet) SaveAndClose() error {
	if spr == nil || spr.wb == nil {
		return nil
	}

	if spr.path == "" {
		return fmt.Errorf("save path not set")
	}

	tmpF, err := os.CreateTemp(filepath.Dir(spr.path), ".*")
	if err != nil {
		return err
	}

	defer os.Remove(tmpF.Name())

	if err := spr.WriteTo(tmpF); err != nil {
		return err
	}

	if err := tmpF.Close(); err != nil {
		return err
	}

	if err := spr.Close(); err != nil {
		return err
	}

	sprF, err := os.Create(spr.path)
	if err != nil {
		return err
	}

	tmpF, err = os.Open(tmpF.Name())
	if err != nil {
		return err
	}

	defer tmpF.Close()

	if _, err := io.Copy(sprF, tmpF); err != nil {
		return err
	}

	return sprF.Close()
}

// WriteTo provides a way to write spreadsheet file to a given writer without
// closing the spreadsheet file.
func (spr *Spreadsheet) WriteTo(w io.Writer) error {
	if spr == nil || spr.wb == nil {
		return fmt.Errorf("malformed spreadsheet")
	}

	if err := spr.wb.rebuildSharedParts(); err != nil {
		return err
	}

	if len(spr.wb.wsSlice) == 0 {
		spr.wb.newWorksheet("Sheet1")
	}

	if spr.cp == nil {
		spr.CoreProperties()
	}

	zw := zip.NewWriter(w)
	for _, zi := range spr.zipItems {
		if err := zi.writeTo(zw); err != nil {
			return err
		}
	}

	return zw.Close()
}

// Close closes the spreadsheet file and cleans up any temporary data generated
// to manage modifications. Any unsaved modifications are permanently lost.
func (spr *Spreadsheet) Close() error {
	if spr == nil {
		return nil
	}

	spr.tmpManager.CleanAll()
	if spr.zr != nil {
		return spr.zr.Close()
	}

	return nil
}

func (spr *Spreadsheet) addZipItem(filePath string, xo types.Element) *zipItem {
	zi := &zipItem{xo: xo, path: filePath, tmpManager: spr.tmpManager}
	spr.zipItems = append(spr.zipItems, zi)
	spr.zipItemMap[filePath] = zi
	return zi
}

func (spr *Spreadsheet) getZipItem(filePath string) *zipItem {
	return spr.zipItemMap[filePath]
}

func (spr *Spreadsheet) deleteZipItem(zi *zipItem) {
	if _, ok := spr.zipItemMap[zi.path]; !ok {
		return
	}

	delete(spr.zipItemMap, zi.path)
	for i := 0; i < len(spr.zipItems); i++ {
		if spr.zipItems[i] == zi {
			spr.zipItems = append(spr.zipItems[:i], spr.zipItems[i+1:]...)
			return
		}
	}
}
