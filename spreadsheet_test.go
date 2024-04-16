package spreadsheet

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestSpreadsheetNew(t *testing.T) {
	spr, err := New()
	if err != nil {
		t.Fatal(spr, err)
	}

	buf := &bytes.Buffer{}
	if err := spr.WriteTo(buf); err != nil {
		t.Fatal(err)
	}

	r := bytes.NewReader(buf.Bytes())
	zr, err := zip.NewReader(r, int64(r.Len()))
	if err != nil {
		t.Fatal(zr, err)
	}

	if len(zr.File) != 4 {
		t.Fatalf("expected: 4\ngot: %d", len(zr.File))
	}
}
