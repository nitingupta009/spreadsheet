package xml

import (
	"encoding/xml"
	"fmt"
	"io"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Reader struct {
	dec      *xml.Decoder
	charData string
}

func NewReader(r io.Reader) *Reader {
	return &Reader{dec: NewDecoder(r)}
}

func (xr *Reader) Read(elem types.Element) error {
	if xr.dec == nil {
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

func (xr *Reader) readElem(elem types.Element, startElem *xml.StartElement) error {
	elem.SetNameSpace(startElem.Name.Space)
	for _, attr := range startElem.Attr {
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

		if child := elem.NewChild(childElem.Name); child != nil {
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
			xr.charData = string(elem)
		}
	}
}
