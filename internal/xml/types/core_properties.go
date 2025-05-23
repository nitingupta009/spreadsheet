package types

import (
	"encoding/xml"
)

type CoreProperties struct {
	nameSpace      string
	attrs          []*xml.Attr
	creator        *CorePropertiesCreator
	created        *CorePropertiesCreated
	contentType    *CorePropertiesContentType
	title          *CorePropertiesTitle
	subject        *CorePropertiesSubject
	description    *CorePropertiesDescription
	identifier     *CorePropertiesIdentifier
	language       *CorePropertiesLanguage
	version        *CorePropertiesVersion
	revision       *CorePropertiesRevision
	lastModifiedBy *CorePropertiesLastModifiedBy
	modified       *CorePropertiesModified
	contentStatus  *CorePropertiesContentStatus
	category       *CorePropertiesCategory
	keywords       *CorePropertiesKeywords
	lastPrinted    *CorePropertiesLastPrinted
}

type CorePropertiesCreator struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesCreated struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesContentType struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesTitle struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesSubject struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesDescription struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesIdentifier struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesLanguage struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesVersion struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesRevision struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesLastModifiedBy struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesModified struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesContentStatus struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesCategory struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesKeywords struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type CorePropertiesLastPrinted struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

const (
	CorePropertiesTagName               = "coreProperties"
	CorePropertiesCreatorTagName        = "creator"
	CorePropertiesCreatedTagName        = "created"
	CorePropertiesCreatedTypeAttrName   = "type"
	CorePropertiesContentTypeTagName    = "contentType"
	CorePropertiesTitleTagName          = "title"
	CorePropertiesSubjectTagName        = "subject"
	CorePropertiesDescriptionTagName    = "description"
	CorePropertiesIdentifierTagName     = "identifier"
	CorePropertiesLanguageTagName       = "language"
	CorePropertiesVersionTagName        = "version"
	CorePropertiesRevisionTagName       = "revision"
	CorePropertiesLastModifiedByTagName = "lastModifiedBy"
	CorePropertiesModifiedTagName       = "modified"
	CorePropertiesModifiedTypeAttrName  = "type"
	CorePropertiesContentStatusTagName  = "contentStatus"
	CorePropertiesCategoryTagName       = "category"
	CorePropertiesKeywordsTagName       = "keywords"
	CorePropertiesLastPrintedTagName    = "lastPrinted"
)

func (xo *CoreProperties) Name() string {
	return CorePropertiesTagName
}

func (xo *CoreProperties) NameSpace() string {
	return xo.nameSpace
}

func (xo *CoreProperties) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.creator; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.created; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.contentType; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.title; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.subject; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.description; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.identifier; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.language; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.version; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.revision; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lastModifiedBy; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.modified; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.contentStatus; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.category; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.keywords; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.lastPrinted; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *CoreProperties) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CoreProperties) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CoreProperties) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CoreProperties) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CoreProperties) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CoreProperties) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CoreProperties) HasCharData() bool {
	return false
}

func (xo *CoreProperties) CharData() string {
	return ""
}

func (xo *CoreProperties) SetCharData(charData string) {
}

func (xo *CoreProperties) HasChildren() bool {
	return true
}

