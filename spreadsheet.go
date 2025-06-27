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

func New() *Spreadsheet {
	spr := &Spreadsheet{zipItemMap: map[string]*zipItem{}, tmpManager: tmpfile.NewManager()}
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

func (spr *Spreadsheet) Workbook() *Workbook {
	if spr == nil {
		return nil
	}

	return spr.wb
}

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

func (spr *Spreadsheet) SavePath() string {
	if spr == nil {
		return ""
	}

	return spr.path
}

func (spr *Spreadsheet) SetSavePath(savePath string) {
	if spr == nil {
		return
	}

	spr.path = savePath
}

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
