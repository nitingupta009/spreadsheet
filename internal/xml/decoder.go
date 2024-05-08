package xml

import (
	"encoding/xml"
	"io"

	"golang.org/x/net/html/charset"
)

type Decoder struct {
	dec        *xml.Decoder
	nextResult *decodeResult
}

type decodeResult struct {
	token xml.Token
	err   error
}

func NewDecoder(r io.Reader) *Decoder {
	dec := xml.NewDecoder(r)
	dec.CharsetReader = charset.NewReaderLabel
	token, err := dec.Token()
	return &Decoder{dec: dec, nextResult: &decodeResult{token, err}}
}

func (xd *Decoder) Next() (xml.Token, error) {
	currResult := xd.nextResult
	token, err := xd.dec.Token()
	nextResult := &decodeResult{token, err}
	xd.nextResult = nextResult
	return currResult.token, currResult.err
}

func (xd *Decoder) IsNextEndElement() bool {
	if xd.nextResult == nil || xd.nextResult.token == nil {
		return false
	}

	if _, ok := xd.nextResult.token.(xml.EndElement); ok {
		return true
	}

	return false
}
