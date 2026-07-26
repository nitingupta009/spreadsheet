// Copyright 2024 Nitin Gupta. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package spreadsheet

import (
	"fmt"
	"os/user"
	"time"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

// CoreProperties represents the core properties of the spreadsheet.
type CoreProperties struct {
	xo *types.CoreProperties
}

const (
	cpPath                 = "docProps/core.xml"
	cpContentType          = "application/vnd.openxmlformats-package.core-properties+xml"
	cpRelType              = "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties"
	cpRelTypeSuffix        = "/relationships/metadata/core-properties"
	cpNameSpace            = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
	cpNameSpacePrefix      = "cp"
	dcNameSpace            = "http://purl.org/dc/elements/1.1/"
	dcNameSpacePrefix      = "dc"
	dctermsNameSpace       = "http://purl.org/dc/terms/"
	dctermsNameSpacePrefix = "dcterms"
	xsiNameSpace           = "http://www.w3.org/2001/XMLSchema-instance"
	xsiNameSpacePrefix     = "xsi"
	xsiDateTimeFormat      = "dcterms:W3CDTF"
)

func (spr *Spreadsheet) newCoreProperties() {
	cp := &CoreProperties{xo: &types.CoreProperties{}}
	cp.xo.SetNameSpace(cpNameSpace, false)
	cp.xo.SetNameSpacePrefixAttribute(cpNameSpacePrefix, cpNameSpace)
	cp.xo.SetNameSpacePrefixAttribute(dcNameSpacePrefix, dcNameSpace)
	cp.xo.SetNameSpacePrefixAttribute(dctermsNameSpacePrefix, dctermsNameSpace)
	cp.xo.SetNameSpacePrefixAttribute(xsiNameSpacePrefix, xsiNameSpace)
	if user, err := user.Current(); err == nil {
		cp.SetCreator(user.Username)
		cp.SetLastModifiedBy(user.Username)
	}

	unixTime := time.Now().Unix()
	cp.SetCreatedAt(unixTime, false)
	cp.SetModifiedAt(unixTime, false)

	spr.cp = cp
	spr.rels.add(cpRelType, cpPath, false)
	spr.cTypes.setOverride(cpPath, cpContentType, false)
	spr.addZipItem(cpPath, cp.xo)
}

func (spr *Spreadsheet) readCoreProperties() error {
	relType := spr.rels.getTypeWithSuffix(cpRelTypeSuffix)
	if relType == "" {
		return fmt.Errorf("coreProperties type not found in package relationship")
	}

	cpPath := spr.rels.getTargetForType(relType)
	if cpPath == "" {
		return fmt.Errorf("coreProperties path not found in package relationship")
	}

	zi := spr.getZipItem(cpPath)
	if zi == nil {
		return fmt.Errorf("'%s' not found", cpPath)
	}

	xo := &types.CoreProperties{}
	zi.xo = xo
	zi.path = cpPath
	if err := zi.read(); err != nil {
		return err
	}

	cp := &CoreProperties{xo: xo}
	spr.cp = cp
	spr.cTypes.setOverride(cpPath, cpContentType, false)
	return nil
}

// Creator returns the creator of the spreadsheet.
func (cp *CoreProperties) Creator() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if creator := cp.xo.Creator(); creator != nil {
		return creator.CharData()
	}

	return ""
}

// SetCreator sets the creator of the spreadsheet.
func (cp *CoreProperties) SetCreator(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteCreator()
		return
	}

	creator := cp.xo.Creator()
	if creator == nil {
		creator = cp.xo.NewCreator()
		creator.SetNameSpace(dcNameSpace, false)
	}

	creator.SetCharData(str)
}

// CreatedAt returns the timestamp at which the spreadsheet was created, if set.
func (cp *CoreProperties) CreatedAt() (int64, bool) {
	if cp == nil || cp.xo == nil {
		return 0, false
	}

	if created := cp.xo.Created(); created != nil {
		if sec, err := cp.parseTimestamp(created.CharData()); err == nil {
			return sec, true
		}
	}

	return 0, false
}

// SetCreatedAt sets or removes the timestamp at which the spreadsheet was
// created.
func (cp *CoreProperties) SetCreatedAt(sec int64, remove bool) {
	if cp == nil || cp.xo == nil {
		return
	}

	if remove {
		cp.xo.DeleteCreated()
		return
	}

	created := cp.xo.Created()
	if created == nil {
		created = cp.xo.NewCreated()
		created.SetNameSpace(dctermsNameSpace, false)
		created.SetType(xsiNameSpace, xsiDateTimeFormat)
	}

	created.SetCharData(time.Unix(sec, 0).Format("2006-01-02T15:04:05Z"))
}

// ContentType returns the content type of the spreadsheet.
func (cp *CoreProperties) ContentType() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if contentType := cp.xo.ContentType(); contentType != nil {
		return contentType.CharData()
	}

	return ""
}

