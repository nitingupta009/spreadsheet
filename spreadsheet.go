package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"

	"github.com/nitingupta009/spreadsheet/internal/tmpfile"
	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Spreadsheet struct {
	path        string
	zr          *zip.ReadCloser
	partFiles   []*partFile
	partFileMap map[string]*partFile
	cTypes      *contentTypes
	rels        *relationships
	wb          *Workbook
	tmpManager  *tmpfile.Manager
}

const tmpDirName = "spreadsheet"

func New() *Spreadsheet {
	spr := &Spreadsheet{partFileMap: map[string]*partFile{}, tmpManager: tmpfile.NewManager(tmpDirName)}
	spr.newContentTypes()
	spr.newPkgRels()
	spr.newWorkbook()
	return spr
}

func Open(filePath string) (*Spreadsheet, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, err
	}

	spr := &Spreadsheet{path: filePath, zr: zr, tmpManager: tmpfile.NewManager(tmpDirName)}
	spr.partFiles = make([]*partFile, len(zr.File))
	spr.partFileMap = make(map[string]*partFile, len(zr.File))
	for i, zf := range zr.File {
		pf := &partFile{zf: zf}
		spr.partFiles[i] = pf
		spr.partFileMap[zf.Name] = pf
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

func (spr *Spreadsheet) Workbook() *Workbook {
	if spr == nil {
		return nil
	}

	return spr.wb
}

func (spr *Spreadsheet) WriteTo(w io.Writer) error {
	if spr == nil || spr.wb == nil {
		return fmt.Errorf("malformed spreadsheet")
	}

	if len(spr.wb.wsMap) == 0 {
		spr.wb.newWorksheet("Sheet1")
	}

	zw := zip.NewWriter(w)
	for _, pf := range spr.partFiles {
		if err := pf.writeTo(zw); err != nil {
			return err
		}
	}

	return zw.Close()
}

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

func (spr *Spreadsheet) addPartFile(filePath string, xo types.Element) *partFile {
	pf := &partFile{xo: xo, status: addedFile, path: filePath}
	spr.partFiles = append(spr.partFiles, pf)
	spr.partFileMap[filePath] = pf
	return pf
}

func (spr *Spreadsheet) getPartFile(filePath string) *partFile {
	return spr.partFileMap[filePath]
}
