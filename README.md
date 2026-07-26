# Spreadsheet Manager for Go
[![Go Reference](https://pkg.go.dev/badge/github.com/nitingupta009/spreadsheet?status.svg)](https://pkg.go.dev/github.com/nitingupta009/spreadsheet?tab=doc)

## Getting Started
```go
package main

import (
	"fmt"

	"github.com/nitingupta009/spreadsheet"
)

func main() {
	// create a new spreadsheet
	spr := spreadsheet.New()

	// fetch the workbook
	wb := spr.Workbook()

	// add a new worksheet
	ws, err := wb.NewWorksheet("My Sheet")
	if err != nil {
		panic(err)
	}

	// open a row writer
	rw := ws.NewRowWriter()

	// add a new row
	row := rw.NewRow()
	cell1 := row.NewCell()
	cell1.SetPlainText("My Cell - 1")
	cell2 := row.NewCell()
	rt := cell2.NewRichText()
	rtr1 := rt.NewRichTextRun()
	rtr1.SetText("My Bold Cell")
	rtr1.SetBold(true)
	rtr2 := rt.NewRichTextRun()
	rtr2.SetText(" - 2")
	if err := rw.WriteRow(row); err != nil {
		panic(err)
	}

	// close the row writer
	if err := rw.Close(); err != nil {
		panic(err)
	}

	// save the spreadsheet
	spr.SetSavePath("my/local/path/file.xlsx")
	if err := spr.SaveAndClose(); err != nil {
		panic(err)
	}

	// open the spreadsheet
	spr, err = spreadsheet.Open("my/local/path/file.xlsx")
	if err != nil {
		panic(err)
	}

	// fetch the workbook
	wb = spr.Workbook()

	// fetch the worksheet
	ws = wb.Worksheet("My Sheet")

	// open a row reader
	rr := ws.NewRowReader()

	// read a row
	row, err = rr.ReadRow()
	if err != nil {
		panic(err)
	}

	// print the cells
	for _, cell := range row.Cells() {
		fmt.Println(cell.String())
	}

	// close the row reader
	if err := rr.Close(); err != nil {
		panic(err)
	}

	// close the spreadsheet
	if err := spr.Close(); err != nil {
		panic(err)
	}
}
```