// SetContentType sets the content type of the spreadsheet.
func (cp *CoreProperties) SetContentType(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteContentType()
		return
	}

	contentType := cp.xo.ContentType()
	if contentType == nil {
		contentType = cp.xo.NewContentType()
	}

	contentType.SetCharData(str)
}

// Title returns the spreadsheet title.
func (cp *CoreProperties) Title() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if title := cp.xo.Title(); title != nil {
		return title.CharData()
	}

	return ""
}

// SetTitle sets the spreadsheet title.
func (cp *CoreProperties) SetTitle(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteTitle()
		return
	}

	title := cp.xo.Title()
	if title == nil {
		title = cp.xo.NewTitle()
		title.SetNameSpace(dcNameSpace, false)
	}

	title.SetCharData(str)
}

// Subject returns the spreadsheet subject.
func (cp *CoreProperties) Subject() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if subject := cp.xo.Subject(); subject != nil {
		return subject.CharData()
	}

	return ""
}

// SetSubject sets the spreadsheet subject.
func (cp *CoreProperties) SetSubject(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteSubject()
		return
	}

	subject := cp.xo.Subject()
	if subject == nil {
		subject = cp.xo.NewSubject()
		subject.SetNameSpace(dcNameSpace, false)
	}

	subject.SetCharData(str)
}

// Description returns the spreadsheet description.
func (cp *CoreProperties) Description() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if description := cp.xo.Description(); description != nil {
		return description.CharData()
	}

	return ""
}

// SetDescription sets the spreadsheet description.
func (cp *CoreProperties) SetDescription(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteDescription()
		return
	}

	description := cp.xo.Description()
	if description == nil {
		description = cp.xo.NewDescription()
		description.SetNameSpace(dcNameSpace, false)
	}

	description.SetCharData(str)
}

// Identifier returns the spreadsheet identifier.
func (cp *CoreProperties) Identifier() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if identifier := cp.xo.Identifier(); identifier != nil {
		return identifier.CharData()
	}

	return ""
}

// SetIndentifier sets the spreadsheet identifier.
func (cp *CoreProperties) SetIdentifier(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteIdentifier()
		return
	}

	identifier := cp.xo.Identifier()
	if identifier == nil {
		identifier = cp.xo.NewIdentifier()
		identifier.SetNameSpace(dcNameSpace, false)
	}

	identifier.SetCharData(str)
}

// Language returns the spreadsheet language.
func (cp *CoreProperties) Language() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if language := cp.xo.Language(); language != nil {
		return language.CharData()
	}

	return ""
}

// SetLanguage sets the spreadsheet language.
func (cp *CoreProperties) SetLanguage(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteLanguage()
		return
	}

	language := cp.xo.Language()
	if language == nil {
		language = cp.xo.NewLanguage()
		language.SetNameSpace(dcNameSpace, false)
	}

	language.SetCharData(str)
}

// Version returns the spreadsheet version.
func (cp *CoreProperties) Version() float64 {
	if cp == nil || cp.xo == nil {
		return 0.0
	}

	if version := cp.xo.Version(); version != nil {
		var value float64
		if n, err := fmt.Sscanf(version.CharData(), "%f", &value); n == 1 && err == nil {
			return value
		}
	}

	return 0.0
}

// SetVersion sets the spreadsheet version.
func (cp *CoreProperties) SetVersion(value float64) {
	if cp == nil || cp.xo == nil {
		return
	}

	if value <= 0.0 {
		cp.xo.DeleteVersion()
		return
	}

	version := cp.xo.Version()
	if version == nil {
		version = cp.xo.NewVersion()
	}

	version.SetCharData(fmt.Sprintf("%f", value))
}

// Revision returns the spreadsheet revision.
func (cp *CoreProperties) Revision() int {
	if cp == nil || cp.xo == nil {
		return 0
	}

	if revision := cp.xo.Revision(); revision != nil {
		var value int
		if n, err := fmt.Sscanf(revision.CharData(), "%d", &value); n == 1 && err == nil {
			return value
		}
	}

	return 0
}

// SetRevision sets the spreadsheet revision.
func (cp *CoreProperties) SetRevision(value int) {
	if cp == nil || cp.xo == nil {
		return
	}

	if value <= 0 {
		cp.xo.DeleteRevision()
		return
	}

	revision := cp.xo.Revision()
	if revision == nil {
		revision = cp.xo.NewRevision()
	}

	revision.SetCharData(fmt.Sprintf("%d", value))
}

// LastModifiedBy returns the user who last modified the spreadsheet.
func (cp *CoreProperties) LastModifiedBy() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if lastModifiedBy := cp.xo.LastModifiedBy(); lastModifiedBy != nil {
		return lastModifiedBy.CharData()
	}

	return ""
}