func (xo *CoreProperties) ReadNamedChildren() []*NamedChannel {
	name0 := CorePropertiesCreatorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.creator != nil {
			ch0 <- xo.creator
		}
	}()

	name1 := CorePropertiesCreatedTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.created != nil {
			ch1 <- xo.created
		}
	}()

	name2 := CorePropertiesContentTypeTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.contentType != nil {
			ch2 <- xo.contentType
		}
	}()

	name3 := CorePropertiesTitleTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.title != nil {
			ch3 <- xo.title
		}
	}()

	name4 := CorePropertiesSubjectTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.subject != nil {
			ch4 <- xo.subject
		}
	}()

	name5 := CorePropertiesDescriptionTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.description != nil {
			ch5 <- xo.description
		}
	}()

	name6 := CorePropertiesIdentifierTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.identifier != nil {
			ch6 <- xo.identifier
		}
	}()

	name7 := CorePropertiesLanguageTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.language != nil {
			ch7 <- xo.language
		}
	}()

	name8 := CorePropertiesVersionTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.version != nil {
			ch8 <- xo.version
		}
	}()

	name9 := CorePropertiesRevisionTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.revision != nil {
			ch9 <- xo.revision
		}
	}()

	name10 := CorePropertiesLastModifiedByTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.lastModifiedBy != nil {
			ch10 <- xo.lastModifiedBy
		}
	}()

	name11 := CorePropertiesModifiedTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.modified != nil {
			ch11 <- xo.modified
		}
	}()

	name12 := CorePropertiesContentStatusTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.contentStatus != nil {
			ch12 <- xo.contentStatus
		}
	}()

	name13 := CorePropertiesCategoryTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.category != nil {
			ch13 <- xo.category
		}
	}()

	name14 := CorePropertiesKeywordsTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.keywords != nil {
			ch14 <- xo.keywords
		}
	}()

	name15 := CorePropertiesLastPrintedTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.lastPrinted != nil {
			ch15 <- xo.lastPrinted
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
		&NamedChannel{Name: name4, Channel: ch4},
		&NamedChannel{Name: name5, Channel: ch5},
		&NamedChannel{Name: name6, Channel: ch6},
		&NamedChannel{Name: name7, Channel: ch7},
		&NamedChannel{Name: name8, Channel: ch8},
		&NamedChannel{Name: name9, Channel: ch9},
		&NamedChannel{Name: name10, Channel: ch10},
		&NamedChannel{Name: name11, Channel: ch11},
		&NamedChannel{Name: name12, Channel: ch12},
		&NamedChannel{Name: name13, Channel: ch13},
		&NamedChannel{Name: name14, Channel: ch14},
		&NamedChannel{Name: name15, Channel: ch15},
	}
}

func (xo *CoreProperties) Child(name string) Element {
	switch name {
	case CorePropertiesCreatorTagName:
		return xo.creator
	case CorePropertiesCreatedTagName:
		return xo.created
	case CorePropertiesContentTypeTagName:
		return xo.contentType
	case CorePropertiesTitleTagName:
		return xo.title
	case CorePropertiesSubjectTagName:
		return xo.subject
	case CorePropertiesDescriptionTagName:
		return xo.description
	case CorePropertiesIdentifierTagName:
		return xo.identifier
	case CorePropertiesLanguageTagName:
		return xo.language
	case CorePropertiesVersionTagName:
		return xo.version
	case CorePropertiesRevisionTagName:
		return xo.revision
	case CorePropertiesLastModifiedByTagName:
		return xo.lastModifiedBy
	case CorePropertiesModifiedTagName:
		return xo.modified
	case CorePropertiesContentStatusTagName:
		return xo.contentStatus
	case CorePropertiesCategoryTagName:
		return xo.category
	case CorePropertiesKeywordsTagName:
		return xo.keywords
	case CorePropertiesLastPrintedTagName:
		return xo.lastPrinted
	}

	return nil
}

func (xo *CoreProperties) NewChild(name string) Element {
	switch name {
	case CorePropertiesCreatorTagName:
		xo.creator = &CorePropertiesCreator{}
		return xo.creator
	case CorePropertiesCreatedTagName:
		xo.created = &CorePropertiesCreated{}
		return xo.created
	case CorePropertiesContentTypeTagName:
		xo.contentType = &CorePropertiesContentType{}
		return xo.contentType
	case CorePropertiesTitleTagName:
		xo.title = &CorePropertiesTitle{}
		return xo.title
	case CorePropertiesSubjectTagName:
		xo.subject = &CorePropertiesSubject{}
		return xo.subject
	case CorePropertiesDescriptionTagName:
		xo.description = &CorePropertiesDescription{}
		return xo.description
	case CorePropertiesIdentifierTagName:
		xo.identifier = &CorePropertiesIdentifier{}
		return xo.identifier
	case CorePropertiesLanguageTagName:
		xo.language = &CorePropertiesLanguage{}
		return xo.language
	case CorePropertiesVersionTagName:
		xo.version = &CorePropertiesVersion{}
		return xo.version
	case CorePropertiesRevisionTagName:
		xo.revision = &CorePropertiesRevision{}
		return xo.revision
	case CorePropertiesLastModifiedByTagName:
		xo.lastModifiedBy = &CorePropertiesLastModifiedBy{}
		return xo.lastModifiedBy
	case CorePropertiesModifiedTagName:
		xo.modified = &CorePropertiesModified{}
		return xo.modified
	case CorePropertiesContentStatusTagName:
		xo.contentStatus = &CorePropertiesContentStatus{}
		return xo.contentStatus
	case CorePropertiesCategoryTagName:
		xo.category = &CorePropertiesCategory{}
		return xo.category
	case CorePropertiesKeywordsTagName:
		xo.keywords = &CorePropertiesKeywords{}
		return xo.keywords
	case CorePropertiesLastPrintedTagName:
		xo.lastPrinted = &CorePropertiesLastPrinted{}
		return xo.lastPrinted
	}

	return nil
}

