package parser

import (
	"encoding/xml"
	"io"
	"strings"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// RecordStream iterates over repeating elements of a large XML document
// without materializing the whole tree. Memory is bounded by the largest
// single record plus the ancestor chain leading to it — not by document size.
//
// The selector is an absolute element path of plain names such as
// "/log/event". Every element whose ancestor name chain equals the selector
// is yielded by Next as a self-contained *models.Element. Inherited namespace
// declarations are merged into the record root's Namespaces map, so a record
// serializes as valid standalone XML when re-rooted under a new parent.
type RecordStream struct {
	dec    *xml.Decoder
	chain  []string
	header *models.XMLDocument

	scanned bool              // header scan to first record performed
	done    bool              // document root closed or exhausted; no further records
	fatal   error             // unrecoverable usage error (e.g. selector names the root)
	pending *models.Element   // record captured while satisfying Header()
	root    *models.Element   // document-root skeleton (name/attrs/ns only)
	chainEl []*models.Element // ancestor skeletons strictly above the record level

	names []string            // open-element name stack
	scope []map[string]string // in-scope xmlns declarations per depth
	elems []*models.Element   // element stack while capturing a record
	texts []*strings.Builder  // text accumulator per captured element
	capt  bool                // a record is being captured
}

// Records creates a RecordStream over r yielding elements whose ancestor
// chain matches selector (e.g. "/log/event").
func Records(r io.Reader, selector string) (*RecordStream, error) {
	chain, err := parseSelector(selector)
	if err != nil {
		return nil, err
	}
	return &RecordStream{
		dec:    NewDecoder(r),
		chain:  chain,
		header: &models.XMLDocument{Encoding: "UTF-8", Version: "1.0"},
	}, nil
}

// parseSelector validates a record selector: absolute path, plain element
// names only (no predicates, wildcards, axes, or prefixes).
func parseSelector(s string) ([]string, error) {
	invalid := func(why string) error {
		return errors.New(errors.ErrInvalidXPath, "invalid record selector").
			WithContext(s + ": " + why)
	}
	if s == "" || s[0] != '/' {
		return nil, invalid("must be an absolute path like /log/event")
	}
	parts := strings.Split(strings.TrimPrefix(s, "/"), "/")
	for _, p := range parts {
		if p == "" || strings.ContainsAny(p, "[]*@|():$ \t\n") {
			return nil, invalid("plain element names only (no predicates, wildcards, or prefixes)")
		}
	}
	return parts, nil
}

// Header returns the document prolog: declaration fields, DOCTYPE,
// comments/PIs before the root, and the root element skeleton (attributes
// and namespace declarations, no children). It blocks until the first record
// is reached; that record is held and returned by the following Next call.
func (rs *RecordStream) Header() (*models.XMLDocument, error) {
	if err := rs.scanToFirst(); err != nil {
		return nil, err
	}
	doc := *rs.header
	doc.Root = rs.root
	return &doc, nil
}

// Chain returns ancestor skeletons from the document root down to (but not
// including) the record level — the wrapper context needed to serialize a
// standalone document around streamed records. Valid after Header.
func (rs *RecordStream) Chain() []*models.Element {
	return rs.chainEl
}

// close pops one element on EndEvent. It reports whether the DOCUMENT ROOT
// closed, and returns a completed record when capture ended at this depth.
func (rs *RecordStream) close() (rec *models.Element, rootClosed bool) {
	depth := len(rs.names)
	if depth == 0 {
		return nil, true
	}
	last := depth - 1

	if !rs.capt {
		rs.names = rs.names[:last]
		rs.scope = rs.scope[:last]
		return nil, last == 0
	}

	if last == len(rs.chain)-1 { // record root closing; ancestors stay open
		root := rs.elems[0]
		root.Text = rs.texts[0].String()
		rs.elems = rs.elems[:0]
		rs.texts = rs.texts[:0]
		rs.capt = false

		// Merge ancestor-scope declarations so the record stands alone.
		for _, sc := range rs.scope[:len(rs.chain)-1] {
			for prefix, uri := range sc {
				if _, ok := root.Namespaces[prefix]; !ok {
					if root.Namespaces == nil {
						root.Namespaces = make(map[string]string, len(sc))
					}
					root.Namespaces[prefix] = uri
				}
			}
		}
		root.Depth = 0
		root.Index = 0
		root.Parent = nil

		rs.names = rs.names[:len(rs.chain)-1]
		rs.scope = rs.scope[:len(rs.chain)-1]
		return root, false
	}

	// Nested captured element: fold text and pop.
	n := len(rs.elems)
	rs.elems[n-1].Text = rs.texts[n-1].String()
	rs.elems = rs.elems[:n-1]
	rs.texts = rs.texts[:n-1]
	rs.names = rs.names[:last]
	rs.scope = rs.scope[:last]
	return nil, false
}

// Next yields the next matching record element, or io.EOF.
func (rs *RecordStream) Next() (*models.Element, error) {
	if err := rs.scanToFirst(); err != nil {
		return nil, err
	}
	if rs.pending != nil {
		p := rs.pending
		rs.pending = nil
		return p, nil
	}
	for {
		if rs.fatal != nil {
			return nil, rs.fatal
		}
		if rs.done {
			return nil, io.EOF
		}
		tok, err := rs.dec.Token()
		if err == io.EOF {
			rs.done = true
			return nil, io.EOF
		}
		if err != nil {
			rs.done = true
			return nil, errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}

		switch t := tok.(type) {
		case xml.StartElement:
			rs.open(t)
		case xml.EndElement:
			rec, rootClosed := rs.close()
			if rootClosed {
				rs.done = true
				return nil, io.EOF
			}
			if rec != nil {
				return rec, nil
			}
		case xml.CharData:
			if rs.capt && strings.TrimSpace(string(t)) != "" {
				rs.texts[len(rs.texts)-1].WriteString(string(t))
			}
		case xml.Comment:
			switch {
			case rs.capt:
				n := len(rs.elems)
				rs.elems[n-1].Comments = append(rs.elems[n-1].Comments, string(t))
			case rs.root == nil:
				rs.header.Comments = append(rs.header.Comments, string(t))
			}
		case xml.Directive:
			rs.header.DocType = strings.TrimSpace(string(t))
		case xml.ProcInst:
			if t.Target == "xml" {
				parseDeclaration(string(t.Inst), rs.header)
			} else if rs.root == nil {
				rs.header.PIs = append(rs.header.PIs,
					models.ProcessingInstruction{Target: t.Target, Value: string(t.Inst)})
			}
			// Mid-document PIs are dropped: records carry elements only.
		}
	}
}

// scanToFirst advances to the first record (or EOF) exactly once so Header
// can report prolog facts before iteration starts.
func (rs *RecordStream) scanToFirst() error {
	if rs.scanned {
		return nil
	}
	rs.scanned = true
	rec, err := rs.Next()
	switch {
	case err == io.EOF:
		rs.done = true
	case err != nil:
		rs.scanned = false
		return err
	default:
		rs.pending = rec
	}
	return nil
}

// open pushes a StartElement onto the tracking stacks, starting capture when
// the element sits at record depth with a matching name.
func (rs *RecordStream) open(t xml.StartElement) {
	depth := len(rs.names)

	elem := rs.build(t, depth)
	rs.names = append(rs.names, t.Name.Local)
	if rs.capt { // extending the current record subtree
		parent := rs.elems[len(rs.elems)-1]
		elem.Parent = parent
		elem.Depth = parent.Depth + 1
		elem.Index = len(parent.Children)
		parent.Children = append(parent.Children, elem)
		rs.elems = append(rs.elems, elem)
		rs.texts = append(rs.texts, new(strings.Builder))
		return
	}

	// Track cheap wrapper context (names + scope only, no children).
	switch {
	case depth == 0:
		rs.root = elem
	case depth < len(rs.chain)-1:
		rs.chainEl = append(rs.chainEl, elem)
	}

	if depth == len(rs.chain)-1 && t.Name.Local == rs.chain[depth] {
		if depth == 0 {
			rs.fatal = errors.New(errors.ErrInvalidXPath, "record selector matches the document root").
				WithContext(strings.Join(rs.chain, "/") + ": use a deeper path so records stay smaller than the document")
			return
		}
		rs.capt = true
		rs.elems = append(rs.elems, elem)
		rs.texts = append(rs.texts, new(strings.Builder))
	}
}

// build constructs an Element from a StartElement at the given stack depth,
// resolving namespaces against the enclosing scope. Attributes and
// Namespaces maps are allocated lazily.
func (rs *RecordStream) build(t xml.StartElement, depth int) *models.Element {
	elem := &models.Element{
		Name:         t.Name.Local,
		NamespaceURI: t.Name.Space,
	}
	var decls int
	for _, attr := range t.Attr {
		isDefaultXmlns := attr.Name.Space == "" && attr.Name.Local == "xmlns"
		switch {
		case attr.Name.Space == "xmlns" || isDefaultXmlns:
			if elem.Namespaces == nil {
				elem.Namespaces = make(map[string]string, 1)
			}
			prefix := attr.Name.Local
			if isDefaultXmlns {
				prefix = ""
			}
			elem.Namespaces[prefix] = attr.Value
			decls++
		default:
			if elem.Attributes == nil {
				elem.Attributes = make(map[string]string, len(t.Attr))
			}
			elem.Attributes[attr.Name.Local] = attr.Value
		}
	}

	// Scope: reuse the enclosing scope unless this element declares new
	// bindings (copy-on-write keeps deep documents cheap).
	var outer map[string]string
	if depth > 0 {
		outer = rs.scope[depth-1]
	}
	switch {
	case decls == 0 || outer == nil:
		rs.scope = append(rs.scope, elem.Namespaces)
	default:
		merged := make(map[string]string, len(outer)+decls)
		for k, v := range outer {
			merged[k] = v
		}
		for k, v := range elem.Namespaces {
			merged[k] = v
		}
		rs.scope = append(rs.scope, merged)
	}
	elem.Prefix = lookupPrefix(rs.scope, elem.NamespaceURI)
	return elem
}

// lookupPrefix resolves uri to a prefix against a scope stack (innermost
// declaration wins).
func lookupPrefix(scope []map[string]string, uri string) string {
	if uri == "" {
		return ""
	}
	for i := len(scope) - 1; i >= 0; i-- {
		for prefix, u := range scope[i] {
			if u == uri {
				return prefix
			}
		}
	}
	return ""
}