// SetLastModifiedBy sets the user who last modified the spreadsheet.
func (cp *CoreProperties) SetLastModifiedBy(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteLastModifiedBy()
		return
	}

	lastModifiedBy := cp.xo.LastModifiedBy()
	if lastModifiedBy == nil {
		lastModifiedBy = cp.xo.NewLastModifiedBy()
	}

	lastModifiedBy.SetCharData(str)
}

// ModifiedAt returns the timestamp at which the spreadsheet was last modified,
// if set.
func (cp *CoreProperties) ModifiedAt() (int64, bool) {
	if cp == nil || cp.xo == nil {
		return 0, false
	}

	if modified := cp.xo.Modified(); modified != nil {
		if sec, err := cp.parseTimestamp(modified.CharData()); err == nil {
			return sec, true
		}
	}

	return 0, false
}

// SetModifiedAt sets or removes the timestamp at which the spreadsheet was last
// modified.
func (cp *CoreProperties) SetModifiedAt(sec int64, remove bool) {
	if cp == nil || cp.xo == nil {
		return
	}

	if remove {
		cp.xo.DeleteModified()
		return
	}

	modified := cp.xo.Modified()
	if modified == nil {
		modified = cp.xo.NewModified()
		modified.SetNameSpace(dctermsNameSpace, false)
		modified.SetType(xsiNameSpace, xsiDateTimeFormat)
	}

	modified.SetCharData(time.Unix(sec, 0).Format("2006-01-02T15:04:05Z"))
}

// ContentStatus returns the content status of the spreadsheet.
func (cp *CoreProperties) ContentStatus() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if contentStatus := cp.xo.ContentStatus(); contentStatus != nil {
		return contentStatus.CharData()
	}

	return ""
}

// SetContentStatus sets the content status of the spreadsheet.
func (cp *CoreProperties) SetContentStatus(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteContentStatus()
		return
	}

	contentStatus := cp.xo.ContentStatus()
	if contentStatus == nil {
		contentStatus = cp.xo.NewContentStatus()
	}

	contentStatus.SetCharData(str)
}

// Category returns the spreadsheet category.
func (cp *CoreProperties) Category() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if category := cp.xo.Category(); category != nil {
		return category.CharData()
	}

	return ""
}

// SetCategory sets the spreadsheet category.
func (cp *CoreProperties) SetCategory(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteCategory()
		return
	}

	category := cp.xo.Category()
	if category == nil {
		category = cp.xo.NewCategory()
	}

	category.SetCharData(str)
}

// Keywords returns the spreadsheet keywords usually separated by comma.
func (cp *CoreProperties) Keywords() string {
	if cp == nil || cp.xo == nil {
		return ""
	}

	if keywords := cp.xo.Keywords(); keywords != nil {
		return keywords.CharData()
	}

	return ""
}

// SetKeywords sets the spreadsheet keywords usually separated by comma.
func (cp *CoreProperties) SetKeywords(str string) {
	if cp == nil || cp.xo == nil {
		return
	}

	if str == "" {
		cp.xo.DeleteKeywords()
		return
	}

	keywords := cp.xo.Keywords()
	if keywords == nil {
		keywords = cp.xo.NewKeywords()
	}

	keywords.SetCharData(str)
}

// LastPrintedAt returns the timestamp at which the spreadsheet was last
// printed, if set.
func (cp *CoreProperties) LastPrintedAt() (int64, bool) {
	if cp == nil || cp.xo == nil {
		return 0, false
	}

	if lastPrinted := cp.xo.LastPrinted(); lastPrinted != nil {
		if sec, err := cp.parseTimestamp(lastPrinted.CharData()); err == nil {
			return sec, true
		}
	}

	return 0, false
}

// SetLastPrintedAt sets or removes the timestamp at which the spreadsheet was
// last printed.
func (cp *CoreProperties) SetLastPrintedAt(sec int64, remove bool) {
	if cp == nil || cp.xo == nil {
		return
	}

	if remove {
		cp.xo.DeleteLastPrinted()
		return
	}

	lastPrinted := cp.xo.LastPrinted()
	if lastPrinted == nil {
		lastPrinted = cp.xo.NewLastPrinted()
	}

	lastPrinted.SetCharData(time.Unix(sec, 0).Format("2006-01-02T15:04:05Z"))
}

func (cp *CoreProperties) parseTimestamp(str string) (int64, error) {
	if t, err := time.Parse("2006-01-02T15:04:05Z07:00", str); err == nil {
		return t.Unix(), nil
	}

	if t, err := time.Parse("2006-01-02T15:04Z07:00", str); err == nil {
		return t.Unix(), nil
	}

	if t, err := time.Parse("2006-01-02", str); err == nil {
		return t.Unix(), nil
	}

	if t, err := time.Parse("2006-01", str); err == nil {
		return t.Unix(), nil
	}

	if t, err := time.Parse("2006", str); err == nil {
		return t.Unix(), nil
	}

	return 0, fmt.Errorf("invalid timestamp")
}
