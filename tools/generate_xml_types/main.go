package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type element struct {
	Tag        string
	Shared     bool
	Attributes []*attribute
	Multiple   bool
	Chardata   bool
	Children   []*element
}

type attribute struct {
	Name      string
	Namespace bool
	Values    []string
}

const (
	configPath  = "tools/generate_xml_types/config"
	packagePath = "internal/xml/types"
	packageName = "types"
)

func main() {
	pattern := filepath.Join(configPath, "*.yml")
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

func readConfig(filePath string) map[string]*element {
	fmt.Println("Reading: ", filePath)
	f, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	config := map[string]*element{}
	if err := decodeConfig(f, config); err != nil {
		panic(err)
	}

	return config
}

func decodeConfig(r io.Reader, config map[string]*element) error {
	return yaml.NewDecoder(r).Decode(config)
}

func write(configPath string, config map[string]*element) {
	fileName := strings.Replace(filepath.Base(configPath), ".yml", ".go", 1)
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

func writeContent(w io.Writer, config map[string]*element) {
	writeLine(w, "package %s", packageName)
	writeLine(w, "")
	writeLine(w, "import (")
	writeLine(w, "\t\"encoding/xml\"")
	writeLine(w, ")")

	for k, v := range config {
		if v.Shared {
			panic(fmt.Sprintf("root element(%s) cannot be a shared element", k))
		}

		writeLine(w, "")
		writeStructs(w, k, v)
	}

	writeLine(w, "")
	writeLine(w, "const (")
	for k, v := range config {
		writeConstants(w, k, v)
	}

	writeLine(w, ")")
	for k, v := range config {
		writeLine(w, "")
		writeMethods(w, k, v)
	}
}

func writeStructs(w io.Writer, k string, v *element) {
	writeLine(w, "type %s struct {", k)
	writeLine(w, "\tnameSpace string")
	writeLine(w, "\tattrs []*xml.Attr")
	if v.Chardata {
		writeLine(w, "\tcharData string")
	}

	for _, child := range v.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		switch {
		case child.Multiple && child.Shared:
			writeLine(w, "\t%ss []*%s", lowerName, titleName)
		case child.Multiple:
			writeLine(w, "\t%ss []*%s%s", lowerName, k, titleName)
		case child.Shared:
			writeLine(w, "\t%s *%s", lowerName, titleName)
		default:
			writeLine(w, "\t%s *%s%s", lowerName, k, titleName)
		}
	}

	writeLine(w, "}")
	for _, child := range v.Children {
		if child.Shared {
			continue
		}

		writeLine(w, "")
		writeStructs(w, fmt.Sprintf("%s%s", k, capitalize(child.Tag)), child)
	}
}

func writeConstants(w io.Writer, k string, v *element) {
	writeLine(w, "\t%sTagName = \"%s\"", k, v.Tag)
	for _, attr := range v.Attributes {
		titleName := capitalize(attr.Name)
		writeLine(w, "\t%s%sAttrName = \"%s\"", k, titleName, attr.Name)
		for _, value := range attr.Values {
			writeLine(w, "\t%s%s%s = \"%s\"", k, titleName, capitalize(value), value)
		}
	}

	for _, child := range v.Children {
		if child.Shared {
			continue
		}

		writeConstants(w, fmt.Sprintf("%s%s", k, capitalize(child.Tag)), child)
	}
}

func writeMethods(w io.Writer, k string, v *element) {
	writeLine(w, "func (xo *%s) Name() string {", k)
	writeLine(w, "\treturn %sTagName", k)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NameSpace() string {", k)
	writeLine(w, "\treturn xo.nameSpace")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetNameSpace(nameSpace string) {", k)
	writeLine(w, "\txo.nameSpace = nameSpace")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) Attributes() []xml.Attr {", k)
	writeLine(w, "\tattrs := make([]xml.Attr, len(xo.attrs))")
	writeLine(w, "\tfor i, attr := range xo.attrs {")
	writeLine(w, "\t\tattrs[i] = *attr")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn attrs")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) GetAttribute(name xml.Name) string {", k)
	writeLine(w, "\tfor _, attr := range xo.attrs {")
	writeLine(w, "\t\tif attr.Name == name {")
	writeLine(w, "\t\t\treturn attr.Value")
	writeLine(w, "\t\t}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn \"\"")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetAttribute(name xml.Name, value string) {", k)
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
	writeLine(w, "func (xo *%s) SetNameSpaceAttribute(value string) {", k)
	writeLine(w, "\txo.SetAttribute(xml.Name{Local: XMLNSAttrName}, value)")
	writeLine(w, "}")

	for _, attr := range v.Attributes {
		titleName := capitalize(attr.Name)
		writeLine(w, "")
		if attr.Namespace {
			writeLine(w, "func (xo *%s) Get%s(nameSpace string) string {", k, titleName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", k, titleName)
		} else {
			writeLine(w, "func (xo *%s) Get%s() string {", k, titleName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", k, titleName)
		}

		writeLine(w, "\treturn xo.GetAttribute(name)")
		writeLine(w, "}")

		writeLine(w, "")
		if attr.Namespace {
			writeLine(w, "func (xo *%s) Set%s(nameSpace, value string) {", k, titleName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", k, titleName)
		} else {
			writeLine(w, "func (xo *%s) Set%s(value string) {", k, titleName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", k, titleName)
		}

		writeLine(w, "\txo.SetAttribute(name, value)")
		writeLine(w, "}")
	}

	writeLine(w, "")
	writeLine(w, "func (xo *%s) HasCharData() bool {", k)
	writeLine(w, "\treturn %t", v.Chardata)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) CharData() string {", k)
	if v.Chardata {
		writeLine(w, "\treturn xo.charData")
	} else {
		writeLine(w, "\treturn \"\"")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func(xo *%s) SetCharData(charData string) {", k)
	if v.Chardata {
		writeLine(w, "\txo.charData = charData")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) HasChildren() bool {", k)
	writeLine(w, "\treturn %t", len(v.Children) > 0)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) ChildrenNames() []xml.Name {", k)
	if len(v.Children) > 0 {
		writeLine(w, "\treturn []xml.Name{")
		for _, child := range v.Children {
			writeLine(w, "\t\txml.Name{Space: xo.nameSpace, Local: %s%sTagName},", k, capitalize(child.Tag))
		}

		writeLine(w, "\t}")
	} else {
		writeLine(w, "\treturn nil")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) StreamChildren() <-chan Element {", k)
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tgo func() {")
	for _, child := range v.Children {
		lowerName := lowerize(child.Tag)
		if child.Multiple {
			writeLine(w, "\t\tfor _, cxo := range xo.%ss {", lowerName)
			writeLine(w, "\t\t\tch <- cxo")
			writeLine(w, "\t\t}")
			writeLine(w, "")
		} else {
			writeLine(w, "\t\tif xo.%s != nil {", lowerName)
			writeLine(w, "\t\t\tch <- xo.%s", lowerName)
			writeLine(w, "\t\t}")
			writeLine(w, "")
		}
	}

	writeLine(w, "\t\tclose(ch)")
	writeLine(w, "\t}()")
	writeLine(w, "")
	writeLine(w, "\treturn ch")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) StreamChildrenWithName(name xml.Name) <-chan Element {", k)
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tswitch name {")
	for _, child := range v.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		writeLine(w, "\tcase xml.Name{Space: xo.nameSpace, Local: %s%sTagName}:", k, titleName)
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
	writeLine(w, "func (xo *%s) NewChild(name xml.Name) Element {", k)
	writeLine(w, "\tswitch name {")
	for _, child := range v.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		writeLine(w, "\tcase xml.Name{Space: xo.nameSpace, Local: %s%sTagName}:", k, titleName)
		writeLine(w, "\t\tcxo := &%s%s{}", k, titleName)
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

	for _, child := range v.Children {
		titleName := capitalize(child.Tag)
		lowerName := lowerize(child.Tag)
		if child.Multiple {
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %ss() []*%s%s {", k, titleName, k, titleName)
			writeLine(w, "\treturn xo.%ss", lowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Add%s(cxo *%s%s) {", k, titleName, k, titleName)
			writeLine(w, "\txo.%ss = append(xo.%ss, cxo)", lowerName, lowerName)
			writeLine(w, "}")
		} else {
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %s() *%s%s {", k, titleName, k, titleName)
			writeLine(w, "\treturn xo.%s", lowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Set%s(cxo *%s%s) {", k, titleName, k, titleName)
			writeLine(w, "\txo.%s = cxo", lowerName)
			writeLine(w, "}")
		}
	}

	for _, child := range v.Children {
		if child.Shared {
			continue
		}

		writeLine(w, "")
		writeMethods(w, fmt.Sprintf("%s%s", k, capitalize(child.Tag)), child)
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
