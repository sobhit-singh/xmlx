// Package extract implements element extraction: selecting elements from a
// document via XPath and re-emitting them under a new root element.
package extract

import (
	"github.com/sobhit-singh/xmlx/internal/xpath"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Extract selects elements matching expr and returns a new document whose
// root (named rootName) wraps the matches.
func Extract(doc *models.XMLDocument, expr, rootName string) (*models.XMLDocument, error) {
	matches, err := xpath.Query(doc, expr)
	if err != nil {
		return nil, err
	}

	root := &models.Element{
		Name:       rootName,
		Attributes: map[string]string{},
		Children:   []*models.Element{},
	}
	for _, m := range matches {
		if m.Kind == xpath.ElementResult && m.Element != nil {
			root.Children = append(root.Children, m.Element)
		}
	}
	return &models.XMLDocument{Root: root, Version: "1.0", Encoding: "UTF-8"}, nil
}
