package types

import (
	"encoding/xml"
)

type Worksheet struct {
	nameSpace     string
	attrs         []*xml.Attr
	sheetPr       *WorksheetSheetPr
	dimension     *WorksheetDimension
	sheetViews    *WorksheetSheetViews
	sheetFormatPr *WorksheetSheetFormatPr
	colss         []*WorksheetCols
	sheetData     *WorksheetSheetData
	tableParts    *WorksheetTableParts
}

type WorksheetSheetPr struct {
	nameSpace   string
	attrs       []*xml.Attr
	tabColor    *WorksheetSheetPrTabColor
	outlinePr   *WorksheetSheetPrOutlinePr
	pageSetUpPr *WorksheetSheetPrPageSetUpPr
}

type WorksheetSheetPrTabColor struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetPrOutlinePr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetPrPageSetUpPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetDimension struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetViews struct {
	nameSpace  string
	attrs      []*xml.Attr
	sheetViews []*WorksheetSheetViewsSheetView
	extLst     *ExtLst
}

type WorksheetSheetViewsSheetView struct {
	nameSpace       string
	attrs           []*xml.Attr
	pane            *WorksheetSheetViewsSheetViewPane
	selections      []*WorksheetSheetViewsSheetViewSelection
	pivotSelections []*WorksheetSheetViewsSheetViewPivotSelection
	extLst          *ExtLst
}

type WorksheetSheetViewsSheetViewPane struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetViewsSheetViewSelection struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetViewsSheetViewPivotSelection struct {
	nameSpace string
	attrs     []*xml.Attr
	pivotArea *WorksheetSheetViewsSheetViewPivotSelectionPivotArea
}

type WorksheetSheetViewsSheetViewPivotSelectionPivotArea struct {
	nameSpace  string
	attrs      []*xml.Attr
	references *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences
	extLst     *ExtLst
}

type WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences struct {
	nameSpace  string
	attrs      []*xml.Attr
	references []*WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference
}

type WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference struct {
	nameSpace string
	attrs     []*xml.Attr
	xs        []*WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX
	extLst    *ExtLst
}

type WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetFormatPr struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetCols struct {
	nameSpace string
	attrs     []*xml.Attr
	cols      []*WorksheetColsCol
}

type WorksheetColsCol struct {
	nameSpace string
	attrs     []*xml.Attr
}

type WorksheetSheetData struct {
	nameSpace  string
	attrs      []*xml.Attr
	rowReadCh  chan *WorksheetSheetDataRow
	rowWriteCh chan Element
}

type WorksheetSheetDataRow struct {
	nameSpace string
	attrs     []*xml.Attr
	cs        []*WorksheetSheetDataRowC
	extLst    *ExtLst
}

type WorksheetSheetDataRowC struct {
	nameSpace string
	attrs     []*xml.Attr
	f         *WorksheetSheetDataRowCF
	v         *WorksheetSheetDataRowCV
	is        *WorksheetSheetDataRowCIs
	extLst    *ExtLst
}

type WorksheetSheetDataRowCF struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type WorksheetSheetDataRowCV struct {
	nameSpace string
	attrs     []*xml.Attr
	charData  string
}

type WorksheetSheetDataRowCIs struct {
	nameSpace    string
	attrs        []*xml.Attr
	plainText    *PlainText
	richTextRuns []*RichTextRun
	rPhs         []*RPh
	phoneticPr   *PhoneticPr
}

type WorksheetTableParts struct {
	nameSpace  string
	attrs      []*xml.Attr
	tableParts []*WorksheetTablePartsTablePart
}

type WorksheetTablePartsTablePart struct {
	nameSpace string
	attrs     []*xml.Attr
}

