// Package conversion translates XML documents to and from JSON, YAML, and
// CSV.
//
// XML -> JSON mapping (the standard XML-JSON convention):
//   - attributes become keys prefixed with "@"
//   - element text content becomes the "#text" key when mixed with
//     attributes or child elements; a text-only leaf becomes a plain string
//   - repeated child element names become JSON arrays
//   - whitespace-only text is dropped
//
// JSON -> XML is the inverse: "@" keys become attributes, "#text" becomes
// text content, arrays become repeated elements. The JSON root must be a
// single-key object: {"elementName": ...}.
package conversion

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

const (
	attrPrefix = "@"
	textKey    = "#text"
)

// XMLToJSON converts an XML document to pretty-printed JSON bytes. The
// document is wrapped in its root element name: <root>...</root> becomes
// {"root": ...}.
func XMLToJSON(doc *models.XMLDocument) ([]byte, error) {
	if doc == nil || doc.Root == nil {
		return []byte("null"), nil
	}
	out := map[string]interface{}{doc.Root.Name: elementToValue(doc.Root)}
	return json.MarshalIndent(out, "", "  ")
}

// XMLToYAML converts an XML document to YAML bytes, wrapped in the root
// element name.
func XMLToYAML(doc *models.XMLDocument) ([]byte, error) {
	if doc == nil || doc.Root == nil {
		return []byte("null\n"), nil
	}
	out := map[string]interface{}{doc.Root.Name: elementToValue(doc.Root)}
	return yaml.Marshal(out)
}

// XMLToCSV flattens the document into CSV rows. Each child of the root
// element is one record. Columns are the union of attribute names, direct
// text child element names, and "#text" for the record's own text, in order
// of first appearance.
func XMLToCSV(doc *models.XMLDocument) ([]byte, error) {
	if doc == nil || doc.Root == nil {
		return nil, errors.New(errors.ErrParseError, "document has no root element")
	}
	records := doc.Root.Children
	if len(records) == 0 {
		return nil, errors.New(errors.ErrParseError, "document has no records (root has no child elements)")
	}

	var columns []string
	seen := map[string]bool{}
	addColumn := func(name string) {
		if !seen[name] {
			seen[name] = true
			columns = append(columns, name)
		}
	}

	rows := make([][]string, 0, len(records))
	for _, rec := range records {
		row := map[string]string{}
		// Attributes become plain columns; element text is the "#text" column.
		for k, v := range rec.Attributes {
			row[k] = v
			addColumn(k)
		}
		if text := strings.TrimSpace(rec.Text); text != "" {
			row[textKey] = text
			addColumn(textKey)
		}
		for _, ch := range rec.Children {
			if len(ch.Children) == 0 {
				txt := strings.TrimSpace(ch.Text)
				row[ch.Name] = txt
				addColumn(ch.Name)
			}
		}
		values := make([]string, len(columns))
		for i, c := range columns {
			values[i] = row[c]
		}
		rows = append(rows, values)
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(columns); err != nil {
		return nil, err
	}
	if err := w.WriteAll(rows); err != nil {
		return nil, err
	}
	w.Flush()
	return buf.Bytes(), nil
}

// JSONToXML converts JSON bytes into an XML document. The JSON root must be
// an object with a single key naming the root element.
func JSONToXML(data []byte) (*models.XMLDocument, error) {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, errors.New(errors.ErrParseError, "invalid JSON input").WithContext(err.Error())
	}
	if v == nil {
		return nil, errors.New(errors.ErrParseError, "JSON input is empty")
	}
	obj, ok := v.(map[string]interface{})
	if !ok {
		return nil, errors.New(errors.ErrParseError, "JSON root must be an object like {\"root\": ...}")
	}
	if len(obj) != 1 {
		return nil, errors.New(errors.ErrParseError, fmt.Sprintf("JSON root must have exactly one key (root element name), got %d", len(obj)))
	}
	var rootName string
	var rootVal interface{}
	for k, val := range obj {
		rootName, rootVal = k, val
	}
	if strings.HasPrefix(rootName, attrPrefix) || rootName == textKey {
		return nil, errors.New(errors.ErrParseError, fmt.Sprintf("root element name %q is reserved", rootName))
	}
	root, err := buildElement(rootName, rootVal)
	if err != nil {
		return nil, err
	}
	return &models.XMLDocument{Root: root, Version: "1.0", Encoding: "UTF-8"}, nil
}