func (xo *CoreProperties) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CoreProperties) Creator() *CorePropertiesCreator {
	return xo.creator
}

func (xo *CoreProperties) NewCreator() *CorePropertiesCreator {
	cxo := &CorePropertiesCreator{nameSpace: xo.nameSpace}
	xo.creator = cxo
	return cxo
}

func (xo *CoreProperties) DeleteCreator() {
	xo.creator = nil
}

func (xo *CoreProperties) Created() *CorePropertiesCreated {
	return xo.created
}

func (xo *CoreProperties) NewCreated() *CorePropertiesCreated {
	cxo := &CorePropertiesCreated{nameSpace: xo.nameSpace}
	xo.created = cxo
	return cxo
}

func (xo *CoreProperties) DeleteCreated() {
	xo.created = nil
}

func (xo *CoreProperties) ContentType() *CorePropertiesContentType {
	return xo.contentType
}

func (xo *CoreProperties) NewContentType() *CorePropertiesContentType {
	cxo := &CorePropertiesContentType{nameSpace: xo.nameSpace}
	xo.contentType = cxo
	return cxo
}

func (xo *CoreProperties) DeleteContentType() {
	xo.contentType = nil
}

func (xo *CoreProperties) Title() *CorePropertiesTitle {
	return xo.title
}

func (xo *CoreProperties) NewTitle() *CorePropertiesTitle {
	cxo := &CorePropertiesTitle{nameSpace: xo.nameSpace}
	xo.title = cxo
	return cxo
}

func (xo *CoreProperties) DeleteTitle() {
	xo.title = nil
}

func (xo *CoreProperties) Subject() *CorePropertiesSubject {
	return xo.subject
}

func (xo *CoreProperties) NewSubject() *CorePropertiesSubject {
	cxo := &CorePropertiesSubject{nameSpace: xo.nameSpace}
	xo.subject = cxo
	return cxo
}

func (xo *CoreProperties) DeleteSubject() {
	xo.subject = nil
}

func (xo *CoreProperties) Description() *CorePropertiesDescription {
	return xo.description
}

func (xo *CoreProperties) NewDescription() *CorePropertiesDescription {
	cxo := &CorePropertiesDescription{nameSpace: xo.nameSpace}
	xo.description = cxo
	return cxo
}

func (xo *CoreProperties) DeleteDescription() {
	xo.description = nil
}

func (xo *CoreProperties) Identifier() *CorePropertiesIdentifier {
	return xo.identifier
}

func (xo *CoreProperties) NewIdentifier() *CorePropertiesIdentifier {
	cxo := &CorePropertiesIdentifier{nameSpace: xo.nameSpace}
	xo.identifier = cxo
	return cxo
}

func (xo *CoreProperties) DeleteIdentifier() {
	xo.identifier = nil
}

func (xo *CoreProperties) Language() *CorePropertiesLanguage {
	return xo.language
}

func (xo *CoreProperties) NewLanguage() *CorePropertiesLanguage {
	cxo := &CorePropertiesLanguage{nameSpace: xo.nameSpace}
	xo.language = cxo
	return cxo
}

func (xo *CoreProperties) DeleteLanguage() {
	xo.language = nil
}

func (xo *CoreProperties) Version() *CorePropertiesVersion {
	return xo.version
}

func (xo *CoreProperties) NewVersion() *CorePropertiesVersion {
	cxo := &CorePropertiesVersion{nameSpace: xo.nameSpace}
	xo.version = cxo
	return cxo
}

