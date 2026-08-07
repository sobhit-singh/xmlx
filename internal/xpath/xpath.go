package xpath

import (
	"strconv"

	"github.com/antchfx/xpath"
	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// NodeKind describes what an XPath result node represents.
type NodeKind int

const (
	// ElementResult is an XML element match.
	ElementResult NodeKind = iota
	// TextResult is a text node match (e.g. //title/text()).
	TextResult
	// AttributeResult is an attribute match (e.g. //item/@id).
	AttributeResult
	// CommentResult is a comment match.
	CommentResult
	// ScalarResult is a non-node result (number, string, boolean).
	ScalarResult
)

// Node is a single XPath match.
type Node struct {
	Kind    NodeKind
	Element *models.Element
	Name    string
	Value   string
}

// Query compiles expr and evaluates it against doc. Node-set results are
// converted to []Node in document order; scalar results (count, sum,
// string, comparisons) are returned as a single ScalarResult node.
func Query(doc *models.XMLDocument, exprStr string) ([]Node, error) {
	expr, err := xpath.Compile(exprStr)
	if err != nil {
		return nil, errors.New(errors.ErrInvalidXPath, "invalid XPath expression").WithContext(err.Error())
	}

	nav := newNavigator(doc)
	res := expr.Evaluate(nav)

	switch r := res.(type) {
	case *xpath.NodeIterator:
		var nodes []Node
		for r.MoveNext() {
			if n, ok := r.Current().(*navigator); ok {
				nodes = append(nodes, n.result())
			}
		}
		return nodes, nil
	case bool:
		return []Node{{Kind: ScalarResult, Value: strconv.FormatBool(r)}}, nil
	case float64:
		return []Node{{Kind: ScalarResult, Value: strconv.FormatFloat(r, 'f', -1, 64)}}, nil
	case string:
		return []Node{{Kind: ScalarResult, Value: r}}, nil
	default:
		return nil, errors.New(errors.ErrXPathEvaluation, "unsupported XPath result type")
	}
}
