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
	xe := &Editor{
		dec:        NewDecoder(r),
		nextResult: &decodeResult{},
		buf:        &bytes.Buffer{},
		w:          w,
		nsGroups:   &NameSpaceGroups{},
	}

	xe.updateNextResult()
	return xe
}

func (xe *Editor) Edit(elem types.Element) error {
	if xe.dec == nil {
		return fmt.Errorf("malformed editor")
	}

	name := xml.Name{Space: elem.NameSpace(), Local: elem.Name()}
	ch := make(chan types.Element)
	nameChMap := map[xml.Name]<-chan types.Element{name: ch}
	go func() {
		ch <- elem
		close(ch)
	}()

	return xe.edit(nameChMap)
}

func (xe *Editor) edit(nameChMap map[xml.Name]<-chan types.Element) error {
	var lastName xml.Name
	for {
		startElem, err := xe.next()
		if err == io.EOF {
			if ch, ok := nameChMap[lastName]; ok {
				for elem := range ch {
					if err := xe.addElem(elem); err != nil {
						return err
					}
				}
			}

			for _, ch := range nameChMap {
				for elem := range ch {
					if err := xe.addElem(elem); err != nil {
						return err
					}
				}
			}

			return xe.flush()
		}

		if err != nil {
			return err
		}

		if startElem.Name != lastName {
			if lastCh, ok := nameChMap[lastName]; ok {
				for elem := range lastCh {
					if err := xe.addElem(elem); err != nil {
						return err
					}
				}
			}
		}

		ch, ok := nameChMap[startElem.Name]
		if !ok {
			if err := xe.keepElem(startElem); err != nil {
				return err
			}

			continue
		}

		if elem, ok := <-ch; ok {
			if err := xe.editElem(elem); err != nil {
				return err
			}

			lastName = startElem.Name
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

		names := elem.ChildrenNames()
		nameChMap := make(map[xml.Name]<-chan types.Element, len(names))
		for _, name := range names {
			nameChMap[name] = elem.StreamChildrenWithName(name)
		}

		if err := xe.edit(nameChMap); err != nil {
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
		xe.updateNextResult()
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

func (xe *Editor) skip() error {
	if !xe.isNextEndElement() {
		if err := xe.dec.Skip(); err != nil {
			return err
		}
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
