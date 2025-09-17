package types

import (
	"encoding/xml"
)

type Workbook struct {
	nameSpace           string
	attrs               []*xml.Attr
	fileVersion         *WorkbookFileVersion
	fileSharing         *WorkbookFileSharing
	workbookPr          *WorkbookWorkbookPr
	workbookProtection  *WorkbookWorkbookProtection
	bookViews           *WorkbookBookViews
	sheets              *WorkbookSheets
	functionGroups      *WorkbookFunctionGroups
	externalReferences  *WorkbookExternalReferences
	definedNames        *WorkbookDefinedNames
	calcPr              *WorkbookCalcPr
	oleSize             *WorkbookOleSize
	customWorkbookViews *WorkbookCustomWorkbookViews
	pivotCaches         *WorkbookPivotCaches
	smartTagPr          *WorkbookSmartTagPr
	smartTagTypes       *WorkbookSmartTagTypes
	webPublishing       *WorkbookWebPublishing
	fileRecoveryPr      *WorkbookFileRecoveryPr
	webPublishObjects   *WorkbookWebPublishObjects
	extLst              *ExtLst
}

type WorkbookFileVersion struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookFileSharing struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookWorkbookPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookWorkbookProtection struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookBookViews struct {
	nameSpace     string
	attrs         []*xml.Attr
	workbookViews []*WorkbookBookViewsWorkbookView
}