func (xo *CoreProperties) DeleteVersion() {
	xo.version = nil
}

func (xo *CoreProperties) Revision() *CorePropertiesRevision {
	return xo.revision
}

func (xo *CoreProperties) NewRevision() *CorePropertiesRevision {
	cxo := &CorePropertiesRevision{nameSpace: xo.nameSpace}
	xo.revision = cxo
	return cxo
}

func (xo *CoreProperties) DeleteRevision() {
	xo.revision = nil
}

func (xo *CoreProperties) LastModifiedBy() *CorePropertiesLastModifiedBy {
	return xo.lastModifiedBy
}

func (xo *CoreProperties) NewLastModifiedBy() *CorePropertiesLastModifiedBy {
	cxo := &CorePropertiesLastModifiedBy{nameSpace: xo.nameSpace}
	xo.lastModifiedBy = cxo
	return cxo
}

func (xo *CoreProperties) DeleteLastModifiedBy() {
	xo.lastModifiedBy = nil
}

func (xo *CoreProperties) Modified() *CorePropertiesModified {
	return xo.modified
}

func (xo *CoreProperties) NewModified() *CorePropertiesModified {
	cxo := &CorePropertiesModified{nameSpace: xo.nameSpace}
	xo.modified = cxo
	return cxo
}

func (xo *CoreProperties) DeleteModified() {
	xo.modified = nil
}

func (xo *CoreProperties) ContentStatus() *CorePropertiesContentStatus {
	return xo.contentStatus
}

func (xo *CoreProperties) NewContentStatus() *CorePropertiesContentStatus {
	cxo := &CorePropertiesContentStatus{nameSpace: xo.nameSpace}
	xo.contentStatus = cxo
	return cxo
}

func (xo *CoreProperties) DeleteContentStatus() {
	xo.contentStatus = nil
}

func (xo *CoreProperties) Category() *CorePropertiesCategory {
	return xo.category
}

func (xo *CoreProperties) NewCategory() *CorePropertiesCategory {
	cxo := &CorePropertiesCategory{nameSpace: xo.nameSpace}
	xo.category = cxo
	return cxo
}

func (xo *CoreProperties) DeleteCategory() {
	xo.category = nil
}

func (xo *CoreProperties) Keywords() *CorePropertiesKeywords {
	return xo.keywords
}

func (xo *CoreProperties) NewKeywords() *CorePropertiesKeywords {
	cxo := &CorePropertiesKeywords{nameSpace: xo.nameSpace}
	xo.keywords = cxo
	return cxo
}

func (xo *CoreProperties) DeleteKeywords() {
	xo.keywords = nil
}

func (xo *CoreProperties) LastPrinted() *CorePropertiesLastPrinted {
	return xo.lastPrinted
}

func (xo *CoreProperties) NewLastPrinted() *CorePropertiesLastPrinted {
	cxo := &CorePropertiesLastPrinted{nameSpace: xo.nameSpace}
	xo.lastPrinted = cxo
	return cxo
}

func (xo *CoreProperties) DeleteLastPrinted() {
	xo.lastPrinted = nil
}

func (xo *CorePropertiesCreator) Name() string {
	return CorePropertiesCreatorTagName
}

func (xo *CorePropertiesCreator) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesCreator) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesCreator) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesCreator) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesCreator) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesCreator) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesCreator) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesCreator) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesCreator) HasCharData() bool {
	return true
}

func (xo *CorePropertiesCreator) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesCreator) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesCreator) HasChildren() bool {
	return false
}

func (xo *CorePropertiesCreator) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesCreator) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesCreator) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesCreator) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesCreated) Name() string {
	return CorePropertiesCreatedTagName
}

func (xo *CorePropertiesCreated) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesCreated) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesCreated) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesCreated) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesCreated) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesCreated) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesCreated) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesCreated) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesCreated) GetType(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: CorePropertiesCreatedTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *CorePropertiesCreated) SetType(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: CorePropertiesCreatedTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CorePropertiesCreated) RemoveType(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: CorePropertiesCreatedTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CorePropertiesCreated) HasCharData() bool {
	return true
}

