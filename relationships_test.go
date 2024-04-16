package spreadsheet

import (
	"strings"
	"testing"
)

func TestRelationshipsDecode(t *testing.T) {
	r := strings.NewReader(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
  <Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="http://docProps/app.xml" TargetMode="External"/></Relationships>`)

	rels := &relationships{}
	if err := rels.decode(r); err != nil {
		t.Fatal(err)
	}

	if l := len(rels.Relationships); l != 2 {
		t.Fatalf("len(rels.Relationships) = %d, expected: 3", l)
	}

	if id := rels.Relationships[0].Id; id != "rId1" {
		t.Errorf("rels.Relationships[0].Id = %s, expected: rId1", id)
	}

	if rType := rels.Relationships[0].Type; rType != "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" {
		t.Errorf("rels.Relationships[0].Type = %s, expected: http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument", rType)
	}

	if target := rels.Relationships[0].Target; target != "xl/workbook.xml" {
		t.Errorf("rels.Relationships[0].Target = %s, expected: xl/workbook.xml", target)
	}

	if id := rels.Relationships[1].Id; id != "rId2" {
		t.Errorf("rels.Relationships[1].Id = %s, expected: rId2", id)
	}

	if rType := rels.Relationships[1].Type; rType != "http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" {
		t.Errorf("rels.Relationships[1].Type = %s, expected: http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties", rType)
	}

	if target := rels.Relationships[1].Target; target != "http://docProps/app.xml" {
		t.Errorf("rels.Relationships[1].Target = %s, expected: http://docProps/app.xml", target)
	}
}
