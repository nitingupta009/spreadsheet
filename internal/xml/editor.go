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

type Editor struct {
	dec        *xml.Decoder
	nextResult *decodeResult
	buf        *bytes.Buffer
	w          io.Writer
	nsGroups   *NameSpaceGroups
}

type decodeResult struct {
	token xml.Token
	err   error
}

func NewEditor(r io.Reader, w io.Writer) *Editor {
	xe := &Editor{
		dec:        NewDecoder(r),
		nextResult: &decodeResult{},
		buf:        &bytes.Buffer{},
		w:          w,
		nsGroups:   NewNameSpaceGroups(),
	}

	xe.updateNextResult()
	return xe
}

func (xe *Editor) Edit(elem types.Element) error {
	if xe.dec == nil {
		return fmt.Errorf("malformed editor")
	}

	ch := make(chan types.Element)
	namedChannels := []*types.NamedChannel{&types.NamedChannel{Name: elem.Name(), Channel: ch}}
	go func() {
		ch <- elem
		close(ch)
	}()

	return xe.edit(namedChannels)
}

func (xe *Editor) edit(namedChannels []*types.NamedChannel) error {
	nameIndexMap := make(map[string]int, len(namedChannels))
	for i, namedCh := range namedChannels {
		nameIndexMap[namedCh.Name] = i
	}

	prevIndex := -1
	for {
		startElem, err := xe.next()
		if err == io.EOF {
			for _, namedCh := range namedChannels {
				for elem := range namedCh.Channel {
					if err := xe.addElem(elem); err != nil {
						return err
					}
				}
			}

			return nil
		}

		if err != nil {
			return err
		}

		if prevIndex >= 0 && startElem.Name.Local != namedChannels[prevIndex].Name {
			for elem := range namedChannels[prevIndex].Channel {
				if err := xe.addElem(elem); err != nil {
					return err
				}
			}
		}

		index, ok := nameIndexMap[startElem.Name.Local]
		if !ok {
			if err := xe.keepElem(startElem); err != nil {
				return err
			}

			continue
		}

		ch := namedChannels[index].Channel
		if elem, ok := <-ch; ok {
			if err := xe.editElem(elem); err != nil {
				return err
			}

			prevIndex = index
			continue
		}

		if err := xe.skip(); err != nil {
			return err
		}
	}
}

func (xe *Editor) editElem(elem types.Element) error {
	name := xml.Name{Space: elem.NameSpace(), Local: elem.Name()}
	attrs := elem.Attributes()
	if elem.HasCharData() && elem.CharData() != strings.TrimSpace(elem.CharData()) {
		attr := &xml.Attr{Name: xml.Name{Space: xmlDefaultNS, Local: xmlSpaceAttrName}, Value: xmlSpacePreserve}
		attrs = append(attrs, attr)
	}

	if HasNSAttr(attrs) {
		xe.nsGroups.Push(attrs)
		defer xe.nsGroups.Pop()
	}

	prefixedName, err := xe.nsGroups.EncodeName(name)
	if err != nil {
		return err
	}

	attrStr, err := xe.nsGroups.EncodeAttributes(attrs)
	if err != nil {
		return err
	}

	if err := xe.flush(); err != nil {
		return err
	}

	switch {
	case elem.HasCharData() && elem.HasChildren():
		return fmt.Errorf("found both chardata and child elements")

	case elem.HasCharData():
		startElem, err := xe.next()
		if err == nil {
			return fmt.Errorf("unexpected start tag '%s'", startElem.Name.Local)
		}

		if err == io.EOF {
			xe.discard()
			_, err := fmt.Fprintf(xe.w, "<%s%s>%s</%s>", prefixedName, attrStr, elem.CharData(), prefixedName)
			return err
		}

		return err

	case elem.HasChildren():
		if _, err := fmt.Fprintf(xe.buf, "<%s%s>", prefixedName, attrStr); err != nil {
			return err
		}

		if err := xe.edit(elem.ReadNamedChildren()); err != nil {
			return err
		}

		if xe.buf.Len() > 0 {
			xe.discard()
			_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
			return err
		}

		_, err := fmt.Fprintf(xe.w, "</%s>", prefixedName)
		return err

	case xe.isNextEndElement():
		startElem, err := xe.next()
		if err == nil {
			return fmt.Errorf("unexpected start tag '%s'", startElem.Name.Local)
		}

		if err == io.EOF {
			_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
			return err
		}

		return err

	default:
		startElem, err := xe.next()
		if err == nil {
			return fmt.Errorf("unexpected start tag '%s'", startElem.Name.Local)
		}

		if err == io.EOF {
			if _, err := fmt.Fprintf(xe.w, "<%s%s>", prefixedName, attrStr); err != nil {
				return err
			}

			if err := xe.flush(); err != nil {
				return err
			}

			_, err := fmt.Fprintf(xe.w, "</%s>", prefixedName)
			return err
		}

		return err
	}
}

