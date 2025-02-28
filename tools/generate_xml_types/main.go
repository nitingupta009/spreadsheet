package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type configRoot struct {
	Elements []*element `xml:"element"`
}

type element struct {
	Name        string       `xml:"name,attr"`
	Tag         string       `xml:"tag,attr"`
	Shared      bool         `xml:"shared,attr"`
	Multiple    bool         `xml:"multiple,attr"`
	HasCharData bool         `xml:"chardata,attr"`
	Attributes  []*attribute `xml:"attribute"`
	Children    []*element   `xml:"element"`
}

type attribute struct {
	Name      string   `xml:"name,attr"`
	NameSpace bool     `xml:"namespace,attr"`
	Values    []*value `xml:"value"`
}

type value struct {
	CharData string `xml:",chardata"`
}

const (
	configPath  = "tools/generate_xml_types/config"
	packagePath = "internal/xml/types"
	packageName = "types"
)

func main() {
	pattern := filepath.Join(configPath, "*.xml")
	configPaths, err := filepath.Glob(pattern)
	if err != nil {
		panic(err)
	}

	for _, configPath := range configPaths {
		elems := readConfig(configPath)
		write(configPath, elems)
	}

	writeCommonTypes()
}

func readConfig(filePath string) []*element {
	fmt.Println("Reading: ", filePath)
	f, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	defer f.Close()
	return decodeConfig(f)
}

func decodeConfig(r io.Reader) []*element {
	config := &configRoot{}
	if err := xml.NewDecoder(r).Decode(config); err != nil {
		panic(err)
	}

	return config.Elements
}

func write(configPath string, elems []*element) {
	fileName := strings.Replace(filepath.Base(configPath), ".xml", ".go", 1)
	filePath := filepath.Join(packagePath, fileName)
	fmt.Println("Writing: ", filePath)

	f, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writeContent(f, elems)
	if err := f.Close(); err != nil {
		panic(err)
	}

	if err := os.Chmod(filePath, 0755); err != nil {
		panic(err)
	}
}

func writeContent(w io.Writer, elems []*element) {
	writeLine(w, "package %s", packageName)
	writeLine(w, "")
	writeLine(w, "import (")
	writeLine(w, "\t\"encoding/xml\"")
	writeLine(w, ")")

	for _, elem := range elems {
		if elem.Shared {
			panic(fmt.Sprintf("root element(%s) cannot be a shared element", capitalName(elem)))
		}

		writeLine(w, "")
		writeStructs(w, capitalName(elem), elem)
	}

	writeLine(w, "")
	writeLine(w, "const (")
	for _, elem := range elems {
		writeConstants(w, capitalName(elem), elem)
	}

	writeLine(w, ")")
	for _, elem := range elems {
		writeLine(w, "")
		writeMethods(w, capitalName(elem), elem)
	}
}

func writeStructs(w io.Writer, name string, elem *element) {
	writeLine(w, "type %s struct {", name)
	writeLine(w, "\tnameSpace string")
	writeLine(w, "\tattrs []*xml.Attr")
	if elem.HasCharData {
		writeLine(w, "\tcharData string")
	}

	for _, child := range elem.Children {
		titleName := capitalName(child)
		lowerName := lowerName(child)
		switch {
		case child.Multiple && child.Shared:
			writeLine(w, "\t%ss []*%s", lowerName, titleName)
		case child.Multiple:
			writeLine(w, "\t%ss []*%s%s", lowerName, name, titleName)
		case child.Shared:
			writeLine(w, "\t%s *%s", lowerName, titleName)
		default:
			writeLine(w, "\t%s *%s%s", lowerName, name, titleName)
		}
	}

	writeLine(w, "}")
	for _, child := range elem.Children {
		if child.Shared {
			continue
		}

		writeLine(w, "")
		writeStructs(w, fmt.Sprintf("%s%s", name, capitalName(child)), child)
	}
}

func writeConstants(w io.Writer, name string, elem *element) {
	writeLine(w, "\t%sTagName = \"%s\"", name, elem.Tag)
	for _, attr := range elem.Attributes {
		titleName := caseConvert(attr.Name, true)
		writeLine(w, "\t%s%sAttrName = \"%s\"", name, titleName, attr.Name)
		for _, value := range attr.Values {
			valueName := caseConvert(value.CharData, true)
			writeLine(w, "\t%s%s%s = \"%s\"", name, titleName, valueName, value.CharData)
		}
	}

	for _, child := range elem.Children {
		if child.Shared {
			continue
		}

		writeConstants(w, fmt.Sprintf("%s%s", name, capitalName(child)), child)
	}
}