type WorkbookBookViewsWorkbookView struct {
	nameSpace string
	attrs     []*xml.Attr
	extLst    *ExtLst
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

type WorkbookFunctionGroups struct {
	nameSpace      string
	attrs          []*xml.Attr
	functionGroups []*WorkbookFunctionGroupsFunctionGroup
}

type WorkbookFunctionGroupsFunctionGroup struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookExternalReferences struct {
	nameSpace          string
	attrs              []*xml.Attr
	externalReferences []*WorkbookExternalReferencesExternalReference
}

type WorkbookExternalReferencesExternalReference struct {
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

type WorkbookCalcPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookOleSize struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookCustomWorkbookViews struct {
	nameSpace           string
	attrs               []*xml.Attr
	customWorkbookViews []*WorkbookCustomWorkbookViewsCustomWorkbookView
}

type WorkbookCustomWorkbookViewsCustomWorkbookView struct {
	nameSpace string
	attrs     []*xml.Attr
	extLst    *ExtLst
}

type WorkbookPivotCaches struct {
	nameSpace   string
	attrs       []*xml.Attr
	pivotCaches []*WorkbookPivotCachesPivotCache
}

type WorkbookPivotCachesPivotCache struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookSmartTagPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookSmartTagTypes struct {
	nameSpace     string
	attrs         []*xml.Attr
	smartTagTypes []*WorkbookSmartTagTypesSmartTagType
}

type WorkbookSmartTagTypesSmartTagType struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookWebPublishing struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookFileRecoveryPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorkbookWebPublishObjects struct {
	nameSpace         string
	attrs             []*xml.Attr
	webPublishObjects []*WorkbookWebPublishObjectsWebPublishObject
}

type WorkbookWebPublishObjectsWebPublishObject struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	WorkbookTagName                                                           = "workbook"
	WorkbookFileVersionTagName                                                = "fileVersion"
	WorkbookFileVersionAppNameAttrName                                        = "appName"
	WorkbookFileVersionLastEditedAttrName                                     = "lastEdited"
	WorkbookFileVersionLowestEditedAttrName                                   = "lowestEdited"
	WorkbookFileVersionRupBuildAttrName                                       = "rupBuild"
	WorkbookFileVersionCodeNameAttrName                                       = "codeName"
	WorkbookFileSharingTagName                                                = "fileSharing"
	WorkbookFileSharingReadOnlyRecommendedAttrName                            = "readOnlyRecommended"
	WorkbookFileSharingUserNameAttrName                                       = "userName"
	WorkbookFileSharingReservationPasswordAttrName                            = "reservationPassword"
	WorkbookWorkbookPrTagName                                                 = "workbookPr"
	WorkbookWorkbookPrDate1904AttrName                                        = "date1904"
	WorkbookWorkbookPrShowObjectsAttrName                                     = "showObjects"
	WorkbookWorkbookPrShowBorderUnselectedTablesAttrName                      = "showBorderUnselectedTables"
	WorkbookWorkbookPrFilterPrivacyAttrName                                   = "filterPrivacy"
	WorkbookWorkbookPrPromptedSolutionsAttrName                               = "promptedSolutions"
	WorkbookWorkbookPrShowInkAnnotationAttrName                               = "showInkAnnotation"
	WorkbookWorkbookPrBackupFileAttrName                                      = "backupFile"
	WorkbookWorkbookPrSaveExternalLinkValuesAttrName                          = "saveExternalLinkValues"
	WorkbookWorkbookPrUpdateLinksAttrName                                     = "updateLinks"
	WorkbookWorkbookPrCodeNameAttrName                                        = "codeName"
	WorkbookWorkbookPrHidePivotFieldListAttrName                              = "hidePivotFieldList"
	WorkbookWorkbookPrShowPivotChartFilterAttrName                            = "showPivotChartFilter"
	WorkbookWorkbookPrAllowRefreshQueryAttrName                               = "allowRefreshQuery"
	WorkbookWorkbookPrPublishItemsAttrName                                    = "publishItems"
	WorkbookWorkbookPrCheckCompatibilityAttrName                              = "checkCompatibility"
	WorkbookWorkbookPrAutoCompressPicturesAttrName                            = "autoCompressPictures"
	WorkbookWorkbookPrRefreshAllConnectionsAttrName                           = "refreshAllConnections"
	WorkbookWorkbookPrDefaultThemeVersionAttrName                             = "defaultThemeVersion"
	WorkbookWorkbookProtectionTagName                                         = "workbookProtection"
	WorkbookWorkbookProtectionWorkbookPasswordAttrName                        = "workbookPassword"
	WorkbookWorkbookProtectionRevisionsPasswordAttrName                       = "revisionsPassword"
	WorkbookWorkbookProtectionLockStructureAttrName                           = "lockStructure"
	WorkbookWorkbookProtectionLockWindowsAttrName                             = "lockWindows"
	WorkbookWorkbookProtectionLockRevisionAttrName                            = "lockRevision"
	WorkbookBookViewsTagName                                                  = "bookViews"
	WorkbookBookViewsWorkbookViewTagName                                      = "workbookView"
	WorkbookBookViewsWorkbookViewVisibilityAttrName                           = "visibility"
	WorkbookBookViewsWorkbookViewMinimizedAttrName                            = "minimized"
	WorkbookBookViewsWorkbookViewShowHorizontalScrollAttrName                 = "showHorizontalScroll"
	WorkbookBookViewsWorkbookViewShowVerticalScrollAttrName                   = "showVerticalScroll"
	WorkbookBookViewsWorkbookViewShowSheetTabsAttrName                        = "showSheetTabs"
	WorkbookBookViewsWorkbookViewXWindowAttrName                              = "xWindow"
	WorkbookBookViewsWorkbookViewYWindowAttrName                              = "yWindow"
	WorkbookBookViewsWorkbookViewWindowWidthAttrName                          = "windowWidth"
	WorkbookBookViewsWorkbookViewWindowHeightAttrName                         = "windowHeight"
	WorkbookBookViewsWorkbookViewTabRatioAttrName                             = "tabRatio"
	WorkbookBookViewsWorkbookViewFirstSheetAttrName                           = "firstSheet"
	WorkbookBookViewsWorkbookViewActiveTabAttrName                            = "activeTab"
	WorkbookBookViewsWorkbookViewAutoFilterDateGroupingAttrName               = "autoFilterDateGrouping"
	WorkbookSheetsTagName                                                     = "sheets"
	WorkbookSheetsSheetTagName                                                = "sheet"
	WorkbookSheetsSheetNameAttrName                                           = "name"
	WorkbookSheetsSheetSheetIdAttrName                                        = "sheetId"
	WorkbookSheetsSheetStateAttrName                                          = "state"
	WorkbookSheetsSheetIdAttrName                                             = "id"
	WorkbookFunctionGroupsTagName                                             = "functionGroups"
	WorkbookFunctionGroupsBuiltInGroupCountAttrName                           = "builtInGroupCount"
	WorkbookFunctionGroupsFunctionGroupTagName                                = "functionGroup"
	WorkbookFunctionGroupsFunctionGroupNameAttrName                           = "name"
	WorkbookExternalReferencesTagName                                         = "externalReferences"
	WorkbookExternalReferencesExternalReferenceTagName                        = "externalReference"
	WorkbookExternalReferencesExternalReferenceIdAttrName                     = "id"
	WorkbookDefinedNamesTagName                                               = "definedNames"
	WorkbookDefinedNamesDefinedNameTagName                                    = "definedName"
	WorkbookDefinedNamesDefinedNameNameAttrName                               = "name"
	WorkbookDefinedNamesDefinedNameCommentAttrName                            = "comment"
	WorkbookDefinedNamesDefinedNameCustomMenuAttrName                         = "customMenu"
	WorkbookDefinedNamesDefinedNameDescriptionAttrName                        = "description"
	WorkbookDefinedNamesDefinedNameHelpAttrName                               = "help"
	WorkbookDefinedNamesDefinedNameStatusBarAttrName                          = "statusBar"
	WorkbookDefinedNamesDefinedNameLocalSheetIdAttrName                       = "localSheetId"
	WorkbookDefinedNamesDefinedNameHiddenAttrName                             = "hidden"
	WorkbookDefinedNamesDefinedNameFunctionAttrName                           = "function"
	WorkbookDefinedNamesDefinedNameVbProcedureAttrName                        = "vbProcedure"
	WorkbookDefinedNamesDefinedNameXlmAttrName                                = "xlm"
	WorkbookDefinedNamesDefinedNameFunctionGroupIdAttrName                    = "functionGroupId"
	WorkbookDefinedNamesDefinedNameShortcutKeyAttrName                        = "shortcutKey"
	WorkbookDefinedNamesDefinedNamePublishToServerAttrName                    = "publishToServer"
	WorkbookDefinedNamesDefinedNameWorkbookParameterAttrName                  = "workbookParameter"
	WorkbookCalcPrTagName                                                     = "calcPr"
	WorkbookCalcPrCalcIdAttrName                                              = "calcId"
	WorkbookCalcPrCalcModeAttrName                                            = "calcMode"
	WorkbookCalcPrFullCalcOnLoadAttrName                                      = "fullCalcOnLoad"
	WorkbookCalcPrRefModeAttrName                                             = "refMode"
	WorkbookCalcPrIterateAttrName                                             = "iterate"
	WorkbookCalcPrIterateCountAttrName                                        = "iterateCount"
	WorkbookCalcPrIterateDeltaAttrName                                        = "iterateDelta"
	WorkbookCalcPrFullPrecisionAttrName                                       = "fullPrecision"
	WorkbookCalcPrCalcCompletedAttrName                                       = "calcCompleted"
	WorkbookCalcPrCalcOnSaveAttrName                                          = "calcOnSave"
	WorkbookCalcPrConcurrentCalcAttrName                                      = "concurrentCalc"
	WorkbookCalcPrConcurrentManualCountAttrName                               = "concurrentManualCount"
	WorkbookCalcPrForceFullCalcAttrName                                       = "forceFullCalc"
	WorkbookOleSizeTagName                                                    = "oleSize"
	WorkbookOleSizeRefAttrName                                                = "ref"
	WorkbookCustomWorkbookViewsTagName                                        = "customWorkbookViews"
	WorkbookCustomWorkbookViewsCustomWorkbookViewTagName                      = "customWorkbookView"
	WorkbookCustomWorkbookViewsCustomWorkbookViewNameAttrName                 = "name"
	WorkbookCustomWorkbookViewsCustomWorkbookViewGuidAttrName                 = "guid"
	WorkbookCustomWorkbookViewsCustomWorkbookViewAutoUpdateAttrName           = "autoUpdate"
	WorkbookCustomWorkbookViewsCustomWorkbookViewMergeIntervalAttrName        = "mergeInterval"
	WorkbookCustomWorkbookViewsCustomWorkbookViewChangesSavedWinAttrName      = "changesSavedWin"
	WorkbookCustomWorkbookViewsCustomWorkbookViewOnlySyncAttrName             = "onlySync"
	WorkbookCustomWorkbookViewsCustomWorkbookViewPersonalViewAttrName         = "personalView"
	WorkbookCustomWorkbookViewsCustomWorkbookViewIncludePrintSettingsAttrName = "includePrintSettings"
	WorkbookCustomWorkbookViewsCustomWorkbookViewIncludeHiddenRowColAttrName  = "includeHiddenRowCol"
	WorkbookCustomWorkbookViewsCustomWorkbookViewMaximizedAttrName            = "maximized"
	WorkbookCustomWorkbookViewsCustomWorkbookViewMinimizedAttrName            = "minimized"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowHorizontalScrollAttrName = "showHorizontalScroll"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowVerticalScrollAttrName   = "showVerticalScroll"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowSheetTabsAttrName        = "showSheetTabs"
	WorkbookCustomWorkbookViewsCustomWorkbookViewXWindowAttrName              = "xWindow"
	WorkbookCustomWorkbookViewsCustomWorkbookViewYWindowAttrName              = "yWindow"
	WorkbookCustomWorkbookViewsCustomWorkbookViewWindowWidthAttrName          = "windowWidth"
	WorkbookCustomWorkbookViewsCustomWorkbookViewWindowHeightAttrName         = "windowHeight"
	WorkbookCustomWorkbookViewsCustomWorkbookViewTabRatioAttrName             = "tabRatio"
	WorkbookCustomWorkbookViewsCustomWorkbookViewActiveSheetIdAttrName        = "activeSheetId"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowFormulaBarAttrName       = "showFormulaBar"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowStatusbarAttrName        = "showStatusbar"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowCommentsAttrName         = "showComments"
	WorkbookCustomWorkbookViewsCustomWorkbookViewShowObjectsAttrName          = "showObjects"
	WorkbookPivotCachesTagName                                                = "pivotCaches"
	WorkbookPivotCachesPivotCacheTagName                                      = "pivotCache"
	WorkbookPivotCachesPivotCacheCacheIdAttrName                              = "cacheId"
	WorkbookPivotCachesPivotCacheIdAttrName                                   = "id"
	WorkbookSmartTagPrTagName                                                 = "smartTagPr"
	WorkbookSmartTagPrEmbedAttrName                                           = "embed"
	WorkbookSmartTagPrShowAttrName                                            = "show"
	WorkbookSmartTagTypesTagName                                              = "smartTagTypes"
	WorkbookSmartTagTypesSmartTagTypeTagName                                  = "smartTagType"
	WorkbookSmartTagTypesSmartTagTypeNamespaceUriAttrName                     = "namespaceUri"
	WorkbookSmartTagTypesSmartTagTypeNameAttrName                             = "name"
	WorkbookSmartTagTypesSmartTagTypeUrlAttrName                              = "url"
	WorkbookWebPublishingTagName                                              = "webPublishing"
	WorkbookWebPublishingCssAttrName                                          = "css"
	WorkbookWebPublishingThicketAttrName                                      = "thicket"
	WorkbookWebPublishingLongFileNamesAttrName                                = "longFileNames"
	WorkbookWebPublishingVmlAttrName                                          = "vml"
	WorkbookWebPublishingAllowPngAttrName                                     = "allowPng"
	WorkbookWebPublishingTargetScreenSizeAttrName                             = "targetScreenSize"
	WorkbookWebPublishingDpiAttrName                                          = "dpi"
	WorkbookWebPublishingCodePageAttrName                                     = "codePage"
	WorkbookFileRecoveryPrTagName                                             = "fileRecoveryPr"
	WorkbookFileRecoveryPrAutoRecoverAttrName                                 = "autoRecover"
	WorkbookFileRecoveryPrCrashSaveAttrName                                   = "crashSave"
	WorkbookFileRecoveryPrDataExtractLoadAttrName                             = "dataExtractLoad"
	WorkbookFileRecoveryPrRepairLoadAttrName                                  = "repairLoad"
	WorkbookWebPublishObjectsTagName                                          = "webPublishObjects"
	WorkbookWebPublishObjectsCountAttrName                                    = "count"
	WorkbookWebPublishObjectsWebPublishObjectTagName                          = "webPublishObject"
	WorkbookWebPublishObjectsWebPublishObjectIdAttrName                       = "id"
	WorkbookWebPublishObjectsWebPublishObjectDivIdAttrName                    = "divId"
	WorkbookWebPublishObjectsWebPublishObjectSourceObjectAttrName             = "sourceObject"
	WorkbookWebPublishObjectsWebPublishObjectDestinationFileAttrName          = "destinationFile"
	WorkbookWebPublishObjectsWebPublishObjectTitleAttrName                    = "title"
	WorkbookWebPublishObjectsWebPublishObjectAutoRepublishAttrName            = "autoRepublish"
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

	if cxo := xo.fileVersion; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fileSharing; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.workbookPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.workbookProtection; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.bookViews; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sheets; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.functionGroups; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.externalReferences; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.definedNames; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.calcPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.oleSize; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.customWorkbookViews; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.pivotCaches; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.smartTagPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.smartTagTypes; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.webPublishing; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.fileRecoveryPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.webPublishObjects; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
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
	name0 := WorkbookFileVersionTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.fileVersion != nil {
			ch0 <- xo.fileVersion
		}
	}()

	name1 := WorkbookFileSharingTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.fileSharing != nil {
			ch1 <- xo.fileSharing
		}
	}()

	name2 := WorkbookWorkbookPrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.workbookPr != nil {
			ch2 <- xo.workbookPr
		}
	}()

	name3 := WorkbookWorkbookProtectionTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.workbookProtection != nil {
			ch3 <- xo.workbookProtection
		}
	}()

	name4 := WorkbookBookViewsTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		if xo.bookViews != nil {
			ch4 <- xo.bookViews
		}
	}()

	name5 := WorkbookSheetsTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.sheets != nil {
			ch5 <- xo.sheets
		}
	}()

	name6 := WorkbookFunctionGroupsTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.functionGroups != nil {
			ch6 <- xo.functionGroups
		}
	}()

	name7 := WorkbookExternalReferencesTagName
	ch7 := make(chan Element)
	go func() {
		defer close(ch7)
		if xo.externalReferences != nil {
			ch7 <- xo.externalReferences
		}
	}()

	name8 := WorkbookDefinedNamesTagName
	ch8 := make(chan Element)
	go func() {
		defer close(ch8)
		if xo.definedNames != nil {
			ch8 <- xo.definedNames
		}
	}()

	name9 := WorkbookCalcPrTagName
	ch9 := make(chan Element)
	go func() {
		defer close(ch9)
		if xo.calcPr != nil {
			ch9 <- xo.calcPr
		}
	}()

	name10 := WorkbookOleSizeTagName
	ch10 := make(chan Element)
	go func() {
		defer close(ch10)
		if xo.oleSize != nil {
			ch10 <- xo.oleSize
		}
	}()

	name11 := WorkbookCustomWorkbookViewsTagName
	ch11 := make(chan Element)
	go func() {
		defer close(ch11)
		if xo.customWorkbookViews != nil {
			ch11 <- xo.customWorkbookViews
		}
	}()

	name12 := WorkbookPivotCachesTagName
	ch12 := make(chan Element)
	go func() {
		defer close(ch12)
		if xo.pivotCaches != nil {
			ch12 <- xo.pivotCaches
		}
	}()

	name13 := WorkbookSmartTagPrTagName
	ch13 := make(chan Element)
	go func() {
		defer close(ch13)
		if xo.smartTagPr != nil {
			ch13 <- xo.smartTagPr
		}
	}()

	name14 := WorkbookSmartTagTypesTagName
	ch14 := make(chan Element)
	go func() {
		defer close(ch14)
		if xo.smartTagTypes != nil {
			ch14 <- xo.smartTagTypes
		}
	}()

	name15 := WorkbookWebPublishingTagName
	ch15 := make(chan Element)
	go func() {
		defer close(ch15)
		if xo.webPublishing != nil {
			ch15 <- xo.webPublishing
		}
	}()

	name16 := WorkbookFileRecoveryPrTagName
	ch16 := make(chan Element)
	go func() {
		defer close(ch16)
		if xo.fileRecoveryPr != nil {
			ch16 <- xo.fileRecoveryPr
		}
	}()

	name17 := WorkbookWebPublishObjectsTagName
	ch17 := make(chan Element)
	go func() {
		defer close(ch17)
		if xo.webPublishObjects != nil {
			ch17 <- xo.webPublishObjects
		}
	}()

	name18 := ExtLstTagName
	ch18 := make(chan Element)
	go func() {
		defer close(ch18)
		if xo.extLst != nil {
			ch18 <- xo.extLst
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
		&NamedChannel{Name: name16, Channel: ch16},
		&NamedChannel{Name: name17, Channel: ch17},
		&NamedChannel{Name: name18, Channel: ch18},
	}
}