func (xe *Editor) addElem(elem types.Element) error {
	name := xml.Name{Space: elem.NameSpace(), Local: elem.Name()}
	attrs := elem.Attributes()
	if elem.HasCharData() && elem.CharData() != strings.TrimSpace(elem.CharData()) {
		attr := &xml.Attr{Name: xml.Name{Space: xmlDefaultNS, Local: xmlSpaceAttrName}, Value: xmlSpacePreserve}
		attrs = append(attrs, attr)
	}

	if HasNSAttr(attrs) {
		xe.nsGroups.Push(attrs)
		defer xe.nsGroups.Pop()
	}

	prefixedName, err := xe.nsGroups.EncodeName(name)
	if err != nil {
		return err
	}

	attrStr, err := xe.nsGroups.EncodeAttributes(attrs)
	if err != nil {
		return err
	}

	if err := xe.flush(); err != nil {
		return err
	}

	switch {
	case elem.HasCharData() && elem.HasChildren():
		return fmt.Errorf("found both chardata and child elements")

	case elem.HasCharData():
		_, err := fmt.Fprintf(xe.w, "<%s%s>%s</%s>", prefixedName, attrStr, elem.CharData(), prefixedName)
		return err

	case elem.HasChildren():
		if _, err := fmt.Fprintf(xe.buf, "<%s%s>", prefixedName, attrStr); err != nil {
			return err
		}

		for _, namedCh := range elem.ReadNamedChildren() {
			for child := range namedCh.Channel {
				if err := xe.addElem(child); err != nil {
					return err
				}
			}
		}

		if xe.buf.Len() > 0 {
			xe.discard()
			_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
			return err
		}

		_, err := fmt.Fprintf(xe.w, "</%s>", prefixedName)
		return err

	default:
		_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
		return err
	}
}

func (xe *Editor) keepElem(elem *xml.StartElement) error {
	elemAttr := elem.Attr
	attrs := make([]*xml.Attr, len(elemAttr))
	for i, attr := range elemAttr {
		attrCopy := attr
		attrs[i] = &attrCopy
	}

	if HasNSAttr(attrs) {
		xe.nsGroups.Push(attrs)
		defer xe.nsGroups.Pop()
	}

	prefixedName, err := xe.nsGroups.EncodeName(elem.Name)
	if err != nil {
		return err
	}

	attrStr, err := xe.nsGroups.EncodeAttributes(attrs)
	if err != nil {
		return err
	}

	if err := xe.flush(); err != nil {
		return err
	}

	if xe.isNextEndElement() {
		startElem, err := xe.next()
		if err == nil {
			return fmt.Errorf("unexpected start tag '%s'", startElem.Name.Local)
		}

		if err == io.EOF {
			_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
			return err
		}

		return err
	}

	if _, err := fmt.Fprintf(xe.buf, "<%s%s>", prefixedName, attrStr); err != nil {
		return err
	}

	for {
		childElem, err := xe.next()
		if err == io.EOF {
			break
		}

		if err := xe.keepElem(childElem); err != nil {
			return err
		}
	}

	if xe.buf.Len() > 0 {
		xe.discard()
		_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
		return err
	}

	_, err = fmt.Fprintf(xe.w, "</%s>", prefixedName)
	return err
}

func (xe *Editor) next() (*xml.StartElement, error) {
	for {
		token, err := xe.nextResult.token, xe.nextResult.err
		xe.updateNextResult()
		if err != nil {
			return nil, err
		}

		switch decoded := token.(type) {
		case xml.StartElement:
			return &decoded, nil
		case xml.EndElement:
			return nil, io.EOF
		case xml.CharData:
			if _, err := xe.buf.Write(decoded); err != nil {
				return nil, err
			}
		case xml.Comment:
			if _, err := fmt.Fprintf(xe.buf, "<!--%s-->", decoded); err != nil {
				return nil, err
			}
		case xml.ProcInst:
			if _, err := fmt.Fprintf(xe.buf, "<?%s %s?>", decoded.Target, decoded.Inst); err != nil {
				return nil, err
			}
		case xml.Directive:
			if _, err := fmt.Fprintf(xe.buf, "<!%s>", decoded); err != nil {
				return nil, err
			}
		}
	}
}

func (xe *Editor) skip() error {
	if xe.isNextEndElement() {
		xe.updateNextResult()
		return nil
	}

	if _, ok := xe.nextResult.token.(xml.StartElement); ok {
		if err := xe.dec.Skip(); err != nil {
			return err
		}
	}

	if err := xe.dec.Skip(); err != nil {
		return err
	}

	xe.updateNextResult()
	return nil
}

func (xe *Editor) updateNextResult() {
	token, err := xe.dec.Token()
	xe.nextResult.token = xml.CopyToken(token)
	xe.nextResult.err = err
}

func (xe *Editor) isNextEndElement() bool {
	if _, ok := xe.nextResult.token.(xml.EndElement); ok {
		return true
	}

	return false
}

func (xe *Editor) flush() error {
	if xe.buf.Len() <= 0 {
		return nil
	}

	if _, err := io.Copy(xe.w, xe.buf); err != nil {
		return err
	}

	xe.buf.Reset()
	return nil
}

func (xe *Editor) discard() {
	xe.buf.Reset()
}
