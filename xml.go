package spreadsheet

type xmlElement interface {
	NameSpace() string
	Name() string
	Attributes() []*xmlAttribute
	HasChardata() bool
	Chardata() string
	HasChildren() bool
	StreamChildren() <-chan xmlElement
}

type xmlAttribute struct {
	nameSpace string
	name      string
	value     string
}

const (
	xmlProcInst   = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	xmlnsAttrName = "xmlns"
)

func newXMLNSAttribute(value string) *xmlAttribute {
	return &xmlAttribute{"", xmlnsAttrName, value}
}

func newXMLAttribute(nameSpace, name, value string) *xmlAttribute {
	return &xmlAttribute{nameSpace, name, value}
}

func (attr *xmlAttribute) NameSpace() string {
	return attr.nameSpace
}

func (attr *xmlAttribute) Name() string {
	return attr.name
}

func (attr *xmlAttribute) Value() string {
	return attr.value
}
