package spreadsheet

import (
	"strings"
	"testing"
)

func TestContentTypesDecode(t *testing.T) {
	r := strings.NewReader(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`)

	types := &contentTypes{}
	if err := types.decode(r); err != nil {
		t.Fatal(err)
	}

	if l := len(types.Defaults); l != 2 {
		t.Fatalf("len(types.Defaults) = %d, expected: 2", l)
	}

	if ext := types.Defaults[0].Extension; ext != "rels" {
		t.Errorf("types.Defaults[0].Extension = %s, expected: rels", ext)
	}

	if cType := types.Defaults[0].ContentType; cType != "application/vnd.openxmlformats-package.relationships+xml" {
		t.Errorf("types.Defaults[0].ContentType = %s, expected: application/vnd.openxmlformats-package.relationships+xml", cType)
	}

	if ext := types.Defaults[1].Extension; ext != "xml" {
		t.Errorf("types.Defaults[1].Extension = %s, expected: xml", ext)
	}

	if cType := types.Defaults[1].ContentType; cType != "application/xml" {
		t.Errorf("types.Defaults[1].ContentType = %s, expected: application/xml", cType)
	}

	if l := len(types.Overrides); l != 2 {
		t.Fatalf("len(types.Overrides) = %d, expected: 2", l)
	}

	if partName := types.Overrides[0].PartName; partName != "/xl/workbook.xml" {
		t.Errorf("types.Overrides[0].PartName = %s, expected: /xl/workbook.xml", partName)
	}

	if cType := types.Overrides[0].ContentType; cType != "application/vnd.openxmlformats-officedocument.spreadsheetml.main+xml" {
		t.Errorf("types.Overrides[0].ContentType = %s, expected: application/vnd.openxmlformats-officedocument.spreadsheetml.main+xml", cType)
	}

	if partName := types.Overrides[1].PartName; partName != "/xl/worksheets/sheet1.xml" {
		t.Errorf("types.Overrides[1].Extension = %s, expected: /xl/worksheets/sheet1.xml", partName)
	}

	if cType := types.Overrides[1].ContentType; cType != "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml" {
		t.Errorf("types.Overrides[1].ContentType = %s, expected: application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml", cType)
	}
}
