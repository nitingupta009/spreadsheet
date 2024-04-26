package xml

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Writer struct {
	w        io.Writer
	nsGroups []*nameSpaceGroup
}

type nameSpaceGroup struct {
	defaultNS   string
	nsPrefixMap map[string]string
}

const (
	ProcInst = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
)

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

func (xw *Writer) WriteProcInst() error {
	_, err := io.WriteString(xw.w, fmt.Sprintf("%s\n", ProcInst))
	return err
}

func (xw *Writer) WriteElem(elem types.Element) error {
	attrs := elem.Attributes()
	if xw.hasNSAttr(attrs) {
		xw.pushNSGroup(attrs)
		defer xw.popNSGroup()
	}

	prefixedName, err := xw.encodeName(elem.Name())
	if err != nil {
		return err
	}

	attrStr, err := xw.encodeAttributes(attrs)
	if err != nil {
		return err
	}

	switch {
	case elem.HasChardata() && elem.HasChildren():
		return fmt.Errorf("found both chardata and child elements")

	case elem.HasChardata():
		str := fmt.Sprintf("<%s%s>%s</%s>", prefixedName, attrStr, elem.Chardata(), prefixedName)
		if _, err := io.WriteString(xw.w, str); err != nil {
			return err
		}

	case elem.HasChildren():
		str := fmt.Sprintf("<%s%s>", prefixedName, attrStr)
		if _, err := io.WriteString(xw.w, str); err != nil {
			return err
		}

		if ch := elem.StreamChildren(); ch != nil {
			for childElem := range ch {
				if err := xw.WriteElem(childElem); err != nil {
					return err
				}
			}
		}

		if _, err := io.WriteString(xw.w, fmt.Sprintf("</%s>", prefixedName)); err != nil {
			return err
		}

	default:
		str := fmt.Sprintf("<%s%s/>", prefixedName, attrStr)
		if _, err := io.WriteString(xw.w, str); err != nil {
			return err
		}
	}

	return nil
}

func (xw *Writer) encodeAttributes(attrs []*xml.Attr) (string, error) {
	var builder strings.Builder
	for _, attr := range attrs {
		prefixedName, err := xw.encodeName(attr.Name)
		if err != nil {
			return "", err
		}

		builder.WriteString(fmt.Sprintf(` %s="%s"`, prefixedName, attr.Value))
	}

	return builder.String(), nil
}

func (xw *Writer) encodeName(name xml.Name) (string, error) {
	if name.Space == "" {
		return name.Local, nil
	}

	if name.Space == types.XMLNSAttrName {
		return fmt.Sprintf("%s:%s", name.Space, name.Local), nil
	}

	if idx := len(xw.nsGroups) - 1; idx >= 0 {
		nsGroup := xw.nsGroups[idx]
		if name.Space == nsGroup.defaultNS {
			return name.Local, nil
		}

		if prefix, ok := nsGroup.nsPrefixMap[name.Space]; ok {
			return fmt.Sprintf("%s:%s", prefix, name.Local), nil
		}
	}

	return "", fmt.Errorf("undeclared namespace '%s'", name.Space)
}

func (xw *Writer) hasNSAttr(attrs []*xml.Attr) bool {
	for _, attr := range attrs {
		if (attr.Name.Space == "" && attr.Name.Local == types.XMLNSAttrName) || attr.Name.Space == types.XMLNSAttrName {
			return true
		}
	}

	return false
}

func (xw *Writer) pushNSGroup(attrs []*xml.Attr) {
	nsGroup := &nameSpaceGroup{nsPrefixMap: map[string]string{}}
	if idx := len(xw.nsGroups) - 1; idx >= 0 {
		nsGroup.defaultNS = xw.nsGroups[idx].defaultNS
		for k, v := range xw.nsGroups[idx].nsPrefixMap {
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

	xw.nsGroups = append(xw.nsGroups, nsGroup)
}

func (xw *Writer) popNSGroup() {
	xw.nsGroups = xw.nsGroups[:len(xw.nsGroups)-1]
}
