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

type element struct {
	XMLName     xml.Name
	Tag         string       `xml:"tag,attr"`
	Shared      bool         `xml:"shared,attr"`
	Multiple    bool         `xml:"multiple,attr"`
	HasCharData bool         `xml:"chardata,attr"`
	Attributes  []*attribute `xml:"attribute"`
	Children    []*element   `xml:"child"`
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
		config := readConfig(configPath)
		write(configPath, config)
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
	config := []*element{}
	if err := xml.NewDecoder(r).Decode(&config); err != nil {
		panic(err)
	}

	return config
}

func write(configPath string, config []*element) {
	fileName := strings.Replace(filepath.Base(configPath), ".xml", ".go", 1)
	filePath := filepath.Join(packagePath, fileName)
	fmt.Println("Writing: ", filePath)

	f, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writeContent(f, config)
	if err := f.Close(); err != nil {
		panic(err)
	}

	if err := os.Chmod(filePath, 0755); err != nil {
		panic(err)
	}
}

func writeContent(w io.Writer, config []*element) {
	writeLine(w, "package %s", packageName)
	writeLine(w, "")
	writeLine(w, "import (")
	writeLine(w, "\t\"encoding/xml\"")
	writeLine(w, ")")

	for _, elem := range config {
		if elem.Shared {
			panic(fmt.Sprintf("root element(%s) cannot be a shared element", elem.XMLName.Local))
		}

		writeLine(w, "")
		writeStructs(w, elem.XMLName.Local, elem)
	}

	writeLine(w, "")
	writeLine(w, "const (")
	for _, elem := range config {
		writeConstants(w, elem.XMLName.Local, elem)
	}

	writeLine(w, ")")
	for _, elem := range config {
		writeLine(w, "")
		writeMethods(w, elem.XMLName.Local, elem)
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
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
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
		writeStructs(w, fmt.Sprintf("%s%s", name, capitalize(child.Tag)), child)
	}
}

func writeConstants(w io.Writer, name string, elem *element) {
	writeLine(w, "\t%sTagName = \"%s\"", name, elem.Tag)
	for _, attr := range elem.Attributes {
		titleName := capitalize(attr.Name)
		writeLine(w, "\t%s%sAttrName = \"%s\"", name, titleName, attr.Name)
		for _, value := range attr.Values {
			writeLine(w, "\t%s%s%s = \"%s\"", name, titleName, capitalize(value.CharData), value.CharData)
		}
	}

	for _, child := range elem.Children {
		if child.Shared {
			continue
		}

		writeConstants(w, fmt.Sprintf("%s%s", name, capitalize(child.Tag)), child)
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
		titleName := capitalize(attr.Name)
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
	writeLine(w, "func (xo *%s) ChildrenNames() []xml.Name {", name)
	if len(elem.Children) > 0 {
		writeLine(w, "\treturn []xml.Name{")
		for _, child := range elem.Children {
			writeLine(w, "\t\txml.Name{Space: xo.nameSpace, Local: %s%sTagName},", name, capitalize(child.Tag))
		}

		writeLine(w, "\t}")
	} else {
		writeLine(w, "\treturn nil")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) StreamChildren() <-chan Element {", name)
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tgo func() {")
	for _, child := range elem.Children {
		lowerName := lowerize(child.Tag)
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
	writeLine(w, "\treturn ch")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) StreamChildrenWithName(name xml.Name) <-chan Element {", name)
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tswitch name {")
	for _, child := range elem.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		writeLine(w, "\tcase xml.Name{Space: xo.nameSpace, Local: %s%sTagName}:", name, titleName)
		writeLine(w, "\t\tgo func() {")
		if child.Multiple {
			writeLine(w, "\t\t\tfor _, cxo := range xo.%ss {", lowerName)
			writeLine(w, "\t\t\t\tch <- cxo")
			writeLine(w, "\t\t\t}")
		} else {
			writeLine(w, "\t\t\tif xo.%s != nil {", lowerName)
			writeLine(w, "\t\t\t\tch <- xo.%s", lowerName)
			writeLine(w, "\t\t\t}")
		}

		writeLine(w, "")
		writeLine(w, "\t\t\tclose(ch)")
		writeLine(w, "\t\t}()")
		writeLine(w, "")
	}

	writeLine(w, "\tdefault:")
	writeLine(w, "\t\tgo func() {")
	writeLine(w, "\t\t\tclose(ch)")
	writeLine(w, "\t\t}()")
	writeLine(w, "\t}")

	writeLine(w, "")
	writeLine(w, "\treturn ch")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NewChild(name xml.Name) Element {", name)
	writeLine(w, "\tswitch name {")
	for _, child := range elem.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		writeLine(w, "\tcase xml.Name{Space: xo.nameSpace, Local: %s%sTagName}:", name, titleName)
		writeLine(w, "\t\tcxo := &%s%s{}", name, titleName)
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
	writeLine(w, "}")

	for _, child := range elem.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		if child.Multiple {
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %ss() []*%s%s {", name, titleName, name, titleName)
			writeLine(w, "\treturn xo.%ss", lowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Add%s(cxo *%s%s) {", name, titleName, name, titleName)
			writeLine(w, "\txo.%ss = append(xo.%ss, cxo)", lowerName, lowerName)
			writeLine(w, "}")
		} else {
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %s() *%s%s {", name, titleName, name, titleName)
			writeLine(w, "\treturn xo.%s", lowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Set%s(cxo *%s%s) {", name, titleName, name, titleName)
			writeLine(w, "\txo.%s = cxo", lowerName)
			writeLine(w, "}")
		}
	}

	for _, child := range elem.Children {
		if child.Shared {
			continue
		}

		writeLine(w, "")
		writeMethods(w, fmt.Sprintf("%s%s", name, capitalize(child.Tag)), child)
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
	writeLine(f, "\tGetAttribute(xml.Name) string")
	writeLine(f, "\tSetAttribute(xml.Name, string)")
	writeLine(f, "\tHasCharData() bool")
	writeLine(f, "\tCharData() string")
	writeLine(f, "\tSetCharData(string)")
	writeLine(f, "\tHasChildren() bool")
	writeLine(f, "\tChildrenNames() []xml.Name")
	writeLine(f, "\tStreamChildren() <-chan Element")
	writeLine(f, "\tStreamChildrenWithName(xml.Name) <-chan Element")
	writeLine(f, "\tNewChild(xml.Name) Element")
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

func capitalize(str string) string {
	r, size := utf8.DecodeRuneInString(str)
	if r == utf8.RuneError {
		panic("decoding rune failed")
	}

	return fmt.Sprintf("%c%s", unicode.ToUpper(r), str[size:])
}

func lowerize(str string) string {
	r, size := utf8.DecodeRuneInString(str)
	if r == utf8.RuneError {
		panic("decoding rune failed")
	}

	return fmt.Sprintf("%c%s", unicode.ToLower(r), str[size:])
}
