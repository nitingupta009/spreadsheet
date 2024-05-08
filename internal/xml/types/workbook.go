package types

import (
	"encoding/xml"
	"io"
)

type Workbook struct {
	XMLName      xml.Name              `xml:"workbook"`
	Attrs        []*xml.Attr           `xml:",any,attr"`
	Sheets       *WorkbookSheets       `xml:"sheets"`
	DefinedNames *WorkbookDefinedNames `xml:"definedNames"`
}

type WorkbookSheets struct {
	XMLName xml.Name               `xml:"sheets"`
	Attrs   []*xml.Attr            `xml:",any,attr"`
	Sheets  []*WorkbookSheetsSheet `xml:"sheet"`
}

type WorkbookSheetsSheet struct {
	XMLName xml.Name    `xml:"sheet"`
	Attrs   []*xml.Attr `xml:",any,attr"`
}

type WorkbookDefinedNames struct {
	XMLName      xml.Name                           `xml:"definedNames"`
	Attrs        []*xml.Attr                        `xml:",any,attr"`
	DefinedNames []*WorkbookDefinedNamesDefinedName `xml:"definedName"`
}

type WorkbookDefinedNamesDefinedName struct {
	XMLName xml.Name    `xml:"definedName"`
	Attrs   []*xml.Attr `xml:",any,attr"`
}

const (
	WorkbookTagName                                          = "workbook"
	WorkbookSheetsTagName                                    = "sheets"
	WorkbookSheetsSheetTagName                               = "sheet"
	WorkbookSheetsSheetNameAttrName                          = "name"
	WorkbookSheetsSheetSheetIdAttrName                       = "sheetId"
	WorkbookSheetsSheetStateAttrName                         = "state"
	WorkbookSheetsSheetStateVisible                          = "visible"
	WorkbookSheetsSheetStateHidden                           = "hidden"
	WorkbookSheetsSheetStateVeryHidden                       = "veryHidden"
	WorkbookSheetsSheetIdAttrName                            = "id"
	WorkbookDefinedNamesTagName                              = "definedNames"
	WorkbookDefinedNamesDefinedNameTagName                   = "definedName"
	WorkbookDefinedNamesDefinedNameNameAttrName              = "name"
	WorkbookDefinedNamesDefinedNameCommentAttrName           = "comment"
	WorkbookDefinedNamesDefinedNameCustomMenuAttrName        = "customMenu"
	WorkbookDefinedNamesDefinedNameDescriptionAttrName       = "description"
	WorkbookDefinedNamesDefinedNameHelpAttrName              = "help"
	WorkbookDefinedNamesDefinedNameStatusBarAttrName         = "statusBar"
	WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName      = "localSheetId"
	WorkbookDefinedNamesDefinedNameHiddenAttrName            = "hidden"
	WorkbookDefinedNamesDefinedNameFunctionAttrName          = "function"
	WorkbookDefinedNamesDefinedNameVbProcedureAttrName       = "vbProcedure"
	WorkbookDefinedNamesDefinedNameXlmAttrName               = "xlm"
	WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName   = "functionGroupId"
	WorkbookDefinedNamesDefinedNameShortcutKeyAttrName       = "shortcutKey"
	WorkbookDefinedNamesDefinedNamePublishToServerAttrName   = "publishToServer"
	WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName = "workbookParameter"
)

func NewWorkbook(nameSpace string, setXMLNSAttr bool) *Workbook {
	obj := &Workbook{XMLName: xml.Name{Space: nameSpace, Local: WorkbookTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *Workbook) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *Workbook) Name() xml.Name {
	return obj.XMLName
}

func (obj *Workbook) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *Workbook) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *Workbook) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *Workbook) HasCharData() bool {
	return false
}

func (obj *Workbook) CharData() string {
	return ""
}

func (obj *Workbook) HasChildren() bool {
	return true
}

func (obj *Workbook) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: obj.XMLName.Space, Local: WorkbookSheetsTagName},
		xml.Name{Space: obj.XMLName.Space, Local: WorkbookDefinedNamesTagName},
	}
}

