package types

import (
	"encoding/xml"
)

type Workbook struct {
	nameSpace    string
	attrs        []*xml.Attr
	sheets       *WorkbookSheets
	definedNames *WorkbookDefinedNames
}

type WorkbookSheets struct {
	nameSpace string
	attrs     []*xml.Attr
	sheets    []*WorkbookSheetsSheet
}

type WorkbookSheetsSheet struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookDefinedNames struct {
	nameSpace    string
	attrs        []*xml.Attr
	definedNames []*WorkbookDefinedNamesDefinedName
}

type WorkbookDefinedNamesDefinedName struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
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

func (xo *Workbook) Name() string {
	return WorkbookTagName
}

func (xo *Workbook) NameSpace() string {
	return xo.nameSpace
}

func (xo *Workbook) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.sheets; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.definedNames; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Workbook) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Workbook) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Workbook) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Workbook) RemoveAttribute(name xml.Name) {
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

func (xo *Workbook) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Workbook) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Workbook) HasCharData() bool {
	return false
}

func (xo *Workbook) CharData() string {
	return ""
}

func (xo *Workbook) SetCharData(charData string) {
}

func (xo *Workbook) HasChildren() bool {
	return true
}

func (xo *Workbook) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookSheetsTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.sheets != nil {
			ch0 <- xo.sheets
		}
	}()

	name1 := WorkbookDefinedNamesTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.definedNames != nil {
			ch1 <- xo.definedNames
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *Workbook) Child(name string) Element {
	switch name {
	case WorkbookSheetsTagName:
		return xo.sheets
	case WorkbookDefinedNamesTagName:
		return xo.definedNames
	}

	return nil
}

func (xo *Workbook) NewChild(name string) Element {
	switch name {
	case WorkbookSheetsTagName:
		xo.sheets = &WorkbookSheets{}
		return xo.sheets
	case WorkbookDefinedNamesTagName:
		xo.definedNames = &WorkbookDefinedNames{}
		return xo.definedNames
	}

	return nil
}

func (xo *Workbook) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Workbook) Sheets() *WorkbookSheets {
	return xo.sheets
}

func (xo *Workbook) NewSheets() *WorkbookSheets {
	cxo := &WorkbookSheets{nameSpace: xo.nameSpace}
	xo.sheets = cxo
	return cxo
}

func (xo *Workbook) DeleteSheets() {
	xo.sheets = nil
}

func (xo *Workbook) DefinedNames() *WorkbookDefinedNames {
	return xo.definedNames
}

func (xo *Workbook) NewDefinedNames() *WorkbookDefinedNames {
	cxo := &WorkbookDefinedNames{nameSpace: xo.nameSpace}
	xo.definedNames = cxo
	return cxo
}

func (xo *Workbook) DeleteDefinedNames() {
	xo.definedNames = nil
}

func (xo *WorkbookSheets) Name() string {
	return WorkbookSheetsTagName
}

func (xo *WorkbookSheets) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookSheets) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.sheets {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookSheets) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookSheets) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookSheets) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookSheets) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookSheets) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookSheets) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookSheets) HasCharData() bool {
	return false
}

func (xo *WorkbookSheets) CharData() string {
	return ""
}

func (xo *WorkbookSheets) SetCharData(charData string) {
}

func (xo *WorkbookSheets) HasChildren() bool {
	return true
}

func (xo *WorkbookSheets) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookSheetsSheetTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.sheets {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookSheets) Child(name string) Element {
	switch name {
	case WorkbookSheetsSheetTagName:
		if len(xo.sheets) > 0 {
			return xo.sheets[0]
		}
	}

	return nil
}

func (xo *WorkbookSheets) NewChild(name string) Element {
	switch name {
	case WorkbookSheetsSheetTagName:
		cxo := &WorkbookSheetsSheet{}
		xo.sheets = append(xo.sheets, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookSheets) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookSheets) Sheets() []*WorkbookSheetsSheet {
	return xo.sheets
}

func (xo *WorkbookSheets) NewSheet() *WorkbookSheetsSheet {
	cxo := &WorkbookSheetsSheet{nameSpace: xo.nameSpace}
	xo.sheets = append(xo.sheets, cxo)
	return cxo
}

func (xo *WorkbookSheets) UpdateSheets(cxos []*WorkbookSheetsSheet) {
	xo.sheets = cxos
}

func (xo *WorkbookSheets) DeleteSheet(i int) {
	xo.sheets = append(xo.sheets[:i], xo.sheets[i+1:]...)
}

func (xo *WorkbookSheetsSheet) Name() string {
	return WorkbookSheetsSheetTagName
}

func (xo *WorkbookSheetsSheet) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookSheetsSheet) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookSheetsSheet) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookSheetsSheet) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookSheetsSheet) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookSheetsSheet) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookSheetsSheet) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookSheetsSheet) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookSheetsSheet) GetName() string {
	name := xml.Name{Local: WorkbookSheetsSheetNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSheetsSheet) SetName(value string) {
	name := xml.Name{Local: WorkbookSheetsSheetNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSheetsSheet) RemoveName() {
	name := xml.Name{Local: WorkbookSheetsSheetNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSheetsSheet) GetSheetId() string {
	name := xml.Name{Local: WorkbookSheetsSheetSheetIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSheetsSheet) SetSheetId(value string) {
	name := xml.Name{Local: WorkbookSheetsSheetSheetIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSheetsSheet) RemoveSheetId() {
	name := xml.Name{Local: WorkbookSheetsSheetSheetIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSheetsSheet) GetState() string {
	name := xml.Name{Local: WorkbookSheetsSheetStateAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSheetsSheet) SetState(value string) {
	name := xml.Name{Local: WorkbookSheetsSheetStateAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSheetsSheet) RemoveState() {
	name := xml.Name{Local: WorkbookSheetsSheetStateAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSheetsSheet) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorkbookSheetsSheetIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSheetsSheet) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorkbookSheetsSheetIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSheetsSheet) RemoveId(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: WorkbookSheetsSheetIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSheetsSheet) HasCharData() bool {
	return false
}

func (xo *WorkbookSheetsSheet) CharData() string {
	return ""
}

func (xo *WorkbookSheetsSheet) SetCharData(charData string) {
}

func (xo *WorkbookSheetsSheet) HasChildren() bool {
	return false
}

func (xo *WorkbookSheetsSheet) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookSheetsSheet) Child(name string) Element {
	return nil
}

func (xo *WorkbookSheetsSheet) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookSheetsSheet) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookDefinedNames) Name() string {
	return WorkbookDefinedNamesTagName
}

func (xo *WorkbookDefinedNames) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookDefinedNames) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.definedNames {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookDefinedNames) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookDefinedNames) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookDefinedNames) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookDefinedNames) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookDefinedNames) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookDefinedNames) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookDefinedNames) HasCharData() bool {
	return false
}