func (xo *Workbook) Child(name string) Element {
	switch name {
	case WorkbookFileVersionTagName:
		return xo.fileVersion
	case WorkbookFileSharingTagName:
		return xo.fileSharing
	case WorkbookWorkbookPrTagName:
		return xo.workbookPr
	case WorkbookWorkbookProtectionTagName:
		return xo.workbookProtection
	case WorkbookBookViewsTagName:
		return xo.bookViews
	case WorkbookSheetsTagName:
		return xo.sheets
	case WorkbookFunctionGroupsTagName:
		return xo.functionGroups
	case WorkbookExternalReferencesTagName:
		return xo.externalReferences
	case WorkbookDefinedNamesTagName:
		return xo.definedNames
	case WorkbookCalcPrTagName:
		return xo.calcPr
	case WorkbookOleSizeTagName:
		return xo.oleSize
	case WorkbookCustomWorkbookViewsTagName:
		return xo.customWorkbookViews
	case WorkbookPivotCachesTagName:
		return xo.pivotCaches
	case WorkbookSmartTagPrTagName:
		return xo.smartTagPr
	case WorkbookSmartTagTypesTagName:
		return xo.smartTagTypes
	case WorkbookWebPublishingTagName:
		return xo.webPublishing
	case WorkbookFileRecoveryPrTagName:
		return xo.fileRecoveryPr
	case WorkbookWebPublishObjectsTagName:
		return xo.webPublishObjects
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *Workbook) NewChild(name string) Element {
	switch name {
	case WorkbookFileVersionTagName:
		xo.fileVersion = &WorkbookFileVersion{}
		return xo.fileVersion
	case WorkbookFileSharingTagName:
		xo.fileSharing = &WorkbookFileSharing{}
		return xo.fileSharing
	case WorkbookWorkbookPrTagName:
		xo.workbookPr = &WorkbookWorkbookPr{}
		return xo.workbookPr
	case WorkbookWorkbookProtectionTagName:
		xo.workbookProtection = &WorkbookWorkbookProtection{}
		return xo.workbookProtection
	case WorkbookBookViewsTagName:
		xo.bookViews = &WorkbookBookViews{}
		return xo.bookViews
	case WorkbookSheetsTagName:
		xo.sheets = &WorkbookSheets{}
		return xo.sheets
	case WorkbookFunctionGroupsTagName:
		xo.functionGroups = &WorkbookFunctionGroups{}
		return xo.functionGroups
	case WorkbookExternalReferencesTagName:
		xo.externalReferences = &WorkbookExternalReferences{}
		return xo.externalReferences
	case WorkbookDefinedNamesTagName:
		xo.definedNames = &WorkbookDefinedNames{}
		return xo.definedNames
	case WorkbookCalcPrTagName:
		xo.calcPr = &WorkbookCalcPr{}
		return xo.calcPr
	case WorkbookOleSizeTagName:
		xo.oleSize = &WorkbookOleSize{}
		return xo.oleSize
	case WorkbookCustomWorkbookViewsTagName:
		xo.customWorkbookViews = &WorkbookCustomWorkbookViews{}
		return xo.customWorkbookViews
	case WorkbookPivotCachesTagName:
		xo.pivotCaches = &WorkbookPivotCaches{}
		return xo.pivotCaches
	case WorkbookSmartTagPrTagName:
		xo.smartTagPr = &WorkbookSmartTagPr{}
		return xo.smartTagPr
	case WorkbookSmartTagTypesTagName:
		xo.smartTagTypes = &WorkbookSmartTagTypes{}
		return xo.smartTagTypes
	case WorkbookWebPublishingTagName:
		xo.webPublishing = &WorkbookWebPublishing{}
		return xo.webPublishing
	case WorkbookFileRecoveryPrTagName:
		xo.fileRecoveryPr = &WorkbookFileRecoveryPr{}
		return xo.fileRecoveryPr
	case WorkbookWebPublishObjectsTagName:
		xo.webPublishObjects = &WorkbookWebPublishObjects{}
		return xo.webPublishObjects
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *Workbook) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Workbook) FileVersion() *WorkbookFileVersion {
	return xo.fileVersion
}

func (xo *Workbook) NewFileVersion() *WorkbookFileVersion {
	cxo := &WorkbookFileVersion{nameSpace: xo.nameSpace}
	xo.fileVersion = cxo
	return cxo
}

func (xo *Workbook) DeleteFileVersion() {
	xo.fileVersion = nil
}

func (xo *Workbook) FileSharing() *WorkbookFileSharing {
	return xo.fileSharing
}

func (xo *Workbook) NewFileSharing() *WorkbookFileSharing {
	cxo := &WorkbookFileSharing{nameSpace: xo.nameSpace}
	xo.fileSharing = cxo
	return cxo
}

func (xo *Workbook) DeleteFileSharing() {
	xo.fileSharing = nil
}

func (xo *Workbook) WorkbookPr() *WorkbookWorkbookPr {
	return xo.workbookPr
}

func (xo *Workbook) NewWorkbookPr() *WorkbookWorkbookPr {
	cxo := &WorkbookWorkbookPr{nameSpace: xo.nameSpace}
	xo.workbookPr = cxo
	return cxo
}

func (xo *Workbook) DeleteWorkbookPr() {
	xo.workbookPr = nil
}

func (xo *Workbook) WorkbookProtection() *WorkbookWorkbookProtection {
	return xo.workbookProtection
}

func (xo *Workbook) NewWorkbookProtection() *WorkbookWorkbookProtection {
	cxo := &WorkbookWorkbookProtection{nameSpace: xo.nameSpace}
	xo.workbookProtection = cxo
	return cxo
}

func (xo *Workbook) DeleteWorkbookProtection() {
	xo.workbookProtection = nil
}

func (xo *Workbook) BookViews() *WorkbookBookViews {
	return xo.bookViews
}

func (xo *Workbook) NewBookViews() *WorkbookBookViews {
	cxo := &WorkbookBookViews{nameSpace: xo.nameSpace}
	xo.bookViews = cxo
	return cxo
}

func (xo *Workbook) DeleteBookViews() {
	xo.bookViews = nil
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

func (xo *Workbook) FunctionGroups() *WorkbookFunctionGroups {
	return xo.functionGroups
}

func (xo *Workbook) NewFunctionGroups() *WorkbookFunctionGroups {
	cxo := &WorkbookFunctionGroups{nameSpace: xo.nameSpace}
	xo.functionGroups = cxo
	return cxo
}

func (xo *Workbook) DeleteFunctionGroups() {
	xo.functionGroups = nil
}

func (xo *Workbook) ExternalReferences() *WorkbookExternalReferences {
	return xo.externalReferences
}

func (xo *Workbook) NewExternalReferences() *WorkbookExternalReferences {
	cxo := &WorkbookExternalReferences{nameSpace: xo.nameSpace}
	xo.externalReferences = cxo
	return cxo
}

func (xo *Workbook) DeleteExternalReferences() {
	xo.externalReferences = nil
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

func (xo *Workbook) CalcPr() *WorkbookCalcPr {
	return xo.calcPr
}

func (xo *Workbook) NewCalcPr() *WorkbookCalcPr {
	cxo := &WorkbookCalcPr{nameSpace: xo.nameSpace}
	xo.calcPr = cxo
	return cxo
}

func (xo *Workbook) DeleteCalcPr() {
	xo.calcPr = nil
}

func (xo *Workbook) OleSize() *WorkbookOleSize {
	return xo.oleSize
}

func (xo *Workbook) NewOleSize() *WorkbookOleSize {
	cxo := &WorkbookOleSize{nameSpace: xo.nameSpace}
	xo.oleSize = cxo
	return cxo
}

func (xo *Workbook) DeleteOleSize() {
	xo.oleSize = nil
}

func (xo *Workbook) CustomWorkbookViews() *WorkbookCustomWorkbookViews {
	return xo.customWorkbookViews
}

func (xo *Workbook) NewCustomWorkbookViews() *WorkbookCustomWorkbookViews {
	cxo := &WorkbookCustomWorkbookViews{nameSpace: xo.nameSpace}
	xo.customWorkbookViews = cxo
	return cxo
}

func (xo *Workbook) DeleteCustomWorkbookViews() {
	xo.customWorkbookViews = nil
}

func (xo *Workbook) PivotCaches() *WorkbookPivotCaches {
	return xo.pivotCaches
}

func (xo *Workbook) NewPivotCaches() *WorkbookPivotCaches {
	cxo := &WorkbookPivotCaches{nameSpace: xo.nameSpace}
	xo.pivotCaches = cxo
	return cxo
}

func (xo *Workbook) DeletePivotCaches() {
	xo.pivotCaches = nil
}

func (xo *Workbook) SmartTagPr() *WorkbookSmartTagPr {
	return xo.smartTagPr
}

func (xo *Workbook) NewSmartTagPr() *WorkbookSmartTagPr {
	cxo := &WorkbookSmartTagPr{nameSpace: xo.nameSpace}
	xo.smartTagPr = cxo
	return cxo
}

func (xo *Workbook) DeleteSmartTagPr() {
	xo.smartTagPr = nil
}

func (xo *Workbook) SmartTagTypes() *WorkbookSmartTagTypes {
	return xo.smartTagTypes
}

func (xo *Workbook) NewSmartTagTypes() *WorkbookSmartTagTypes {
	cxo := &WorkbookSmartTagTypes{nameSpace: xo.nameSpace}
	xo.smartTagTypes = cxo
	return cxo
}

func (xo *Workbook) DeleteSmartTagTypes() {
	xo.smartTagTypes = nil
}

func (xo *Workbook) WebPublishing() *WorkbookWebPublishing {
	return xo.webPublishing
}

func (xo *Workbook) NewWebPublishing() *WorkbookWebPublishing {
	cxo := &WorkbookWebPublishing{nameSpace: xo.nameSpace}
	xo.webPublishing = cxo
	return cxo
}

func (xo *Workbook) DeleteWebPublishing() {
	xo.webPublishing = nil
}

func (xo *Workbook) FileRecoveryPr() *WorkbookFileRecoveryPr {
	return xo.fileRecoveryPr
}

func (xo *Workbook) NewFileRecoveryPr() *WorkbookFileRecoveryPr {
	cxo := &WorkbookFileRecoveryPr{nameSpace: xo.nameSpace}
	xo.fileRecoveryPr = cxo
	return cxo
}

func (xo *Workbook) DeleteFileRecoveryPr() {
	xo.fileRecoveryPr = nil
}

func (xo *Workbook) WebPublishObjects() *WorkbookWebPublishObjects {
	return xo.webPublishObjects
}

func (xo *Workbook) NewWebPublishObjects() *WorkbookWebPublishObjects {
	cxo := &WorkbookWebPublishObjects{nameSpace: xo.nameSpace}
	xo.webPublishObjects = cxo
	return cxo
}

func (xo *Workbook) DeleteWebPublishObjects() {
	xo.webPublishObjects = nil
}

func (xo *Workbook) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *Workbook) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *Workbook) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorkbookFileVersion) Name() string {
	return WorkbookFileVersionTagName
}