func (obj *Workbook) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		if obj.Sheets != nil {
			ch <- obj.Sheets
		}
		if obj.DefinedNames != nil {
			ch <- obj.DefinedNames
		}
		close(ch)
	}()

	return ch
}

func (obj *Workbook) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	case WorkbookSheetsTagName:
		go func() {
			if obj.Sheets != nil {
				ch <- obj.Sheets
			}

			close(ch)
		}()

	case WorkbookDefinedNamesTagName:
		go func() {
			if obj.DefinedNames != nil {
				ch <- obj.DefinedNames
			}

			close(ch)
		}()

	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func NewWorkbookSheets(nameSpace string, setXMLNSAttr bool) *WorkbookSheets {
	obj := &WorkbookSheets{XMLName: xml.Name{Space: nameSpace, Local: WorkbookSheetsTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *WorkbookSheets) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *WorkbookSheets) Name() xml.Name {
	return obj.XMLName
}

func (obj *WorkbookSheets) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *WorkbookSheets) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *WorkbookSheets) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *WorkbookSheets) HasCharData() bool {
	return false
}

func (obj *WorkbookSheets) CharData() string {
	return ""
}

func (obj *WorkbookSheets) HasChildren() bool {
	return true
}

func (obj *WorkbookSheets) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: obj.XMLName.Space, Local: WorkbookSheetsSheetTagName},
	}
}

func (obj *WorkbookSheets) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cObj := range obj.Sheets {
			ch <- cObj
		}

		close(ch)
	}()

	return ch
}

func (obj *WorkbookSheets) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	case WorkbookSheetsSheetTagName:
		go func() {
			for _, cObj := range obj.Sheets {
				ch <- cObj
			}

			close(ch)
		}()

	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func NewWorkbookSheetsSheet(nameSpace string, setXMLNSAttr bool) *WorkbookSheetsSheet {
	obj := &WorkbookSheetsSheet{XMLName: xml.Name{Space: nameSpace, Local: WorkbookSheetsSheetTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *WorkbookSheetsSheet) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *WorkbookSheetsSheet) Name() xml.Name {
	return obj.XMLName
}

func (obj *WorkbookSheetsSheet) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *WorkbookSheetsSheet) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *WorkbookSheetsSheet) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *WorkbookSheetsSheet) GetName() string {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetNameAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookSheetsSheet) SetName(value string) {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetNameAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookSheetsSheet) GetSheetId() string {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetSheetIdAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookSheetsSheet) SetSheetId(value string) {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetSheetIdAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookSheetsSheet) GetState() string {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetStateAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookSheetsSheet) SetState(value string) {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetStateAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookSheetsSheet) GetId() string {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetIdAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookSheetsSheet) SetId(value string) {
	name := xml.Name{Space: "", Local: WorkbookSheetsSheetIdAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookSheetsSheet) HasCharData() bool {
	return false
}

func (obj *WorkbookSheetsSheet) CharData() string {
	return ""
}

func (obj *WorkbookSheetsSheet) HasChildren() bool {
	return false
}

func (obj *WorkbookSheetsSheet) ChildrenNames() []xml.Name {
	return []xml.Name{}
}

func (obj *WorkbookSheetsSheet) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (obj *WorkbookSheetsSheet) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func NewWorkbookDefinedNames(nameSpace string, setXMLNSAttr bool) *WorkbookDefinedNames {
	obj := &WorkbookDefinedNames{XMLName: xml.Name{Space: nameSpace, Local: WorkbookDefinedNamesTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *WorkbookDefinedNames) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *WorkbookDefinedNames) Name() xml.Name {
	return obj.XMLName
}

func (obj *WorkbookDefinedNames) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *WorkbookDefinedNames) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *WorkbookDefinedNames) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *WorkbookDefinedNames) HasCharData() bool {
	return false
}

func (obj *WorkbookDefinedNames) CharData() string {
	return ""
}

func (obj *WorkbookDefinedNames) HasChildren() bool {
	return true
}

