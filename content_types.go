package spreadsheet

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
)

type contentTypes struct {
	Defaults  []*contentTypesDefault  `xml:"Default"`
	Overrides []*contentTypesOverride `xml:"Override"`
}

type contentTypesDefault struct {
	Extension   string `xml:",attr"`
	ContentType string `xml:",attr"`
}

type contentTypesOverride struct {
	PartName    string `xml:",attr"`
	ContentType string `xml:",attr"`
}

const (
	typesPath                = "[Content_Types].xml"
	pieceExt                 = ".piece"
	typesNameSpace           = "http://schemas.openxmlformats.org/package/2006/content-types"
	typesRootElemName        = "Types"
	typesDefaultElemName     = "Default"
	typesOverrideElemName    = "Override"
	typesExtensionAttrName   = "Extension"
	typesPartNameAttrName    = "PartName"
	typesContentTypeAttrName = "ContentType"
)

func (spr *Spreadsheet) newContentTypes() error {
	spr.types = &contentTypes{}
	return spr.addPartFile(typesPath, spr.types)
}

func (spr *Spreadsheet) readContentTypes() error {
	pf := spr.getPartFile(typesPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", typesPath)
	}

	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for content types")
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	types := &contentTypes{}
	if err := types.decode(zfr); err != nil {
		return err
	}

	spr.types = types
	pf.w = types
	return nil
}

func (types *contentTypes) decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(types)
}

func (types *contentTypes) addDefault(extension, contentType string) error {
	if extension == pieceExt {
		return fmt.Errorf("unsupported extension '%s' for content types", pieceExt)
	}

	for _, dflt := range types.Defaults {
		if extension[1:] == dflt.Extension {
			return fmt.Errorf("extension '%s' already exists", extension)
		}
	}

	types.Defaults = append(types.Defaults, &contentTypesDefault{extension[1:], contentType})
	return nil
}

func (types *contentTypes) WriteTo(zw *zip.Writer) error {
	w, err := zw.Create(typesPath)
	if err != nil {
		return err
	}

	xw := newXMLWriter(w)
	if err := xw.WriteProcInst(); err != nil {
		return err
	}

	return xw.WriteElem(types)
}

func (types *contentTypes) NameSpace() string {
	return typesNameSpace
}

func (types *contentTypes) Name() string {
	return typesRootElemName
}

func (types *contentTypes) Attributes() []*xmlAttribute {
	return []*xmlAttribute{newXMLNSAttribute(typesNameSpace)}
}

func (types *contentTypes) HasChardata() bool {
	return false
}

func (types *contentTypes) Chardata() string {
	return ""
}

func (types *contentTypes) HasChildren() bool {
	return true
}

func (types *contentTypes) StreamChildren() <-chan xmlElement {
	ch := make(chan xmlElement)
	go types.sendChild(ch)
	return ch
}

func (types *contentTypes) sendChild(ch chan<- xmlElement) {
	for _, dflt := range types.Defaults {
		ch <- dflt
	}

	for _, override := range types.Overrides {
		ch <- override
	}

	close(ch)
}

func (dflt *contentTypesDefault) NameSpace() string {
	return typesNameSpace
}

func (dflt *contentTypesDefault) Name() string {
	return typesDefaultElemName
}

func (dflt *contentTypesDefault) Attributes() []*xmlAttribute {
	return []*xmlAttribute{
		newXMLAttribute("", typesExtensionAttrName, dflt.Extension),
		newXMLAttribute("", typesContentTypeAttrName, dflt.ContentType),
	}
}

func (dflt *contentTypesDefault) HasChardata() bool {
	return false
}

func (dflt *contentTypesDefault) Chardata() string {
	return ""
}

func (dflt *contentTypesDefault) HasChildren() bool {
	return false
}

func (dflt *contentTypesDefault) StreamChildren() <-chan xmlElement {
	return nil
}

func (override *contentTypesOverride) NameSpace() string {
	return typesNameSpace
}

func (override *contentTypesOverride) Name() string {
	return typesOverrideElemName
}

func (override *contentTypesOverride) Attributes() []*xmlAttribute {
	return []*xmlAttribute{
		newXMLAttribute("", typesPartNameAttrName, override.PartName),
		newXMLAttribute("", typesContentTypeAttrName, override.ContentType),
	}
}

func (override *contentTypesOverride) HasChardata() bool {
	return false
}

func (override *contentTypesOverride) Chardata() string {
	return ""
}

func (override *contentTypesOverride) HasChildren() bool {
	return false
}

func (override *contentTypesOverride) StreamChildren() <-chan xmlElement {
	return nil
}
