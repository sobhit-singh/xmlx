// Package split chunks a document's root children into multiple documents.
package split

import (
	"fmt"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Options controls how a document is split.
type Options struct {
	// Chunks is the number of output documents (each gets ceil(n/chunks)
	// children). Mutually exclusive with MaxPerChunk.
	Chunks int
	// MaxPerChunk is the maximum number of children per output document.
	MaxPerChunk int
}

// Split divides doc's root children into separate documents. Each output
// document keeps the original root element name, attributes, and namespace
// declarations.
func Split(doc *models.XMLDocument, opts Options) ([]*models.XMLDocument, error) {
	if doc == nil || doc.Root == nil {
		return nil, fmt.Errorf("document has no root element")
	}
	children := doc.Root.Children
	if len(children) == 0 {
		return nil, fmt.Errorf("document has no children to split")
	}

	size := opts.MaxPerChunk
	switch {
	case size > 0:
	case opts.Chunks > 0:
		size = (len(children) + opts.Chunks - 1) / opts.Chunks
	default:
		return nil, fmt.Errorf("either --chunks or --max must be given")
	}
	if size < 1 {
		size = 1
	}

	var docs []*models.XMLDocument
	for i := 0; i < len(children); i += size {
		end := i + size
		if end > len(children) {
			end = len(children)
		}
		root := &models.Element{
			Name:       doc.Root.Name,
			Prefix:     doc.Root.Prefix,
			Attributes: copyMap(doc.Root.Attributes),
			Namespaces: copyMap(doc.Root.Namespaces),
			Children:   append([]*models.Element{}, children[i:end]...),
		}
		docs = append(docs, &models.XMLDocument{
			Root:     root,
			Version:  doc.Version,
			Encoding: doc.Encoding,
		})
	}
	return docs, nil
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