func (obj *WorkbookDefinedNames) ChildrenNames() []xml.Name {
	return []xml.Name{
		xml.Name{Space: obj.XMLName.Space, Local: WorkbookDefinedNamesDefinedNameTagName},
	}
}

func (obj *WorkbookDefinedNames) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		for _, cObj := range obj.DefinedNames {
			ch <- cObj
		}

		close(ch)
	}()

	return ch
}

func (obj *WorkbookDefinedNames) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	case WorkbookDefinedNamesDefinedNameTagName:
		go func() {
			for _, cObj := range obj.DefinedNames {
				ch <- cObj
			}

			close(ch)
		}()

	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}

func NewWorkbookDefinedNamesDefinedName(nameSpace string, setXMLNSAttr bool) *WorkbookDefinedNamesDefinedName {
	obj := &WorkbookDefinedNamesDefinedName{XMLName: xml.Name{Space: nameSpace, Local: WorkbookDefinedNamesDefinedNameTagName}}
	if setXMLNSAttr {
		nsAttr := &xml.Attr{Name: xml.Name{Space: "", Local: XMLNSAttrName}, Value: nameSpace}
		obj.Attrs = []*xml.Attr{nsAttr}
	}

	return obj
}

func (obj *WorkbookDefinedNamesDefinedName) Decode(r io.Reader) error {
	return xml.NewDecoder(r).Decode(obj)
}

func (obj *WorkbookDefinedNamesDefinedName) Name() xml.Name {
	return obj.XMLName
}

func (obj *WorkbookDefinedNamesDefinedName) Attributes() []*xml.Attr {
	return obj.Attrs
}

func (obj *WorkbookDefinedNamesDefinedName) GetAttribute(name xml.Name) (string, bool) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			return attr.Value, true
		}
	}

	return "", false
}

func (obj *WorkbookDefinedNamesDefinedName) SetAttribute(name xml.Name, value string) {
	for _, attr := range obj.Attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	obj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})
}

func (obj *WorkbookDefinedNamesDefinedName) GetName() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameNameAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetName(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameNameAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetComment() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameCommentAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetComment(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameCommentAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetCustomMenu() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameCustomMenuAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetCustomMenu(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameCustomMenuAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetDescription() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameDescriptionAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetDescription(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameDescriptionAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetHelp() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameHelpAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetHelp(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameHelpAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetStatusBar() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameStatusBarAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetStatusBar(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameStatusBarAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetLocalSheetId() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetLocalSheetId(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetHidden() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameHiddenAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetHidden(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameHiddenAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetFunction() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameFunctionAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetFunction(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameFunctionAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetVbProcedure() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameVbProcedureAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetVbProcedure(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameVbProcedureAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetXlm() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameXlmAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetXlm(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameXlmAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetFunctionGroupId() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetFunctionGroupId(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetShortcutKey() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameShortcutKeyAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetShortcutKey(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameShortcutKeyAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetPublishToServer() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNamePublishToServerAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetPublishToServer(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNamePublishToServerAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) GetWorkbookParameter() string {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName}
	if value, ok := obj.GetAttribute(name); ok {
		return value
	}

	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) SetWorkbookParameter(value string) {
	name := xml.Name{Space: "", Local: WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName}
	obj.SetAttribute(name, value)
}

func (obj *WorkbookDefinedNamesDefinedName) HasCharData() bool {
	return false
}

func (obj *WorkbookDefinedNamesDefinedName) CharData() string {
	return ""
}

func (obj *WorkbookDefinedNamesDefinedName) HasChildren() bool {
	return false
}

func (obj *WorkbookDefinedNamesDefinedName) ChildrenNames() []xml.Name {
	return []xml.Name{}
}

func (obj *WorkbookDefinedNamesDefinedName) StreamChildren() <-chan Element {
	ch := make(chan Element)
	go func() {
		close(ch)
	}()

	return ch
}

func (obj *WorkbookDefinedNamesDefinedName) StreamChildrenWithName(name xml.Name) <-chan Element {
	ch := make(chan Element)
	switch name.Local {
	default:
		go func() {
			close(ch)
		}()
	}

	return ch
}
