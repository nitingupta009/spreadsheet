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
	Name   string
	Values []string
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
	if err := yaml.NewDecoder(f).Decode(config); err != nil {
		panic(err)
	}

	return config
}

func write(configPath string, config map[string]*element) {
	fileName := strings.Replace(filepath.Base(configPath), ".yml", ".go", 1)
	filePath := filepath.Join(packagePath, fileName)
	fmt.Println("Writing: ", filePath)

	f, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writeLine(f, "package %s", packageName)
	writeLine(f, "")
	writeLine(f, "import (")
	writeLine(f, "\t\"encoding/xml\"")
	writeLine(f, "\t\"io\"")
	writeLine(f, ")")

	for k, v := range config {
		if v.Shared {
			panic(fmt.Sprintf("root element(%s) cannot be a shared element", k))
		}

		writeLine(f, "")
		writeStructs(f, k, v)
	}

	writeLine(f, "")
	writeLine(f, "const (")
	for k, v := range config {
		writeConstants(f, k, v)
	}

	writeLine(f, ")")
	for k, v := range config {
		writeLine(f, "")
		writeMethods(f, k, v)
	}

	if err := f.Close(); err != nil {
		panic(err)
	}

	if err := os.Chmod(filePath, 0755); err != nil {
		panic(err)
	}
}

