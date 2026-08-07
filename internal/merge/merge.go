// Package merge combines multiple XML documents into one, concatenating the
// children of each document's root under the first document's root.
package merge

import (
	"fmt"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Merge combines docs into a single document. All documents must have the
// same root element name.
func Merge(docs []*models.XMLDocument) (*models.XMLDocument, error) {
	if len(docs) == 0 {
		return nil, fmt.Errorf("no documents to merge")
	}
	first := docs[0]
	if first == nil || first.Root == nil {
		return nil, fmt.Errorf("first document has no root element")
	}

	root := &models.Element{
		Name:       first.Root.Name,
		Prefix:     first.Root.Prefix,
		Attributes: copyMap(first.Root.Attributes),
		Namespaces: copyMap(first.Root.Namespaces),
		Comments:   append([]string{}, first.Root.Comments...),
		Children:   []*models.Element{},
	}

	for i, doc := range docs {
		if doc == nil || doc.Root == nil {
			return nil, fmt.Errorf("document %d has no root element", i+1)
		}
		if doc.Root.Name != first.Root.Name {
			return nil, fmt.Errorf("root element mismatch: %q (doc %d) vs %q (doc 1)",
				doc.Root.Name, i+1, first.Root.Name)
		}
		root.Children = append(root.Children, doc.Root.Children...)
	}

	return &models.XMLDocument{
		Root:     root,
		Version:  first.Version,
		Encoding: first.Encoding,
	}, nil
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
