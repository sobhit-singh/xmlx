package parser

import (
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// DefaultParser parses XML using encoding/xml
type DefaultParser struct{}

// NewDefaultParser creates a new default parser
func NewDefaultParser() *DefaultParser {
	return &DefaultParser{}
}

var xmlDeclAttrRe = regexp.MustCompile(`(\w+)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

// declAttrValue returns a declaration pseudo-attribute value regardless of
// whether it was single- or double-quoted.
func declAttrValue(m []string) string {
	if m[3] != "" {
		return m[3]
	}
	return m[2]
}

// Parse reads and parses XML from an io.Reader
func (p *DefaultParser) Parse(r io.Reader) (*models.XMLDocument, error) {
	decoder := NewDecoder(r)

	doc := &models.XMLDocument{
		Encoding: "UTF-8",
		Version:  "1.0",
	}

	var current *models.Element
	var texts []*strings.Builder // per-open-element text accumulation

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}

		switch t := token.(type) {
		case xml.ProcInst:
			if t.Target == "xml" {
				parseDeclaration(string(t.Inst), doc)
			} else {
				doc.PIs = append(doc.PIs, models.ProcessingInstruction{Target: t.Target, Value: string(t.Inst)})
			}

		case xml.Comment:
			if current != nil {
				current.Comments = append(current.Comments, string(t))
			} else {
				doc.Comments = append(doc.Comments, string(t))
			}

		case xml.Directive:
			doc.DocType = strings.TrimSpace(string(t))

		case xml.StartElement:
			elem := &models.Element{
				Name:         t.Name.Local,
				NamespaceURI: t.Name.Space,
				Parent:       current,
			}

			for _, attr := range t.Attr {
				if attr.Name.Space == "xmlns" || (attr.Name.Space == "" && attr.Name.Local == "xmlns") {
					if elem.Namespaces == nil {
						elem.Namespaces = make(map[string]string)
					}
					prefix := ""
					if attr.Name.Space == "xmlns" && attr.Name.Local != "xmlns" {
						prefix = attr.Name.Local
					}
					elem.Namespaces[prefix] = attr.Value
					continue
				}
				if elem.Attributes == nil {
					elem.Attributes = make(map[string]string, len(t.Attr))
				}
				elem.Attributes[attr.Name.Local] = attr.Value
			}
			elem.Prefix = resolvePrefix(elem, t.Name.Space)

			if current != nil {
				elem.Depth = current.Depth + 1
				elem.Index = len(current.Children)
				current.Children = append(current.Children, elem)
			} else {
				doc.Root = elem
			}
			current = elem
			texts = append(texts, new(strings.Builder))

		case xml.EndElement:
			if current != nil {
				current.Text = texts[len(texts)-1].String()
				texts = texts[:len(texts)-1]
				current = current.Parent
			}

		case xml.CharData:
			if current != nil && strings.TrimSpace(string(t)) != "" {
				texts[len(texts)-1].WriteString(string(t))
			}
		}
	}

	return doc, nil
}

// resolvePrefix finds the prefix that maps to uri in the element's
// in-scope namespace declarations, walking up the ancestor chain.
func resolvePrefix(e *models.Element, uri string) string {
	if uri == "" {
		return ""
	}
	for ; e != nil; e = e.Parent {
		for prefix, u := range e.Namespaces {
			if u == uri {
				return prefix
			}
		}
	}
	return ""
}

// DeclEncoding extracts the encoding pseudo-attribute from an XML declaration
// (e.g. encoding="UTF-8" from `version="1.0" encoding="UTF-8"`).
func DeclEncoding(decl string) string {
	for _, m := range xmlDeclAttrRe.FindAllStringSubmatch(decl, -1) {
		if m[1] == "encoding" {
			return declAttrValue(m)
		}
	}
	return ""
}

// parseDeclaration parses the XML declaration pseudo-attribute list
// (e.g. version="1.0" encoding="UTF-8" standalone="yes") into the document.
func parseDeclaration(value string, doc *models.XMLDocument) {
	for _, m := range xmlDeclAttrRe.FindAllStringSubmatch(value, -1) {
		switch m[1] {
		case "version":
			doc.Version = declAttrValue(m)
		case "encoding":
			doc.Encoding = declAttrValue(m)
		case "standalone":
			doc.Standalone = strings.EqualFold(declAttrValue(m), "yes")
		}
	}
}

// ParseString parses XML from a string
func (p *DefaultParser) ParseString(s string) (*models.XMLDocument, error) {
	r := io.NopCloser(strings.NewReader(s))
	defer r.Close()
	return p.Parse(r)
}

// ParseFile parses XML from a file
func (p *DefaultParser) ParseFile(path string) (*models.XMLDocument, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New(errors.ErrFileNotFound, "file not found: "+path)
		}
		return nil, errors.New(errors.ErrFileRead, "failed to read file: "+path).WithContext(err.Error())
	}
	defer file.Close()
	return p.Parse(file)
}
