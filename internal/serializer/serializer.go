// Package serializer renders models.Element trees back to XML text.
// It is the reverse of internal/parser and is used by convert, extract,
// split, merge, and clean.
package serializer

import (
	"bytes"
	"encoding/xml"
	"sort"
	"strings"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Options control how an element tree is serialized.
type Options struct {
	// Indent is the indentation unit for pretty printing; empty means
	// minified output.
	Indent string
	// SortAttrs emits attributes in sorted order for deterministic output.
	SortAttrs bool
	// IncludeComments emits element comments.
	IncludeComments bool
	// Declaration emits an XML declaration header.
	Declaration bool
	// Version and Encoding of the emitted declaration.
	Version  string
	Encoding string
}

// Serialize renders a document's root element (and declaration) to XML bytes.
func Serialize(e *models.Element, opts Options) ([]byte, error) {
	var b bytes.Buffer
	if opts.Declaration {
		version := opts.Version
		if version == "" {
			version = "1.0"
		}
		encoding := opts.Encoding
		if encoding == "" {
			encoding = "UTF-8"
		}
		b.WriteString(`<?xml version="` + version + `" encoding="` + encoding + `"?>`)
		if opts.Indent != "" {
			b.WriteString("\n")
		}
	}
	if err := writeElement(&b, e, opts, 0); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// writeElement writes one element (and its subtree) with the given depth
// indentation. Elements are semantically serialized: whitespace-only text
// is dropped and empty elements self-close.
func writeElement(b *bytes.Buffer, e *models.Element, opts Options, depth int) error {
	if e == nil {
		return nil
	}
	indent := ""
	if opts.Indent != "" {
		indent = strings.Repeat(opts.Indent, depth)
	}

	open := "<" + qualifiedName(e) + attrString(e, opts.SortAttrs) + nsString(e) + ">"

	text := strings.TrimSpace(e.Text)
	hasContent := text != "" || len(e.Children) > 0 || (opts.IncludeComments && len(e.Comments) > 0)

	if !hasContent {
		b.WriteString(indent + "<" + qualifiedName(e) + attrString(e, opts.SortAttrs) + nsString(e) + "/>")
		return nil
	}

	b.WriteString(indent + open)

	// Leaf text (no children) renders inline: <name>text</name>.
	// Mixed content text renders on its own line.
	inline := text != "" && len(e.Children) == 0 && len(e.Comments) == 0
	if text != "" && !inline {
		if opts.Indent != "" {
			b.WriteString("\n" + indent + opts.Indent)
		}
		if err := xml.EscapeText(b, []byte(text)); err != nil {
			return err
		}
	} else if inline {
		if err := xml.EscapeText(b, []byte(text)); err != nil {
			return err
		}
	}

	if opts.IncludeComments {
		for _, c := range e.Comments {
			if opts.Indent != "" {
				b.WriteString("\n" + indent + opts.Indent)
			}
			b.WriteString("<!--")
			b.WriteString(c)
			b.WriteString("-->")
		}
	}

	for _, ch := range e.Children {
		if opts.Indent != "" {
			b.WriteString("\n")
		}
		if err := writeElement(b, ch, opts, depth+1); err != nil {
			return err
		}
	}

	if opts.Indent != "" && (len(e.Children) > 0 || (opts.IncludeComments && len(e.Comments) > 0) || (text != "" && !inline)) {
		b.WriteString("\n" + indent)
	}
	b.WriteString("</" + qualifiedName(e) + ">")
	return nil
}

func qualifiedName(e *models.Element) string {
	if e.Prefix != "" {
		return e.Prefix + ":" + e.Name
	}
	return e.Name
}

func attrString(e *models.Element, sorted bool) string {
	if len(e.Attributes) == 0 {
		return ""
	}
	keys := make([]string, 0, len(e.Attributes))
	for k := range e.Attributes {
		keys = append(keys, k)
	}
	if sorted {
		sort.Strings(keys)
	}
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(" " + k + `="`)
		escaped, _ := xmlEscape(e.Attributes[k])
		b.WriteString(escaped)
		b.WriteString(`"`)
	}
	return b.String()
}

// nsString re-declares in-scope xmlns declarations on their element.
func nsString(e *models.Element) string {
	if len(e.Namespaces) == 0 {
		return ""
	}
	prefixes := make([]string, 0, len(e.Namespaces))
	for p := range e.Namespaces {
		prefixes = append(prefixes, p)
	}
	sort.Strings(prefixes)
	var b strings.Builder
	for _, p := range prefixes {
		b.WriteString(" xmlns")
		if p != "" {
			b.WriteString(":" + p)
		}
		b.WriteString(`="`)
		escaped, _ := xmlEscape(e.Namespaces[p])
		b.WriteString(escaped)
		b.WriteString(`"`)
	}
	return b.String()
}

func xmlEscape(s string) (string, error) {
	var b bytes.Buffer
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		return "", err
	}
	return b.String(), nil
}