const (
	WorksheetTagName                                                                              = "worksheet"
	WorksheetSheetPrTagName                                                                       = "sheetPr"
	WorksheetSheetPrSyncHorizontalAttrName                                                        = "syncHorizontal"
	WorksheetSheetPrSyncVerticalAttrName                                                          = "syncVertical"
	WorksheetSheetPrSyncRefAttrName                                                               = "syncRef"
	WorksheetSheetPrTransitionEvaluationAttrName                                                  = "transitionEvaluation"
	WorksheetSheetPrTransitionEntryAttrName                                                       = "transitionEntry"
	WorksheetSheetPrPublishedAttrName                                                             = "published"
	WorksheetSheetPrCodeNameAttrName                                                              = "codeName"
	WorksheetSheetPrFilterModeAttrName                                                            = "filterMode"
	WorksheetSheetPrEnableFormatConditionsCalculationAttrName                                     = "enableFormatConditionsCalculation"
	WorksheetSheetPrTabColorTagName                                                               = "tabColor"
	WorksheetSheetPrTabColorAutoAttrName                                                          = "auto"
	WorksheetSheetPrTabColorIndexedAttrName                                                       = "indexed"
	WorksheetSheetPrTabColorRgbAttrName                                                           = "rgb"
	WorksheetSheetPrTabColorThemeAttrName                                                         = "theme"
	WorksheetSheetPrTabColorTintAttrName                                                          = "tint"
	WorksheetSheetPrOutlinePrTagName                                                              = "outlinePr"
	WorksheetSheetPrOutlinePrApplyStylesAttrName                                                  = "applyStyles"
	WorksheetSheetPrOutlinePrSummaryBelowAttrName                                                 = "summaryBelow"
	WorksheetSheetPrOutlinePrSummaryRightAttrName                                                 = "summaryRight"
	WorksheetSheetPrOutlinePrShowOutlineSymbolsAttrName                                           = "showOutlineSymbols"
	WorksheetSheetPrPageSetUpPrTagName                                                            = "pageSetUpPr"
	WorksheetSheetPrPageSetUpPrAutoPageBreaksAttrName                                             = "autoPageBreaks"
	WorksheetSheetPrPageSetUpPrFitToPageAttrName                                                  = "fitToPage"
	WorksheetDimensionTagName                                                                     = "dimension"
	WorksheetDimensionRefAttrName                                                                 = "ref"
	WorksheetSheetViewsTagName                                                                    = "sheetViews"
	WorksheetSheetViewsSheetViewTagName                                                           = "sheetView"
	WorksheetSheetViewsSheetViewWindowProtectionAttrName                                          = "windowProtection"
	WorksheetSheetViewsSheetViewShowFormulasAttrName                                              = "showFormulas"
	WorksheetSheetViewsSheetViewShowGridLinesAttrName                                             = "showGridLines"
	WorksheetSheetViewsSheetViewShowRowColHeadersAttrName                                         = "showRowColHeaders"
	WorksheetSheetViewsSheetViewShowZerosAttrName                                                 = "showZeros"
	WorksheetSheetViewsSheetViewRightToLeftAttrName                                               = "rightToLeft"
	WorksheetSheetViewsSheetViewTabSelectedAttrName                                               = "tabSelected"
	WorksheetSheetViewsSheetViewShowRulerAttrName                                                 = "showRuler"
	WorksheetSheetViewsSheetViewShowOutlineSymbolsAttrName                                        = "showOutlineSymbols"
	WorksheetSheetViewsSheetViewDefaultGridColorAttrName                                          = "defaultGridColor"
	WorksheetSheetViewsSheetViewShowWhiteSpaceAttrName                                            = "showWhiteSpace"
	WorksheetSheetViewsSheetViewViewAttrName                                                      = "view"
	WorksheetSheetViewsSheetViewTopLeftCellAttrName                                               = "topLeftCell"
	WorksheetSheetViewsSheetViewColorIdAttrName                                                   = "colorId"
	WorksheetSheetViewsSheetViewZoomScaleAttrName                                                 = "zoomScale"
	WorksheetSheetViewsSheetViewZoomScaleNormalAttrName                                           = "zoomScaleNormal"
	WorksheetSheetViewsSheetViewZoomScaleSheetLayoutViewAttrName                                  = "zoomScaleSheetLayoutView"
	WorksheetSheetViewsSheetViewZoomScalePageLayoutViewAttrName                                   = "zoomScalePageLayoutView"
	WorksheetSheetViewsSheetViewWorkbookViewIdAttrName                                            = "workbookViewId"
	WorksheetSheetViewsSheetViewPaneTagName                                                       = "pane"
	WorksheetSheetViewsSheetViewPaneXSplitAttrName                                                = "xSplit"
	WorksheetSheetViewsSheetViewPaneYSplitAttrName                                                = "ySplit"
	WorksheetSheetViewsSheetViewPaneTopLeftCellAttrName                                           = "topLeftCell"
	WorksheetSheetViewsSheetViewPaneActivePaneAttrName                                            = "activePane"
	WorksheetSheetViewsSheetViewPaneStateAttrName                                                 = "state"
	WorksheetSheetViewsSheetViewSelectionTagName                                                  = "selection"
	WorksheetSheetViewsSheetViewSelectionPaneAttrName                                             = "pane"
	WorksheetSheetViewsSheetViewSelectionActiveCellAttrName                                       = "activeCell"
	WorksheetSheetViewsSheetViewSelectionActiveCellIdAttrName                                     = "activeCellId"
	WorksheetSheetViewsSheetViewSelectionSqrefAttrName                                            = "sqref"
	WorksheetSheetViewsSheetViewPivotSelectionTagName                                             = "pivotSelection"
	WorksheetSheetViewsSheetViewPivotSelectionPaneAttrName                                        = "pane"
	WorksheetSheetViewsSheetViewPivotSelectionShowHeaderAttrName                                  = "showHeader"
	WorksheetSheetViewsSheetViewPivotSelectionLabelAttrName                                       = "label"
	WorksheetSheetViewsSheetViewPivotSelectionDataAttrName                                        = "data"
	WorksheetSheetViewsSheetViewPivotSelectionExtendableAttrName                                  = "extendable"
	WorksheetSheetViewsSheetViewPivotSelectionCountAttrName                                       = "count"
	WorksheetSheetViewsSheetViewPivotSelectionAxisAttrName                                        = "axis"
	WorksheetSheetViewsSheetViewPivotSelectionDimensionAttrName                                   = "dimension"
	WorksheetSheetViewsSheetViewPivotSelectionStartAttrName                                       = "start"
	WorksheetSheetViewsSheetViewPivotSelectionMinAttrName                                         = "min"
	WorksheetSheetViewsSheetViewPivotSelectionMaxAttrName                                         = "max"
	WorksheetSheetViewsSheetViewPivotSelectionActiveRowAttrName                                   = "activeRow"
	WorksheetSheetViewsSheetViewPivotSelectionActiveColAttrName                                   = "activeCol"
	WorksheetSheetViewsSheetViewPivotSelectionPreviousRowAttrName                                 = "previousRow"
	WorksheetSheetViewsSheetViewPivotSelectionPreviousColAttrName                                 = "previousCol"
	WorksheetSheetViewsSheetViewPivotSelectionClickAttrName                                       = "click"
	WorksheetSheetViewsSheetViewPivotSelectionIdAttrName                                          = "id"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTagName                                    = "pivotArea"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldAttrName                              = "field"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTypeAttrName                               = "type"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaDataOnlyAttrName                           = "dataOnly"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaLabelOnlyAttrName                          = "labelOnly"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandRowAttrName                           = "grandRow"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandColAttrName                           = "grandCol"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCacheIndexAttrName                         = "cacheIndex"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOutlineAttrName                            = "outline"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOffsetAttrName                             = "offset"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCollapsedLevelsAreSubtotalsAttrName        = "collapsedLevelsAreSubtotals"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaAxisAttrName                               = "axis"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldPositionAttrName                      = "fieldPosition"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesTagName                          = "references"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesCountAttrName                    = "count"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceTagName                 = "reference"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceFieldAttrName           = "field"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountAttrName           = "count"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSelectedAttrName        = "selected"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceByPositionAttrName      = "byPosition"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceRelativeAttrName        = "relative"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceDefaultSubtotalAttrName = "defaultSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSumSubtotalAttrName     = "sumSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountASubtotalAttrName  = "countASubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceAvgSubtotalAttrName     = "avgSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMaxSubtotalAttrName     = "maxSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMinSubtotalAttrName     = "minSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceProductSubtotalAttrName = "productSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountSubtotalAttrName   = "countSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevSubtotalAttrName  = "stdDevSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevPSubtotalAttrName = "stdDevPSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarSubtotalAttrName     = "varSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarPSubtotalAttrName    = "varPSubtotal"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXTagName                = "x"
	WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXVAttrName              = "v"
	WorksheetSheetFormatPrTagName                                                                 = "sheetFormatPr"
	WorksheetSheetFormatPrBaseColWidthAttrName                                                    = "baseColWidth"
	WorksheetSheetFormatPrDefaultColWidthAttrName                                                 = "defaultColWidth"
	WorksheetSheetFormatPrDefaultRowHeightAttrName                                                = "defaultRowHeight"
	WorksheetSheetFormatPrCustomHeightAttrName                                                    = "customHeight"
	WorksheetSheetFormatPrZeroHeightAttrName                                                      = "zeroHeight"
	WorksheetSheetFormatPrThickTopAttrName                                                        = "thickTop"
	WorksheetSheetFormatPrThickBottomAttrName                                                     = "thickBottom"
	WorksheetSheetFormatPrOutlineLevelRowAttrName                                                 = "outlineLevelRow"
	WorksheetSheetFormatPrOutlineLevelColAttrName                                                 = "outlineLevelCol"
	WorksheetColsTagName                                                                          = "cols"
	WorksheetColsColTagName                                                                       = "col"
	WorksheetColsColMinAttrName                                                                   = "min"
	WorksheetColsColMaxAttrName                                                                   = "max"
	WorksheetColsColWidthAttrName                                                                 = "width"
	WorksheetColsColStyleAttrName                                                                 = "style"
	WorksheetColsColHiddenAttrName                                                                = "hidden"
	WorksheetColsColBestFitAttrName                                                               = "bestFit"
	WorksheetColsColCustomWidthAttrName                                                           = "customWidth"
	WorksheetColsColPhoneticAttrName                                                              = "phonetic"
	WorksheetColsColOutlineLevelAttrName                                                          = "outlineLevel"
	WorksheetColsColCollapsedAttrName                                                             = "collapsed"
	WorksheetSheetDataTagName                                                                     = "sheetData"
	WorksheetSheetDataRowTagName                                                                  = "row"
	WorksheetSheetDataRowRAttrName                                                                = "r"
	WorksheetSheetDataRowSpansAttrName                                                            = "spans"
	WorksheetSheetDataRowSAttrName                                                                = "s"
	WorksheetSheetDataRowCustomFormatAttrName                                                     = "customFormat"
	WorksheetSheetDataRowHtAttrName                                                               = "ht"
	WorksheetSheetDataRowHiddenAttrName                                                           = "hidden"
	WorksheetSheetDataRowCustomHeightAttrName                                                     = "customHeight"
	WorksheetSheetDataRowOutlineLevelAttrName                                                     = "outlineLevel"
	WorksheetSheetDataRowCollapsedAttrName                                                        = "collapsed"
	WorksheetSheetDataRowThickTopAttrName                                                         = "thickTop"
	WorksheetSheetDataRowThickBotAttrName                                                         = "thickBot"
	WorksheetSheetDataRowPhAttrName                                                               = "ph"
	WorksheetSheetDataRowCTagName                                                                 = "c"
	WorksheetSheetDataRowCRAttrName                                                               = "r"
	WorksheetSheetDataRowCSAttrName                                                               = "s"
	WorksheetSheetDataRowCTAttrName                                                               = "t"
	WorksheetSheetDataRowCCmAttrName                                                              = "cm"
	WorksheetSheetDataRowCVmAttrName                                                              = "vm"
	WorksheetSheetDataRowCPhAttrName                                                              = "ph"
	WorksheetSheetDataRowCFTagName                                                                = "f"
	WorksheetSheetDataRowCFTAttrName                                                              = "t"
	WorksheetSheetDataRowCFAcaAttrName                                                            = "aca"
	WorksheetSheetDataRowCFRefAttrName                                                            = "ref"
	WorksheetSheetDataRowCFDt2DAttrName                                                           = "dt2D"
	WorksheetSheetDataRowCFDtrAttrName                                                            = "dtr"
	WorksheetSheetDataRowCFDel1AttrName                                                           = "del1"
	WorksheetSheetDataRowCFDel2AttrName                                                           = "del2"
	WorksheetSheetDataRowCFR1AttrName                                                             = "r1"
	WorksheetSheetDataRowCFR2AttrName                                                             = "r2"
	WorksheetSheetDataRowCFCaAttrName                                                             = "ca"
	WorksheetSheetDataRowCFSiAttrName                                                             = "si"
	WorksheetSheetDataRowCFBxAttrName                                                             = "bx"
	WorksheetSheetDataRowCVTagName                                                                = "v"
	WorksheetSheetDataRowCIsTagName                                                               = "is"
	WorksheetTablePartsTagName                                                                    = "tableParts"
	WorksheetTablePartsCountAttrName                                                              = "count"
	WorksheetTablePartsTablePartTagName                                                           = "tablePart"
	WorksheetTablePartsTablePartIdAttrName                                                        = "id"
)

func (xo *Worksheet) Name() string {
	return WorksheetTagName
}

func (xo *Worksheet) NameSpace() string {
	return xo.nameSpace
}

func (xo *Worksheet) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.sheetPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.dimension; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sheetViews; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sheetFormatPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.colss {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.sheetData; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.tableParts; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *Worksheet) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *Worksheet) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *Worksheet) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *Worksheet) RemoveAttribute(name xml.Name) {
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

func (xo *Worksheet) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *Worksheet) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *Worksheet) HasCharData() bool {
	return false
}

func (xo *Worksheet) CharData() string {
	return ""
}

func (xo *Worksheet) SetCharData(charData string) {
}

func (xo *Worksheet) HasChildren() bool {
	return true
}

func (xo *Worksheet) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetPrTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.sheetPr != nil {
			ch0 <- xo.sheetPr
		}
	}()

	name1 := WorksheetDimensionTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.dimension != nil {
			ch1 <- xo.dimension
		}
	}()

	name2 := WorksheetSheetViewsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.sheetViews != nil {
			ch2 <- xo.sheetViews
		}
	}()

	name3 := WorksheetSheetFormatPrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.sheetFormatPr != nil {
			ch3 <- xo.sheetFormatPr
		}
	}()

	name4 := WorksheetColsTagName
	ch4 := make(chan Element)
	go func() {
		defer close(ch4)
		for _, cxo := range xo.colss {
			ch4 <- cxo
		}
	}()

	name5 := WorksheetSheetDataTagName
	ch5 := make(chan Element)
	go func() {
		defer close(ch5)
		if xo.sheetData != nil {
			ch5 <- xo.sheetData
		}
	}()

	name6 := WorksheetTablePartsTagName
	ch6 := make(chan Element)
	go func() {
		defer close(ch6)
		if xo.tableParts != nil {
			ch6 <- xo.tableParts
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
	}
}

func (xo *Worksheet) Child(name string) Element {
	switch name {
	case WorksheetSheetPrTagName:
		return xo.sheetPr
	case WorksheetDimensionTagName:
		return xo.dimension
	case WorksheetSheetViewsTagName:
		return xo.sheetViews
	case WorksheetSheetFormatPrTagName:
		return xo.sheetFormatPr
	case WorksheetColsTagName:
		if len(xo.colss) > 0 {
			return xo.colss[0]
		}
	case WorksheetSheetDataTagName:
		return xo.sheetData
	case WorksheetTablePartsTagName:
		return xo.tableParts
	}

	return nil
}

func (xo *Worksheet) NewChild(name string) Element {
	switch name {
	case WorksheetSheetPrTagName:
		xo.sheetPr = &WorksheetSheetPr{}
		return xo.sheetPr
	case WorksheetDimensionTagName:
		xo.dimension = &WorksheetDimension{}
		return xo.dimension
	case WorksheetSheetViewsTagName:
		xo.sheetViews = &WorksheetSheetViews{}
		return xo.sheetViews
	case WorksheetSheetFormatPrTagName:
		xo.sheetFormatPr = &WorksheetSheetFormatPr{}
		return xo.sheetFormatPr
	case WorksheetColsTagName:
		cxo := &WorksheetCols{}
		xo.colss = append(xo.colss, cxo)
		return cxo
	case WorksheetSheetDataTagName:
		xo.sheetData = &WorksheetSheetData{}
		return xo.sheetData
	case WorksheetTablePartsTagName:
		xo.tableParts = &WorksheetTableParts{}
		return xo.tableParts
	}

	return nil
}

func (xo *Worksheet) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *Worksheet) SheetPr() *WorksheetSheetPr {
	return xo.sheetPr
}