func (xo *CorePropertiesCreated) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesCreated) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesCreated) HasChildren() bool {
	return false
}

func (xo *CorePropertiesCreated) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesCreated) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesCreated) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesCreated) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesContentType) Name() string {
	return CorePropertiesContentTypeTagName
}

func (xo *CorePropertiesContentType) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesContentType) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesContentType) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesContentType) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesContentType) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesContentType) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesContentType) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesContentType) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesContentType) HasCharData() bool {
	return true
}

func (xo *CorePropertiesContentType) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesContentType) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesContentType) HasChildren() bool {
	return false
}

func (xo *CorePropertiesContentType) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesContentType) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesContentType) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesContentType) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesTitle) Name() string {
	return CorePropertiesTitleTagName
}

func (xo *CorePropertiesTitle) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesTitle) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesTitle) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesTitle) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesTitle) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesTitle) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesTitle) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesTitle) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesTitle) HasCharData() bool {
	return true
}

func (xo *CorePropertiesTitle) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesTitle) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesTitle) HasChildren() bool {
	return false
}

func (xo *CorePropertiesTitle) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesTitle) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesTitle) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesTitle) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesSubject) Name() string {
	return CorePropertiesSubjectTagName
}

func (xo *CorePropertiesSubject) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesSubject) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesSubject) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesSubject) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesSubject) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesSubject) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesSubject) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesSubject) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesSubject) HasCharData() bool {
	return true
}

func (xo *CorePropertiesSubject) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesSubject) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesSubject) HasChildren() bool {
	return false
}

func (xo *CorePropertiesSubject) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesSubject) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesSubject) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesSubject) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesDescription) Name() string {
	return CorePropertiesDescriptionTagName
}

func (xo *CorePropertiesDescription) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesDescription) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesDescription) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesDescription) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesDescription) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesDescription) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesDescription) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesDescription) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesDescription) HasCharData() bool {
	return true
}

func (xo *CorePropertiesDescription) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesDescription) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesDescription) HasChildren() bool {
	return false
}

func (xo *CorePropertiesDescription) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesDescription) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesDescription) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesDescription) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesIdentifier) Name() string {
	return CorePropertiesIdentifierTagName
}

func (xo *CorePropertiesIdentifier) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesIdentifier) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesIdentifier) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesIdentifier) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesIdentifier) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesIdentifier) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesIdentifier) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesIdentifier) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesIdentifier) HasCharData() bool {
	return true
}

func (xo *CorePropertiesIdentifier) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesIdentifier) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesIdentifier) HasChildren() bool {
	return false
}

func (xo *CorePropertiesIdentifier) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesIdentifier) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesIdentifier) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesIdentifier) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesLanguage) Name() string {
	return CorePropertiesLanguageTagName
}

func (xo *CorePropertiesLanguage) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesLanguage) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesLanguage) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesLanguage) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesLanguage) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesLanguage) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesLanguage) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesLanguage) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesLanguage) HasCharData() bool {
	return true
}

func (xo *CorePropertiesLanguage) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesLanguage) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesLanguage) HasChildren() bool {
	return false
}

func (xo *CorePropertiesLanguage) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesLanguage) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesLanguage) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesLanguage) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesVersion) Name() string {
	return CorePropertiesVersionTagName
}

func (xo *CorePropertiesVersion) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesVersion) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesVersion) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesVersion) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesVersion) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesVersion) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesVersion) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesVersion) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesVersion) HasCharData() bool {
	return true
}

func (xo *CorePropertiesVersion) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesVersion) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesVersion) HasChildren() bool {
	return false
}

func (xo *CorePropertiesVersion) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesVersion) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesVersion) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesVersion) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesRevision) Name() string {
	return CorePropertiesRevisionTagName
}

func (xo *CorePropertiesRevision) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesRevision) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesRevision) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesRevision) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesRevision) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesRevision) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesRevision) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesRevision) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesRevision) HasCharData() bool {
	return true
}

func (xo *CorePropertiesRevision) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesRevision) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesRevision) HasChildren() bool {
	return false
}

func (xo *CorePropertiesRevision) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesRevision) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesRevision) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesRevision) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesLastModifiedBy) Name() string {
	return CorePropertiesLastModifiedByTagName
}