func writeStructs(w io.Writer, k string, v *element) {
	writeLine(w, "type %s struct {", k)
	writeLine(w, "\tXMLName xml.Name `xml:\"%s\"`", v.Tag)
	writeLine(w, "\tAttrs []*xml.Attr `xml:\",any,attr\"`")
	if v.Chardata {
		writeLine(w, "\tCharData string `xml:\",chardata\"`")
	}

	for _, child := range v.Children {
		fieldName := capitalize(child.Tag)
		typeName := fmt.Sprintf("*%s%s", k, fieldName)
		if child.Shared {
			typeName = fmt.Sprintf("*%s", fieldName)
		}

		if child.Multiple {
			fieldName = fmt.Sprintf("%ss", fieldName)
			typeName = fmt.Sprintf("[]%s", typeName)
		}

		writeLine(w, "\t%s %s `xml:\"%s\"`", fieldName, typeName, child.Tag)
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
		fieldName := capitalize(attr.Name)
		writeLine(w, "\t%s%sAttrName = \"%s\"", k, fieldName, attr.Name)
		for _, value := range attr.Values {
			writeLine(w, "\t%s%s%s = \"%s\"", k, fieldName, capitalize(value), value)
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
	writeLine(w, "func New%s(nameSpace string, setXMLNSAttr bool) *%s {", k, k)
	writeLine(w, "\tobj := &%s{XMLName: xml.Name{Space: nameSpace, Local: %sTagName}}", k, k)
	writeLine(w, "\tif setXMLNSAttr {")
	writeLine(w, "\t\tnsAttr := &xml.Attr{Name: xml.Name{Space: \"\", Local: XMLNSAttrName}, Value: nameSpace}")
	writeLine(w, "\t\tobj.Attrs = []*xml.Attr{nsAttr}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn obj")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) Decode(r io.Reader) error {", k)
	writeLine(w, "\treturn xml.NewDecoder(r).Decode(obj)")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) Name() xml.Name {", k)
	writeLine(w, "\treturn obj.XMLName")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) Attributes() []*xml.Attr {", k)
	writeLine(w, "\treturn obj.Attrs")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) GetAttribute(name xml.Name) (string, bool) {", k)
	writeLine(w, "\tfor _, attr := range obj.Attrs {")
	writeLine(w, "\t\tif attr.Name == name {")
	writeLine(w, "\t\t\treturn attr.Value, true")
	writeLine(w, "\t\t}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn \"\", false")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) SetAttribute(name xml.Name, value string) {", k)
	writeLine(w, "\tfor _, attr := range obj.Attrs {")
	writeLine(w, "\t\tif attr.Name == name {")
	writeLine(w, "\t\t\tattr.Value = value")
	writeLine(w, "\t\t\treturn")
	writeLine(w, "\t\t}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\tobj.Attrs = append(obj.Attrs, &xml.Attr{Name: name, Value: value})")
	writeLine(w, "}")

	for _, attr := range v.Attributes {
		fieldName := capitalize(attr.Name)

		writeLine(w, "")
		writeLine(w, "func (obj *%s) Get%s() string {", k, fieldName)
		writeLine(w, "\tname := xml.Name{Space: \"\", Local: %s%sAttrName}", k, fieldName)
		writeLine(w, "\tif value, ok := obj.GetAttribute(name); ok {")
		writeLine(w, "\t\treturn value")
		writeLine(w, "\t}")
		writeLine(w, "")
		writeLine(w, "\treturn \"\"")
		writeLine(w, "}")

		writeLine(w, "")
		writeLine(w, "func (obj *%s) Set%s(value string) {", k, fieldName)
		writeLine(w, "\tname := xml.Name{Space: \"\", Local: %s%sAttrName}", k, fieldName)
		writeLine(w, "\tobj.SetAttribute(name, value)")
		writeLine(w, "}")
	}

	writeLine(w, "")
	writeLine(w, "func (obj *%s) HasCharData() bool {", k)
	writeLine(w, "\treturn %t", v.Chardata)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) CharData() string {", k)
	if v.Chardata {
		writeLine(w, "\treturn obj.CharData")
	} else {
		writeLine(w, "\treturn \"\"")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) HasChildren() bool {", k)
	writeLine(w, "\treturn %t", len(v.Children) > 0)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) ChildrenNames() []xml.Name {", k)
	writeLine(w, "\treturn []xml.Name{")
	for _, child := range v.Children {
		writeLine(w, "\t\txml.Name{Space: obj.XMLName.Space, Local: %s%sTagName},", k, capitalize(child.Tag))
	}

	writeLine(w, "\t}")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) StreamChildren() <-chan Element {", k)
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tgo func() {")
	for _, child := range v.Children {
		fieldName := capitalize(child.Tag)
		if child.Multiple {
			writeLine(w, "\t\tfor _, cObj := range obj.%ss {", fieldName)
			writeLine(w, "\t\t\tch <- cObj")
			writeLine(w, "\t\t}")
			writeLine(w, "")
		} else {
			writeLine(w, "\t\tif obj.%s != nil {", fieldName)
			writeLine(w, "\t\t\tch <- obj.%s", fieldName)
			writeLine(w, "\t\t}")
		}
	}

	writeLine(w, "\t\tclose(ch)")
	writeLine(w, "\t}()")
	writeLine(w, "")
	writeLine(w, "\treturn ch")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (obj *%s) StreamChildrenWithName(name xml.Name) <-chan Element {", k)
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tswitch name.Local {")
	for _, child := range v.Children {
		fieldName := capitalize(child.Tag)
		writeLine(w, "\tcase %s%sTagName:", k, fieldName)
		writeLine(w, "\t\tgo func() {")
		if child.Multiple {
			writeLine(w, "\t\t\tfor _, cObj := range obj.%ss {", fieldName)
			writeLine(w, "\t\t\t\tch <- cObj")
			writeLine(w, "\t\t\t}")
		} else {
			writeLine(w, "\t\t\tif obj.%s != nil {", fieldName)
			writeLine(w, "\t\t\t\tch <- obj.%s", fieldName)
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
	writeLine(f, "\tName() xml.Name")
	writeLine(f, "\tAttributes() []*xml.Attr")
	writeLine(f, "\tHasCharData() bool")
	writeLine(f, "\tCharData() string")
	writeLine(f, "\tHasChildren() bool")
	writeLine(f, "\tChildrenNames() []xml.Name")
	writeLine(f, "\tStreamChildren() <-chan Element")
	writeLine(f, "\tStreamChildrenWithName(xml.Name) <-chan Element")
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
