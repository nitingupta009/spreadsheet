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
	Async       bool         `xml:"async,attr"`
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

	writeCommonTypes()
	for _, configPath := range configPaths {
		elems := readConfig(configPath)
		write(configPath, elems)
	}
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

func writeCommonTypes() {
	if err := os.MkdirAll(packagePath, 0755); err != nil {
		panic(err)
	}

	filePath := filepath.Join(packagePath, fmt.Sprintf("%s.go", packageName))
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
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
	writeLine(f, "\tSetNameSpace(string, bool)")
	writeLine(f, "\tAttributes() []*xml.Attr")
	writeLine(f, "\tSetAttribute(xml.Name, string)")
	writeLine(f, "\tHasCharData() bool")
	writeLine(f, "\tCharData() string")
	writeLine(f, "\tSetCharData(string)")
	writeLine(f, "\tHasChildren() bool")
	writeLine(f, "\tReadNamedChildren() []*NamedChannel")
	writeLine(f, "\tChild(string) Element")
	writeLine(f, "\tNewChild(string) Element")
	writeLine(f, "\tNewAsyncChild(string) (Element, func())")
	writeLine(f, "}")
	writeLine(f, "")
	writeLine(f, "type NamedChannel struct {")
	writeLine(f, "\tName string")
	writeLine(f, "\tChannel <-chan Element")
	writeLine(f, "}")
	writeLine(f, "")
	writeLine(f, "const (")
	writeLine(f, "\tXMLNSAttrName = \"xmlns\"")
	writeLine(f, ")")

	if err := f.Close(); err != nil {
		panic(err)
	}
}

