package xpath

import (
	"sort"
	"strings"

	"github.com/antchfx/xpath"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// slot identifies which kind of node the navigator is positioned on.
type slot int

const (
	slotRoot slot = iota
	slotElement
	slotAttr
	slotText
	slotComment
)

// navigator implements xpath.NodeNavigator over the models.Element tree.
//
// Child model: an element exposes its comments, then its child elements,
// then a single text node (if it has text). This is a documented limitation
// of the models tree, which concatenates mixed content text and does not
// preserve interleaving between text and child elements.
type navigator struct {
	root *models.Element
	cur  *models.Element

	slot slot

	attrNames []string
	attrIdx   int

	commentIdx int
}

func newNavigator(doc *models.XMLDocument) *navigator {
	n := &navigator{slot: slotRoot, attrIdx: -1, commentIdx: -1}
	if doc != nil && doc.Root != nil {
		n.root = doc.Root
	}
	return n
}

func (n *navigator) NodeType() xpath.NodeType {
	switch n.slot {
	case slotRoot:
		return xpath.RootNode
	case slotAttr:
		return xpath.AttributeNode
	case slotText:
		return xpath.TextNode
	case slotComment:
		return xpath.CommentNode
	default:
		return xpath.ElementNode
	}
}

func (n *navigator) LocalName() string {
	switch n.slot {
	case slotAttr:
		return n.attrNames[n.attrIdx]
	case slotElement:
		return n.cur.Name
	default:
		return ""
	}
}

func (n *navigator) Prefix() string {
	if n.slot == slotElement {
		return n.cur.Prefix
	}
	return ""
}

func (n *navigator) Value() string {
	switch n.slot {
	case slotAttr:
		return n.cur.Attributes[n.attrNames[n.attrIdx]]
	case slotText:
		return n.cur.Text
	case slotComment:
		return n.cur.Comments[n.commentIdx]
	case slotElement:
		// XPath string-value of an element: concatenation of all
		// descendant text (matches xmlquery's InnerText semantics).
		return textContent(n.cur)
	default:
		return ""
	}
}

// textContent returns the concatenation of an element's own text and all
// descendant text.
func textContent(e *models.Element) string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	var walk func(el *models.Element)
	walk = func(el *models.Element) {
		b.WriteString(el.Text)
		for _, ch := range el.Children {
			walk(ch)
		}
	}
	walk(e)
	return b.String()
}

func (n *navigator) Copy() xpath.NodeNavigator {
	c := *n
	c.attrNames = append([]string(nil), n.attrNames...)
	return &c
}

func (n *navigator) MoveToRoot() {
	n.cur = nil
	n.slot = slotRoot
	n.attrIdx = -1
	n.commentIdx = -1
}

func (n *navigator) MoveToParent() bool {
	switch n.slot {
	case slotRoot:
		return false
	case slotAttr, slotText, slotComment:
		// attributes and text/comment children are owned by an element
		n.slot = slotElement
		n.attrIdx = -1
		n.commentIdx = -1
		return true
	default:
		if n.cur.Parent == nil {
			n.slot = slotRoot
			return true
		}
		n.cur = n.cur.Parent
		return true
	}
}

func (n *navigator) MoveToNextAttribute() bool {
	if n.slot != slotElement && n.slot != slotAttr {
		return false
	}
	if n.slot == slotElement {
		if len(n.cur.Attributes) == 0 {
			return false
		}
		n.attrNames = make([]string, 0, len(n.cur.Attributes))
		for k := range n.cur.Attributes {
			n.attrNames = append(n.attrNames, k)
		}
		sort.Strings(n.attrNames)
		n.attrIdx = 0
		n.slot = slotAttr
		return true
	}
	n.attrIdx++
	if n.attrIdx >= len(n.attrNames) {
		return false
	}
	return true
}

// childCount returns the number of nodes in the flattened child list of e.
func childCount(e *models.Element) int {
	c := len(e.Comments) + len(e.Children)
	if e.Text != "" {
		c++
	}
	return c
}

// positionAt moves the navigator to the offset-th node of e's child list.
func (n *navigator) positionAt(e *models.Element, off int) {
	if off < len(e.Comments) {
		n.cur = e
		n.slot = slotComment
		n.commentIdx = off
		return
	}
	off -= len(e.Comments)
	if off < len(e.Children) {
		n.cur = e.Children[off]
		n.slot = slotElement
		return
	}
	n.cur = e
	n.slot = slotText
}

// parentAndOffset returns the element whose child list contains the
// current node and the node's offset within that list. For element nodes
// that is the parent element; for comment and text nodes it is the owner
// element itself (they are children of the element they belong to).
func (n *navigator) parentAndOffset() (parent *models.Element, off int, ok bool) {
	switch n.slot {
	case slotElement:
		if n.cur.Parent == nil {
			return nil, 0, false
		}
		return n.cur.Parent, len(n.cur.Parent.Comments) + n.cur.Index, true
	case slotComment:
		return n.cur, n.commentIdx, true
	case slotText:
		return n.cur, len(n.cur.Comments) + len(n.cur.Children), true
	default:
		return nil, 0, false
	}
}

func (n *navigator) MoveToChild() bool {
	switch n.slot {
	case slotRoot:
		if n.root == nil {
			return false
		}
		n.cur = n.root
		n.slot = slotElement
		return true
	case slotElement:
		if childCount(n.cur) == 0 {
			return false
		}
		n.positionAt(n.cur, 0)
		return true
	default:
		return false
	}
}

func (n *navigator) MoveToFirst() bool {
	parent, _, ok := n.parentAndOffset()
	if !ok || childCount(parent) == 0 {
		return false
	}
	n.positionAt(parent, 0)
	return true
}

func (n *navigator) MoveToNext() bool {
	parent, off, ok := n.parentAndOffset()
	if !ok || off+1 >= childCount(parent) {
		return false
	}
	n.positionAt(parent, off+1)
	return true
}

func (n *navigator) MoveToPrevious() bool {
	parent, off, ok := n.parentAndOffset()
	if !ok || off <= 0 {
		return false
	}
	n.positionAt(parent, off-1)
	return true
}

func (n *navigator) MoveTo(self xpath.NodeNavigator) bool {
	s, ok := self.(*navigator)
	if !ok {
		return false
	}
	n.root = s.root
	n.cur = s.cur
	n.slot = s.slot
	n.attrNames = append([]string(nil), s.attrNames...)
	n.attrIdx = s.attrIdx
	n.commentIdx = s.commentIdx
	return true
}

// result converts the navigator's current position into a public Node.
func (n *navigator) result() Node {
	switch n.slot {
	case slotAttr:
		name := n.attrNames[n.attrIdx]
		return Node{Kind: AttributeResult, Name: name, Value: n.cur.Attributes[name]}
	case slotText:
		return Node{Kind: TextResult, Value: n.cur.Text}
	case slotComment:
		return Node{Kind: CommentResult, Value: n.cur.Comments[n.commentIdx]}
	default:
		return Node{Kind: ElementResult, Element: n.cur}
	}
}