func (xo *CorePropertiesLastModifiedBy) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesLastModifiedBy) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesLastModifiedBy) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesLastModifiedBy) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesLastModifiedBy) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesLastModifiedBy) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesLastModifiedBy) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesLastModifiedBy) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesLastModifiedBy) HasCharData() bool {
	return true
}

func (xo *CorePropertiesLastModifiedBy) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesLastModifiedBy) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesLastModifiedBy) HasChildren() bool {
	return false
}

func (xo *CorePropertiesLastModifiedBy) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesLastModifiedBy) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesLastModifiedBy) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesLastModifiedBy) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesModified) Name() string {
	return CorePropertiesModifiedTagName
}

func (xo *CorePropertiesModified) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesModified) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesModified) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesModified) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesModified) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesModified) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesModified) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesModified) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesModified) GetType(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: CorePropertiesModifiedTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *CorePropertiesModified) SetType(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: CorePropertiesModifiedTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *CorePropertiesModified) RemoveType(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: CorePropertiesModifiedTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *CorePropertiesModified) HasCharData() bool {
	return true
}

func (xo *CorePropertiesModified) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesModified) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesModified) HasChildren() bool {
	return false
}

func (xo *CorePropertiesModified) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesModified) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesModified) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesModified) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesContentStatus) Name() string {
	return CorePropertiesContentStatusTagName
}

func (xo *CorePropertiesContentStatus) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesContentStatus) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesContentStatus) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesContentStatus) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesContentStatus) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesContentStatus) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesContentStatus) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesContentStatus) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesContentStatus) HasCharData() bool {
	return true
}

func (xo *CorePropertiesContentStatus) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesContentStatus) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesContentStatus) HasChildren() bool {
	return false
}

func (xo *CorePropertiesContentStatus) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesContentStatus) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesContentStatus) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesContentStatus) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesCategory) Name() string {
	return CorePropertiesCategoryTagName
}

func (xo *CorePropertiesCategory) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesCategory) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesCategory) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesCategory) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesCategory) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesCategory) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesCategory) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesCategory) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesCategory) HasCharData() bool {
	return true
}

func (xo *CorePropertiesCategory) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesCategory) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesCategory) HasChildren() bool {
	return false
}

func (xo *CorePropertiesCategory) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesCategory) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesCategory) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesCategory) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesKeywords) Name() string {
	return CorePropertiesKeywordsTagName
}

func (xo *CorePropertiesKeywords) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesKeywords) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesKeywords) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesKeywords) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesKeywords) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesKeywords) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesKeywords) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesKeywords) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesKeywords) HasCharData() bool {
	return true
}

func (xo *CorePropertiesKeywords) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesKeywords) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesKeywords) HasChildren() bool {
	return false
}

func (xo *CorePropertiesKeywords) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesKeywords) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesKeywords) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesKeywords) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *CorePropertiesLastPrinted) Name() string {
	return CorePropertiesLastPrintedTagName
}

func (xo *CorePropertiesLastPrinted) NameSpace() string {
	return xo.nameSpace
}

func (xo *CorePropertiesLastPrinted) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *CorePropertiesLastPrinted) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *CorePropertiesLastPrinted) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *CorePropertiesLastPrinted) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *CorePropertiesLastPrinted) RemoveAttribute(name xml.Name) {
	var length int
	for i := 0; i < len(xo.attrs); i++ {
		if xo.attrs[i].Name == name {
			continue
		}

		xo.attrs[length] = xo.attrs[i]
		length += 1
	}

	xo.attrs = xo.attrs[:length]
}

func (xo *CorePropertiesLastPrinted) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *CorePropertiesLastPrinted) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *CorePropertiesLastPrinted) HasCharData() bool {
	return true
}

func (xo *CorePropertiesLastPrinted) CharData() string {
	return xo.charData
}

func (xo *CorePropertiesLastPrinted) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *CorePropertiesLastPrinted) HasChildren() bool {
	return false
}

func (xo *CorePropertiesLastPrinted) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *CorePropertiesLastPrinted) Child(name string) Element {
	return nil
}

func (xo *CorePropertiesLastPrinted) NewChild(name string) Element {
	return nil
}

func (xo *CorePropertiesLastPrinted) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