func (xo *Worksheet) NewSheetPr() *WorksheetSheetPr {
	cxo := &WorksheetSheetPr{nameSpace: xo.nameSpace}
	xo.sheetPr = cxo
	return cxo
}

func (xo *Worksheet) DeleteSheetPr() {
	xo.sheetPr = nil
}

func (xo *Worksheet) Dimension() *WorksheetDimension {
	return xo.dimension
}

func (xo *Worksheet) NewDimension() *WorksheetDimension {
	cxo := &WorksheetDimension{nameSpace: xo.nameSpace}
	xo.dimension = cxo
	return cxo
}

func (xo *Worksheet) DeleteDimension() {
	xo.dimension = nil
}

func (xo *Worksheet) SheetViews() *WorksheetSheetViews {
	return xo.sheetViews
}

func (xo *Worksheet) NewSheetViews() *WorksheetSheetViews {
	cxo := &WorksheetSheetViews{nameSpace: xo.nameSpace}
	xo.sheetViews = cxo
	return cxo
}

func (xo *Worksheet) DeleteSheetViews() {
	xo.sheetViews = nil
}

func (xo *Worksheet) SheetFormatPr() *WorksheetSheetFormatPr {
	return xo.sheetFormatPr
}

func (xo *Worksheet) NewSheetFormatPr() *WorksheetSheetFormatPr {
	cxo := &WorksheetSheetFormatPr{nameSpace: xo.nameSpace}
	xo.sheetFormatPr = cxo
	return cxo
}

func (xo *Worksheet) DeleteSheetFormatPr() {
	xo.sheetFormatPr = nil
}

func (xo *Worksheet) Colss() []*WorksheetCols {
	return xo.colss
}

func (xo *Worksheet) NewCols() *WorksheetCols {
	cxo := &WorksheetCols{nameSpace: xo.nameSpace}
	xo.colss = append(xo.colss, cxo)
	return cxo
}

func (xo *Worksheet) UpdateColss(cxos []*WorksheetCols) {
	xo.colss = cxos
}

func (xo *Worksheet) SheetData() *WorksheetSheetData {
	return xo.sheetData
}

func (xo *Worksheet) NewSheetData() *WorksheetSheetData {
	cxo := &WorksheetSheetData{nameSpace: xo.nameSpace}
	xo.sheetData = cxo
	return cxo
}

func (xo *Worksheet) DeleteSheetData() {
	xo.sheetData = nil
}

func (xo *Worksheet) TableParts() *WorksheetTableParts {
	return xo.tableParts
}

func (xo *Worksheet) NewTableParts() *WorksheetTableParts {
	cxo := &WorksheetTableParts{nameSpace: xo.nameSpace}
	xo.tableParts = cxo
	return cxo
}

func (xo *Worksheet) DeleteTableParts() {
	xo.tableParts = nil
}

func (xo *WorksheetSheetPr) Name() string {
	return WorksheetSheetPrTagName
}

