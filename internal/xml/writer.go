// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Writer struct {
	w        io.Writer
	buf      *bytes.Buffer
	nsGroups *NameSpaceGroups
}

const (
	ProcInst = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
)

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w, buf: &bytes.Buffer{}, nsGroups: NewNameSpaceGroups()}
}

func (xw *Writer) Write(elem types.Element) error {
	if xw.w == nil {
		return fmt.Errorf("malformed writer")
	}

	if _, err := fmt.Fprintln(xw.w, ProcInst); err != nil {
		return err
	}

	return xw.writeElem(elem)
}

func (xw *Writer) writeElem(elem types.Element) error {
	name := xml.Name{Space: elem.NameSpace(), Local: elem.Name()}
	attrs := elem.Attributes()
	if elem.HasCharData() && elem.CharData() != strings.TrimSpace(elem.CharData()) {
		attr := &xml.Attr{Name: xml.Name{Space: xmlDefaultNS, Local: xmlSpaceAttrName}, Value: xmlSpacePreserve}
		attrs = append(attrs, attr)
	}

	if HasNSAttr(attrs) {
		xw.nsGroups.Push(attrs)
		defer xw.nsGroups.Pop()
	}

	prefixedName, err := xw.nsGroups.EncodeName(name)
	if err != nil {
		return err
	}

	attrStr, err := xw.nsGroups.EncodeAttributes(attrs)
	if err != nil {
		return err
	}

	if err := xw.flush(); err != nil {
		return err
	}

	switch {
	case elem.HasCharData() && elem.HasChildren():
		return fmt.Errorf("found both chardata and child elements")

	case elem.HasCharData():
		_, err := fmt.Fprintf(xw.w, "<%s%s>%s</%s>", prefixedName, attrStr, elem.CharData(), prefixedName)
		return err

	case elem.HasChildren():
		if _, err := fmt.Fprintf(xw.buf, "<%s%s>", prefixedName, attrStr); err != nil {
			return err
		}

		for _, namedCh := range elem.ReadNamedChildren() {
			for childElem := range namedCh.Channel {
				if err := xw.writeElem(childElem); err != nil {
					return err
				}
			}
		}

		if xw.buf.Len() > 0 {
			xw.buf.Reset()
			_, err := fmt.Fprintf(xw.w, "<%s%s/>", prefixedName, attrStr)
			return err
		}

		_, err := fmt.Fprintf(xw.w, "</%s>", prefixedName)
		return err

	default:
		_, err := fmt.Fprintf(xw.w, "<%s%s/>", prefixedName, attrStr)
		return err
	}
}

func (xw *Writer) flush() error {
	if xw.buf.Len() <= 0 {
		return nil
	}

	if _, err := io.Copy(xw.w, xw.buf); err != nil {
		return err
	}

	xw.buf.Reset()
	return nil
}
