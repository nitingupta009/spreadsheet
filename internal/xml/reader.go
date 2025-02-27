package xml

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Reader struct {
	dec      *xml.Decoder
	charData string
}

type RowReadResult struct {
	Row *types.Row
	Err error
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

func (xr *Reader) StreamRows() <-chan *RowReadResult {
	ch := make(chan *RowReadResult)
	go xr.streamRows(ch)
	return ch
}

func (xr *Reader) streamRows(ch chan<- *RowReadResult) {
	defer close(ch)

	if xr.dec == nil {
		ch <- &RowReadResult{Err: fmt.Errorf("malformed reader")}
		return
	}

	xr.readWorksheetElem(ch)
}

func (xr *Reader) readWorksheetElem(ch chan<- *RowReadResult) {
	for {
		startElem, err := xr.next()
		if err == io.EOF {
			return
		}

		if err != nil {
			ch <- &RowReadResult{Err: err}
			return
		}

		if startElem.Name.Local == types.WorksheetTagName {
			xr.readSheetDataElem(ch)
			return
		}

		if err := xr.dec.Skip(); err != nil {
			ch <- &RowReadResult{Err: err}
			return
		}
	}
}

func (xr *Reader) readSheetDataElem(ch chan<- *RowReadResult) {
	for {
		startElem, err := xr.next()
		if err == io.EOF {
			return
		}

		if err != nil {
			ch <- &RowReadResult{Err: err}
			return
		}

		if startElem.Name.Local == types.WorksheetSheetDataTagName {
			xr.readRowElems(ch)
			return
		}

		if err := xr.dec.Skip(); err != nil {
			ch <- &RowReadResult{Err: err}
			return
		}
	}
}

func (xr *Reader) readRowElems(ch chan<- *RowReadResult) {
	for {
		startElem, err := xr.next()
		if err == io.EOF {
			return
		}

		if err != nil {
			ch <- &RowReadResult{Err: err}
			return
		}

		if startElem.Name.Local == types.RowTagName {
			rowElem := &types.Row{}
			if err := xr.readElem(rowElem, startElem); err != nil {
				ch <- &RowReadResult{Err: err}
				return
			}

			ch <- &RowReadResult{Row: rowElem}
			continue
		}

		if err := xr.dec.Skip(); err != nil {
			ch <- &RowReadResult{Err: err}
			return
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
			xr.charData = strings.TrimSpace(string(elem))
		}
	}
}
