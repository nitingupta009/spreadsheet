package spreadsheet

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/nitingupta009/spreadsheet/internal/xml/types"
)

type Cell struct {
	row *Row
	xo  *types.WorksheetSheetDataRowC
	r   *CellRef
}

type CellRange struct {
	first *CellRef
	last  *CellRef
}

type CellRef struct {
	rowNum   int
	colNum   int
	isAbsRow bool
	isAbsCol bool
}

type CellType string

const (
	CellTypeBool       CellType = "b"
	CellTypeNumber     CellType = "n"
	CellTypeError      CellType = "e"
	CellTypeSharedStr  CellType = "s"
	CellTypeFormulaStr CellType = "str"
	CellTypeInlineStr  CellType = "inlineStr"
)

const (
	cellRangeDelimiter = ":"
	cellRefAbsSymbol   = "$"
)

var cellTypeValues = [6]CellType{CellTypeBool, CellTypeNumber, CellTypeError, CellTypeSharedStr, CellTypeFormulaStr, CellTypeInlineStr}

func (row *Row) NewCell() *Cell {
	if row == nil || row.xo == nil {
		return nil
	}

	cell := row.newCell(row.Number(), len(row.cells)+1)
	row.cells = append(row.cells, cell)
	return cell
}

func (cell *Cell) Ref() *CellRef {
	if cell == nil {
		return nil
	}

	return cell.r
}

func (cell *Cell) Type() CellType {
	if cell == nil || cell.xo == nil {
		return CellTypeNumber
	}

	if t := cell.xo.GetT(); t != "" {
		return CellType(t).clean()
	}

	return CellTypeNumber
}

func (cell *Cell) String() string {
	if cell == nil || cell.xo == nil {
		return ""
	}

	if cell.Type() == CellTypeInlineStr {
		is := cell.xo.Is()
		if is == nil {
			return ""
		}

		rt := &RichText{xo: is}
		return rt.Text()
	}

	v := cell.xo.V()
	if v == nil {
		return ""
	}

	str := v.CharData()
	if str == "" {
		return ""
	}

	if cell.Type() == CellTypeSharedStr {
		var index int
		if n, err := fmt.Sscanf(str, "%d", &index); n == 1 && err == nil {
			if rt := cell.row.sst.getRichTextAt(index); rt != nil {
				return rt.Text()
			}
		}

		return ""
	}

	return str
}

func (cell *Cell) GetBoolValue() (bool, bool) {
	if cell == nil || cell.xo == nil {
		return false, false
	}

	if cell.Type() != CellTypeBool {
		return false, false
	}

	v := cell.xo.V()
	if v == nil {
		return false, false
	}

	switch v.CharData() {
	case "0":
		return false, true
	case "1":
		return true, true
	default:
		return false, false
	}
}

func (cell *Cell) SetBoolValue(value bool) {
	if cell == nil || cell.xo == nil {
		return
	}

	cell.xo.SetT(string(CellTypeBool))
	cell.xo.RemoveS()
	cell.xo.DeleteF()
	cell.xo.DeleteIs()
	v := cell.xo.V()
	if v == nil {
		v = cell.xo.NewV()
	}

	if value {
		v.SetCharData("1")
	} else {
		v.SetCharData("0")
	}
}

func (cell *Cell) GetIntValue() (int, bool) {
	if cell == nil || cell.xo == nil {
		return 0, false
	}

	if cell.Type() != CellTypeNumber {
		return 0, false
	}

	v := cell.xo.V()
	if v == nil {
		return 0, false
	}

	var value int
	if n, err := fmt.Sscanf(v.CharData(), "%d", &value); n == 1 && err == nil {
		return value, true
	}

	return 0, false
}

func (cell *Cell) SetIntValue(value int) {
	if cell == nil || cell.xo == nil {
		return
	}

	cell.xo.SetT(string(CellTypeNumber))
	cell.xo.DeleteF()
	cell.xo.DeleteIs()
	v := cell.xo.V()
	if v == nil {
		v = cell.xo.NewV()
	}

	v.SetCharData(fmt.Sprintf("%d", value))
}

func (cell *Cell) GetFloatValue() (float64, bool) {
	if cell == nil || cell.xo == nil {
		return 0.0, false
	}

	if cell.Type() != CellTypeNumber {
		return 0.0, false
	}

	v := cell.xo.V()
	if v == nil {
		return 0.0, false
	}

	var value float64
	if n, err := fmt.Sscanf(v.CharData(), "%g", &value); n == 1 && err == nil {
		return value, true
	}

	return 0.0, false
}

func (cell *Cell) SetFloatValue(value float64) {
	if cell == nil || cell.xo == nil {
		return
	}

	cell.xo.SetT(string(CellTypeNumber))
	cell.xo.DeleteF()
	cell.xo.DeleteIs()
	v := cell.xo.V()
	if v == nil {
		v = cell.xo.NewV()
	}

	v.SetCharData(fmt.Sprintf("%g", value))
}

func (cell *Cell) GetTextValue() (string, bool) {
	if cell == nil || cell.xo == nil {
		return "", false
	}

	if cellType := cell.Type(); cellType != CellTypeInlineStr && cellType != CellTypeSharedStr {
		return "", false
	}

	return cell.RichText().Text(), true
}

func (cell *Cell) SetPlainText(str string) {
	cell.NewRichText().SetPlainText(str)
}

func (cell *Cell) RichText() *RichText {
	if cell == nil || cell.xo == nil {
		return nil
	}

	cell.copySharedString()
	if cell.Type() == CellTypeInlineStr {
		if is := cell.xo.Is(); is != nil {
			return &RichText{xo: is}
		}
	}

	return nil
}

