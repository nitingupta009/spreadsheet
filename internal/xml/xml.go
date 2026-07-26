// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
	"golang.org/x/net/html/charset"
)

type NameSpaceGroups struct {
	groups []*NameSpaceGroup
}

type NameSpaceGroup struct {
	defaultNS   string
	nsPrefixMap map[string]string
}

const (
	xmlDefaultNS       = "http://www.w3.org/XML/1998/namespace"
	xmlDefaultNSPrefix = "xml"
	xmlSpaceAttrName   = "space"
	xmlSpacePreserve   = "preserve"
)

func NewDecoder(r io.Reader) *xml.Decoder {
	dec := xml.NewDecoder(r)
	dec.CharsetReader = charset.NewReaderLabel
	return dec
}

func NewNameSpaceGroups() *NameSpaceGroups {
	nsPrefixMap := map[string]string{
		xmlDefaultNS:        xmlDefaultNSPrefix,
		types.XMLNSAttrName: types.XMLNSAttrName,
	}

	nsGroup := &NameSpaceGroup{nsPrefixMap: nsPrefixMap}
	return &NameSpaceGroups{groups: []*NameSpaceGroup{nsGroup}}
}

func HasNSAttr(attrs []*xml.Attr) bool {
	for _, attr := range attrs {
		if (attr.Name.Space == "" && attr.Name.Local == types.XMLNSAttrName) || attr.Name.Space == types.XMLNSAttrName {
			return true
		}
	}

	return false
}

func (nsGroups *NameSpaceGroups) Push(attrs []*xml.Attr) {
	nsGroup := &NameSpaceGroup{nsPrefixMap: map[string]string{}}
	if idx := len(nsGroups.groups) - 1; idx >= 0 {
		prevGroup := nsGroups.groups[idx]
		nsGroup.defaultNS = prevGroup.defaultNS
		for k, v := range prevGroup.nsPrefixMap {
			nsGroup.nsPrefixMap[k] = v
		}
	}

	for _, attr := range attrs {
		if attr.Name.Space == "" && attr.Name.Local == types.XMLNSAttrName {
			nsGroup.defaultNS = attr.Value
		} else if attr.Name.Space == types.XMLNSAttrName {
			nsGroup.nsPrefixMap[attr.Value] = attr.Name.Local
		}
	}

	nsGroups.groups = append(nsGroups.groups, nsGroup)
}

func (nsGroups *NameSpaceGroups) Pop() {
	if length := len(nsGroups.groups); length > 1 {
		nsGroups.groups = nsGroups.groups[:length-1]
	}
}

func (nsGroups *NameSpaceGroups) EncodeAttributes(attrs []*xml.Attr) (string, error) {
	buf := &bytes.Buffer{}
	for _, attr := range attrs {
		prefixedName, err := nsGroups.EncodeName(attr.Name)
		if err != nil {
			return "", err
		}

		fmt.Fprintf(buf, ` %s="%s"`, prefixedName, attr.Value)
	}

	return buf.String(), nil
}

func (nsGroups *NameSpaceGroups) EncodeName(name xml.Name) (string, error) {
	if name.Space == "" {
		return name.Local, nil
	}

	if idx := len(nsGroups.groups) - 1; idx >= 0 {
		nsGroup := nsGroups.groups[idx]
		if name.Space == nsGroup.defaultNS {
			return name.Local, nil
		}

		if prefix, ok := nsGroup.nsPrefixMap[name.Space]; ok {
			return fmt.Sprintf("%s:%s", prefix, name.Local), nil
		}
	}

	return "", fmt.Errorf("undeclared namespace '%s'", name.Space)
}
