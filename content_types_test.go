package spreadsheet

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

func TestContentTypesNew(t *testing.T) {
	spr := &Spreadsheet{partFileMap: map[string]*partFile{}}
	if err := spr.newContentTypes(); err != nil {
		t.Fatal(err)
	}

	cTypes := spr.cTypes
	buf := &bytes.Buffer{}
	if err := cTypes.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/></Types>`
	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}

	if err := cTypes.addDefault(".rels", "relationships+xml"); err != nil {
		t.Error(err)
	}

	if err := cTypes.addOverride("xl/workbook.xml", "workbook+xml"); err != nil {
		t.Error(err)
	}

	buf.Reset()
	if err := cTypes.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/><Default Extension="rels" ContentType="relationships+xml"/><Override PartName="/xl/workbook.xml" ContentType="workbook+xml"/></Types>`
	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}
}

func TestContentTypesRead(t *testing.T) {
	str := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`
	r := strings.NewReader(str)

	cTypes := &contentTypes{xo: &types.ContentTypes{}}
	if err := cTypes.decode(r); err != nil {
		t.Fatal(err)
	}

	buf := &bytes.Buffer{}
	if err := cTypes.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	if got := buf.String(); got != str {
		t.Errorf("expected: `%s`\ngot: `%s`", str, got)
	}

	if err := cTypes.addDefault(".png", "image/png"); err != nil {
		t.Error(err)
	}

	if err := cTypes.addOverride("xl/worksheets/sheet2.xml", "worksheet+xml"); err != nil {
		t.Error(err)
	}

	buf.Reset()
	if err := cTypes.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Default Extension="png" ContentType="image/png"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/worksheets/sheet2.xml" ContentType="worksheet+xml"/></Types>`

	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}
}
