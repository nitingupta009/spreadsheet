package spreadsheet

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

func TestRelationshipsNew(t *testing.T) {
	rels := &relationships{xo: types.NewRelationships("relationships", true)}
	buf := &bytes.Buffer{}
	if err := rels.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="relationships"></Relationships>`

	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}

	id, err := rels.add("worksheets", "http://xl/worksheets/sheet1.xml", true)
	if err != nil {
		t.Fatal(err)
	}

	if id != "rId1" {
		t.Errorf("expected: rId1\ngot: %s", id)
	}

	buf.Reset()
	if err := rels.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="relationships"><Relationship Id="rId1" Type="worksheets" Target="http://xl/worksheets/sheet1.xml" TargetMode="External"/></Relationships>`

	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}
}

func TestRelationshipsRead(t *testing.T) {
	str := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="http://docProps/app.xml" TargetMode="External"/></Relationships>`
	r := strings.NewReader(str)

	rels := &relationships{xo: &types.Relationships{}}
	if err := rels.decode(r); err != nil {
		t.Fatal(err)
	}

	if rels.maxId != 2 {
		t.Errorf("expected: 2\ngot: %d", rels.maxId)
	}

	buf := &bytes.Buffer{}
	if err := rels.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	if got := buf.String(); got != str {
		t.Errorf("expected: `%s`\ngot: `%s`", str, got)
	}

	id, err := rels.add("core-properties", "docProps/core.xml", false)
	if err != nil {
		t.Error(err)
	}

	if id != "rId3" {
		t.Errorf("expected: rId3\ngot: %s", id)
	}

	buf.Reset()
	if err := rels.writeTo(buf); err != nil {
		t.Fatal(err)
	}

	expected := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="http://docProps/app.xml" TargetMode="External"/><Relationship Id="rId3" Type="core-properties" Target="docProps/core.xml"/></Relationships>`

	if got := buf.String(); got != expected {
		t.Errorf("expected: `%s`\ngot: `%s`", expected, got)
	}
}
