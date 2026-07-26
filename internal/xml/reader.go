// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package xml

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Reader struct {
	dec            *xml.Decoder
	charData       string
	preserveSpaces []bool
}

func NewReader(r io.Reader) *Reader {
	return &Reader{dec: NewDecoder(r)}
}

func (xr *Reader) Read(elem types.Element) error {
	if xr == nil || xr.dec == nil {
		return fmt.Errorf("malformed reader")
	}

	for {
		startElem, err := xr.next()
		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		if startElem.Name.Local == elem.Name() {
			return xr.readElem(elem, startElem)
		}

		if err := xr.dec.Skip(); err != nil {
			return err
		}
	}
}

func (xr *Reader) ReadAsync(elem types.Element, names []string) error {
	if xr == nil || xr.dec == nil {
		return fmt.Errorf("malformed reader")
	}

	if len(names) < 1 {
		return nil
	}

	for {
		startElem, err := xr.next()
		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		if startElem.Name.Local == elem.Name() {
			return xr.readAsync(elem, startElem, names)
		}

		if err := xr.dec.Skip(); err != nil {
			return err
		}
	}
}

func (xr *Reader) readAsync(elem types.Element, startElem *xml.StartElement, names []string) error {
	for _, attr := range startElem.Attr {
		if attr.Name.Space == xmlDefaultNS && attr.Name.Local == xmlSpaceAttrName {
			if value := attr.Value == xmlSpacePreserve; value != xr.preserveSpace() {
				xr.pushPreserveSpaces(value)
				defer xr.popPreserveSpaces()
			}
		}
	}

	for {
		childElem, err := xr.next()
		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		if childElem.Name.Local == names[0] {
			if len(names) > 1 {
				child := elem.Child(names[0])
				if child == nil {
					return nil
				}

				return xr.readAsync(child, childElem, names[1:])
			}

			child, sendFunc := elem.NewAsyncChild(names[0])
			if child == nil || sendFunc == nil {
				return nil
			}

			if err := xr.readElem(child, childElem); err != nil {
				return err
			}

			sendFunc()
			continue
		}

		if err := xr.dec.Skip(); err != nil {
			return err
		}
	}
}

func (xr *Reader) readElem(elem types.Element, startElem *xml.StartElement) error {
	elem.SetNameSpace(startElem.Name.Space, false)
	for _, attr := range startElem.Attr {
		if attr.Name.Space == xmlDefaultNS && attr.Name.Local == xmlSpaceAttrName {
			if value := attr.Value == xmlSpacePreserve; value != xr.preserveSpace() {
				xr.pushPreserveSpaces(value)
				defer xr.popPreserveSpaces()
			}

			continue
		}

		elem.SetAttribute(attr.Name, attr.Value)
	}

	for {
		childElem, err := xr.next()
		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		if child := elem.NewChild(childElem.Name.Local); child != nil {
			if err := xr.readElem(child, childElem); err != nil {
				return err
			}

			continue
		}

		if err := xr.dec.Skip(); err != nil {
			return err
		}
	}

	if elem.HasCharData() {
		elem.SetCharData(xr.charData)
	}

	return nil
}

func (xr *Reader) next() (*xml.StartElement, error) {
	for {
		token, err := xr.dec.Token()
		if err != nil {
			return nil, err
		}

		switch elem := token.(type) {
		case xml.StartElement:
			xr.charData = ""
			return &elem, nil
		case xml.EndElement:
			return nil, io.EOF
		case xml.CharData:
			if xr.preserveSpace() {
				xr.charData = string(elem)
			} else {
				xr.charData = strings.TrimSpace(string(elem))
			}
		}
	}
}

func (xr *Reader) preserveSpace() bool {
	if length := len(xr.preserveSpaces); length > 0 {
		return xr.preserveSpaces[length-1]
	}

	return false
}

func (xr *Reader) pushPreserveSpaces(value bool) {
	xr.preserveSpaces = append(xr.preserveSpaces, value)
}

func (xr *Reader) popPreserveSpaces() {
	if length := len(xr.preserveSpaces); length > 0 {
		xr.preserveSpaces = xr.preserveSpaces[:length-1]
	}
}
