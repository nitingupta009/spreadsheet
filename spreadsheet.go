package spreadsheet

import (
	"archive/zip"
	"fmt"
	"io"
)

type Spreadsheet struct {
	path        string
	zr          *zip.ReadCloser
	partFiles   []*partFile
	partFileMap map[string]*partFile
	cTypes      *contentTypes
	rels        *relationships
	wb          *workbook
}

func New() (*Spreadsheet, error) {
	spr := &Spreadsheet{partFileMap: map[string]*partFile{}}
	if err := spr.newContentTypes(); err != nil {
		return nil, fmt.Errorf("unexpected error: %v", err)
	}

	if err := spr.newPkgRels(); err != nil {
		return nil, fmt.Errorf("unexpected error: %v", err)
	}

	if err := spr.newWorkbook(); err != nil {
		return nil, fmt.Errorf("unexpected error: %v", err)
	}

	return spr, nil
}

func Open(filePath string) (*Spreadsheet, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, err
	}

	spr := &Spreadsheet{path: filePath, zr: zr}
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

func (spr *Spreadsheet) addPartFile(filePath string, writable partFileWritable) error {
	if _, ok := spr.partFileMap[filePath]; ok {
		return fmt.Errorf("path '%s' already exists", filePath)
	}

	pf := &partFile{writable: writable, status: addedFile}
	spr.partFiles = append(spr.partFiles, pf)
	spr.partFileMap[filePath] = pf
	return nil
}

func (spr *Spreadsheet) getPartFile(filePath string) *partFile {
	return spr.partFileMap[filePath]
}

func (spr *Spreadsheet) WriteTo(w io.Writer) error {
	if len(spr.partFiles) == 0 {
		return fmt.Errorf("data not found")
	}

	zw := zip.NewWriter(w)
	for _, pf := range spr.partFiles {
		if err := pf.WriteTo(zw); err != nil {
			return err
		}
	}

	return zw.Close()
}

func (spr *Spreadsheet) Close() error {
	if spr.zr != nil {
		return spr.zr.Close()
	}

	return nil
}