func write(configPath string, elems []*element) {
	fileName := strings.Replace(filepath.Base(configPath), ".xml", ".go", 1)
	filePath := filepath.Join(packagePath, fileName)
	fmt.Println("Writing: ", filePath)

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}

	writeContent(f, elems)
	if err := f.Close(); err != nil {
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
		childName := capitalName(child)
		childLowerName := lowerName(child)
		if !child.Shared {
			childName = fmt.Sprintf("%s%s", name, childName)
		}

		switch {
		case child.Async:
			writeLine(w, "\t%sReadCh chan *%s", childLowerName, childName)
			writeLine(w, "\t%sWriteCh chan Element", childLowerName)
		case child.Multiple:
			writeLine(w, "\t%ss []*%s", childLowerName, childName)
		default:
			writeLine(w, "\t%s *%s", childLowerName, childName)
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
		attrName := caseConvert(attr.Name, true)
		writeLine(w, "\t%s%sAttrName = \"%s\"", name, attrName, attr.Name)
		for _, value := range attr.Values {
			valueName := caseConvert(value.CharData, true)
			writeLine(w, "\t%s%s%s = \"%s\"", name, attrName, valueName, value.CharData)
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
	var hasNormalChildren, hasAsyncChildren bool
	for _, child := range elem.Children {
		if child.Async {
			hasAsyncChildren = true
		} else {
			hasNormalChildren = true
		}

		if hasNormalChildren && hasAsyncChildren {
			break
		}
	}

	writeLine(w, "func (xo *%s) Name() string {", name)
	writeLine(w, "\treturn %sTagName", name)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NameSpace() string {", name)
	writeLine(w, "\treturn xo.nameSpace")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) SetNameSpace(nameSpace string, recursive bool) {", name)
	writeLine(w, "\txo.nameSpace = nameSpace")
	if hasNormalChildren {
		writeLine(w, "\tif !recursive {")
		writeLine(w, "\t\treturn")
		writeLine(w, "\t}")
		for _, child := range elem.Children {
			if child.Async {
				continue
			}

			childLowerName := lowerName(child)
			writeLine(w, "")
			if child.Multiple {
				writeLine(w, "\tfor _, cxo := range xo.%ss {", childLowerName)
				writeLine(w, "\t\tcxo.SetNameSpace(nameSpace, recursive)")
				writeLine(w, "\t}")
			} else {
				writeLine(w, "\tif cxo := xo.%s; cxo != nil {", childLowerName)
				writeLine(w, "\t\tcxo.SetNameSpace(nameSpace, recursive)")
				writeLine(w, "\t}")
			}
		}
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) Attributes() []*xml.Attr {", name)
	writeLine(w, "\treturn xo.attrs")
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
	writeLine(w, "func (xo *%s) RemoveAttribute(name xml.Name) {", name)
	writeLine(w, "\tvar length int")
	writeLine(w, "\tfor i := 0; i < len(xo.attrs); i++ {")
	writeLine(w, "\t\tif xo.attrs[i].Name == name {")
	writeLine(w, "\t\t\tcontinue")
	writeLine(w, "\t\t}")
	writeLine(w, "")
	writeLine(w, "\t\txo.attrs[length] = xo.attrs[i]")
	writeLine(w, "\t\tlength += 1")
	writeLine(w, "\t}")
	writeLine(w, "")
	writeLine(w, "\txo.attrs = xo.attrs[:length]")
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
		attrName := caseConvert(attr.Name, true)
		writeLine(w, "")
		if attr.NameSpace {
			writeLine(w, "func (xo *%s) Get%s(nameSpace string) string {", name, attrName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", name, attrName)
			writeLine(w, "\treturn xo.GetAttribute(name)")
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Set%s(nameSpace, value string) {", name, attrName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", name, attrName)
			writeLine(w, "\txo.SetAttribute(name, value)")
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Remove%s(nameSpace string) {", name, attrName)
			writeLine(w, "\tname := xml.Name{Space: nameSpace, Local: %s%sAttrName}", name, attrName)
			writeLine(w, "\txo.RemoveAttribute(name)")
			writeLine(w, "}")
		} else {
			writeLine(w, "func (xo *%s) Get%s() string {", name, attrName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", name, attrName)
			writeLine(w, "\treturn xo.GetAttribute(name)")
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Set%s(value string) {", name, attrName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", name, attrName)
			writeLine(w, "\txo.SetAttribute(name, value)")
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Remove%s() {", name, attrName)
			writeLine(w, "\tname := xml.Name{Local: %s%sAttrName}", name, attrName)
			writeLine(w, "\txo.RemoveAttribute(name)")
			writeLine(w, "}")
		}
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
	writeLine(w, "func (xo *%s) SetCharData(charData string) {", name)
	if elem.HasCharData {
		writeLine(w, "\txo.charData = charData")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) HasChildren() bool {", name)
	writeLine(w, "\treturn %t", len(elem.Children) > 0)
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) ReadNamedChildren() []*NamedChannel {", name)
	for i, child := range elem.Children {
		childName := capitalName(child)
		childLowerName := lowerName(child)
		if !child.Shared {
			childName = fmt.Sprintf("%s%s", name, childName)
		}

		writeLine(w, "\tname%d := %sTagName", i, childName)
		switch {
		case child.Async:
			writeLine(w, "\tch%d := xo.%sWriteCh", i, childLowerName)
			writeLine(w, "\tif ch%d == nil {", i)
			writeLine(w, "\t\tch%d = make(chan Element)", i)
			writeLine(w, "\t\tclose(ch%d)", i)
			writeLine(w, "\t}")
		case child.Multiple:
			writeLine(w, "\tch%d := make(chan Element)", i)
			writeLine(w, "\tgo func() {")
			writeLine(w, "\t\tdefer close(ch%d)", i)
			writeLine(w, "\t\tfor _, cxo := range xo.%ss {", childLowerName)
			writeLine(w, "\t\t\tch%d <- cxo", i)
			writeLine(w, "\t\t}")
			writeLine(w, "\t}()")
		default:
			writeLine(w, "\tch%d := make(chan Element)", i)
			writeLine(w, "\tgo func() {")
			writeLine(w, "\t\tdefer close(ch%d)", i)
			writeLine(w, "\t\tif xo.%s != nil {", childLowerName)
			writeLine(w, "\t\t\tch%d <- xo.%s", i, childLowerName)
			writeLine(w, "\t\t}")
			writeLine(w, "\t}()")
		}

		writeLine(w, "")
	}

	if len(elem.Children) > 0 {
		writeLine(w, "\treturn []*NamedChannel{")
		for i := 0; i < len(elem.Children); i++ {
			writeLine(w, "\t\t&NamedChannel{Name: name%d, Channel: ch%d},", i, i)
		}

		writeLine(w, "\t}")
	} else {
		writeLine(w, "\treturn nil")
	}

	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) Child(name string) Element {", name)
	if hasNormalChildren {
		writeLine(w, "\tswitch name {")
		for _, child := range elem.Children {
			if child.Async {
				continue
			}

			childName := capitalName(child)
			childLowerName := lowerName(child)
			if !child.Shared {
				childName = fmt.Sprintf("%s%s", name, childName)
			}

			writeLine(w, "\tcase %sTagName:", childName)
			if child.Multiple {
				writeLine(w, "\t\tif len(xo.%ss) > 0 {", childLowerName)
				writeLine(w, "\t\t\treturn xo.%ss[0]", childLowerName)
				writeLine(w, "\t\t}")
			} else {
				writeLine(w, "\t\treturn xo.%s", childLowerName)
			}
		}

		writeLine(w, "\t}")
		writeLine(w, "")
	}

	writeLine(w, "\treturn nil")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NewChild(name string) Element {", name)
	if hasNormalChildren {
		writeLine(w, "\tswitch name {")
		for _, child := range elem.Children {
			if child.Async {
				continue
			}

			childName := capitalName(child)
			childLowerName := lowerName(child)
			if !child.Shared {
				childName = fmt.Sprintf("%s%s", name, childName)
			}

			writeLine(w, "\tcase %sTagName:", childName)
			if child.Multiple {
				writeLine(w, "\t\tcxo := &%s{}", childName)
				writeLine(w, "\t\txo.%ss = append(xo.%ss, cxo)", childLowerName, childLowerName)
				writeLine(w, "\t\treturn cxo")
			} else {
				writeLine(w, "\t\txo.%s = &%s{}", childLowerName, childName)
				writeLine(w, "\t\treturn xo.%s", childLowerName)
			}
		}

		writeLine(w, "\t}")
		writeLine(w, "")
	}

	writeLine(w, "\treturn nil")
	writeLine(w, "}")

	writeLine(w, "")
	writeLine(w, "func (xo *%s) NewAsyncChild(name string) (Element, func()) {", name)
	if hasAsyncChildren {
		writeLine(w, "\tswitch name {")
		for _, child := range elem.Children {
			if !child.Async {
				continue
			}

			childName := capitalName(child)
			childLowerName := lowerName(child)
			if !child.Shared {
				childName = fmt.Sprintf("%s%s", name, childName)
			}

			writeLine(w, "\tcase %sTagName:", childName)
			writeLine(w, "\t\tif xo.%sReadCh != nil {", childLowerName)
			writeLine(w, "\t\t\tcxo := &%s{}", childName)
			writeLine(w, "\t\t\treturn cxo, func() { xo.%sReadCh <- cxo }", childLowerName)
			writeLine(w, "\t\t}")
		}

		writeLine(w, "\t}")
		writeLine(w, "")
	}

	writeLine(w, "\treturn nil, nil")
	writeLine(w, "}")

	for _, child := range elem.Children {
		childName := capitalName(child)
		childLowerName := lowerName(child)
		childTypeName := childName
		if !child.Shared {
			childTypeName = fmt.Sprintf("%s%s", name, childTypeName)
		}

		switch {
		case child.Async:
			writeLine(w, "")
			writeLine(w, "func (xo *%s) Set%sReadCh(ch chan *%s) {", name, childName, childTypeName)
			writeLine(w, "\txo.%sReadCh = ch", childLowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Set%sWriteCh(ch chan Element) {", name, childName)
			writeLine(w, "\txo.%sWriteCh = ch", childLowerName)
			writeLine(w, "}")
		case child.Multiple:
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %ss() []*%s {", name, childName, childTypeName)
			writeLine(w, "\treturn xo.%ss", childLowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) New%s() *%s {", name, childName, childTypeName)
			writeLine(w, "\tcxo := &%s{nameSpace: xo.nameSpace}", childTypeName)
			writeLine(w, "\txo.%ss = append(xo.%ss, cxo)", childLowerName, childLowerName)
			writeLine(w, "\treturn cxo")
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Update%ss(cxos []*%s) {", name, childName, childTypeName)
			writeLine(w, "\txo.%ss = cxos", childLowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Delete%s(i int) {", name, childName)
			writeLine(w, "\txo.%ss = append(xo.%ss[:i], xo.%ss[i+1:]...)", childLowerName, childLowerName, childLowerName)
			writeLine(w, "}")
		default:
			writeLine(w, "")
			writeLine(w, "func (xo *%s) %s() *%s {", name, childName, childTypeName)
			writeLine(w, "\treturn xo.%s", childLowerName)
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) New%s() *%s {", name, childName, childTypeName)
			writeLine(w, "\tcxo := &%s{nameSpace: xo.nameSpace}", childTypeName)
			writeLine(w, "\txo.%s = cxo", childLowerName)
			writeLine(w, "\treturn cxo")
			writeLine(w, "}")

			writeLine(w, "")
			writeLine(w, "func (xo *%s) Delete%s() {", name, childName)
			writeLine(w, "\txo.%s = nil", childLowerName)
			writeLine(w, "}")
		}
	}

	for _, child := range elem.Children {
		if child.Shared {
			continue
		}

		writeLine(w, "")
		writeMethods(w, fmt.Sprintf("%s%s", name, capitalName(child)), child)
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
