package spreadsheet

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

func TestWorkbookNew(t *testing.T) {
	wb := &workbook{xo: types.NewWorkbook("namespace/workbook", true)}
	buf := &bytes.Buffer{}
	if err := wb.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="namespace/workbook"></workbook>`

	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}
}

func TestWorkbookRead(t *testing.T) {
	str := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="namespace/workbook" xmlns:r="namespace/relationships"><sheets><sheet name="Test Sheet" sheetId="1" r:id="rId1"/><sheet name="Test Sheet 2" sheetId="2" state="hidden" r:id="rId2"/></sheets></workbook>`

	r := strings.NewReader(str)
	wb := &workbook{xo: &types.Workbook{}}
	if err := wb.decode(r); err != nil {
		t.Fatal(err)
	}

	buf := &bytes.Buffer{}
	if err := wb.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	if got := buf.String(); got != str {
		t.Errorf("expected: `%s`\ngot: `%s`", str, got)
	}
}
