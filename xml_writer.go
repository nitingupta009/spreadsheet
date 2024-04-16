package spreadsheet

import (
	"fmt"
	"io"
	"strings"
)

type xmlWriter struct {
	w        io.Writer
	nsGroups []*xmlNameSpaceGroup
}

type xmlNameSpaceGroup struct {
	defaultNS   string
	nsPrefixMap map[string]string
}

func newXMLWriter(w io.Writer) *xmlWriter {
	return &xmlWriter{w: w}
}

func (xw *xmlWriter) WriteProcInst() error {
	_, err := io.WriteString(xw.w, fmt.Sprintf("%s\n", xmlProcInst))
	return err
}

func (xw *xmlWriter) WriteElem(elem xmlElement) error {
	attrs := elem.Attributes()
	if xw.hasNSAttr(attrs) {
		xw.pushNSGroup(attrs)
		defer xw.popNSGroup()
	}

	prefixedName, err := xw.encodeName(elem.NameSpace(), elem.Name())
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

func (xw *xmlWriter) encodeAttributes(attrs []*xmlAttribute) (string, error) {
	var builder strings.Builder
	for _, attr := range attrs {
		prefixedName, err := xw.encodeName(attr.NameSpace(), attr.Name())
		if err != nil {
			return "", err
		}

		builder.WriteString(fmt.Sprintf(` %s="%s"`, prefixedName, attr.Value()))
	}

	return builder.String(), nil
}

func (xw *xmlWriter) encodeName(nameSpace, name string) (string, error) {
	if nameSpace == "" {
		return name, nil
	}

	if idx := len(xw.nsGroups) - 1; idx >= 0 {
		nsGroup := xw.nsGroups[idx]
		if nameSpace == nsGroup.defaultNS {
			return name, nil
		}

		if prefix, ok := nsGroup.nsPrefixMap[nameSpace]; ok {
			return fmt.Sprintf("%s:%s", prefix, name), nil
		}
	}

	return "", fmt.Errorf("undeclared namespace '%s'", nameSpace)
}

func (xw *xmlWriter) hasNSAttr(attrs []*xmlAttribute) bool {
	for _, attr := range attrs {
		if (attr.NameSpace() == "" && attr.Name() == xmlnsAttrName) || attr.NameSpace() == xmlnsAttrName {
			return true
		}
	}

	return false
}

func (xw *xmlWriter) pushNSGroup(attrs []*xmlAttribute) {
	nsGroup := &xmlNameSpaceGroup{nsPrefixMap: map[string]string{}}
	if idx := len(xw.nsGroups) - 1; idx >= 0 {
		nsGroup.defaultNS = xw.nsGroups[idx].defaultNS
		for k, v := range xw.nsGroups[idx].nsPrefixMap {
			nsGroup.nsPrefixMap[k] = v
		}
	}

	for _, attr := range attrs {
		if attr.NameSpace() == "" && attr.Name() == xmlnsAttrName {
			nsGroup.defaultNS = attr.Value()
		} else if attr.NameSpace() == xmlnsAttrName {
			nsGroup.nsPrefixMap[attr.Value()] = attr.Name()
		}
	}

	xw.nsGroups = append(xw.nsGroups, nsGroup)
}

func (xw *xmlWriter) popNSGroup() {
	xw.nsGroups = xw.nsGroups[:len(xw.nsGroups)-1]
}