func writeMethods(w io.Writer, name string, elem *element) {
	writeLine(w, "func (xo *%s) Name() string {", name)
	writeLine(w, "\treturn %sTagName", name)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NameSpace() string {", name)
	writeLine(w, "\treturn xo.nameSpace")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetNameSpace(nameSpace string) {", name)
	writeLine(w, "\txo.nameSpace = nameSpace")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) Attributes() []xml.Attr {", name)
	writeLine(w, "\tattrs := make([]xml.Attr, len(xo.attrs))")
	writeLine(w, "\tfor i, attr := range xo.attrs {")
	writeLine(w, "\t\tattrs[i] = *attr")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn attrs")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) GetAttribute(name xml.Name) string {", name)
	writeLine(w, "\tfor _, attr := range xo.attrs {")
	writeLine(w, "\t\tif attr.Name == name {")
	writeLine(w, "\t\t\treturn attr.Value")
	writeLine(w, "\t\t}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn \"\"")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetAttribute(name xml.Name, value string) {", name)
	writeLine(w, "\tfor _, attr := range xo.attrs {")
	writeLine(w, "\t\tif attr.Name == name {")
	writeLine(w, "\t\t\tattr.Value = value")
	writeLine(w, "\t\t\treturn")
	writeLine(w, "\t\t}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\txo.attrs = append(xo.attrs, &xml.Attr{Name: name, Value: value})")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetNameSpaceAttribute(value string) {", name)
	writeLine(w, "\txo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetNameSpacePrefixAttribute(prefix, value string) {", name)
	writeLine(w, "\txo.SetAttribute(xml.Name{Space: XMLNSAttrName, Local: prefix}, value)")
	writeLine(w, "}")

	for _, attr := range elem.Attributes {
		titleName := caseConvert(attr.Name, true)
		writeLine(w, "")
		if attr.NameSpace {
			writeLine(w, "func (xo *%s) Get%s(nameSpace string) string {", name, titleName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", name, titleName)
		} else {
			writeLine(w, "func (xo *%s) Get%s() string {", name, titleName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", name, titleName)
		}

		writeLine(w, "\treturn xo.GetAttribute(name)")
		writeLine(w, "}")

		writeLine(w, "")
		if attr.NameSpace {
			writeLine(w, "func (xo *%s) Set%s(nameSpace, value string) {", name, titleName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", name, titleName)
		} else {
			writeLine(w, "func (xo *%s) Set%s(value string) {", name, titleName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", name, titleName)
		}

		writeLine(w, "\txo.SetAttribute(name, value)")
		writeLine(w, "}")
	}

	writeLine(w, "")
	writeLine(w, "func (xo *%s) HasCharData() bool {", name)
	writeLine(w, "\treturn %t", elem.HasCharData)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) CharData() string {", name)
	if elem.HasCharData {
		writeLine(w, "\treturn xo.charData")
	} else {
		writeLine(w, "\treturn \"\"")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func(xo *%s) SetCharData(charData string) {", name)
	if elem.HasCharData {
		writeLine(w, "\txo.charData = charData")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) HasChildren() bool {", name)
	writeLine(w, "\treturn %t", len(elem.Children) > 0)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) StreamChildren() <-chan Element {", name)
	writeLine(w, "\tch := make(chan Element)")
	if len(elem.Children) > 0 {
		writeLine(w, "\tgo func() {")
		for _, child := range elem.Children {
			lowerName := lowerName(child)
			if child.Multiple {
				writeLine(w, "\t\tfor _, cxo := range xo.%ss {", lowerName)
				writeLine(w, "\t\t\tch <- cxo")
				writeLine(w, "\t\t}")
			} else {
				writeLine(w, "\t\tif xo.%s != nil {", lowerName)
				writeLine(w, "\t\t\tch <- xo.%s", lowerName)
				writeLine(w, "\t\t}")
			}

			writeLine(w, "")
		}

		writeLine(w, "\t\tclose(ch)")
		writeLine(w, "\t}()")
		writeLine(w, "")
	} else {
		writeLine(w, "\tclose(ch)")
	}

	writeLine(w, "\treturn ch")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) StreamNamedChildren() []NamedChannel {", name)
	for i, child := range elem.Children {
		titleName := capitalName(child)
		lowerName := lowerName(child)
		if !child.Shared {
			titleName = fmt.Sprintf("%s%s", name, titleName)
		}

		writeLine(w, "\tname%d := xml.Name{Space: xo.nameSpace, Local: %sTagName}", i, titleName)
		writeLine(w, "\tch%d := make(chan Element)", i)
		writeLine(w, "\tgo func() {")
		if child.Multiple {
			writeLine(w, "\t\tfor _, cxo := range xo.%ss {", lowerName)
			writeLine(w, "\t\t\tch%d <- cxo", i)
			writeLine(w, "\t\t}")
		} else {
			writeLine(w, "\t\tif xo.%s != nil {", lowerName)
			writeLine(w, "\t\t\tch%d <- xo.%s", i, lowerName)
			writeLine(w, "\t\t}")
		}

		writeLine(w, "")
		writeLine(w, "\t\tclose(ch%d)", i)
		writeLine(w, "\t}()")
		writeLine(w, "")
	}

	if len(elem.Children) > 0 {
		writeLine(w, "\treturn []NamedChannel{")
		for i := 0; i < len(elem.Children); i++ {
			writeLine(w, "\t\tNamedChannel{Name: name%d, Channel: ch%d},", i, i)
		}

		writeLine(w, "\t}")
	} else {
		writeLine(w, "\treturn nil")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NewChild(name xml.Name) Element {", name)
	if len(elem.Children) > 0 {
		writeLine(w, "\tswitch name {")
		for _, child := range elem.Children {
			titleName := capitalName(child)
			lowerName := lowerName(child)
			if !child.Shared {
				titleName = fmt.Sprintf("%s%s", name, titleName)
			}

			writeLine(w, "\tcase xml.Name{Space: xo.nameSpace, Local: %sTagName}:", titleName)
			writeLine(w, "\t\tcxo := &%s{}", titleName)
			if child.Multiple {
				writeLine(w, "\t\txo.%ss = append(xo.%ss, cxo)", lowerName, lowerName)
			} else {
				writeLine(w, "\t\txo.%s = cxo", lowerName)
			}

			writeLine(w, "\t\treturn cxo")
		}

		writeLine(w, "\tdefault:")
		writeLine(w, "\t\treturn nil")
		writeLine(w, "\t}")
	} else {
		writeLine(w, "\treturn nil")
	}

	writeLine(w, "}")

	for _, child := range elem.Children {
		titleName := capitalName(child)
		lowerName := lowerName(child)
		typeName := titleName
		if !child.Shared {
			typeName = fmt.Sprintf("%s%s", name, titleName)
		}

		if child.Multiple {
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %ss() []*%s {", name, titleName, typeName)
			writeLine(w, "\treturn xo.%ss", lowerName)
			writeLine(w, "}")
		} else {
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %s() *%s {", name, titleName, typeName)
			writeLine(w, "\treturn xo.%s", lowerName)
			writeLine(w, "}")
		}

		writeLine(w, "")
		writeLine(w, "func (xo *%s) New%s() *%s {", name, titleName, typeName)
		writeLine(w, "\tcxo := &%s{nameSpace: xo.nameSpace}", typeName)
		if child.Multiple {
			writeLine(w, "\txo.%ss = append(xo.%ss, cxo)", lowerName, lowerName)
		} else {
			writeLine(w, "\txo.%s = cxo", lowerName)
		}
		writeLine(w, "\treturn cxo")
		writeLine(w, "}")
	}

	for _, child := range elem.Children {
		if child.Shared {
			continue
		}

		writeLine(w, "")
		writeMethods(w, fmt.Sprintf("%s%s", name, capitalName(child)), child)
	}
}

func writeCommonTypes() {
	filePath := filepath.Join(packagePath, fmt.Sprintf("%s.go", packageName))
	f, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writeLine(f, "package %s", packageName)
	writeLine(f, "")
	writeLine(f, "import (")
	writeLine(f, "\t\"encoding/xml\"")
	writeLine(f, ")")
	writeLine(f, "")
	writeLine(f, "type Element interface {")
	writeLine(f, "\tName() string")
	writeLine(f, "\tNameSpace() string")
	writeLine(f, "\tSetNameSpace(string)")
	writeLine(f, "\tAttributes() []xml.Attr")
	writeLine(f, "\tSetAttribute(xml.Name, string)")
	writeLine(f, "\tHasCharData() bool")
	writeLine(f, "\tCharData() string")
	writeLine(f, "\tSetCharData(string)")
	writeLine(f, "\tHasChildren() bool")
	writeLine(f, "\tStreamChildren() <-chan Element")
	writeLine(f, "\tStreamNamedChildren() []NamedChannel")
	writeLine(f, "\tNewChild(xml.Name) Element")
	writeLine(f, "}")
	writeLine(f, "")
	writeLine(f, "type NamedChannel struct {")
	writeLine(f, "\tName xml.Name")
	writeLine(f, "\tChannel <-chan Element")
	writeLine(f, "}")
	writeLine(f, "")
	writeLine(f, "const (")
	writeLine(f, "\tXMLNSAttrName = \"xmlns\"")
	writeLine(f, ")")

	if err := f.Close(); err != nil {
		panic(err)
	}

	if err := os.Chmod(filePath, 0755); err != nil {
		panic(err)
	}
}

func writeLine(w io.Writer, format string, args ...any) {
	format = fmt.Sprintln(format)
	if _, err := fmt.Fprintf(w, format, args...); err != nil {
		panic(err)
	}
}

func capitalName(elem *element) string {
	if elem.Name != "" {
		return caseConvert(elem.Name, true)
	}

	return caseConvert(elem.Tag, true)
}

func lowerName(elem *element) string {
	if elem.Name != "" {
		return caseConvert(elem.Name, false)
	}

	return caseConvert(elem.Tag, false)
}

func caseConvert(str string, upper bool) string {
	r, size := utf8.DecodeRuneInString(str)
	if r == utf8.RuneError {
		panic("decoding rune failed")
	}

	if upper {
		return fmt.Sprintf("%c%s", unicode.ToUpper(r), str[size:])
	}

	return fmt.Sprintf("%c%s", unicode.ToLower(r), str[size:])
}
