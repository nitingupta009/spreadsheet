package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type element struct {
	Tag        string
	Field      string
	Attributes []*attribute
	Multiple   bool
	Chardata   bool
	Children   []*element
}

type attribute struct {
	Name   string
	Field  string
	Values []*value
}

type value struct {
	Value string
	Field string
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
	f, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writeLine(f, fmt.Sprintf("package %s", packageName))
	writeLine(f, "")
	writeLine(f, "import (")
	writeLine(f, "\t\"encoding/xml\"")
	writeLine(f, "\t\"io\"")
	writeLine(f, ")")

	for k, v := range config {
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

func writeStructs(w io.StringWriter, k string, v *element) {
	writeLine(w, fmt.Sprintf("type %s struct {", k))
	if v.Tag == "" {
		writeLine(w, "\tXMLName xml.Name")
	} else {
		writeLine(w, fmt.Sprintf("\tXMLName xml.Name `xml:\"%s\"`", v.Tag))
	}

	writeLine(w, "\tAttrs []*xml.Attr `xml:\",any,attr\"`")
	if v.Chardata {
		writeLine(w, "\tChardata string `xml:\",chardata\"`")
	}

	for _, child := range v.Children {
		fieldName := child.Field
		typeName := fmt.Sprintf("*%s%s", k, child.Field)
		if child.Multiple {
			fieldName = fmt.Sprintf("%ss", fieldName)
			typeName = fmt.Sprintf("[]%s", typeName)
		}

		if child.Tag == "" {
			writeLine(w, fmt.Sprintf("\t%s %s", fieldName, typeName))
		} else {
			writeLine(w, fmt.Sprintf("\t%s %s `xml:\"%s\"`", fieldName, typeName, child.Tag))
		}
	}

	writeLine(w, "}")
	for _, child := range v.Children {
		writeLine(w, "")
		writeStructs(w, fmt.Sprintf("%s%s", k, child.Field), child)
	}
}

func writeConstants(w io.StringWriter, k string, v *element) {
	writeLine(w, fmt.Sprintf("\t%sTagName = \"%s\"", k, v.Tag))
	for _, attr := range v.Attributes {
		writeLine(w, fmt.Sprintf("\t%s%sAttrName = \"%s\"", k, attr.Field, attr.Name))
		for _, value := range attr.Values {
			writeLine(w, fmt.Sprintf("\t%s%s%s = \"%s\"", k, attr.Field, value.Field, value.Value))
		}
	}

	for _, child := range v.Children {
		writeConstants(w, fmt.Sprintf("%s%s", k, child.Field), child)
	}
}

func writeMethods(w io.StringWriter, k string, v *element) {
	writeLine(w, fmt.Sprintf("func New%s(nameSpace string, setXMLNSAttr bool) *%s {", k, k))
	writeLine(w, fmt.Sprintf("\tobj := &%s{XMLName: xml.Name{Space: nameSpace, Local: %sTagName}}", k, k))
	writeLine(w, "\tif setXMLNSAttr {")
	writeLine(w, "\t\tnsAttr := &xml.Attr{Name: xml.Name{Space: \"\", Local: XMLNSAttrName}, Value: nameSpace}")
	writeLine(w, "\t\tobj.Attrs = []*xml.Attr{nsAttr}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn obj")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) Decode(r io.Reader) error {", k))
	writeLine(w, "\treturn xml.NewDecoder(r).Decode(obj)")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) Name() xml.Name {", k))
	writeLine(w, "\treturn obj.XMLName")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) Attributes() []*xml.Attr {", k))
	writeLine(w, "\treturn obj.Attrs")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) GetAttribute(name xml.Name) (string, bool) {", k))
	writeLine(w, "\tfor _, attr := range obj.Attrs {")
	writeLine(w, "\t\tif attr.Name == name {")
	writeLine(w, "\t\t\treturn attr.Value, true")
	writeLine(w, "\t\t}")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\treturn \"\", false")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) SetAttribute(name xml.Name, value string) {", k))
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
		writeLine(w, "")
		writeLine(w, fmt.Sprintf("func (obj *%s) Get%s() string {", k, attr.Field))
		writeLine(w, fmt.Sprintf("\tname := xml.Name{Space: \"\", Local: %s%sAttrName}", k, attr.Field))
		writeLine(w, "\tif value, ok := obj.GetAttribute(name); ok {")
		writeLine(w, "\t\treturn value")
		writeLine(w, "\t}")
		writeLine(w, "")
		writeLine(w, "\treturn \"\"")
		writeLine(w, "}")

		writeLine(w, "")
		writeLine(w, fmt.Sprintf("func (obj *%s) Set%s(value string) {", k, attr.Field))
		writeLine(w, fmt.Sprintf("\tname := xml.Name{Space: \"\", Local: %s%sAttrName}", k, attr.Field))
		writeLine(w, "\tobj.SetAttribute(name, value)")
		writeLine(w, "}")
	}

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) HasChardata() bool {", k))
	writeLine(w, fmt.Sprintf("\treturn %t", v.Chardata))
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) Chardata() string {", k))
	if v.Chardata {
		writeLine(w, "\treturn obj.Chardata")
	} else {
		writeLine(w, "\treturn \"\"")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) HasChildren() bool {", k))
	writeLine(w, fmt.Sprintf("\treturn %t", len(v.Children) > 0))
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, fmt.Sprintf("func (obj *%s) StreamChildren() <-chan Element {", k))
	writeLine(w, "\tch := make(chan Element)")
	writeLine(w, "\tgo func() {")
	for _, child := range v.Children {
		if child.Multiple {
			writeLine(w, fmt.Sprintf("\t\tfor _, cObj := range obj.%ss {", child.Field))
			writeLine(w, "\t\t\tch <- cObj")
			writeLine(w, "\t\t}")
			writeLine(w, "")
		} else {
			writeLine(w, fmt.Sprintf("\t\tch <- obj.%s", child.Field))
		}
	}

	writeLine(w, "\t\tclose(ch)")
	writeLine(w, "\t}()")
	writeLine(w, "")
	writeLine(w, "\treturn ch")
	writeLine(w, "}")

	for _, child := range v.Children {
		writeLine(w, "")
		writeMethods(w, fmt.Sprintf("%s%s", k, child.Field), child)
	}
}

func writeCommonTypes() {
	filePath := filepath.Join(packagePath, fmt.Sprintf("%s.go", packageName))
	f, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writeLine(f, fmt.Sprintf("package %s", packageName))
	writeLine(f, "")
	writeLine(f, "import (")
	writeLine(f, "\t\"encoding/xml\"")
	writeLine(f, ")")
	writeLine(f, "")
	writeLine(f, "type Element interface {")
	writeLine(f, "\tName() xml.Name")
	writeLine(f, "\tAttributes() []*xml.Attr")
	writeLine(f, "\tHasChardata() bool")
	writeLine(f, "\tChardata() string")
	writeLine(f, "\tHasChildren() bool")
	writeLine(f, "\tStreamChildren() <-chan Element")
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

func writeLine(w io.StringWriter, s string) {
	if _, err := w.WriteString(fmt.Sprintf("%s\n", s)); err != nil {
		panic(err)
	}
}