// elementToValue converts an element to its JSON-compatible value.
func elementToValue(e *models.Element) interface{} {
	text := strings.TrimSpace(e.Text)
	hasChildren := len(e.Children) > 0

	switch {
	case !hasChildren && len(e.Attributes) == 0 && text == "":
		return nil
	case !hasChildren && len(e.Attributes) == 0:
		return text
	case !hasChildren:
		out := map[string]interface{}{textKey: text}
		for k, v := range e.Attributes {
			out[attrPrefix+k] = v
		}
		return out
	default:
		out := map[string]interface{}{}
		if text != "" {
			out[textKey] = text
		}
		for k, v := range e.Attributes {
			out[attrPrefix+k] = v
		}
		// Group children by name; repeated names become arrays.
		groups := map[string][]*models.Element{}
		var names []string
		for _, ch := range e.Children {
			if _, ok := groups[ch.Name]; !ok {
				names = append(names, ch.Name)
			}
			groups[ch.Name] = append(groups[ch.Name], ch)
		}
		sort.Strings(names)
		for _, name := range names {
			group := groups[name]
			if len(group) > 1 {
				vals := make([]interface{}, 0, len(group))
				for _, ch := range group {
					vals = append(vals, elementToValue(ch))
				}
				out[name] = vals
			} else {
				out[name] = elementToValue(group[0])
			}
		}
		return out
	}
}

// buildElement constructs an element from a decoded JSON value.
func buildElement(name string, v interface{}) (*models.Element, error) {
	e := &models.Element{Name: name, Attributes: map[string]string{}, Children: []*models.Element{}}

	switch t := v.(type) {
	case nil:
		// empty element
	case string:
		e.Text = t
	case float64:
		e.Text = strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		e.Text = strconv.FormatBool(t)
	case []interface{}:
		for _, item := range t {
			if _, isScalar := item.(map[string]interface{}); !isScalar {
				// Scalars inside arrays become repeated text children.
				ch, err := buildElement(name, item)
				if err != nil {
					return nil, err
				}
				e.Children = append(e.Children, ch)
				continue
			}
			ch, err := buildElement(name, item)
			if err != nil {
				return nil, err
			}
			e.Children = append(e.Children, ch)
		}
	case map[string]interface{}:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			val := t[k]
			switch {
			case k == textKey:
				if s, ok := scalarText(val); ok {
					e.Text = s
				} else {
					return nil, errors.New(errors.ErrParseError, fmt.Sprintf("$%s must be a scalar value", textKey))
				}
			case strings.HasPrefix(k, attrPrefix):
				if s, ok := scalarText(val); ok {
					e.Attributes[strings.TrimPrefix(k, attrPrefix)] = s
				} else {
					return nil, errors.New(errors.ErrParseError, fmt.Sprintf("attribute %q must be a scalar value", k))
				}
			default:
				if arr, ok := val.([]interface{}); ok {
					for _, item := range arr {
						ch, err := buildElement(k, item)
						if err != nil {
							return nil, err
						}
						e.Children = append(e.Children, ch)
					}
				} else {
					ch, err := buildElement(k, val)
					if err != nil {
						return nil, err
					}
					e.Children = append(e.Children, ch)
				}
			}
		}
	default:
		return nil, errors.New(errors.ErrParseError, fmt.Sprintf("unsupported JSON value for %q", name))
	}
	return e, nil
}

// scalarText converts a JSON scalar to its text form.
func scalarText(v interface{}) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(t), true
	case nil:
		return "", true
	}
	return "", false
}
