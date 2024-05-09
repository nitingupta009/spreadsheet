package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"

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
	dec := NewDecoder(r)
	token, err := dec.Token()
	return &Editor{
		dec:        dec,
		nextResult: &decodeResult{token, err},
		buf:        &bytes.Buffer{},
		w:          w,
		nsGroups:   &NameSpaceGroups{},
	}
}

func (xe *Editor) Edit(elem types.Element) error {
	if xe.dec == nil {
		return fmt.Errorf("malformed editor")
	}

	edited := false
	for {
		startElem, err := xe.next()
		if err == io.EOF && edited {
			return nil
		}

		if err == io.EOF {
			return xe.addElem(elem)
		}

		if err != nil {
			return err
		}

		if startElem.Name.Space == elem.NameSpace() && startElem.Name.Local == elem.Name() {
			if err := xe.editElem(elem); err != nil {
				return err
			}

			edited = true
			continue
		}

		if err := xe.keepElem(startElem); err != nil {
			return err
		}
	}
}

func (xe *Editor) editElem(elem types.Element) error {
	name := xml.Name{Space: elem.NameSpace(), Local: elem.Name()}
	attrs := elem.Attributes()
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
		if _, err := fmt.Fprintf(xe.w, "<%s%s>", prefixedName, attrStr); err != nil {
			return err
		}

		if err := xe.editChildren(elem); err != nil {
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

func (xe *Editor) editChildren(parent types.Element) error {
	names := parent.ChildrenNames()
	nameMap := make(map[xml.Name]bool, len(names))
	for _, name := range names {
		nameMap[name] = true
	}

	editedMap := make(map[xml.Name]bool, len(names))
	for {
		startElem, err := xe.next()
		if err == io.EOF {
			return xe.addElems(parent, names, editedMap)
		}

		if err != nil {
			return err
		}

		if nameMap[startElem.Name] {
			for elem := range parent.StreamChildrenWithName(startElem.Name) {
				if err := xe.editElem(elem); err != nil {
					return err
				}
			}

			editedMap[startElem.Name] = true
			continue
		}

		if err := xe.keepElem(startElem); err != nil {
			return err
		}
	}
}

func (xe *Editor) addElems(parent types.Element, names []xml.Name, editedMap map[xml.Name]bool) error {
	if err := xe.flush(); err != nil {
		return err
	}

	for _, name := range names {
		if editedMap[name] {
			continue
		}

		for elem := range parent.StreamChildrenWithName(name) {
			if err := xe.addElem(elem); err != nil {
				return err
			}
		}
	}

	return nil
}

func (xe *Editor) addElem(elem types.Element) error {
	name := xml.Name{Space: elem.NameSpace(), Local: elem.Name()}
	attrs := elem.Attributes()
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

	switch {
	case elem.HasCharData() && elem.HasChildren():
		return fmt.Errorf("found both chardata and child elements")

	case elem.HasCharData():
		_, err := fmt.Fprintf(xe.w, "<%s%s>%s</%s>", prefixedName, attrStr, elem.CharData(), prefixedName)
		return err

	case elem.HasChildren():
		if _, err := fmt.Fprintf(xe.w, "<%s%s>", prefixedName, attrStr); err != nil {
			return err
		}

		for child := range elem.StreamChildren() {
			if err := xe.addElem(child); err != nil {
				return err
			}
		}

		_, err := fmt.Fprintf(xe.w, "</%s>", prefixedName)
		return err

	default:
		_, err := fmt.Fprintf(xe.w, "<%s%s/>", prefixedName, attrStr)
		return err
	}
}

func (xe *Editor) keepElem(elem *xml.StartElement) error {
	if HasNSAttr(elem.Attr) {
		xe.nsGroups.Push(elem.Attr)
		defer xe.nsGroups.Pop()
	}

	prefixedName, err := xe.nsGroups.EncodeName(elem.Name)
	if err != nil {
		return err
	}

	attrStr, err := xe.nsGroups.EncodeAttributes(elem.Attr)
	if err != nil {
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

	if _, err := fmt.Fprintf(xe.w, "<%s%s>", prefixedName, attrStr); err != nil {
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

	if err := xe.flush(); err != nil {
		return err
	}

	_, err = fmt.Fprintf(xe.w, "</%s>", prefixedName)
	return err
}

func (xe *Editor) next() (*xml.StartElement, error) {
	for {
		token, err := xe.nextResult.token, xe.nextResult.err
		xe.nextResult.token, xe.nextResult.err = xe.dec.Token()
		if err != nil {
			return nil, err
		}

		switch decoded := token.(type) {
		case xml.StartElement:
			if err := xe.flush(); err != nil {
				return nil, err
			} else {
				return &decoded, nil
			}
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