func (xo *WorksheetSheetPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.tabColor; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.outlinePr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.pageSetUpPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetPr) GetSyncHorizontal() string {
	name := xml.Name{Local: WorksheetSheetPrSyncHorizontalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetSyncHorizontal(value string) {
	name := xml.Name{Local: WorksheetSheetPrSyncHorizontalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveSyncHorizontal() {
	name := xml.Name{Local: WorksheetSheetPrSyncHorizontalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetSyncVertical() string {
	name := xml.Name{Local: WorksheetSheetPrSyncVerticalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetSyncVertical(value string) {
	name := xml.Name{Local: WorksheetSheetPrSyncVerticalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveSyncVertical() {
	name := xml.Name{Local: WorksheetSheetPrSyncVerticalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetSyncRef() string {
	name := xml.Name{Local: WorksheetSheetPrSyncRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetSyncRef(value string) {
	name := xml.Name{Local: WorksheetSheetPrSyncRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveSyncRef() {
	name := xml.Name{Local: WorksheetSheetPrSyncRefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetTransitionEvaluation() string {
	name := xml.Name{Local: WorksheetSheetPrTransitionEvaluationAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetTransitionEvaluation(value string) {
	name := xml.Name{Local: WorksheetSheetPrTransitionEvaluationAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveTransitionEvaluation() {
	name := xml.Name{Local: WorksheetSheetPrTransitionEvaluationAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetTransitionEntry() string {
	name := xml.Name{Local: WorksheetSheetPrTransitionEntryAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetTransitionEntry(value string) {
	name := xml.Name{Local: WorksheetSheetPrTransitionEntryAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveTransitionEntry() {
	name := xml.Name{Local: WorksheetSheetPrTransitionEntryAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetPublished() string {
	name := xml.Name{Local: WorksheetSheetPrPublishedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetPublished(value string) {
	name := xml.Name{Local: WorksheetSheetPrPublishedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemovePublished() {
	name := xml.Name{Local: WorksheetSheetPrPublishedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetCodeName() string {
	name := xml.Name{Local: WorksheetSheetPrCodeNameAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetCodeName(value string) {
	name := xml.Name{Local: WorksheetSheetPrCodeNameAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveCodeName() {
	name := xml.Name{Local: WorksheetSheetPrCodeNameAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetFilterMode() string {
	name := xml.Name{Local: WorksheetSheetPrFilterModeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetFilterMode(value string) {
	name := xml.Name{Local: WorksheetSheetPrFilterModeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveFilterMode() {
	name := xml.Name{Local: WorksheetSheetPrFilterModeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) GetEnableFormatConditionsCalculation() string {
	name := xml.Name{Local: WorksheetSheetPrEnableFormatConditionsCalculationAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPr) SetEnableFormatConditionsCalculation(value string) {
	name := xml.Name{Local: WorksheetSheetPrEnableFormatConditionsCalculationAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPr) RemoveEnableFormatConditionsCalculation() {
	name := xml.Name{Local: WorksheetSheetPrEnableFormatConditionsCalculationAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPr) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetPr) CharData() string {
	return ""
}

func (xo *WorksheetSheetPr) SetCharData(charData string) {
}

func (xo *WorksheetSheetPr) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetPr) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetPrTabColorTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.tabColor != nil {
			ch0 <- xo.tabColor
		}
	}()

	name1 := WorksheetSheetPrOutlinePrTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.outlinePr != nil {
			ch1 <- xo.outlinePr
		}
	}()

	name2 := WorksheetSheetPrPageSetUpPrTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.pageSetUpPr != nil {
			ch2 <- xo.pageSetUpPr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
	}
}

func (xo *WorksheetSheetPr) Child(name string) Element {
	switch name {
	case WorksheetSheetPrTabColorTagName:
		return xo.tabColor
	case WorksheetSheetPrOutlinePrTagName:
		return xo.outlinePr
	case WorksheetSheetPrPageSetUpPrTagName:
		return xo.pageSetUpPr
	}

	return nil
}

func (xo *WorksheetSheetPr) NewChild(name string) Element {
	switch name {
	case WorksheetSheetPrTabColorTagName:
		xo.tabColor = &WorksheetSheetPrTabColor{}
		return xo.tabColor
	case WorksheetSheetPrOutlinePrTagName:
		xo.outlinePr = &WorksheetSheetPrOutlinePr{}
		return xo.outlinePr
	case WorksheetSheetPrPageSetUpPrTagName:
		xo.pageSetUpPr = &WorksheetSheetPrPageSetUpPr{}
		return xo.pageSetUpPr
	}

	return nil
}

func (xo *WorksheetSheetPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetPr) TabColor() *WorksheetSheetPrTabColor {
	return xo.tabColor
}

func (xo *WorksheetSheetPr) NewTabColor() *WorksheetSheetPrTabColor {
	cxo := &WorksheetSheetPrTabColor{nameSpace: xo.nameSpace}
	xo.tabColor = cxo
	return cxo
}

func (xo *WorksheetSheetPr) DeleteTabColor() {
	xo.tabColor = nil
}

func (xo *WorksheetSheetPr) OutlinePr() *WorksheetSheetPrOutlinePr {
	return xo.outlinePr
}

func (xo *WorksheetSheetPr) NewOutlinePr() *WorksheetSheetPrOutlinePr {
	cxo := &WorksheetSheetPrOutlinePr{nameSpace: xo.nameSpace}
	xo.outlinePr = cxo
	return cxo
}

func (xo *WorksheetSheetPr) DeleteOutlinePr() {
	xo.outlinePr = nil
}

func (xo *WorksheetSheetPr) PageSetUpPr() *WorksheetSheetPrPageSetUpPr {
	return xo.pageSetUpPr
}

func (xo *WorksheetSheetPr) NewPageSetUpPr() *WorksheetSheetPrPageSetUpPr {
	cxo := &WorksheetSheetPrPageSetUpPr{nameSpace: xo.nameSpace}
	xo.pageSetUpPr = cxo
	return cxo
}

func (xo *WorksheetSheetPr) DeletePageSetUpPr() {
	xo.pageSetUpPr = nil
}

func (xo *WorksheetSheetPrTabColor) Name() string {
	return WorksheetSheetPrTabColorTagName
}

func (xo *WorksheetSheetPrTabColor) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetPrTabColor) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetPrTabColor) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetPrTabColor) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetPrTabColor) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetPrTabColor) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetPrTabColor) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetPrTabColor) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetPrTabColor) GetAuto() string {
	name := xml.Name{Local: WorksheetSheetPrTabColorAutoAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) SetAuto(value string) {
	name := xml.Name{Local: WorksheetSheetPrTabColorAutoAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrTabColor) RemoveAuto() {
	name := xml.Name{Local: WorksheetSheetPrTabColorAutoAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) GetIndexed() string {
	name := xml.Name{Local: WorksheetSheetPrTabColorIndexedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) SetIndexed(value string) {
	name := xml.Name{Local: WorksheetSheetPrTabColorIndexedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrTabColor) RemoveIndexed() {
	name := xml.Name{Local: WorksheetSheetPrTabColorIndexedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) GetRgb() string {
	name := xml.Name{Local: WorksheetSheetPrTabColorRgbAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) SetRgb(value string) {
	name := xml.Name{Local: WorksheetSheetPrTabColorRgbAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrTabColor) RemoveRgb() {
	name := xml.Name{Local: WorksheetSheetPrTabColorRgbAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) GetTheme() string {
	name := xml.Name{Local: WorksheetSheetPrTabColorThemeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) SetTheme(value string) {
	name := xml.Name{Local: WorksheetSheetPrTabColorThemeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrTabColor) RemoveTheme() {
	name := xml.Name{Local: WorksheetSheetPrTabColorThemeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) GetTint() string {
	name := xml.Name{Local: WorksheetSheetPrTabColorTintAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) SetTint(value string) {
	name := xml.Name{Local: WorksheetSheetPrTabColorTintAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrTabColor) RemoveTint() {
	name := xml.Name{Local: WorksheetSheetPrTabColorTintAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrTabColor) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetPrTabColor) CharData() string {
	return ""
}

func (xo *WorksheetSheetPrTabColor) SetCharData(charData string) {
}

func (xo *WorksheetSheetPrTabColor) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetPrTabColor) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetPrTabColor) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetPrTabColor) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetPrTabColor) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetPrOutlinePr) Name() string {
	return WorksheetSheetPrOutlinePrTagName
}

func (xo *WorksheetSheetPrOutlinePr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetPrOutlinePr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetPrOutlinePr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetPrOutlinePr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetPrOutlinePr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetPrOutlinePr) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetPrOutlinePr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetPrOutlinePr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetPrOutlinePr) GetApplyStyles() string {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrApplyStylesAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) SetApplyStyles(value string) {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrApplyStylesAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrOutlinePr) RemoveApplyStyles() {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrApplyStylesAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) GetSummaryBelow() string {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrSummaryBelowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) SetSummaryBelow(value string) {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrSummaryBelowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrOutlinePr) RemoveSummaryBelow() {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrSummaryBelowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) GetSummaryRight() string {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrSummaryRightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) SetSummaryRight(value string) {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrSummaryRightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrOutlinePr) RemoveSummaryRight() {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrSummaryRightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) GetShowOutlineSymbols() string {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrShowOutlineSymbolsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) SetShowOutlineSymbols(value string) {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrShowOutlineSymbolsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrOutlinePr) RemoveShowOutlineSymbols() {
	name := xml.Name{Local: WorksheetSheetPrOutlinePrShowOutlineSymbolsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrOutlinePr) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetPrOutlinePr) CharData() string {
	return ""
}

func (xo *WorksheetSheetPrOutlinePr) SetCharData(charData string) {
}

func (xo *WorksheetSheetPrOutlinePr) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetPrOutlinePr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetPrOutlinePr) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetPrOutlinePr) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetPrOutlinePr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetPrPageSetUpPr) Name() string {
	return WorksheetSheetPrPageSetUpPrTagName
}

func (xo *WorksheetSheetPrPageSetUpPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetPrPageSetUpPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetPrPageSetUpPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetPrPageSetUpPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetPrPageSetUpPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetPrPageSetUpPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetPrPageSetUpPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetPrPageSetUpPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetPrPageSetUpPr) GetAutoPageBreaks() string {
	name := xml.Name{Local: WorksheetSheetPrPageSetUpPrAutoPageBreaksAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrPageSetUpPr) SetAutoPageBreaks(value string) {
	name := xml.Name{Local: WorksheetSheetPrPageSetUpPrAutoPageBreaksAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrPageSetUpPr) RemoveAutoPageBreaks() {
	name := xml.Name{Local: WorksheetSheetPrPageSetUpPrAutoPageBreaksAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrPageSetUpPr) GetFitToPage() string {
	name := xml.Name{Local: WorksheetSheetPrPageSetUpPrFitToPageAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetPrPageSetUpPr) SetFitToPage(value string) {
	name := xml.Name{Local: WorksheetSheetPrPageSetUpPrFitToPageAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetPrPageSetUpPr) RemoveFitToPage() {
	name := xml.Name{Local: WorksheetSheetPrPageSetUpPrFitToPageAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetPrPageSetUpPr) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetPrPageSetUpPr) CharData() string {
	return ""
}

func (xo *WorksheetSheetPrPageSetUpPr) SetCharData(charData string) {
}

func (xo *WorksheetSheetPrPageSetUpPr) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetPrPageSetUpPr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetPrPageSetUpPr) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetPrPageSetUpPr) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetPrPageSetUpPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetDimension) Name() string {
	return WorksheetDimensionTagName
}

func (xo *WorksheetDimension) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetDimension) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetDimension) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetDimension) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetDimension) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetDimension) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetDimension) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetDimension) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetDimension) GetRef() string {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetDimension) SetRef(value string) {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetDimension) RemoveRef() {
	name := xml.Name{Local: WorksheetDimensionRefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetDimension) HasCharData() bool {
	return false
}

func (xo *WorksheetDimension) CharData() string {
	return ""
}

func (xo *WorksheetDimension) SetCharData(charData string) {
}

func (xo *WorksheetDimension) HasChildren() bool {
	return false
}

func (xo *WorksheetDimension) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetDimension) Child(name string) Element {
	return nil
}

func (xo *WorksheetDimension) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetDimension) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViews) Name() string {
	return WorksheetSheetViewsTagName
}

func (xo *WorksheetSheetViews) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViews) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.sheetViews {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetViews) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViews) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViews) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViews) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViews) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViews) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViews) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViews) CharData() string {
	return ""
}

func (xo *WorksheetSheetViews) SetCharData(charData string) {
}

func (xo *WorksheetSheetViews) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetViews) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetViewsSheetViewTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.sheetViews {
			ch0 <- cxo
		}
	}()

	name1 := ExtLstTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.extLst != nil {
			ch1 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *WorksheetSheetViews) Child(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewTagName:
		if len(xo.sheetViews) > 0 {
			return xo.sheetViews[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViews) NewChild(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewTagName:
		cxo := &WorksheetSheetViewsSheetView{}
		xo.sheetViews = append(xo.sheetViews, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViews) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViews) SheetViews() []*WorksheetSheetViewsSheetView {
	return xo.sheetViews
}

func (xo *WorksheetSheetViews) NewSheetView() *WorksheetSheetViewsSheetView {
	cxo := &WorksheetSheetViewsSheetView{nameSpace: xo.nameSpace}
	xo.sheetViews = append(xo.sheetViews, cxo)
	return cxo
}

func (xo *WorksheetSheetViews) UpdateSheetViews(cxos []*WorksheetSheetViewsSheetView) {
	xo.sheetViews = cxos
}

func (xo *WorksheetSheetViews) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetViews) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetViews) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetViewsSheetView) Name() string {
	return WorksheetSheetViewsSheetViewTagName
}

func (xo *WorksheetSheetViewsSheetView) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetView) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.pane; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.selections {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.pivotSelections {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetViewsSheetView) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetView) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetView) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetView) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetView) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetView) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetView) GetWindowProtection() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewWindowProtectionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetWindowProtection(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewWindowProtectionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveWindowProtection() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewWindowProtectionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowFormulas() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowFormulasAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowFormulas(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowFormulasAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowFormulas() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowFormulasAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowGridLines() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowGridLinesAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowGridLines(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowGridLinesAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowGridLines() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowGridLinesAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowRowColHeaders() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowRowColHeadersAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowRowColHeaders(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowRowColHeadersAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowRowColHeaders() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowRowColHeadersAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowZeros() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowZerosAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowZeros(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowZerosAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowZeros() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowZerosAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetRightToLeft() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewRightToLeftAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetRightToLeft(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewRightToLeftAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveRightToLeft() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewRightToLeftAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetTabSelected() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewTabSelectedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetTabSelected(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewTabSelectedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveTabSelected() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewTabSelectedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowRuler() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowRulerAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowRuler(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowRulerAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowRuler() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowRulerAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowOutlineSymbols() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowOutlineSymbolsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowOutlineSymbols(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowOutlineSymbolsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowOutlineSymbols() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowOutlineSymbolsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetDefaultGridColor() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewDefaultGridColorAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetDefaultGridColor(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewDefaultGridColorAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveDefaultGridColor() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewDefaultGridColorAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetShowWhiteSpace() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowWhiteSpaceAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetShowWhiteSpace(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowWhiteSpaceAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveShowWhiteSpace() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewShowWhiteSpaceAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetView() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewViewAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetView(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewViewAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveView() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewViewAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetTopLeftCell() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewTopLeftCellAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetTopLeftCell(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewTopLeftCellAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveTopLeftCell() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewTopLeftCellAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetColorId() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewColorIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetColorId(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewColorIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveColorId() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewColorIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetZoomScale() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetZoomScale(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveZoomScale() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetZoomScaleNormal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleNormalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetZoomScaleNormal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleNormalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveZoomScaleNormal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleNormalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetZoomScaleSheetLayoutView() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleSheetLayoutViewAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetZoomScaleSheetLayoutView(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleSheetLayoutViewAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveZoomScaleSheetLayoutView() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScaleSheetLayoutViewAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetZoomScalePageLayoutView() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScalePageLayoutViewAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetZoomScalePageLayoutView(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScalePageLayoutViewAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveZoomScalePageLayoutView() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewZoomScalePageLayoutViewAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) GetWorkbookViewId() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewWorkbookViewIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) SetWorkbookViewId(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewWorkbookViewIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetView) RemoveWorkbookViewId() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewWorkbookViewIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetView) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetView) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetView) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetView) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetViewsSheetView) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetViewsSheetViewPaneTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.pane != nil {
			ch0 <- xo.pane
		}
	}()

	name1 := WorksheetSheetViewsSheetViewSelectionTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.selections {
			ch1 <- cxo
		}
	}()

	name2 := WorksheetSheetViewsSheetViewPivotSelectionTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.pivotSelections {
			ch2 <- cxo
		}
	}()

	name3 := ExtLstTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.extLst != nil {
			ch3 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *WorksheetSheetViewsSheetView) Child(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPaneTagName:
		return xo.pane
	case WorksheetSheetViewsSheetViewSelectionTagName:
		if len(xo.selections) > 0 {
			return xo.selections[0]
		}
	case WorksheetSheetViewsSheetViewPivotSelectionTagName:
		if len(xo.pivotSelections) > 0 {
			return xo.pivotSelections[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetView) NewChild(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPaneTagName:
		xo.pane = &WorksheetSheetViewsSheetViewPane{}
		return xo.pane
	case WorksheetSheetViewsSheetViewSelectionTagName:
		cxo := &WorksheetSheetViewsSheetViewSelection{}
		xo.selections = append(xo.selections, cxo)
		return cxo
	case WorksheetSheetViewsSheetViewPivotSelectionTagName:
		cxo := &WorksheetSheetViewsSheetViewPivotSelection{}
		xo.pivotSelections = append(xo.pivotSelections, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetView) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetView) Pane() *WorksheetSheetViewsSheetViewPane {
	return xo.pane
}

func (xo *WorksheetSheetViewsSheetView) NewPane() *WorksheetSheetViewsSheetViewPane {
	cxo := &WorksheetSheetViewsSheetViewPane{nameSpace: xo.nameSpace}
	xo.pane = cxo
	return cxo
}

func (xo *WorksheetSheetViewsSheetView) DeletePane() {
	xo.pane = nil
}

func (xo *WorksheetSheetViewsSheetView) Selections() []*WorksheetSheetViewsSheetViewSelection {
	return xo.selections
}

func (xo *WorksheetSheetViewsSheetView) NewSelection() *WorksheetSheetViewsSheetViewSelection {
	cxo := &WorksheetSheetViewsSheetViewSelection{nameSpace: xo.nameSpace}
	xo.selections = append(xo.selections, cxo)
	return cxo
}

func (xo *WorksheetSheetViewsSheetView) UpdateSelections(cxos []*WorksheetSheetViewsSheetViewSelection) {
	xo.selections = cxos
}

func (xo *WorksheetSheetViewsSheetView) PivotSelections() []*WorksheetSheetViewsSheetViewPivotSelection {
	return xo.pivotSelections
}

func (xo *WorksheetSheetViewsSheetView) NewPivotSelection() *WorksheetSheetViewsSheetViewPivotSelection {
	cxo := &WorksheetSheetViewsSheetViewPivotSelection{nameSpace: xo.nameSpace}
	xo.pivotSelections = append(xo.pivotSelections, cxo)
	return cxo
}

func (xo *WorksheetSheetViewsSheetView) UpdatePivotSelections(cxos []*WorksheetSheetViewsSheetViewPivotSelection) {
	xo.pivotSelections = cxos
}

func (xo *WorksheetSheetViewsSheetView) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetViewsSheetView) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetViewsSheetView) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetViewsSheetViewPane) Name() string {
	return WorksheetSheetViewsSheetViewPaneTagName
}

func (xo *WorksheetSheetViewsSheetViewPane) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPane) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPane) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewPane) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewPane) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewPane) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewPane) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) GetXSplit() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneXSplitAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) SetXSplit(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneXSplitAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) RemoveXSplit() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneXSplitAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) GetYSplit() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneYSplitAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) SetYSplit(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneYSplitAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) RemoveYSplit() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneYSplitAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) GetTopLeftCell() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneTopLeftCellAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) SetTopLeftCell(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneTopLeftCellAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) RemoveTopLeftCell() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneTopLeftCellAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) GetActivePane() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneActivePaneAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) SetActivePane(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneActivePaneAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) RemoveActivePane() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneActivePaneAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) GetState() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneStateAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) SetState(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneStateAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPane) RemoveState() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPaneStateAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPane) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPane) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewPane) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewPane) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPane) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewPane) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewPane) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewPane) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetViewSelection) Name() string {
	return WorksheetSheetViewsSheetViewSelectionTagName
}

