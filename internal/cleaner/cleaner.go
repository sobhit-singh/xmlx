// Package cleaner normalizes element trees: removing empty elements and
// trimming text whitespace.
package cleaner

import (
	"strings"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Options controls which cleaning operations run.
type Options struct {
	// RemoveEmpty drops elements with no attributes, no text, and no
	// children (after their own children were cleaned).
	RemoveEmpty bool
	// TrimText trims leading/trailing whitespace from element text.
	TrimText bool
}

// Clean returns a cleaned copy of the tree. The original document is not
// modified.
func Clean(doc *models.XMLDocument, opts Options) *models.XMLDocument {
	if doc == nil || doc.Root == nil {
		return doc
	}
	cleaned := cleanElement(doc.Root, opts)
	return &models.XMLDocument{
		Root:     cleaned,
		Version:  doc.Version,
		Encoding: doc.Encoding,
		Comments: append([]string{}, doc.Comments...),
	}
}

func cleanElement(e *models.Element, opts Options) *models.Element {
	if e == nil {
		return nil
	}
	out := &models.Element{
		Name:         e.Name,
		Prefix:       e.Prefix,
		NamespaceURI: e.NamespaceURI,
		Namespaces:   copyMap(e.Namespaces),
		Attributes:   copyMap(e.Attributes),
		Text:         e.Text,
		Comments:     append([]string{}, e.Comments...),
	}
	if opts.TrimText {
		out.Text = strings.TrimSpace(out.Text)
	}
	for _, ch := range e.Children {
		c := cleanElement(ch, opts)
		if opts.RemoveEmpty && isEmpty(c) {
			continue
		}
		out.Children = append(out.Children, c)
	}
	return out
}

// isEmpty reports whether the element is content-less: no attributes, no
// text, no children, no comments.
func isEmpty(e *models.Element) bool {
	return e != nil &&
		len(e.Attributes) == 0 &&
		strings.TrimSpace(e.Text) == "" &&
		len(e.Children) == 0 &&
		len(e.Comments) == 0
}

func copyMap(m map[string]string) map[string]string {
	if len(m) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
