package spreadsheet

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
)

type relationships struct {
	Relationships []*relationship `xml:"Relationship"`
	writePath     string
}

type relationship struct {
	Id         string `xml:",attr"`
	Type       string `xml:",attr"`
	Target     string `xml:",attr"`
	TargetMode string `xml:",attr"`
}

const (
	pkgRelsPath            = "_rels/.rels"
	relsExt                = ".rels"
	relsContentType        = "application/vnd.openxmlformats-package.relationships+xml"
	relsNameSpace          = "http://schemas.openxmlformats.org/package/2006/relationships"
	relsRootElemName       = "Relationships"
	relsRelElemName        = "Relationship"
	relsIdAttrName         = "Id"
	relsTypeAttrName       = "Type"
	relsTargetAttrName     = "Target"
	relsTargetModeAttrName = "TargetMode"
	relsTargetModeInternal = "Internal"
	relsTargetModeExternal = "External"
)

func (spr *Spreadsheet) newPkgRels() error {
	spr.rels = &relationships{writePath: pkgRelsPath}
	if err := spr.addPartFile(pkgRelsPath, spr.rels); err != nil {
		return err
	}

	return spr.types.addDefault(relsExt, relsContentType)
}

func (spr *Spreadsheet) readPkgRels() error {
	pf := spr.getPartFile(pkgRelsPath)
	if pf == nil {
		return fmt.Errorf("'%s' not found", pkgRelsPath)
	}

	if pf.zf == nil {
		return fmt.Errorf("missing underlying object for pkg relationships")
	}

	zfr, err := pf.zf.Open()
	if err != nil {
		return err
	}

	defer zfr.Close()

	rels := &relationships{writePath: pkgRelsPath}
	if err := rels.decode(zfr); err != nil {
		return err
	}

	spr.rels = rels
	pf.w = rels
	return nil
}

func (rels *relationships) decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(rels)
}

func (rels *relationships) WriteTo(zw *zip.Writer) error {
	w, err := zw.Create(rels.writePath)
	if err != nil {
		return err
	}

	xw := newXMLWriter(w)
	if err := xw.WriteProcInst(); err != nil {
		return err
	}

	return xw.WriteElem(rels)
}

func (rels *relationships) NameSpace() string {
	return relsNameSpace
}

func (rels *relationships) Name() string {
	return relsRootElemName
}

func (rels *relationships) Attributes() []*xmlAttribute {
	return []*xmlAttribute{newXMLNSAttribute(relsNameSpace)}
}

func (rels *relationships) HasChardata() bool {
	return false
}

func (rels *relationships) Chardata() string {
	return ""
}

func (rels *relationships) HasChildren() bool {
	return len(rels.Relationships) > 0
}

func (rels *relationships) StreamChildren() <-chan xmlElement {
	ch := make(chan xmlElement)
	go rels.sendChild(ch)
	return ch
}

func (rels *relationships) sendChild(ch chan<- xmlElement) {
	for _, rel := range rels.Relationships {
		ch <- rel
	}

	close(ch)
}

func (rel *relationship) NameSpace() string {
	return relsNameSpace
}

func (rel *relationship) Name() string {
	return relsRelElemName
}

func (rel *relationship) Attributes() []*xmlAttribute {
	attrs := []*xmlAttribute{
		newXMLAttribute("", relsIdAttrName, rel.Id),
		newXMLAttribute("", relsTypeAttrName, rel.Type),
		newXMLAttribute("", relsTargetAttrName, rel.Target),
	}

	if rel.TargetMode == relsTargetModeExternal {
		return append(attrs, newXMLAttribute("", relsTargetModeAttrName, rel.TargetMode))
	}

	return attrs
}

func (rel *relationship) HasChardata() bool {
	return false
}

func (rel *relationship) Chardata() string {
	return ""
}

func (rel *relationship) HasChildren() bool {
	return false
}

func (rel *relationship) StreamChildren() <-chan xmlElement {
	return nil
}