func (xo *WorksheetSheetViewsSheetViewSelection) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetViewsSheetViewSelection) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewSelection) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewSelection) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewSelection) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewSelection) GetPane() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionPaneAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetPane(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionPaneAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewSelection) RemovePane() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionPaneAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) GetActiveCell() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionActiveCellAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetActiveCell(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionActiveCellAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewSelection) RemoveActiveCell() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionActiveCellAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) GetActiveCellId() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionActiveCellIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetActiveCellId(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionActiveCellIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewSelection) RemoveActiveCellId() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionActiveCellIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) GetSqref() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionSqrefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetSqref(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionSqrefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewSelection) RemoveSqref() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewSelectionSqrefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewSelection) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewSelection) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewSelection) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewSelection) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewSelection) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewSelection) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewSelection) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewSelection) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) Name() string {
	return WorksheetSheetViewsSheetViewPivotSelectionTagName
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.pivotArea; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetPane() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPaneAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetPane(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPaneAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemovePane() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPaneAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetShowHeader() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionShowHeaderAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetShowHeader(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionShowHeaderAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveShowHeader() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionShowHeaderAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetLabel() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionLabelAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetLabel(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionLabelAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveLabel() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionLabelAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetData() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionDataAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetData(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionDataAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveData() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionDataAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetExtendable() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionExtendableAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetExtendable(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionExtendableAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveExtendable() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionExtendableAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetCount() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetCount(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveCount() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetAxis() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionAxisAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetAxis(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionAxisAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveAxis() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionAxisAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetDimension() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionDimensionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetDimension(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionDimensionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveDimension() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionDimensionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetStart() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionStartAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetStart(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionStartAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveStart() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionStartAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetMin() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionMinAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetMin(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionMinAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveMin() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionMinAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetMax() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionMaxAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetMax(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionMaxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveMax() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionMaxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetActiveRow() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionActiveRowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetActiveRow(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionActiveRowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveActiveRow() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionActiveRowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetActiveCol() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionActiveColAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetActiveCol(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionActiveColAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveActiveCol() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionActiveColAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetPreviousRow() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPreviousRowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetPreviousRow(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPreviousRowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemovePreviousRow() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPreviousRowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetPreviousCol() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPreviousColAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetPreviousCol(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPreviousColAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemovePreviousCol() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPreviousColAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetClick() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionClickAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetClick(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionClickAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveClick() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionClickAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorksheetSheetViewsSheetViewPivotSelectionIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetSheetViewsSheetViewPivotSelectionIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) RemoveId(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetSheetViewsSheetViewPivotSelectionIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.pivotArea != nil {
			ch0 <- xo.pivotArea
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) Child(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTagName:
		return xo.pivotArea
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) NewChild(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTagName:
		xo.pivotArea = &WorksheetSheetViewsSheetViewPivotSelectionPivotArea{}
		return xo.pivotArea
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) PivotArea() *WorksheetSheetViewsSheetViewPivotSelectionPivotArea {
	return xo.pivotArea
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) NewPivotArea() *WorksheetSheetViewsSheetViewPivotSelectionPivotArea {
	cxo := &WorksheetSheetViewsSheetViewPivotSelectionPivotArea{nameSpace: xo.nameSpace}
	xo.pivotArea = cxo
	return cxo
}

func (xo *WorksheetSheetViewsSheetViewPivotSelection) DeletePivotArea() {
	xo.pivotArea = nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) Name() string {
	return WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTagName
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.references; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetField() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetField(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveField() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetType() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTypeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetType(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTypeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveType() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaTypeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetDataOnly() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaDataOnlyAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetDataOnly(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaDataOnlyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveDataOnly() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaDataOnlyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetLabelOnly() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaLabelOnlyAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetLabelOnly(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaLabelOnlyAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveLabelOnly() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaLabelOnlyAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetGrandRow() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandRowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetGrandRow(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandRowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveGrandRow() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandRowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetGrandCol() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandColAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetGrandCol(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandColAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveGrandCol() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaGrandColAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetCacheIndex() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCacheIndexAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetCacheIndex(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCacheIndexAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveCacheIndex() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCacheIndexAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetOutline() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOutlineAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetOutline(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOutlineAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveOutline() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOutlineAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetOffset() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOffsetAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetOffset(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOffsetAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveOffset() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaOffsetAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetCollapsedLevelsAreSubtotals() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCollapsedLevelsAreSubtotalsAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetCollapsedLevelsAreSubtotals(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCollapsedLevelsAreSubtotalsAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveCollapsedLevelsAreSubtotals() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaCollapsedLevelsAreSubtotalsAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetAxis() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaAxisAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetAxis(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaAxisAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveAxis() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaAxisAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) GetFieldPosition() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldPositionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetFieldPosition(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldPositionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) RemoveFieldPosition() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaFieldPositionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.references != nil {
			ch0 <- xo.references
		}
	}()

	name1 := ExtLstTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.extLst != nil {
			ch1 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) Child(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesTagName:
		return xo.references
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) NewChild(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesTagName:
		xo.references = &WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences{}
		return xo.references
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) References() *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences {
	return xo.references
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) NewReferences() *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences {
	cxo := &WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences{nameSpace: xo.nameSpace}
	xo.references = cxo
	return cxo
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) DeleteReferences() {
	xo.references = nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotArea) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) Name() string {
	return WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesTagName
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.references {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) GetCount() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) SetCount(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) RemoveCount() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.references {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) Child(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceTagName:
		if len(xo.references) > 0 {
			return xo.references[0]
		}
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) NewChild(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceTagName:
		cxo := &WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference{}
		xo.references = append(xo.references, cxo)
		return cxo
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) References() []*WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference {
	return xo.references
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) NewReference() *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference {
	cxo := &WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference{nameSpace: xo.nameSpace}
	xo.references = append(xo.references, cxo)
	return cxo
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferences) UpdateReferences(cxos []*WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) {
	xo.references = cxos
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) Name() string {
	return WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceTagName
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.xs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetField() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceFieldAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetField(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceFieldAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveField() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceFieldAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetCount() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetCount(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveCount() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetSelected() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSelectedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetSelected(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSelectedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveSelected() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSelectedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetByPosition() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceByPositionAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetByPosition(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceByPositionAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveByPosition() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceByPositionAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetRelative() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceRelativeAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetRelative(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceRelativeAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveRelative() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceRelativeAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetDefaultSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceDefaultSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetDefaultSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceDefaultSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveDefaultSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceDefaultSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetSumSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSumSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetSumSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSumSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveSumSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceSumSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetCountASubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountASubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetCountASubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountASubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveCountASubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountASubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetAvgSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceAvgSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetAvgSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceAvgSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveAvgSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceAvgSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetMaxSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMaxSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetMaxSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMaxSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveMaxSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMaxSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetMinSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMinSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetMinSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMinSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveMinSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceMinSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetProductSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceProductSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetProductSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceProductSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveProductSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceProductSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetCountSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetCountSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveCountSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceCountSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetStdDevSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetStdDevSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveStdDevSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetStdDevPSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevPSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetStdDevPSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevPSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveStdDevPSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceStdDevPSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetVarSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetVarSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveVarSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) GetVarPSubtotal() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarPSubtotalAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetVarPSubtotal(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarPSubtotalAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) RemoveVarPSubtotal() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceVarPSubtotalAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.xs {
			ch0 <- cxo
		}
	}()

	name1 := ExtLstTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.extLst != nil {
			ch1 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) Child(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXTagName:
		if len(xo.xs) > 0 {
			return xo.xs[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) NewChild(name string) Element {
	switch name {
	case WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXTagName:
		cxo := &WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX{}
		xo.xs = append(xo.xs, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) Xs() []*WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX {
	return xo.xs
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) NewX() *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX {
	cxo := &WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX{nameSpace: xo.nameSpace}
	xo.xs = append(xo.xs, cxo)
	return cxo
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) UpdateXs(cxos []*WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) {
	xo.xs = cxos
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReference) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) Name() string {
	return WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXTagName
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) GetV() string {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXVAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) SetV(value string) {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXVAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) RemoveV() {
	name := xml.Name{Local: WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceXVAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) CharData() string {
	return ""
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) SetCharData(charData string) {
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetViewsSheetViewPivotSelectionPivotAreaReferencesReferenceX) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetFormatPr) Name() string {
	return WorksheetSheetFormatPrTagName
}

func (xo *WorksheetSheetFormatPr) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetFormatPr) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetFormatPr) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetFormatPr) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetFormatPr) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetFormatPr) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetFormatPr) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetFormatPr) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetFormatPr) GetBaseColWidth() string {
	name := xml.Name{Local: WorksheetSheetFormatPrBaseColWidthAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetBaseColWidth(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrBaseColWidthAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveBaseColWidth() {
	name := xml.Name{Local: WorksheetSheetFormatPrBaseColWidthAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetDefaultColWidth() string {
	name := xml.Name{Local: WorksheetSheetFormatPrDefaultColWidthAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetDefaultColWidth(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrDefaultColWidthAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveDefaultColWidth() {
	name := xml.Name{Local: WorksheetSheetFormatPrDefaultColWidthAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetDefaultRowHeight() string {
	name := xml.Name{Local: WorksheetSheetFormatPrDefaultRowHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetDefaultRowHeight(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrDefaultRowHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveDefaultRowHeight() {
	name := xml.Name{Local: WorksheetSheetFormatPrDefaultRowHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetCustomHeight() string {
	name := xml.Name{Local: WorksheetSheetFormatPrCustomHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetCustomHeight(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrCustomHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveCustomHeight() {
	name := xml.Name{Local: WorksheetSheetFormatPrCustomHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetZeroHeight() string {
	name := xml.Name{Local: WorksheetSheetFormatPrZeroHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetZeroHeight(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrZeroHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveZeroHeight() {
	name := xml.Name{Local: WorksheetSheetFormatPrZeroHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetThickTop() string {
	name := xml.Name{Local: WorksheetSheetFormatPrThickTopAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetThickTop(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrThickTopAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveThickTop() {
	name := xml.Name{Local: WorksheetSheetFormatPrThickTopAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetThickBottom() string {
	name := xml.Name{Local: WorksheetSheetFormatPrThickBottomAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetThickBottom(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrThickBottomAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveThickBottom() {
	name := xml.Name{Local: WorksheetSheetFormatPrThickBottomAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetOutlineLevelRow() string {
	name := xml.Name{Local: WorksheetSheetFormatPrOutlineLevelRowAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetOutlineLevelRow(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrOutlineLevelRowAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveOutlineLevelRow() {
	name := xml.Name{Local: WorksheetSheetFormatPrOutlineLevelRowAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) GetOutlineLevelCol() string {
	name := xml.Name{Local: WorksheetSheetFormatPrOutlineLevelColAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetFormatPr) SetOutlineLevelCol(value string) {
	name := xml.Name{Local: WorksheetSheetFormatPrOutlineLevelColAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetFormatPr) RemoveOutlineLevelCol() {
	name := xml.Name{Local: WorksheetSheetFormatPrOutlineLevelColAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetFormatPr) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetFormatPr) CharData() string {
	return ""
}

func (xo *WorksheetSheetFormatPr) SetCharData(charData string) {
}

func (xo *WorksheetSheetFormatPr) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetFormatPr) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetFormatPr) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetFormatPr) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetFormatPr) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetCols) Name() string {
	return WorksheetColsTagName
}

func (xo *WorksheetCols) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetCols) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.cols {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetCols) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetCols) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetCols) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetCols) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetCols) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetCols) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetCols) HasCharData() bool {
	return false
}

func (xo *WorksheetCols) CharData() string {
	return ""
}

func (xo *WorksheetCols) SetCharData(charData string) {
}

func (xo *WorksheetCols) HasChildren() bool {
	return true
}

func (xo *WorksheetCols) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetColsColTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.cols {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetCols) Child(name string) Element {
	switch name {
	case WorksheetColsColTagName:
		if len(xo.cols) > 0 {
			return xo.cols[0]
		}
	}

	return nil
}

func (xo *WorksheetCols) NewChild(name string) Element {
	switch name {
	case WorksheetColsColTagName:
		cxo := &WorksheetColsCol{}
		xo.cols = append(xo.cols, cxo)
		return cxo
	}

	return nil
}

func (xo *WorksheetCols) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetCols) Cols() []*WorksheetColsCol {
	return xo.cols
}

func (xo *WorksheetCols) NewCol() *WorksheetColsCol {
	cxo := &WorksheetColsCol{nameSpace: xo.nameSpace}
	xo.cols = append(xo.cols, cxo)
	return cxo
}

func (xo *WorksheetCols) UpdateCols(cxos []*WorksheetColsCol) {
	xo.cols = cxos
}

func (xo *WorksheetColsCol) Name() string {
	return WorksheetColsColTagName
}

func (xo *WorksheetColsCol) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetColsCol) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetColsCol) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetColsCol) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetColsCol) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetColsCol) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetColsCol) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetColsCol) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetColsCol) GetMin() string {
	name := xml.Name{Local: WorksheetColsColMinAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetMin(value string) {
	name := xml.Name{Local: WorksheetColsColMinAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveMin() {
	name := xml.Name{Local: WorksheetColsColMinAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetMax() string {
	name := xml.Name{Local: WorksheetColsColMaxAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetMax(value string) {
	name := xml.Name{Local: WorksheetColsColMaxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveMax() {
	name := xml.Name{Local: WorksheetColsColMaxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetWidth() string {
	name := xml.Name{Local: WorksheetColsColWidthAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetWidth(value string) {
	name := xml.Name{Local: WorksheetColsColWidthAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveWidth() {
	name := xml.Name{Local: WorksheetColsColWidthAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetStyle() string {
	name := xml.Name{Local: WorksheetColsColStyleAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetStyle(value string) {
	name := xml.Name{Local: WorksheetColsColStyleAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveStyle() {
	name := xml.Name{Local: WorksheetColsColStyleAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetHidden() string {
	name := xml.Name{Local: WorksheetColsColHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetHidden(value string) {
	name := xml.Name{Local: WorksheetColsColHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveHidden() {
	name := xml.Name{Local: WorksheetColsColHiddenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetBestFit() string {
	name := xml.Name{Local: WorksheetColsColBestFitAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetBestFit(value string) {
	name := xml.Name{Local: WorksheetColsColBestFitAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveBestFit() {
	name := xml.Name{Local: WorksheetColsColBestFitAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetCustomWidth() string {
	name := xml.Name{Local: WorksheetColsColCustomWidthAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetCustomWidth(value string) {
	name := xml.Name{Local: WorksheetColsColCustomWidthAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveCustomWidth() {
	name := xml.Name{Local: WorksheetColsColCustomWidthAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetPhonetic() string {
	name := xml.Name{Local: WorksheetColsColPhoneticAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetPhonetic(value string) {
	name := xml.Name{Local: WorksheetColsColPhoneticAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemovePhonetic() {
	name := xml.Name{Local: WorksheetColsColPhoneticAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetOutlineLevel() string {
	name := xml.Name{Local: WorksheetColsColOutlineLevelAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetOutlineLevel(value string) {
	name := xml.Name{Local: WorksheetColsColOutlineLevelAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveOutlineLevel() {
	name := xml.Name{Local: WorksheetColsColOutlineLevelAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) GetCollapsed() string {
	name := xml.Name{Local: WorksheetColsColCollapsedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetColsCol) SetCollapsed(value string) {
	name := xml.Name{Local: WorksheetColsColCollapsedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetColsCol) RemoveCollapsed() {
	name := xml.Name{Local: WorksheetColsColCollapsedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetColsCol) HasCharData() bool {
	return false
}

func (xo *WorksheetColsCol) CharData() string {
	return ""
}

func (xo *WorksheetColsCol) SetCharData(charData string) {
}

func (xo *WorksheetColsCol) HasChildren() bool {
	return false
}

func (xo *WorksheetColsCol) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetColsCol) Child(name string) Element {
	return nil
}

func (xo *WorksheetColsCol) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetColsCol) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetData) Name() string {
	return WorksheetSheetDataTagName
}

func (xo *WorksheetSheetData) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetData) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetData) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetData) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetData) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetData) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetData) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetData) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetData) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetData) CharData() string {
	return ""
}

func (xo *WorksheetSheetData) SetCharData(charData string) {
}

func (xo *WorksheetSheetData) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetData) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetDataRowTagName
	ch0 := xo.rowWriteCh
	if ch0 == nil {
		ch0 = make(chan Element)
		close(ch0)
	}

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetSheetData) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetData) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetData) NewAsyncChild(name string) (Element, func()) {
	switch name {
	case WorksheetSheetDataRowTagName:
		if xo.rowReadCh != nil {
			cxo := &WorksheetSheetDataRow{}
			return cxo, func() { xo.rowReadCh <- cxo }
		}
	}

	return nil, nil
}

func (xo *WorksheetSheetData) SetRowReadCh(ch chan *WorksheetSheetDataRow) {
	xo.rowReadCh = ch
}

func (xo *WorksheetSheetData) SetRowWriteCh(ch chan Element) {
	xo.rowWriteCh = ch
}

func (xo *WorksheetSheetDataRow) Name() string {
	return WorksheetSheetDataRowTagName
}

func (xo *WorksheetSheetDataRow) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRow) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.cs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetDataRow) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRow) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRow) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRow) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRow) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRow) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRow) GetR() string {
	name := xml.Name{Local: WorksheetSheetDataRowRAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetR(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveR() {
	name := xml.Name{Local: WorksheetSheetDataRowRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetSpans() string {
	name := xml.Name{Local: WorksheetSheetDataRowSpansAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetSpans(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowSpansAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveSpans() {
	name := xml.Name{Local: WorksheetSheetDataRowSpansAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetS() string {
	name := xml.Name{Local: WorksheetSheetDataRowSAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetS(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveS() {
	name := xml.Name{Local: WorksheetSheetDataRowSAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetCustomFormat() string {
	name := xml.Name{Local: WorksheetSheetDataRowCustomFormatAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetCustomFormat(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCustomFormatAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveCustomFormat() {
	name := xml.Name{Local: WorksheetSheetDataRowCustomFormatAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetHt() string {
	name := xml.Name{Local: WorksheetSheetDataRowHtAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetHt(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowHtAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveHt() {
	name := xml.Name{Local: WorksheetSheetDataRowHtAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetHidden() string {
	name := xml.Name{Local: WorksheetSheetDataRowHiddenAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetHidden(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowHiddenAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveHidden() {
	name := xml.Name{Local: WorksheetSheetDataRowHiddenAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetCustomHeight() string {
	name := xml.Name{Local: WorksheetSheetDataRowCustomHeightAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetCustomHeight(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCustomHeightAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveCustomHeight() {
	name := xml.Name{Local: WorksheetSheetDataRowCustomHeightAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetOutlineLevel() string {
	name := xml.Name{Local: WorksheetSheetDataRowOutlineLevelAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetOutlineLevel(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowOutlineLevelAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveOutlineLevel() {
	name := xml.Name{Local: WorksheetSheetDataRowOutlineLevelAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetCollapsed() string {
	name := xml.Name{Local: WorksheetSheetDataRowCollapsedAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetCollapsed(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCollapsedAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveCollapsed() {
	name := xml.Name{Local: WorksheetSheetDataRowCollapsedAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetThickTop() string {
	name := xml.Name{Local: WorksheetSheetDataRowThickTopAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetThickTop(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowThickTopAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveThickTop() {
	name := xml.Name{Local: WorksheetSheetDataRowThickTopAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetThickBot() string {
	name := xml.Name{Local: WorksheetSheetDataRowThickBotAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetThickBot(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowThickBotAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemoveThickBot() {
	name := xml.Name{Local: WorksheetSheetDataRowThickBotAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) GetPh() string {
	name := xml.Name{Local: WorksheetSheetDataRowPhAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRow) SetPh(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowPhAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRow) RemovePh() {
	name := xml.Name{Local: WorksheetSheetDataRowPhAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRow) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetDataRow) CharData() string {
	return ""
}

func (xo *WorksheetSheetDataRow) SetCharData(charData string) {
}

func (xo *WorksheetSheetDataRow) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetDataRow) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetDataRowCTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.cs {
			ch0 <- cxo
		}
	}()

	name1 := ExtLstTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.extLst != nil {
			ch1 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
	}
}

func (xo *WorksheetSheetDataRow) Child(name string) Element {
	switch name {
	case WorksheetSheetDataRowCTagName:
		if len(xo.cs) > 0 {
			return xo.cs[0]
		}
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRow) NewChild(name string) Element {
	switch name {
	case WorksheetSheetDataRowCTagName:
		cxo := &WorksheetSheetDataRowC{}
		xo.cs = append(xo.cs, cxo)
		return cxo
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRow) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRow) Cs() []*WorksheetSheetDataRowC {
	return xo.cs
}

func (xo *WorksheetSheetDataRow) NewC() *WorksheetSheetDataRowC {
	cxo := &WorksheetSheetDataRowC{nameSpace: xo.nameSpace}
	xo.cs = append(xo.cs, cxo)
	return cxo
}

func (xo *WorksheetSheetDataRow) UpdateCs(cxos []*WorksheetSheetDataRowC) {
	xo.cs = cxos
}

func (xo *WorksheetSheetDataRow) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetDataRow) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetDataRow) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetDataRowC) Name() string {
	return WorksheetSheetDataRowCTagName
}

func (xo *WorksheetSheetDataRowC) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowC) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.f; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.v; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.is; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.extLst; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetDataRowC) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowC) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowC) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowC) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowC) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowC) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowC) GetR() string {
	name := xml.Name{Local: WorksheetSheetDataRowCRAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetR(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCRAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveR() {
	name := xml.Name{Local: WorksheetSheetDataRowCRAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetS() string {
	name := xml.Name{Local: WorksheetSheetDataRowCSAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetS(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCSAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveS() {
	name := xml.Name{Local: WorksheetSheetDataRowCSAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetT() string {
	name := xml.Name{Local: WorksheetSheetDataRowCTAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetT(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveT() {
	name := xml.Name{Local: WorksheetSheetDataRowCTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetCm() string {
	name := xml.Name{Local: WorksheetSheetDataRowCCmAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetCm(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCCmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveCm() {
	name := xml.Name{Local: WorksheetSheetDataRowCCmAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetVm() string {
	name := xml.Name{Local: WorksheetSheetDataRowCVmAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetVm(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCVmAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemoveVm() {
	name := xml.Name{Local: WorksheetSheetDataRowCVmAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) GetPh() string {
	name := xml.Name{Local: WorksheetSheetDataRowCPhAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowC) SetPh(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCPhAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowC) RemovePh() {
	name := xml.Name{Local: WorksheetSheetDataRowCPhAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowC) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetDataRowC) CharData() string {
	return ""
}

func (xo *WorksheetSheetDataRowC) SetCharData(charData string) {
}

func (xo *WorksheetSheetDataRowC) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetDataRowC) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetSheetDataRowCFTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.f != nil {
			ch0 <- xo.f
		}
	}()

	name1 := WorksheetSheetDataRowCVTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		if xo.v != nil {
			ch1 <- xo.v
		}
	}()

	name2 := WorksheetSheetDataRowCIsTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		if xo.is != nil {
			ch2 <- xo.is
		}
	}()

	name3 := ExtLstTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.extLst != nil {
			ch3 <- xo.extLst
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *WorksheetSheetDataRowC) Child(name string) Element {
	switch name {
	case WorksheetSheetDataRowCFTagName:
		return xo.f
	case WorksheetSheetDataRowCVTagName:
		return xo.v
	case WorksheetSheetDataRowCIsTagName:
		return xo.is
	case ExtLstTagName:
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRowC) NewChild(name string) Element {
	switch name {
	case WorksheetSheetDataRowCFTagName:
		xo.f = &WorksheetSheetDataRowCF{}
		return xo.f
	case WorksheetSheetDataRowCVTagName:
		xo.v = &WorksheetSheetDataRowCV{}
		return xo.v
	case WorksheetSheetDataRowCIsTagName:
		xo.is = &WorksheetSheetDataRowCIs{}
		return xo.is
	case ExtLstTagName:
		xo.extLst = &ExtLst{}
		return xo.extLst
	}

	return nil
}

func (xo *WorksheetSheetDataRowC) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowC) F() *WorksheetSheetDataRowCF {
	return xo.f
}

func (xo *WorksheetSheetDataRowC) NewF() *WorksheetSheetDataRowCF {
	cxo := &WorksheetSheetDataRowCF{nameSpace: xo.nameSpace}
	xo.f = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteF() {
	xo.f = nil
}

func (xo *WorksheetSheetDataRowC) V() *WorksheetSheetDataRowCV {
	return xo.v
}

func (xo *WorksheetSheetDataRowC) NewV() *WorksheetSheetDataRowCV {
	cxo := &WorksheetSheetDataRowCV{nameSpace: xo.nameSpace}
	xo.v = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteV() {
	xo.v = nil
}

func (xo *WorksheetSheetDataRowC) Is() *WorksheetSheetDataRowCIs {
	return xo.is
}

func (xo *WorksheetSheetDataRowC) NewIs() *WorksheetSheetDataRowCIs {
	cxo := &WorksheetSheetDataRowCIs{nameSpace: xo.nameSpace}
	xo.is = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteIs() {
	xo.is = nil
}

func (xo *WorksheetSheetDataRowC) ExtLst() *ExtLst {
	return xo.extLst
}

func (xo *WorksheetSheetDataRowC) NewExtLst() *ExtLst {
	cxo := &ExtLst{nameSpace: xo.nameSpace}
	xo.extLst = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowC) DeleteExtLst() {
	xo.extLst = nil
}

func (xo *WorksheetSheetDataRowCF) Name() string {
	return WorksheetSheetDataRowCFTagName
}

func (xo *WorksheetSheetDataRowCF) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowCF) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetDataRowCF) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowCF) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowCF) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowCF) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowCF) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowCF) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowCF) GetT() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFTAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetT(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFTAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveT() {
	name := xml.Name{Local: WorksheetSheetDataRowCFTAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetAca() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFAcaAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetAca(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFAcaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveAca() {
	name := xml.Name{Local: WorksheetSheetDataRowCFAcaAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetRef() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFRefAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetRef(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFRefAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveRef() {
	name := xml.Name{Local: WorksheetSheetDataRowCFRefAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDt2D() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDt2DAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDt2D(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDt2DAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDt2D() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDt2DAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDtr() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDtrAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDtr(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDtrAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDtr() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDtrAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDel1() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel1AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDel1(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDel1() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel1AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetDel2() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel2AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetDel2(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveDel2() {
	name := xml.Name{Local: WorksheetSheetDataRowCFDel2AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetR1() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFR1AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetR1(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFR1AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveR1() {
	name := xml.Name{Local: WorksheetSheetDataRowCFR1AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetR2() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFR2AttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetR2(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFR2AttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveR2() {
	name := xml.Name{Local: WorksheetSheetDataRowCFR2AttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetCa() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFCaAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetCa(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFCaAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveCa() {
	name := xml.Name{Local: WorksheetSheetDataRowCFCaAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetSi() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFSiAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetSi(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFSiAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveSi() {
	name := xml.Name{Local: WorksheetSheetDataRowCFSiAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) GetBx() string {
	name := xml.Name{Local: WorksheetSheetDataRowCFBxAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) SetBx(value string) {
	name := xml.Name{Local: WorksheetSheetDataRowCFBxAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetSheetDataRowCF) RemoveBx() {
	name := xml.Name{Local: WorksheetSheetDataRowCFBxAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetSheetDataRowCF) HasCharData() bool {
	return true
}

func (xo *WorksheetSheetDataRowCF) CharData() string {
	return xo.charData
}

func (xo *WorksheetSheetDataRowCF) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *WorksheetSheetDataRowCF) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetDataRowCF) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetDataRowCF) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCF) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCF) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowCV) Name() string {
	return WorksheetSheetDataRowCVTagName
}

func (xo *WorksheetSheetDataRowCV) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowCV) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetSheetDataRowCV) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowCV) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowCV) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowCV) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowCV) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowCV) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowCV) HasCharData() bool {
	return true
}

func (xo *WorksheetSheetDataRowCV) CharData() string {
	return xo.charData
}

func (xo *WorksheetSheetDataRowCV) SetCharData(charData string) {
	xo.charData = charData
}

func (xo *WorksheetSheetDataRowCV) HasChildren() bool {
	return false
}

func (xo *WorksheetSheetDataRowCV) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetSheetDataRowCV) Child(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCV) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetSheetDataRowCV) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowCIs) Name() string {
	return WorksheetSheetDataRowCIsTagName
}

func (xo *WorksheetSheetDataRowCIs) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetSheetDataRowCIs) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	if cxo := xo.plainText; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.richTextRuns {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	for _, cxo := range xo.rPhs {
		cxo.SetNameSpace(nameSpace, recursive)
	}

	if cxo := xo.phoneticPr; cxo != nil {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetSheetDataRowCIs) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetSheetDataRowCIs) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetSheetDataRowCIs) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetSheetDataRowCIs) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetSheetDataRowCIs) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetSheetDataRowCIs) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetSheetDataRowCIs) HasCharData() bool {
	return false
}

func (xo *WorksheetSheetDataRowCIs) CharData() string {
	return ""
}

func (xo *WorksheetSheetDataRowCIs) SetCharData(charData string) {
}

func (xo *WorksheetSheetDataRowCIs) HasChildren() bool {
	return true
}

func (xo *WorksheetSheetDataRowCIs) ReadNamedChildren() []*NamedChannel {
	name0 := PlainTextTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		if xo.plainText != nil {
			ch0 <- xo.plainText
		}
	}()

	name1 := RichTextRunTagName
	ch1 := make(chan Element)
	go func() {
		defer close(ch1)
		for _, cxo := range xo.richTextRuns {
			ch1 <- cxo
		}
	}()

	name2 := RPhTagName
	ch2 := make(chan Element)
	go func() {
		defer close(ch2)
		for _, cxo := range xo.rPhs {
			ch2 <- cxo
		}
	}()

	name3 := PhoneticPrTagName
	ch3 := make(chan Element)
	go func() {
		defer close(ch3)
		if xo.phoneticPr != nil {
			ch3 <- xo.phoneticPr
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
		&NamedChannel{Name: name1, Channel: ch1},
		&NamedChannel{Name: name2, Channel: ch2},
		&NamedChannel{Name: name3, Channel: ch3},
	}
}

func (xo *WorksheetSheetDataRowCIs) Child(name string) Element {
	switch name {
	case PlainTextTagName:
		return xo.plainText
	case RichTextRunTagName:
		if len(xo.richTextRuns) > 0 {
			return xo.richTextRuns[0]
		}
	case RPhTagName:
		if len(xo.rPhs) > 0 {
			return xo.rPhs[0]
		}
	case PhoneticPrTagName:
		return xo.phoneticPr
	}

	return nil
}

func (xo *WorksheetSheetDataRowCIs) NewChild(name string) Element {
	switch name {
	case PlainTextTagName:
		xo.plainText = &PlainText{}
		return xo.plainText
	case RichTextRunTagName:
		cxo := &RichTextRun{}
		xo.richTextRuns = append(xo.richTextRuns, cxo)
		return cxo
	case RPhTagName:
		cxo := &RPh{}
		xo.rPhs = append(xo.rPhs, cxo)
		return cxo
	case PhoneticPrTagName:
		xo.phoneticPr = &PhoneticPr{}
		return xo.phoneticPr
	}

	return nil
}

func (xo *WorksheetSheetDataRowCIs) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetSheetDataRowCIs) PlainText() *PlainText {
	return xo.plainText
}

func (xo *WorksheetSheetDataRowCIs) NewPlainText() *PlainText {
	cxo := &PlainText{nameSpace: xo.nameSpace}
	xo.plainText = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) DeletePlainText() {
	xo.plainText = nil
}

func (xo *WorksheetSheetDataRowCIs) RichTextRuns() []*RichTextRun {
	return xo.richTextRuns
}

func (xo *WorksheetSheetDataRowCIs) NewRichTextRun() *RichTextRun {
	cxo := &RichTextRun{nameSpace: xo.nameSpace}
	xo.richTextRuns = append(xo.richTextRuns, cxo)
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) UpdateRichTextRuns(cxos []*RichTextRun) {
	xo.richTextRuns = cxos
}

func (xo *WorksheetSheetDataRowCIs) RPhs() []*RPh {
	return xo.rPhs
}

func (xo *WorksheetSheetDataRowCIs) NewRPh() *RPh {
	cxo := &RPh{nameSpace: xo.nameSpace}
	xo.rPhs = append(xo.rPhs, cxo)
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) UpdateRPhs(cxos []*RPh) {
	xo.rPhs = cxos
}

func (xo *WorksheetSheetDataRowCIs) PhoneticPr() *PhoneticPr {
	return xo.phoneticPr
}

func (xo *WorksheetSheetDataRowCIs) NewPhoneticPr() *PhoneticPr {
	cxo := &PhoneticPr{nameSpace: xo.nameSpace}
	xo.phoneticPr = cxo
	return cxo
}

func (xo *WorksheetSheetDataRowCIs) DeletePhoneticPr() {
	xo.phoneticPr = nil
}

func (xo *WorksheetTableParts) Name() string {
	return WorksheetTablePartsTagName
}

func (xo *WorksheetTableParts) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTableParts) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
	if !recursive {
		return
	}

	for _, cxo := range xo.tableParts {
		cxo.SetNameSpace(nameSpace, recursive)
	}
}

func (xo *WorksheetTableParts) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetTableParts) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetTableParts) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetTableParts) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetTableParts) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetTableParts) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetTableParts) GetCount() string {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetTableParts) SetCount(value string) {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetTableParts) RemoveCount() {
	name := xml.Name{Local: WorksheetTablePartsCountAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetTableParts) HasCharData() bool {
	return false
}

func (xo *WorksheetTableParts) CharData() string {
	return ""
}

func (xo *WorksheetTableParts) SetCharData(charData string) {
}

func (xo *WorksheetTableParts) HasChildren() bool {
	return true
}

func (xo *WorksheetTableParts) ReadNamedChildren() []*NamedChannel {
	name0 := WorksheetTablePartsTablePartTagName
	ch0 := make(chan Element)
	go func() {
		defer close(ch0)
		for _, cxo := range xo.tableParts {
			ch0 <- cxo
		}
	}()

	return []*NamedChannel{
		&NamedChannel{Name: name0, Channel: ch0},
	}
}

func (xo *WorksheetTableParts) Child(name string) Element {
	switch name {
	case WorksheetTablePartsTablePartTagName:
		if len(xo.tableParts) > 0 {
			return xo.tableParts[0]
		}
	}

	return nil
}

func (xo *WorksheetTableParts) NewChild(name string) Element {
	switch name {
	case WorksheetTablePartsTablePartTagName:
		cxo := &WorksheetTablePartsTablePart{}
		xo.tableParts = append(xo.tableParts, cxo)
		return cxo
	}

	return nil
}

func (xo *WorksheetTableParts) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}

func (xo *WorksheetTableParts) TableParts() []*WorksheetTablePartsTablePart {
	return xo.tableParts
}

func (xo *WorksheetTableParts) NewTablePart() *WorksheetTablePartsTablePart {
	cxo := &WorksheetTablePartsTablePart{nameSpace: xo.nameSpace}
	xo.tableParts = append(xo.tableParts, cxo)
	return cxo
}

func (xo *WorksheetTableParts) UpdateTableParts(cxos []*WorksheetTablePartsTablePart) {
	xo.tableParts = cxos
}

func (xo *WorksheetTablePartsTablePart) Name() string {
	return WorksheetTablePartsTablePartTagName
}

func (xo *WorksheetTablePartsTablePart) NameSpace() string {
	return xo.nameSpace
}

func (xo *WorksheetTablePartsTablePart) SetNameSpace(nameSpace string, recursive bool) {
	xo.nameSpace = nameSpace
}

func (xo *WorksheetTablePartsTablePart) Attributes() []*xml.Attr {
	return xo.attrs
}

func (xo *WorksheetTablePartsTablePart) GetAttribute(name xml.Name) string {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			return attr.Value
		}
	}

	return ""
}

func (xo *WorksheetTablePartsTablePart) SetAttribute(name xml.Name, value string) {
	for _, attr := range xo.attrs {
		if attr.Name == name {
			attr.Value = value
			return
		}
	}

	xo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})
}

func (xo *WorksheetTablePartsTablePart) RemoveAttribute(name xml.Name) {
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

func (xo *WorksheetTablePartsTablePart) SetNameSpaceAttribute(value string) {
	xo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)
}

func (xo *WorksheetTablePartsTablePart) SetNameSpacePrefixAttribute(prefix, value string) {
	xo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)
}

func (xo *WorksheetTablePartsTablePart) GetId(nameSpace string) string {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	return xo.GetAttribute(name)
}

func (xo *WorksheetTablePartsTablePart) SetId(nameSpace, value string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	xo.SetAttribute(name, value)
}

func (xo *WorksheetTablePartsTablePart) RemoveId(nameSpace string) {
	name := xml.Name{Space: nameSpace, Local: WorksheetTablePartsTablePartIdAttrName}
	xo.RemoveAttribute(name)
}

func (xo *WorksheetTablePartsTablePart) HasCharData() bool {
	return false
}

func (xo *WorksheetTablePartsTablePart) CharData() string {
	return ""
}

func (xo *WorksheetTablePartsTablePart) SetCharData(charData string) {
}

func (xo *WorksheetTablePartsTablePart) HasChildren() bool {
	return false
}

func (xo *WorksheetTablePartsTablePart) ReadNamedChildren() []*NamedChannel {
	return nil
}

func (xo *WorksheetTablePartsTablePart) Child(name string) Element {
	return nil
}

func (xo *WorksheetTablePartsTablePart) NewChild(name string) Element {
	return nil
}

func (xo *WorksheetTablePartsTablePart) NewAsyncChild(name string) (Element, func()) {
	return nil, nil
}