func (xo *WorkbookFileVersion) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookFileVersion) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookFileVersion) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookFileVersion) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookFileVersion) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookFileVersion) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookFileVersion) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookFileVersion) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookFileVersion) GetAppName() string {
	name := xml.Name{Local: WorkbookFileVersionAppNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileVersion) SetAppName(value string) {
	name := xml.Name{Local: WorkbookFileVersionAppNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileVersion) RemoveAppName() {
	name := xml.Name{Local: WorkbookFileVersionAppNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileVersion) GetLastEdited() string {
	name := xml.Name{Local: WorkbookFileVersionLastEditedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileVersion) SetLastEdited(value string) {
	name := xml.Name{Local: WorkbookFileVersionLastEditedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileVersion) RemoveLastEdited() {
	name := xml.Name{Local: WorkbookFileVersionLastEditedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileVersion) GetLowestEdited() string {
	name := xml.Name{Local: WorkbookFileVersionLowestEditedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileVersion) SetLowestEdited(value string) {
	name := xml.Name{Local: WorkbookFileVersionLowestEditedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileVersion) RemoveLowestEdited() {
	name := xml.Name{Local: WorkbookFileVersionLowestEditedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileVersion) GetRupBuild() string {
	name := xml.Name{Local: WorkbookFileVersionRupBuildAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileVersion) SetRupBuild(value string) {
	name := xml.Name{Local: WorkbookFileVersionRupBuildAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileVersion) RemoveRupBuild() {
	name := xml.Name{Local: WorkbookFileVersionRupBuildAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileVersion) GetCodeName() string {
	name := xml.Name{Local: WorkbookFileVersionCodeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileVersion) SetCodeName(value string) {
	name := xml.Name{Local: WorkbookFileVersionCodeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileVersion) RemoveCodeName() {
	name := xml.Name{Local: WorkbookFileVersionCodeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileVersion) HasCharData() bool {
	return false
}

func (xo *WorkbookFileVersion) CharData() string {
	return ""
}

func (xo *WorkbookFileVersion) SetCharData(charData string) {
}

func (xo *WorkbookFileVersion) HasChildren() bool {
	return false
}

func (xo *WorkbookFileVersion) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookFileVersion) Child(name string) Element {
	return nil
}

func (xo *WorkbookFileVersion) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookFileVersion) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookFileSharing) Name() string {
	return WorkbookFileSharingTagName
}

func (xo *WorkbookFileSharing) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookFileSharing) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookFileSharing) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookFileSharing) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookFileSharing) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookFileSharing) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookFileSharing) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookFileSharing) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookFileSharing) GetReadOnlyRecommended() string {
	name := xml.Name{Local: WorkbookFileSharingReadOnlyRecommendedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileSharing) SetReadOnlyRecommended(value string) {
	name := xml.Name{Local: WorkbookFileSharingReadOnlyRecommendedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileSharing) RemoveReadOnlyRecommended() {
	name := xml.Name{Local: WorkbookFileSharingReadOnlyRecommendedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileSharing) GetUserName() string {
	name := xml.Name{Local: WorkbookFileSharingUserNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileSharing) SetUserName(value string) {
	name := xml.Name{Local: WorkbookFileSharingUserNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileSharing) RemoveUserName() {
	name := xml.Name{Local: WorkbookFileSharingUserNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileSharing) GetReservationPassword() string {
	name := xml.Name{Local: WorkbookFileSharingReservationPasswordAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileSharing) SetReservationPassword(value string) {
	name := xml.Name{Local: WorkbookFileSharingReservationPasswordAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileSharing) RemoveReservationPassword() {
	name := xml.Name{Local: WorkbookFileSharingReservationPasswordAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileSharing) HasCharData() bool {
	return false
}

func (xo *WorkbookFileSharing) CharData() string {
	return ""
}

func (xo *WorkbookFileSharing) SetCharData(charData string) {
}

func (xo *WorkbookFileSharing) HasChildren() bool {
	return false
}

func (xo *WorkbookFileSharing) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookFileSharing) Child(name string) Element {
	return nil
}

func (xo *WorkbookFileSharing) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookFileSharing) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookWorkbookPr) Name() string {
	return WorkbookWorkbookPrTagName
}

func (xo *WorkbookWorkbookPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookWorkbookPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookWorkbookPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookWorkbookPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookWorkbookPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookWorkbookPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookWorkbookPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookWorkbookPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookWorkbookPr) GetDate1904() string {
	name := xml.Name{Local: WorkbookWorkbookPrDate1904AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetDate1904(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrDate1904AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveDate1904() {
	name := xml.Name{Local: WorkbookWorkbookPrDate1904AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetShowObjects() string {
	name := xml.Name{Local: WorkbookWorkbookPrShowObjectsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetShowObjects(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrShowObjectsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveShowObjects() {
	name := xml.Name{Local: WorkbookWorkbookPrShowObjectsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetShowBorderUnselectedTables() string {
	name := xml.Name{Local: WorkbookWorkbookPrShowBorderUnselectedTablesAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetShowBorderUnselectedTables(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrShowBorderUnselectedTablesAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveShowBorderUnselectedTables() {
	name := xml.Name{Local: WorkbookWorkbookPrShowBorderUnselectedTablesAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetFilterPrivacy() string {
	name := xml.Name{Local: WorkbookWorkbookPrFilterPrivacyAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetFilterPrivacy(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrFilterPrivacyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveFilterPrivacy() {
	name := xml.Name{Local: WorkbookWorkbookPrFilterPrivacyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetPromptedSolutions() string {
	name := xml.Name{Local: WorkbookWorkbookPrPromptedSolutionsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetPromptedSolutions(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrPromptedSolutionsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemovePromptedSolutions() {
	name := xml.Name{Local: WorkbookWorkbookPrPromptedSolutionsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetShowInkAnnotation() string {
	name := xml.Name{Local: WorkbookWorkbookPrShowInkAnnotationAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetShowInkAnnotation(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrShowInkAnnotationAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveShowInkAnnotation() {
	name := xml.Name{Local: WorkbookWorkbookPrShowInkAnnotationAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetBackupFile() string {
	name := xml.Name{Local: WorkbookWorkbookPrBackupFileAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetBackupFile(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrBackupFileAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveBackupFile() {
	name := xml.Name{Local: WorkbookWorkbookPrBackupFileAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetSaveExternalLinkValues() string {
	name := xml.Name{Local: WorkbookWorkbookPrSaveExternalLinkValuesAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetSaveExternalLinkValues(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrSaveExternalLinkValuesAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveSaveExternalLinkValues() {
	name := xml.Name{Local: WorkbookWorkbookPrSaveExternalLinkValuesAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetUpdateLinks() string {
	name := xml.Name{Local: WorkbookWorkbookPrUpdateLinksAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetUpdateLinks(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrUpdateLinksAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveUpdateLinks() {
	name := xml.Name{Local: WorkbookWorkbookPrUpdateLinksAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetCodeName() string {
	name := xml.Name{Local: WorkbookWorkbookPrCodeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetCodeName(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrCodeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveCodeName() {
	name := xml.Name{Local: WorkbookWorkbookPrCodeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetHidePivotFieldList() string {
	name := xml.Name{Local: WorkbookWorkbookPrHidePivotFieldListAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetHidePivotFieldList(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrHidePivotFieldListAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveHidePivotFieldList() {
	name := xml.Name{Local: WorkbookWorkbookPrHidePivotFieldListAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetShowPivotChartFilter() string {
	name := xml.Name{Local: WorkbookWorkbookPrShowPivotChartFilterAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetShowPivotChartFilter(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrShowPivotChartFilterAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveShowPivotChartFilter() {
	name := xml.Name{Local: WorkbookWorkbookPrShowPivotChartFilterAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetAllowRefreshQuery() string {
	name := xml.Name{Local: WorkbookWorkbookPrAllowRefreshQueryAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetAllowRefreshQuery(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrAllowRefreshQueryAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveAllowRefreshQuery() {
	name := xml.Name{Local: WorkbookWorkbookPrAllowRefreshQueryAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetPublishItems() string {
	name := xml.Name{Local: WorkbookWorkbookPrPublishItemsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetPublishItems(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrPublishItemsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemovePublishItems() {
	name := xml.Name{Local: WorkbookWorkbookPrPublishItemsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetCheckCompatibility() string {
	name := xml.Name{Local: WorkbookWorkbookPrCheckCompatibilityAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetCheckCompatibility(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrCheckCompatibilityAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveCheckCompatibility() {
	name := xml.Name{Local: WorkbookWorkbookPrCheckCompatibilityAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetAutoCompressPictures() string {
	name := xml.Name{Local: WorkbookWorkbookPrAutoCompressPicturesAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetAutoCompressPictures(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrAutoCompressPicturesAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveAutoCompressPictures() {
	name := xml.Name{Local: WorkbookWorkbookPrAutoCompressPicturesAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetRefreshAllConnections() string {
	name := xml.Name{Local: WorkbookWorkbookPrRefreshAllConnectionsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetRefreshAllConnections(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrRefreshAllConnectionsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveRefreshAllConnections() {
	name := xml.Name{Local: WorkbookWorkbookPrRefreshAllConnectionsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) GetDefaultThemeVersion() string {
	name := xml.Name{Local: WorkbookWorkbookPrDefaultThemeVersionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookPr) SetDefaultThemeVersion(value string) {
	name := xml.Name{Local: WorkbookWorkbookPrDefaultThemeVersionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookPr) RemoveDefaultThemeVersion() {
	name := xml.Name{Local: WorkbookWorkbookPrDefaultThemeVersionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookPr) HasCharData() bool {
	return false
}

func (xo *WorkbookWorkbookPr) CharData() string {
	return ""
}

func (xo *WorkbookWorkbookPr) SetCharData(charData string) {
}

func (xo *WorkbookWorkbookPr) HasChildren() bool {
	return false
}

func (xo *WorkbookWorkbookPr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookWorkbookPr) Child(name string) Element {
	return nil
}

func (xo *WorkbookWorkbookPr) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookWorkbookPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookWorkbookProtection) Name() string {
	return WorkbookWorkbookProtectionTagName
}

func (xo *WorkbookWorkbookProtection) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookWorkbookProtection) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookWorkbookProtection) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookWorkbookProtection) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookWorkbookProtection) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookWorkbookProtection) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookWorkbookProtection) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookWorkbookProtection) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookWorkbookProtection) GetWorkbookPassword() string {
	name := xml.Name{Local: WorkbookWorkbookProtectionWorkbookPasswordAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookProtection) SetWorkbookPassword(value string) {
	name := xml.Name{Local: WorkbookWorkbookProtectionWorkbookPasswordAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookProtection) RemoveWorkbookPassword() {
	name := xml.Name{Local: WorkbookWorkbookProtectionWorkbookPasswordAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookProtection) GetRevisionsPassword() string {
	name := xml.Name{Local: WorkbookWorkbookProtectionRevisionsPasswordAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookProtection) SetRevisionsPassword(value string) {
	name := xml.Name{Local: WorkbookWorkbookProtectionRevisionsPasswordAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookProtection) RemoveRevisionsPassword() {
	name := xml.Name{Local: WorkbookWorkbookProtectionRevisionsPasswordAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookProtection) GetLockStructure() string {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockStructureAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookProtection) SetLockStructure(value string) {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockStructureAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookProtection) RemoveLockStructure() {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockStructureAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookProtection) GetLockWindows() string {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockWindowsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookProtection) SetLockWindows(value string) {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockWindowsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookProtection) RemoveLockWindows() {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockWindowsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookProtection) GetLockRevision() string {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockRevisionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWorkbookProtection) SetLockRevision(value string) {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockRevisionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWorkbookProtection) RemoveLockRevision() {
	name := xml.Name{Local: WorkbookWorkbookProtectionLockRevisionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWorkbookProtection) HasCharData() bool {
	return false
}

func (xo *WorkbookWorkbookProtection) CharData() string {
	return ""
}

func (xo *WorkbookWorkbookProtection) SetCharData(charData string) {
}

func (xo *WorkbookWorkbookProtection) HasChildren() bool {
	return false
}

func (xo *WorkbookWorkbookProtection) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookWorkbookProtection) Child(name string) Element {
	return nil
}

func (xo *WorkbookWorkbookProtection) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookWorkbookProtection) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookBookViews) Name() string {
	return WorkbookBookViewsTagName
}

func (xo *WorkbookBookViews) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookBookViews) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.workbookViews {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookBookViews) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookBookViews) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookBookViews) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookBookViews) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookBookViews) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookBookViews) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookBookViews) HasCharData() bool {
	return false
}

func (xo *WorkbookBookViews) CharData() string {
	return ""
}

func (xo *WorkbookBookViews) SetCharData(charData string) {
}

func (xo *WorkbookBookViews) HasChildren() bool {
	return true
}

func (xo *WorkbookBookViews) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookBookViewsWorkbookViewTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.workbookViews {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookBookViews) Child(name string) Element {
	switch name {
	case WorkbookBookViewsWorkbookViewTagName:
		if len(xo.workbookViews) > 0 {
			return xo.workbookViews[0]
		}
	}

	return nil
}

func (xo *WorkbookBookViews) NewChild(name string) Element {
	switch name {
	case WorkbookBookViewsWorkbookViewTagName:
		cxo := &WorkbookBookViewsWorkbookView{}
		xo.workbookViews = append(xo.workbookViews, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookBookViews) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookBookViews) WorkbookViews() []*WorkbookBookViewsWorkbookView {
	return xo.workbookViews
}

func (xo *WorkbookBookViews) NewWorkbookView() *WorkbookBookViewsWorkbookView {
	cxo := &WorkbookBookViewsWorkbookView{nameSpace: xo.nameSpace}
	xo.workbookViews = append(xo.workbookViews, cxo)
	return cxo
}

func (xo *WorkbookBookViews) UpdateWorkbookViews(cxos []*WorkbookBookViewsWorkbookView) {
	xo.workbookViews = cxos
}

func (xo *WorkbookBookViewsWorkbookView) Name() string {
	return WorkbookBookViewsWorkbookViewTagName
}

func (xo *WorkbookBookViewsWorkbookView) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookBookViewsWorkbookView) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookBookViewsWorkbookView) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookBookViewsWorkbookView) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookBookViewsWorkbookView) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookBookViewsWorkbookView) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookBookViewsWorkbookView) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookBookViewsWorkbookView) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookBookViewsWorkbookView) GetVisibility() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewVisibilityAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetVisibility(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewVisibilityAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveVisibility() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewVisibilityAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetMinimized() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewMinimizedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetMinimized(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewMinimizedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveMinimized() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewMinimizedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetShowHorizontalScroll() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowHorizontalScrollAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetShowHorizontalScroll(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowHorizontalScrollAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveShowHorizontalScroll() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowHorizontalScrollAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetShowVerticalScroll() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowVerticalScrollAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetShowVerticalScroll(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowVerticalScrollAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveShowVerticalScroll() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowVerticalScrollAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetShowSheetTabs() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowSheetTabsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetShowSheetTabs(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowSheetTabsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveShowSheetTabs() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewShowSheetTabsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetXWindow() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewXWindowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetXWindow(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewXWindowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveXWindow() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewXWindowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetYWindow() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewYWindowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetYWindow(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewYWindowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveYWindow() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewYWindowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetWindowWidth() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewWindowWidthAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetWindowWidth(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewWindowWidthAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveWindowWidth() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewWindowWidthAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetWindowHeight() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewWindowHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetWindowHeight(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewWindowHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveWindowHeight() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewWindowHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetTabRatio() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewTabRatioAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetTabRatio(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewTabRatioAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveTabRatio() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewTabRatioAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetFirstSheet() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewFirstSheetAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetFirstSheet(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewFirstSheetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveFirstSheet() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewFirstSheetAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetActiveTab() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewActiveTabAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetActiveTab(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewActiveTabAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveActiveTab() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewActiveTabAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) GetAutoFilterDateGrouping() string {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewAutoFilterDateGroupingAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) SetAutoFilterDateGrouping(value string) {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewAutoFilterDateGroupingAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookBookViewsWorkbookView) RemoveAutoFilterDateGrouping() {
	name := xml.Name{Local: WorkbookBookViewsWorkbookViewAutoFilterDateGroupingAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookBookViewsWorkbookView) HasCharData() bool {
	return false
}

func (xo *WorkbookBookViewsWorkbookView) CharData() string {
	return ""
}

func (xo *WorkbookBookViewsWorkbookView) SetCharData(charData string) {
}

func (xo *WorkbookBookViewsWorkbookView) HasChildren() bool {
	return true
}

func (xo *WorkbookBookViewsWorkbookView) ReadNamedChildren() []*NamedChannel {
	name0 := ExtLstTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.extLst != nil {
			ch0 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookBookViewsWorkbookView) Child(name string) Element {
	switch name {
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorkbookBookViewsWorkbookView) NewChild(name string) Element {
	switch name {
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorkbookBookViewsWorkbookView) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookBookViewsWorkbookView) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorkbookBookViewsWorkbookView) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorkbookBookViewsWorkbookView) DeleteExtLst() {
	xo.extLst = nil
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

func (xo *WorkbookFunctionGroups) Name() string {
	return WorkbookFunctionGroupsTagName
}

func (xo *WorkbookFunctionGroups) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookFunctionGroups) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.functionGroups {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookFunctionGroups) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookFunctionGroups) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookFunctionGroups) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookFunctionGroups) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookFunctionGroups) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookFunctionGroups) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookFunctionGroups) GetBuiltInGroupCount() string {
	name := xml.Name{Local: WorkbookFunctionGroupsBuiltInGroupCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFunctionGroups) SetBuiltInGroupCount(value string) {
	name := xml.Name{Local: WorkbookFunctionGroupsBuiltInGroupCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFunctionGroups) RemoveBuiltInGroupCount() {
	name := xml.Name{Local: WorkbookFunctionGroupsBuiltInGroupCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFunctionGroups) HasCharData() bool {
	return false
}

func (xo *WorkbookFunctionGroups) CharData() string {
	return ""
}

func (xo *WorkbookFunctionGroups) SetCharData(charData string) {
}

func (xo *WorkbookFunctionGroups) HasChildren() bool {
	return true
}

func (xo *WorkbookFunctionGroups) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookFunctionGroupsFunctionGroupTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.functionGroups {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookFunctionGroups) Child(name string) Element {
	switch name {
	case WorkbookFunctionGroupsFunctionGroupTagName:
		if len(xo.functionGroups) > 0 {
			return xo.functionGroups[0]
		}
	}

	return nil
}

func (xo *WorkbookFunctionGroups) NewChild(name string) Element {
	switch name {
	case WorkbookFunctionGroupsFunctionGroupTagName:
		cxo := &WorkbookFunctionGroupsFunctionGroup{}
		xo.functionGroups = append(xo.functionGroups, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookFunctionGroups) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookFunctionGroups) FunctionGroups() []*WorkbookFunctionGroupsFunctionGroup {
	return xo.functionGroups
}

func (xo *WorkbookFunctionGroups) NewFunctionGroup() *WorkbookFunctionGroupsFunctionGroup {
	cxo := &WorkbookFunctionGroupsFunctionGroup{nameSpace: xo.nameSpace}
	xo.functionGroups = append(xo.functionGroups, cxo)
	return cxo
}

func (xo *WorkbookFunctionGroups) UpdateFunctionGroups(cxos []*WorkbookFunctionGroupsFunctionGroup) {
	xo.functionGroups = cxos
}

func (xo *WorkbookFunctionGroupsFunctionGroup) Name() string {
	return WorkbookFunctionGroupsFunctionGroupTagName
}

func (xo *WorkbookFunctionGroupsFunctionGroup) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookFunctionGroupsFunctionGroup) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookFunctionGroupsFunctionGroup) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookFunctionGroupsFunctionGroup) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookFunctionGroupsFunctionGroup) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookFunctionGroupsFunctionGroup) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookFunctionGroupsFunctionGroup) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookFunctionGroupsFunctionGroup) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookFunctionGroupsFunctionGroup) GetName() string {
	name := xml.Name{Local: WorkbookFunctionGroupsFunctionGroupNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFunctionGroupsFunctionGroup) SetName(value string) {
	name := xml.Name{Local: WorkbookFunctionGroupsFunctionGroupNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFunctionGroupsFunctionGroup) RemoveName() {
	name := xml.Name{Local: WorkbookFunctionGroupsFunctionGroupNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFunctionGroupsFunctionGroup) HasCharData() bool {
	return false
}

func (xo *WorkbookFunctionGroupsFunctionGroup) CharData() string {
	return ""
}

func (xo *WorkbookFunctionGroupsFunctionGroup) SetCharData(charData string) {
}

func (xo *WorkbookFunctionGroupsFunctionGroup) HasChildren() bool {
	return false
}

func (xo *WorkbookFunctionGroupsFunctionGroup) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookFunctionGroupsFunctionGroup) Child(name string) Element {
	return nil
}

func (xo *WorkbookFunctionGroupsFunctionGroup) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookFunctionGroupsFunctionGroup) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookExternalReferences) Name() string {
	return WorkbookExternalReferencesTagName
}

func (xo *WorkbookExternalReferences) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookExternalReferences) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.externalReferences {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookExternalReferences) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookExternalReferences) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookExternalReferences) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookExternalReferences) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookExternalReferences) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookExternalReferences) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookExternalReferences) HasCharData() bool {
	return false
}

func (xo *WorkbookExternalReferences) CharData() string {
	return ""
}

func (xo *WorkbookExternalReferences) SetCharData(charData string) {
}

func (xo *WorkbookExternalReferences) HasChildren() bool {
	return true
}

func (xo *WorkbookExternalReferences) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookExternalReferencesExternalReferenceTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.externalReferences {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookExternalReferences) Child(name string) Element {
	switch name {
	case WorkbookExternalReferencesExternalReferenceTagName:
		if len(xo.externalReferences) > 0 {
			return xo.externalReferences[0]
		}
	}

	return nil
}

func (xo *WorkbookExternalReferences) NewChild(name string) Element {
	switch name {
	case WorkbookExternalReferencesExternalReferenceTagName:
		cxo := &WorkbookExternalReferencesExternalReference{}
		xo.externalReferences = append(xo.externalReferences, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookExternalReferences) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookExternalReferences) ExternalReferences() []*WorkbookExternalReferencesExternalReference {
	return xo.externalReferences
}

func (xo *WorkbookExternalReferences) NewExternalReference() *WorkbookExternalReferencesExternalReference {
	cxo := &WorkbookExternalReferencesExternalReference{nameSpace: xo.nameSpace}
	xo.externalReferences = append(xo.externalReferences, cxo)
	return cxo
}

func (xo *WorkbookExternalReferences) UpdateExternalReferences(cxos []*WorkbookExternalReferencesExternalReference) {
	xo.externalReferences = cxos
}

func (xo *WorkbookExternalReferencesExternalReference) Name() string {
	return WorkbookExternalReferencesExternalReferenceTagName
}

func (xo *WorkbookExternalReferencesExternalReference) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookExternalReferencesExternalReference) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookExternalReferencesExternalReference) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookExternalReferencesExternalReference) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookExternalReferencesExternalReference) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookExternalReferencesExternalReference) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookExternalReferencesExternalReference) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookExternalReferencesExternalReference) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookExternalReferencesExternalReference) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorkbookExternalReferencesExternalReferenceIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookExternalReferencesExternalReference) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorkbookExternalReferencesExternalReferenceIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookExternalReferencesExternalReference) RemoveId(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: WorkbookExternalReferencesExternalReferenceIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookExternalReferencesExternalReference) HasCharData() bool {
	return false
}

func (xo *WorkbookExternalReferencesExternalReference) CharData() string {
	return ""
}

func (xo *WorkbookExternalReferencesExternalReference) SetCharData(charData string) {
}

func (xo *WorkbookExternalReferencesExternalReference) HasChildren() bool {
	return false
}

func (xo *WorkbookExternalReferencesExternalReference) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookExternalReferencesExternalReference) Child(name string) Element {
	return nil
}

func (xo *WorkbookExternalReferencesExternalReference) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookExternalReferencesExternalReference) NewAsyncChild(name string) (Element, func()) {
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

func (xo *WorkbookCalcPr) Name() string {
	return WorkbookCalcPrTagName
}

func (xo *WorkbookCalcPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookCalcPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookCalcPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookCalcPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookCalcPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookCalcPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookCalcPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookCalcPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookCalcPr) GetCalcId() string {
	name := xml.Name{Local: WorkbookCalcPrCalcIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetCalcId(value string) {
	name := xml.Name{Local: WorkbookCalcPrCalcIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveCalcId() {
	name := xml.Name{Local: WorkbookCalcPrCalcIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetCalcMode() string {
	name := xml.Name{Local: WorkbookCalcPrCalcModeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetCalcMode(value string) {
	name := xml.Name{Local: WorkbookCalcPrCalcModeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveCalcMode() {
	name := xml.Name{Local: WorkbookCalcPrCalcModeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetFullCalcOnLoad() string {
	name := xml.Name{Local: WorkbookCalcPrFullCalcOnLoadAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetFullCalcOnLoad(value string) {
	name := xml.Name{Local: WorkbookCalcPrFullCalcOnLoadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveFullCalcOnLoad() {
	name := xml.Name{Local: WorkbookCalcPrFullCalcOnLoadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetRefMode() string {
	name := xml.Name{Local: WorkbookCalcPrRefModeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetRefMode(value string) {
	name := xml.Name{Local: WorkbookCalcPrRefModeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveRefMode() {
	name := xml.Name{Local: WorkbookCalcPrRefModeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetIterate() string {
	name := xml.Name{Local: WorkbookCalcPrIterateAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetIterate(value string) {
	name := xml.Name{Local: WorkbookCalcPrIterateAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveIterate() {
	name := xml.Name{Local: WorkbookCalcPrIterateAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetIterateCount() string {
	name := xml.Name{Local: WorkbookCalcPrIterateCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetIterateCount(value string) {
	name := xml.Name{Local: WorkbookCalcPrIterateCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveIterateCount() {
	name := xml.Name{Local: WorkbookCalcPrIterateCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetIterateDelta() string {
	name := xml.Name{Local: WorkbookCalcPrIterateDeltaAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetIterateDelta(value string) {
	name := xml.Name{Local: WorkbookCalcPrIterateDeltaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveIterateDelta() {
	name := xml.Name{Local: WorkbookCalcPrIterateDeltaAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetFullPrecision() string {
	name := xml.Name{Local: WorkbookCalcPrFullPrecisionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetFullPrecision(value string) {
	name := xml.Name{Local: WorkbookCalcPrFullPrecisionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveFullPrecision() {
	name := xml.Name{Local: WorkbookCalcPrFullPrecisionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetCalcCompleted() string {
	name := xml.Name{Local: WorkbookCalcPrCalcCompletedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetCalcCompleted(value string) {
	name := xml.Name{Local: WorkbookCalcPrCalcCompletedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveCalcCompleted() {
	name := xml.Name{Local: WorkbookCalcPrCalcCompletedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetCalcOnSave() string {
	name := xml.Name{Local: WorkbookCalcPrCalcOnSaveAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetCalcOnSave(value string) {
	name := xml.Name{Local: WorkbookCalcPrCalcOnSaveAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveCalcOnSave() {
	name := xml.Name{Local: WorkbookCalcPrCalcOnSaveAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetConcurrentCalc() string {
	name := xml.Name{Local: WorkbookCalcPrConcurrentCalcAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetConcurrentCalc(value string) {
	name := xml.Name{Local: WorkbookCalcPrConcurrentCalcAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveConcurrentCalc() {
	name := xml.Name{Local: WorkbookCalcPrConcurrentCalcAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetConcurrentManualCount() string {
	name := xml.Name{Local: WorkbookCalcPrConcurrentManualCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetConcurrentManualCount(value string) {
	name := xml.Name{Local: WorkbookCalcPrConcurrentManualCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveConcurrentManualCount() {
	name := xml.Name{Local: WorkbookCalcPrConcurrentManualCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) GetForceFullCalc() string {
	name := xml.Name{Local: WorkbookCalcPrForceFullCalcAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCalcPr) SetForceFullCalc(value string) {
	name := xml.Name{Local: WorkbookCalcPrForceFullCalcAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCalcPr) RemoveForceFullCalc() {
	name := xml.Name{Local: WorkbookCalcPrForceFullCalcAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCalcPr) HasCharData() bool {
	return false
}

func (xo *WorkbookCalcPr) CharData() string {
	return ""
}

func (xo *WorkbookCalcPr) SetCharData(charData string) {
}

func (xo *WorkbookCalcPr) HasChildren() bool {
	return false
}

func (xo *WorkbookCalcPr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookCalcPr) Child(name string) Element {
	return nil
}

func (xo *WorkbookCalcPr) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookCalcPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookOleSize) Name() string {
	return WorkbookOleSizeTagName
}

func (xo *WorkbookOleSize) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookOleSize) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookOleSize) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookOleSize) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookOleSize) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookOleSize) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookOleSize) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookOleSize) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookOleSize) GetRef() string {
	name := xml.Name{Local: WorkbookOleSizeRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookOleSize) SetRef(value string) {
	name := xml.Name{Local: WorkbookOleSizeRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookOleSize) RemoveRef() {
	name := xml.Name{Local: WorkbookOleSizeRefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookOleSize) HasCharData() bool {
	return false
}

func (xo *WorkbookOleSize) CharData() string {
	return ""
}

func (xo *WorkbookOleSize) SetCharData(charData string) {
}

func (xo *WorkbookOleSize) HasChildren() bool {
	return false
}

func (xo *WorkbookOleSize) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookOleSize) Child(name string) Element {
	return nil
}

func (xo *WorkbookOleSize) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookOleSize) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookCustomWorkbookViews) Name() string {
	return WorkbookCustomWorkbookViewsTagName
}

func (xo *WorkbookCustomWorkbookViews) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookCustomWorkbookViews) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.customWorkbookViews {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookCustomWorkbookViews) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookCustomWorkbookViews) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookCustomWorkbookViews) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookCustomWorkbookViews) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookCustomWorkbookViews) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookCustomWorkbookViews) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookCustomWorkbookViews) HasCharData() bool {
	return false
}

func (xo *WorkbookCustomWorkbookViews) CharData() string {
	return ""
}

func (xo *WorkbookCustomWorkbookViews) SetCharData(charData string) {
}

func (xo *WorkbookCustomWorkbookViews) HasChildren() bool {
	return true
}

func (xo *WorkbookCustomWorkbookViews) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookCustomWorkbookViewsCustomWorkbookViewTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.customWorkbookViews {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookCustomWorkbookViews) Child(name string) Element {
	switch name {
	case WorkbookCustomWorkbookViewsCustomWorkbookViewTagName:
		if len(xo.customWorkbookViews) > 0 {
			return xo.customWorkbookViews[0]
		}
	}

	return nil
}

func (xo *WorkbookCustomWorkbookViews) NewChild(name string) Element {
	switch name {
	case WorkbookCustomWorkbookViewsCustomWorkbookViewTagName:
		cxo := &WorkbookCustomWorkbookViewsCustomWorkbookView{}
		xo.customWorkbookViews = append(xo.customWorkbookViews, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookCustomWorkbookViews) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookCustomWorkbookViews) CustomWorkbookViews() []*WorkbookCustomWorkbookViewsCustomWorkbookView {
	return xo.customWorkbookViews
}

func (xo *WorkbookCustomWorkbookViews) NewCustomWorkbookView() *WorkbookCustomWorkbookViewsCustomWorkbookView {
	cxo := &WorkbookCustomWorkbookViewsCustomWorkbookView{nameSpace: xo.nameSpace}
	xo.customWorkbookViews = append(xo.customWorkbookViews, cxo)
	return cxo
}

func (xo *WorkbookCustomWorkbookViews) UpdateCustomWorkbookViews(cxos []*WorkbookCustomWorkbookViewsCustomWorkbookView) {
	xo.customWorkbookViews = cxos
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) Name() string {
	return WorkbookCustomWorkbookViewsCustomWorkbookViewTagName
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetName() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetName(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveName() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetGuid() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewGuidAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetGuid(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewGuidAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveGuid() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewGuidAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetAutoUpdate() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewAutoUpdateAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetAutoUpdate(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewAutoUpdateAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveAutoUpdate() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewAutoUpdateAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetMergeInterval() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMergeIntervalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetMergeInterval(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMergeIntervalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveMergeInterval() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMergeIntervalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetChangesSavedWin() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewChangesSavedWinAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetChangesSavedWin(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewChangesSavedWinAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveChangesSavedWin() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewChangesSavedWinAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetOnlySync() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewOnlySyncAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetOnlySync(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewOnlySyncAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveOnlySync() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewOnlySyncAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetPersonalView() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewPersonalViewAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetPersonalView(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewPersonalViewAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemovePersonalView() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewPersonalViewAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetIncludePrintSettings() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewIncludePrintSettingsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetIncludePrintSettings(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewIncludePrintSettingsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveIncludePrintSettings() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewIncludePrintSettingsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetIncludeHiddenRowCol() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewIncludeHiddenRowColAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetIncludeHiddenRowCol(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewIncludeHiddenRowColAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveIncludeHiddenRowCol() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewIncludeHiddenRowColAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetMaximized() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMaximizedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetMaximized(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMaximizedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveMaximized() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMaximizedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetMinimized() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMinimizedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetMinimized(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMinimizedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveMinimized() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewMinimizedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowHorizontalScroll() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowHorizontalScrollAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowHorizontalScroll(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowHorizontalScrollAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowHorizontalScroll() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowHorizontalScrollAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowVerticalScroll() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowVerticalScrollAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowVerticalScroll(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowVerticalScrollAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowVerticalScroll() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowVerticalScrollAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowSheetTabs() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowSheetTabsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowSheetTabs(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowSheetTabsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowSheetTabs() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowSheetTabsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetXWindow() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewXWindowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetXWindow(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewXWindowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveXWindow() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewXWindowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetYWindow() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewYWindowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetYWindow(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewYWindowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveYWindow() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewYWindowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetWindowWidth() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewWindowWidthAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetWindowWidth(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewWindowWidthAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveWindowWidth() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewWindowWidthAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetWindowHeight() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewWindowHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetWindowHeight(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewWindowHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveWindowHeight() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewWindowHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetTabRatio() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewTabRatioAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetTabRatio(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewTabRatioAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveTabRatio() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewTabRatioAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetActiveSheetId() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewActiveSheetIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetActiveSheetId(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewActiveSheetIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveActiveSheetId() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewActiveSheetIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowFormulaBar() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowFormulaBarAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowFormulaBar(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowFormulaBarAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowFormulaBar() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowFormulaBarAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowStatusbar() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowStatusbarAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowStatusbar(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowStatusbarAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowStatusbar() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowStatusbarAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowComments() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowCommentsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowComments(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowCommentsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowComments() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowCommentsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) GetShowObjects() string {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowObjectsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetShowObjects(value string) {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowObjectsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) RemoveShowObjects() {
	name := xml.Name{Local: WorkbookCustomWorkbookViewsCustomWorkbookViewShowObjectsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) HasCharData() bool {
	return false
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) CharData() string {
	return ""
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) SetCharData(charData string) {
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) HasChildren() bool {
	return true
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) ReadNamedChildren() []*NamedChannel {
	name0 := ExtLstTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.extLst != nil {
			ch0 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) Child(name string) Element {
	switch name {
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) NewChild(name string) Element {
	switch name {
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorkbookCustomWorkbookViewsCustomWorkbookView) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorkbookPivotCaches) Name() string {
	return WorkbookPivotCachesTagName
}

func (xo *WorkbookPivotCaches) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookPivotCaches) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.pivotCaches {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookPivotCaches) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookPivotCaches) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookPivotCaches) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookPivotCaches) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookPivotCaches) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookPivotCaches) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookPivotCaches) HasCharData() bool {
	return false
}

func (xo *WorkbookPivotCaches) CharData() string {
	return ""
}

func (xo *WorkbookPivotCaches) SetCharData(charData string) {
}

func (xo *WorkbookPivotCaches) HasChildren() bool {
	return true
}

func (xo *WorkbookPivotCaches) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookPivotCachesPivotCacheTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.pivotCaches {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookPivotCaches) Child(name string) Element {
	switch name {
	case WorkbookPivotCachesPivotCacheTagName:
		if len(xo.pivotCaches) > 0 {
			return xo.pivotCaches[0]
		}
	}

	return nil
}

func (xo *WorkbookPivotCaches) NewChild(name string) Element {
	switch name {
	case WorkbookPivotCachesPivotCacheTagName:
		cxo := &WorkbookPivotCachesPivotCache{}
		xo.pivotCaches = append(xo.pivotCaches, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookPivotCaches) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookPivotCaches) PivotCaches() []*WorkbookPivotCachesPivotCache {
	return xo.pivotCaches
}

func (xo *WorkbookPivotCaches) NewPivotCache() *WorkbookPivotCachesPivotCache {
	cxo := &WorkbookPivotCachesPivotCache{nameSpace: xo.nameSpace}
	xo.pivotCaches = append(xo.pivotCaches, cxo)
	return cxo
}

func (xo *WorkbookPivotCaches) UpdatePivotCaches(cxos []*WorkbookPivotCachesPivotCache) {
	xo.pivotCaches = cxos
}

func (xo *WorkbookPivotCachesPivotCache) Name() string {
	return WorkbookPivotCachesPivotCacheTagName
}

func (xo *WorkbookPivotCachesPivotCache) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookPivotCachesPivotCache) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookPivotCachesPivotCache) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookPivotCachesPivotCache) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookPivotCachesPivotCache) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookPivotCachesPivotCache) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookPivotCachesPivotCache) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookPivotCachesPivotCache) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookPivotCachesPivotCache) GetCacheId() string {
	name := xml.Name{Local: WorkbookPivotCachesPivotCacheCacheIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookPivotCachesPivotCache) SetCacheId(value string) {
	name := xml.Name{Local: WorkbookPivotCachesPivotCacheCacheIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookPivotCachesPivotCache) RemoveCacheId() {
	name := xml.Name{Local: WorkbookPivotCachesPivotCacheCacheIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookPivotCachesPivotCache) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorkbookPivotCachesPivotCacheIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookPivotCachesPivotCache) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorkbookPivotCachesPivotCacheIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookPivotCachesPivotCache) RemoveId(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: WorkbookPivotCachesPivotCacheIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookPivotCachesPivotCache) HasCharData() bool {
	return false
}

func (xo *WorkbookPivotCachesPivotCache) CharData() string {
	return ""
}

func (xo *WorkbookPivotCachesPivotCache) SetCharData(charData string) {
}

func (xo *WorkbookPivotCachesPivotCache) HasChildren() bool {
	return false
}

func (xo *WorkbookPivotCachesPivotCache) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookPivotCachesPivotCache) Child(name string) Element {
	return nil
}

func (xo *WorkbookPivotCachesPivotCache) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookPivotCachesPivotCache) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookSmartTagPr) Name() string {
	return WorkbookSmartTagPrTagName
}

func (xo *WorkbookSmartTagPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookSmartTagPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookSmartTagPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookSmartTagPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookSmartTagPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookSmartTagPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookSmartTagPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookSmartTagPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookSmartTagPr) GetEmbed() string {
	name := xml.Name{Local: WorkbookSmartTagPrEmbedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSmartTagPr) SetEmbed(value string) {
	name := xml.Name{Local: WorkbookSmartTagPrEmbedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSmartTagPr) RemoveEmbed() {
	name := xml.Name{Local: WorkbookSmartTagPrEmbedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSmartTagPr) GetShow() string {
	name := xml.Name{Local: WorkbookSmartTagPrShowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSmartTagPr) SetShow(value string) {
	name := xml.Name{Local: WorkbookSmartTagPrShowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSmartTagPr) RemoveShow() {
	name := xml.Name{Local: WorkbookSmartTagPrShowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSmartTagPr) HasCharData() bool {
	return false
}

func (xo *WorkbookSmartTagPr) CharData() string {
	return ""
}

func (xo *WorkbookSmartTagPr) SetCharData(charData string) {
}

func (xo *WorkbookSmartTagPr) HasChildren() bool {
	return false
}

func (xo *WorkbookSmartTagPr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookSmartTagPr) Child(name string) Element {
	return nil
}

func (xo *WorkbookSmartTagPr) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookSmartTagPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookSmartTagTypes) Name() string {
	return WorkbookSmartTagTypesTagName
}

func (xo *WorkbookSmartTagTypes) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookSmartTagTypes) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.smartTagTypes {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookSmartTagTypes) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookSmartTagTypes) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookSmartTagTypes) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookSmartTagTypes) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookSmartTagTypes) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookSmartTagTypes) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookSmartTagTypes) HasCharData() bool {
	return false
}

func (xo *WorkbookSmartTagTypes) CharData() string {
	return ""
}

func (xo *WorkbookSmartTagTypes) SetCharData(charData string) {
}

func (xo *WorkbookSmartTagTypes) HasChildren() bool {
	return true
}

func (xo *WorkbookSmartTagTypes) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookSmartTagTypesSmartTagTypeTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.smartTagTypes {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookSmartTagTypes) Child(name string) Element {
	switch name {
	case WorkbookSmartTagTypesSmartTagTypeTagName:
		if len(xo.smartTagTypes) > 0 {
			return xo.smartTagTypes[0]
		}
	}

	return nil
}

func (xo *WorkbookSmartTagTypes) NewChild(name string) Element {
	switch name {
	case WorkbookSmartTagTypesSmartTagTypeTagName:
		cxo := &WorkbookSmartTagTypesSmartTagType{}
		xo.smartTagTypes = append(xo.smartTagTypes, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookSmartTagTypes) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookSmartTagTypes) SmartTagTypes() []*WorkbookSmartTagTypesSmartTagType {
	return xo.smartTagTypes
}

func (xo *WorkbookSmartTagTypes) NewSmartTagType() *WorkbookSmartTagTypesSmartTagType {
	cxo := &WorkbookSmartTagTypesSmartTagType{nameSpace: xo.nameSpace}
	xo.smartTagTypes = append(xo.smartTagTypes, cxo)
	return cxo
}

func (xo *WorkbookSmartTagTypes) UpdateSmartTagTypes(cxos []*WorkbookSmartTagTypesSmartTagType) {
	xo.smartTagTypes = cxos
}

func (xo *WorkbookSmartTagTypesSmartTagType) Name() string {
	return WorkbookSmartTagTypesSmartTagTypeTagName
}

func (xo *WorkbookSmartTagTypesSmartTagType) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookSmartTagTypesSmartTagType) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookSmartTagTypesSmartTagType) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookSmartTagTypesSmartTagType) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookSmartTagTypesSmartTagType) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookSmartTagTypesSmartTagType) GetNamespaceUri() string {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeNamespaceUriAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetNamespaceUri(value string) {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeNamespaceUriAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSmartTagTypesSmartTagType) RemoveNamespaceUri() {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeNamespaceUriAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSmartTagTypesSmartTagType) GetName() string {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetName(value string) {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSmartTagTypesSmartTagType) RemoveName() {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSmartTagTypesSmartTagType) GetUrl() string {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeUrlAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetUrl(value string) {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeUrlAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookSmartTagTypesSmartTagType) RemoveUrl() {
	name := xml.Name{Local: WorkbookSmartTagTypesSmartTagTypeUrlAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookSmartTagTypesSmartTagType) HasCharData() bool {
	return false
}

func (xo *WorkbookSmartTagTypesSmartTagType) CharData() string {
	return ""
}

func (xo *WorkbookSmartTagTypesSmartTagType) SetCharData(charData string) {
}

func (xo *WorkbookSmartTagTypesSmartTagType) HasChildren() bool {
	return false
}

func (xo *WorkbookSmartTagTypesSmartTagType) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookSmartTagTypesSmartTagType) Child(name string) Element {
	return nil
}

func (xo *WorkbookSmartTagTypesSmartTagType) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookSmartTagTypesSmartTagType) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookWebPublishing) Name() string {
	return WorkbookWebPublishingTagName
}

func (xo *WorkbookWebPublishing) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookWebPublishing) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookWebPublishing) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookWebPublishing) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookWebPublishing) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookWebPublishing) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookWebPublishing) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookWebPublishing) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookWebPublishing) GetCss() string {
	name := xml.Name{Local: WorkbookWebPublishingCssAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetCss(value string) {
	name := xml.Name{Local: WorkbookWebPublishingCssAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveCss() {
	name := xml.Name{Local: WorkbookWebPublishingCssAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetThicket() string {
	name := xml.Name{Local: WorkbookWebPublishingThicketAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetThicket(value string) {
	name := xml.Name{Local: WorkbookWebPublishingThicketAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveThicket() {
	name := xml.Name{Local: WorkbookWebPublishingThicketAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetLongFileNames() string {
	name := xml.Name{Local: WorkbookWebPublishingLongFileNamesAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetLongFileNames(value string) {
	name := xml.Name{Local: WorkbookWebPublishingLongFileNamesAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveLongFileNames() {
	name := xml.Name{Local: WorkbookWebPublishingLongFileNamesAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetVml() string {
	name := xml.Name{Local: WorkbookWebPublishingVmlAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetVml(value string) {
	name := xml.Name{Local: WorkbookWebPublishingVmlAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveVml() {
	name := xml.Name{Local: WorkbookWebPublishingVmlAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetAllowPng() string {
	name := xml.Name{Local: WorkbookWebPublishingAllowPngAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetAllowPng(value string) {
	name := xml.Name{Local: WorkbookWebPublishingAllowPngAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveAllowPng() {
	name := xml.Name{Local: WorkbookWebPublishingAllowPngAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetTargetScreenSize() string {
	name := xml.Name{Local: WorkbookWebPublishingTargetScreenSizeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetTargetScreenSize(value string) {
	name := xml.Name{Local: WorkbookWebPublishingTargetScreenSizeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveTargetScreenSize() {
	name := xml.Name{Local: WorkbookWebPublishingTargetScreenSizeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetDpi() string {
	name := xml.Name{Local: WorkbookWebPublishingDpiAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetDpi(value string) {
	name := xml.Name{Local: WorkbookWebPublishingDpiAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveDpi() {
	name := xml.Name{Local: WorkbookWebPublishingDpiAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) GetCodePage() string {
	name := xml.Name{Local: WorkbookWebPublishingCodePageAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishing) SetCodePage(value string) {
	name := xml.Name{Local: WorkbookWebPublishingCodePageAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishing) RemoveCodePage() {
	name := xml.Name{Local: WorkbookWebPublishingCodePageAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishing) HasCharData() bool {
	return false
}

func (xo *WorkbookWebPublishing) CharData() string {
	return ""
}

func (xo *WorkbookWebPublishing) SetCharData(charData string) {
}

func (xo *WorkbookWebPublishing) HasChildren() bool {
	return false
}

func (xo *WorkbookWebPublishing) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookWebPublishing) Child(name string) Element {
	return nil
}

func (xo *WorkbookWebPublishing) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookWebPublishing) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookFileRecoveryPr) Name() string {
	return WorkbookFileRecoveryPrTagName
}

func (xo *WorkbookFileRecoveryPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookFileRecoveryPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookFileRecoveryPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookFileRecoveryPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookFileRecoveryPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookFileRecoveryPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookFileRecoveryPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookFileRecoveryPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookFileRecoveryPr) GetAutoRecover() string {
	name := xml.Name{Local: WorkbookFileRecoveryPrAutoRecoverAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) SetAutoRecover(value string) {
	name := xml.Name{Local: WorkbookFileRecoveryPrAutoRecoverAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileRecoveryPr) RemoveAutoRecover() {
	name := xml.Name{Local: WorkbookFileRecoveryPrAutoRecoverAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) GetCrashSave() string {
	name := xml.Name{Local: WorkbookFileRecoveryPrCrashSaveAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) SetCrashSave(value string) {
	name := xml.Name{Local: WorkbookFileRecoveryPrCrashSaveAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileRecoveryPr) RemoveCrashSave() {
	name := xml.Name{Local: WorkbookFileRecoveryPrCrashSaveAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) GetDataExtractLoad() string {
	name := xml.Name{Local: WorkbookFileRecoveryPrDataExtractLoadAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) SetDataExtractLoad(value string) {
	name := xml.Name{Local: WorkbookFileRecoveryPrDataExtractLoadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileRecoveryPr) RemoveDataExtractLoad() {
	name := xml.Name{Local: WorkbookFileRecoveryPrDataExtractLoadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) GetRepairLoad() string {
	name := xml.Name{Local: WorkbookFileRecoveryPrRepairLoadAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) SetRepairLoad(value string) {
	name := xml.Name{Local: WorkbookFileRecoveryPrRepairLoadAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookFileRecoveryPr) RemoveRepairLoad() {
	name := xml.Name{Local: WorkbookFileRecoveryPrRepairLoadAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookFileRecoveryPr) HasCharData() bool {
	return false
}

func (xo *WorkbookFileRecoveryPr) CharData() string {
	return ""
}

func (xo *WorkbookFileRecoveryPr) SetCharData(charData string) {
}

func (xo *WorkbookFileRecoveryPr) HasChildren() bool {
	return false
}

func (xo *WorkbookFileRecoveryPr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookFileRecoveryPr) Child(name string) Element {
	return nil
}

func (xo *WorkbookFileRecoveryPr) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookFileRecoveryPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookWebPublishObjects) Name() string {
	return WorkbookWebPublishObjectsTagName
}

func (xo *WorkbookWebPublishObjects) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookWebPublishObjects) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.webPublishObjects {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorkbookWebPublishObjects) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookWebPublishObjects) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookWebPublishObjects) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookWebPublishObjects) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookWebPublishObjects) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookWebPublishObjects) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookWebPublishObjects) GetCount() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjects) SetCount(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjects) RemoveCount() {
	name := xml.Name{Local: WorkbookWebPublishObjectsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjects) HasCharData() bool {
	return false
}

func (xo *WorkbookWebPublishObjects) CharData() string {
	return ""
}

func (xo *WorkbookWebPublishObjects) SetCharData(charData string) {
}

func (xo *WorkbookWebPublishObjects) HasChildren() bool {
	return true
}

func (xo *WorkbookWebPublishObjects) ReadNamedChildren() []*NamedChannel {
	name0 := WorkbookWebPublishObjectsWebPublishObjectTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.webPublishObjects {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorkbookWebPublishObjects) Child(name string) Element {
	switch name {
	case WorkbookWebPublishObjectsWebPublishObjectTagName:
		if len(xo.webPublishObjects) > 0 {
			return xo.webPublishObjects[0]
		}
	}

	return nil
}

func (xo *WorkbookWebPublishObjects) NewChild(name string) Element {
	switch name {
	case WorkbookWebPublishObjectsWebPublishObjectTagName:
		cxo := &WorkbookWebPublishObjectsWebPublishObject{}
		xo.webPublishObjects = append(xo.webPublishObjects, cxo)
		return cxo
	}

	return nil
}

func (xo *WorkbookWebPublishObjects) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorkbookWebPublishObjects) WebPublishObjects() []*WorkbookWebPublishObjectsWebPublishObject {
	return xo.webPublishObjects
}

func (xo *WorkbookWebPublishObjects) NewWebPublishObject() *WorkbookWebPublishObjectsWebPublishObject {
	cxo := &WorkbookWebPublishObjectsWebPublishObject{nameSpace: xo.nameSpace}
	xo.webPublishObjects = append(xo.webPublishObjects, cxo)
	return cxo
}

func (xo *WorkbookWebPublishObjects) UpdateWebPublishObjects(cxos []*WorkbookWebPublishObjectsWebPublishObject) {
	xo.webPublishObjects = cxos
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) Name() string {
	return WorkbookWebPublishObjectsWebPublishObjectTagName
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveAttribute(name xml.Name) {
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

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetId() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetId(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveId() {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetDivId() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectDivIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetDivId(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectDivIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveDivId() {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectDivIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetSourceObject() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectSourceObjectAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetSourceObject(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectSourceObjectAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveSourceObject() {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectSourceObjectAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetDestinationFile() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectDestinationFileAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetDestinationFile(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectDestinationFileAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveDestinationFile() {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectDestinationFileAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetTitle() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectTitleAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetTitle(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectTitleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveTitle() {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectTitleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) GetAutoRepublish() string {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectAutoRepublishAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetAutoRepublish(value string) {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectAutoRepublishAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) RemoveAutoRepublish() {
	name := xml.Name{Local: WorkbookWebPublishObjectsWebPublishObjectAutoRepublishAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) HasCharData() bool {
	return false
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) CharData() string {
	return ""
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) SetCharData(charData string) {
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) HasChildren() bool {
	return false
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) Child(name string) Element {
	return nil
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) NewChild(name string) Element {
	return nil
}

func (xo *WorkbookWebPublishObjectsWebPublishObject) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