func (cell *Cell) NewRichText() *RichText {
	if cell == nil || cell.xo == nil {
		return nil
	}

	cell.xo.SetT(string(CellTypeInlineStr))
	cell.xo.DeleteF()
	cell.xo.DeleteV()
	return &RichText{xo: cell.xo.NewIs()}
}

func (cell *Cell) isEmpty() bool {
	if cell.xo.F() == nil && cell.xo.V() == nil && cell.xo.Is() == nil {
		return true
	}

	return false
}

func (cell *Cell) copySharedString() {
	if cell.Type() == CellTypeSharedStr {
		if v := cell.xo.V(); v != nil {
			if str := v.CharData(); str != "" {
				var index int
				if n, err := fmt.Sscanf(str, "%d", &index); n == 1 && err == nil {
					if rtFrom := cell.row.sst.getRichTextAt(index); rtFrom != nil {
						rt := cell.NewRichText()
						rt.copyFrom(rtFrom)
					}
				}
			}
		}
	}
}

func NewCellRange(first, last *CellRef) *CellRange {
	if first == nil || first.rowNum < 1 || first.colNum < 1 {
		return nil
	}

	if last == nil || last.rowNum < 1 || last.colNum < 1 {
		last = first
	}

	if first.rowNum > last.rowNum {
		first.rowNum, last.rowNum = last.rowNum, first.rowNum
	}

	if first.colNum > last.colNum {
		first.colNum, last.colNum = last.colNum, first.colNum
	}

	return &CellRange{first, last}
}

func NewCellRangeFromString(str string) *CellRange {
	subStrs := strings.Split(str, cellRangeDelimiter)
	switch len(subStrs) {
	case 1:
		return NewCellRange(NewCellRefFromString(subStrs[0]), nil)
	case 2:
		return NewCellRange(NewCellRefFromString(subStrs[0]), NewCellRefFromString(subStrs[1]))
	default:
		return nil
	}
}

func (cellRange *CellRange) FirstRef() *CellRef {
	if cellRange == nil {
		return nil
	}

	return cellRange.first
}

func (cellRange *CellRange) LastRef() *CellRef {
	if cellRange == nil {
		return nil
	}

	return cellRange.last
}

func (cellRange *CellRange) String() string {
	if cellRange == nil || cellRange.first == nil {
		return ""
	}

	if cellRange.first == cellRange.last {
		return cellRange.first.String()
	}

	if str := cellRange.first.String(); str == cellRange.last.String() {
		return str
	}

	return fmt.Sprintf("%s%s%s", cellRange.first.String(), cellRangeDelimiter, cellRange.last.String())
}

func NewCellRef(rowNum, colNum int, isAbsRow, isAbsCol bool) *CellRef {
	if rowNum < 1 || colNum < 1 {
		return nil
	}

	return &CellRef{rowNum, colNum, isAbsRow, isAbsCol}
}

func NewCellRefFromString(str string) *CellRef {
	if str == "" {
		return nil
	}

	isAbsCol := str[:1] == cellRefAbsSymbol
	if isAbsCol {
		str = str[1:]
	}

	var colStr, rowStr string
	for pos, r := range str {
		if !unicode.IsLetter(r) {
			colStr = str[:pos]
			rowStr = str[pos:]
			break
		}
	}

	colLetters := []rune(colStr)
	colNum := 0
	mod := 1
	for i := len(colLetters) - 1; i >= 0; i-- {
		if !unicode.IsLetter(colLetters[i]) {
			return nil
		}

		letterN := int(unicode.ToUpper(colLetters[i]) - 'A' + 1)
		colNum += letterN * mod
		mod *= 26
	}

	if colNum < 1 {
		return nil
	}

	isAbsRow := rowStr[:1] == cellRefAbsSymbol
	if isAbsRow {
		rowStr = rowStr[1:]
	}

	var rowNum int
	if n, err := fmt.Sscan(rowStr, &rowNum); err != nil || n != 1 || rowNum < 1 {
		return nil
	}

	return &CellRef{rowNum, colNum, isAbsRow, isAbsCol}
}

func (cellRef *CellRef) RowNum() int {
	if cellRef == nil {
		return 0
	}

	return cellRef.rowNum
}

func (cellRef *CellRef) ColNum() int {
	if cellRef == nil {
		return 0
	}

	return cellRef.colNum
}

func (cellRef *CellRef) IsAbsRow() bool {
	if cellRef == nil {
		return false
	}

	return cellRef.isAbsRow
}

func (cellRef *CellRef) IsAbsCol() bool {
	if cellRef == nil {
		return false
	}

	return cellRef.isAbsCol
}

func (cellRef *CellRef) String() string {
	if cellRef == nil || cellRef.rowNum < 1 || cellRef.colNum < 1 {
		return ""
	}

	var colStr string
	for n := cellRef.colNum; n > 0; n = (n - 1) / 26 {
		letter := rune((n-1)%26) + 'A'
		colStr = string(letter) + colStr
	}

	switch {
	case cellRef.isAbsRow && cellRef.isAbsCol:
		return fmt.Sprintf("%s%s%s%d", cellRefAbsSymbol, colStr, cellRefAbsSymbol, cellRef.rowNum)
	case cellRef.isAbsRow:
		return fmt.Sprintf("%s%s%d", colStr, cellRefAbsSymbol, cellRef.rowNum)
	case cellRef.isAbsCol:
		return fmt.Sprintf("%s%s%d", cellRefAbsSymbol, colStr, cellRef.rowNum)
	default:
		return fmt.Sprintf("%s%d", colStr, cellRef.rowNum)
	}
}

func (value CellType) clean() CellType {
	for _, v := range cellTypeValues {
		if value == v {
			return value
		}
	}

	return CellTypeNumber
}