func (xo *WorkbookDefinedNames) CharData() string {
	return ""
}

func (xo *WorkbookDefinedNames) SetCharData(charData string) {
}

func (xo *WorkbookDefinedNames) HasChildren() bool {
	return true
}

func (xo *WorkbookDefinedNames) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookDefinedNamesDefinedNameTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.definedNames {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookDefinedNames) Child(name string) Element {
	switch name {
	case WorkbookDefinedNamesDefinedNameTagName:
		if len(xo.definedNames) > 0 {
			return xo.definedNames[0]
		}
	}

	return nil
}

func (xo *WorkbookDefinedNames) NewChild(name string) Element {
	switch name {
	case WorkbookDefinedNamesDefinedNameTagName:
		cxo := &WorkbookDefinedNamesDefinedName{}
		xo.definedNames = append(xo.definedNames, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookDefinedNames) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookDefinedNames) DefinedNames() []*WorkbookDefinedNamesDefinedName {
	return xo.definedNames
}

func (xo *WorkbookDefinedNames) NewDefinedName() *WorkbookDefinedNamesDefinedName {
	cxo := &WorkbookDefinedNamesDefinedName{nameSpace: xo.nameSpace}
	xo.definedNames = append(xo.definedNames, cxo)
	return cxo
}

func (xo *WorkbookDefinedNames) UpdateDefinedNames(cxos []*WorkbookDefinedNamesDefinedName) {
	xo.definedNames = cxos
}

func (xo *WorkbookDefinedNames) DeleteDefinedName(i int) {
	xo.definedNames = append(xo.definedNames[:i], xo.definedNames[i+1:]...)
}

func (xo *WorkbookDefinedNamesDefinedName) Name() string {
	return WorkbookDefinedNamesDefinedNameTagName
}

func (xo *WorkbookDefinedNamesDefinedName) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookDefinedNamesDefinedName) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookDefinedNamesDefinedName) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookDefinedNamesDefinedName) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookDefinedNamesDefinedName) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookDefinedNamesDefinedName) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookDefinedNamesDefinedName) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookDefinedNamesDefinedName) GetName() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetName(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveName() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetComment() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameCommentAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetComment(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameCommentAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveComment() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameCommentAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetCustomMenu() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameCustomMenuAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetCustomMenu(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameCustomMenuAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveCustomMenu() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameCustomMenuAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetDescription() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameDescriptionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetDescription(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameDescriptionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveDescription() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameDescriptionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetHelp() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameHelpAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetHelp(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameHelpAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveHelp() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameHelpAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetStatusBar() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameStatusBarAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetStatusBar(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameStatusBarAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveStatusBar() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameStatusBarAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetLocalSheetId() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetLocalSheetId(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveLocalSheetId() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetHidden() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetHidden(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveHidden() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameHiddenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetFunction() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameFunctionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetFunction(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameFunctionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveFunction() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameFunctionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetVbProcedure() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameVbProcedureAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetVbProcedure(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameVbProcedureAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveVbProcedure() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameVbProcedureAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetXlm() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameXlmAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetXlm(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameXlmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveXlm() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameXlmAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetFunctionGroupId() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetFunctionGroupId(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveFunctionGroupId() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetShortcutKey() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameShortcutKeyAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetShortcutKey(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameShortcutKeyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveShortcutKey() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameShortcutKeyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetPublishToServer() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNamePublishToServerAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetPublishToServer(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNamePublishToServerAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemovePublishToServer() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNamePublishToServerAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) GetWorkbookParameter() string {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) SetWorkbookParameter(value string) {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookDefinedNamesDefinedName) RemoveWorkbookParameter() {
	name := xml.Name{Local: WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookDefinedNamesDefinedName) HasCharData() bool {
	return true
}

func (xo *WorkbookDefinedNamesDefinedName) CharData() string {
	return xo.charData
}

func (xo *WorkbookDefinedNamesDefinedName) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *WorkbookDefinedNamesDefinedName) HasChildren() bool {
	return false
}

func (xo *WorkbookDefinedNamesDefinedName) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookDefinedNamesDefinedName) Child(name string) Element {
	return nil
}

func (xo *WorkbookDefinedNamesDefinedName) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookDefinedNamesDefinedName) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
