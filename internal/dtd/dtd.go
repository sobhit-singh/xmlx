// Package dtd implements a practical subset of DTD parsing and document
// validation against the parsed grammar: element declarations with content
// models (sequences, choices, repetition, mixed content, EMPTY, ANY),
// attribute declarations (#REQUIRED/#IMPLIED/#FIXED, enumerations, ID/IDREF),
// and the matching of a document tree against that grammar.
//
// Not supported (documented limitations): parameter entities, general
// entity declarations, notations, and conditional sections.
package dtd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Kind describes the shape of a content model node.
type Kind int

const (
	// KindName matches a single element name.
	KindName Kind = iota
	// KindSeq matches its children in order.
	KindSeq
	// KindChoice matches exactly one of its children.
	KindChoice
)

// ContentModel is one node of a parsed content model tree. Min/Max describe
// the repetition of the node's body: (0,1) for "?", (1,1) for none, (0,-1)
// for "*" and (1,-1) for "+".
type ContentModel struct {
	Kind     Kind
	Name     string
	Children []*ContentModel
	Min, Max int
	index    int
}

// ElementDecl is a parsed <!ELEMENT> declaration.
type ElementDecl struct {
	Name    string
	Empty   bool
	Any     bool
	Mixed   bool
	PCDATA  bool
	Allowed []string // mixed-content: permitted child names
	Model   *ContentModel
}

// AttrDecl is one attribute declared in a <!ATTLIST>.
type AttrDecl struct {
	Name     string
	Type     string // CDATA, ID, IDREF, IDREFS, NMTOKEN, or ENUM
	EnumVals []string
	Required bool
	Implied  bool
	Fixed    string
	HasFixed bool
	Default  string
}

// Grammar is a parsed set of DTD declarations.
type Grammar struct {
	RootName  string
	Elements  map[string]*ElementDecl
	AttLists  map[string][]AttrDecl
	Warnings  []string
	elementID map[string]int
}

// NewGrammar returns an empty grammar.
func NewGrammar() *Grammar {
	return &Grammar{
		Elements:  make(map[string]*ElementDecl),
		AttLists:  make(map[string][]AttrDecl),
		elementID: make(map[string]int),
	}
}

// dtdParser scans declaration text.
type dtdParser struct {
	src  string
	pos  int
	gram *Grammar
	next int
}

// ParseSubset parses a block of DTD declarations (the contents of an
// internal subset, or an external DTD file) into a Grammar.
func ParseSubset(text string) (*Grammar, error) {
	g := NewGrammar()
	p := &dtdParser{src: text, gram: g}
	for {
		p.ws()
		if p.eof() {
			break
		}
		if p.peek() != '<' {
			return nil, fmt.Errorf("unexpected content at offset %d: %q", p.pos, p.rest()[:min(20, len(p.rest()))])
		}
		p.pos++ // consume '<'
		p.ws()
		if p.peek() != '!' {
			return nil, fmt.Errorf("expected declaration at offset %d", p.pos)
		}
		p.pos++ // consume '!'
		p.ws()
		kw := p.ident()
		switch kw {
		case "ELEMENT":
			if err := p.parseElementDecl(); err != nil {
				return nil, err
			}
		case "ATTLIST":
			if err := p.parseAttListDecl(); err != nil {
				return nil, err
			}
		case "ENTITY", "NOTATION":
			// Not supported: skip the declaration.
			g.Warnings = append(g.Warnings, fmt.Sprintf("ignored unsupported declaration <%s>", kw))
			if err := p.skipDecl(); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unsupported declaration <%s>", kw)
		}
	}
	return g, nil
}

func (p *dtdParser) eof() bool { return p.pos >= len(p.src) }

func (p *dtdParser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *dtdParser) ws() {
	for !p.eof() && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t' || p.src[p.pos] == '\n' || p.src[p.pos] == '\r') {
		p.pos++
	}
}

func (p *dtdParser) rest() string { return p.src[p.pos:] }

func (p *dtdParser) ident() string {
	p.ws()
	start := p.pos
	for !p.eof() {
		c := p.src[p.pos]
		if !(c == ':' || c == '_' || c == '.' || c == '-' || c == '%' ||
			(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			break
		}
		p.pos++
	}
	if p.pos == start {
		return ""
	}
	return p.src[start:p.pos]
}

func (p *dtdParser) expect(what string) error {
	p.ws()
	if p.eof() || !strings.HasPrefix(p.rest(), what) {
		return fmt.Errorf("expected %q at offset %d", what, p.pos)
	}
	p.pos += len(what)
	return nil
}

// skipDecl consumes the remainder of a declaration up to and including '>'.
func (p *dtdParser) skipDecl() error {
	for !p.eof() {
		if p.src[p.pos] == '"' || p.src[p.pos] == '\'' {
			quote := p.src[p.pos]
			p.pos++
			for !p.eof() && p.src[p.pos] != quote {
				p.pos++
			}
			if p.eof() {
				return fmt.Errorf("unterminated string in declaration")
			}
			p.pos++
			continue
		}
		if p.src[p.pos] == '>' {
			p.pos++
			return nil
		}
		p.pos++
	}
	return fmt.Errorf("unterminated declaration")
}

func (p *dtdParser) parseElementDecl() error {
	name := p.ident()
	if name == "" {
		return fmt.Errorf("missing element name")
	}
	decl := &ElementDecl{Name: name}
	p.ws()
	rest := p.rest()
	switch {
	case strings.HasPrefix(rest, "EMPTY"):
		p.pos += len("EMPTY")
		decl.Empty = true
	case strings.HasPrefix(rest, "ANY"):
		p.pos += len("ANY")
		decl.Any = true
	case strings.HasPrefix(rest, "(#PCDATA)"):
		p.pos += len("(#PCDATA)")
		decl.Mixed = true
		decl.PCDATA = true
	case strings.HasPrefix(rest, "("):
		model, mixed, err := p.parseGroup()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if mixed != nil {
			decl.Mixed = true
			decl.PCDATA = mixed.PCDATA
			decl.Allowed = mixed.Allowed
		} else {
			decl.Model = model
		}
	default:
		return fmt.Errorf("%s: unsupported content model %q", name, rest[:min(20, len(rest))])
	}
	if err := p.expect(">"); err != nil {
		return err
	}
	if _, dup := p.gram.Elements[name]; dup {
		p.gram.Warnings = append(p.gram.Warnings, fmt.Sprintf("duplicate declaration for element <%s>", name))
	}
	if decl.Model != nil {
		var idx int
		var assign func(*ContentModel)
		assign = func(m *ContentModel) {
			m.index = idx
			idx++
			for _, c := range m.Children {
				assign(c)
			}
		}
		assign(decl.Model)
	}
	p.gram.Elements[name] = decl
	return nil
}

// mixedContent is the result of parsing a (#PCDATA | a | b)* model.
type mixedContent struct {
	PCDATA  bool
	Allowed []string
}

// parseGroup parses a "(...)" content model, returning the model, or for
// mixed content a *mixedContent describing permitted children.
func (p *dtdParser) parseGroup() (*ContentModel, *mixedContent, error) {
	if p.peek() != '(' {
		return nil, nil, fmt.Errorf("expected '(' at offset %d", p.pos)
	}
	p.pos++
	p.ws()

	// Mixed content: (#PCDATA | a | b)*
	if strings.HasPrefix(p.rest(), "#PCDATA") {
		p.pos += len("#PCDATA")
		m := &mixedContent{PCDATA: true}
		for {
			p.ws()
			if p.peek() == ')' {
				p.pos++
				break
			}
			if p.peek() == '|' {
				p.pos++
				continue
			}
			name := p.ident()
			if name == "" {
				return nil, nil, fmt.Errorf("expected name in mixed content")
			}
			m.Allowed = append(m.Allowed, name)
		}
		if !p.eof() && p.peek() == '*' {
			p.pos++
		}
		return nil, m, nil
	}

	// Sequence or choice: (a, b | c) with an optional quantifier.
	root := &ContentModel{Kind: KindSeq, Min: 1, Max: 1}
	first := true
	sep := byte(0)
	for {
		p.ws()
		if p.peek() == ')' {
			p.pos++
			break
		}
		if first {
			first = false
		} else {
			p.ws()
			if p.eof() {
				return nil, nil, fmt.Errorf("unterminated group")
			}
			c := p.peek()
			if c != ',' && c != '|' {
				return nil, nil, fmt.Errorf("expected ',' or '|' in group at offset %d", p.pos)
			}
			if sep == 0 {
				sep = c
			} else if sep != c {
				return nil, nil, fmt.Errorf("mixed ',' and '|' in group (unsupported)")
			}
			p.pos++
		}
		p.ws()
		item := &ContentModel{Min: 1, Max: 1}
		if p.peek() == '(' {
			sub, _, err := p.parseGroup()
			if err != nil {
				return nil, nil, err
			}
			item.Kind = sub.Kind
			item.Name = sub.Name
			item.Children = sub.Children
		} else {
			name := p.ident()
			if name == "" {
				return nil, nil, fmt.Errorf("expected name in group at offset %d", p.pos)
			}
			item.Kind = KindName
			item.Name = name
		}
		p.parseQuantifier(item)
		root.Children = append(root.Children, item)
	}

	single := len(root.Children) == 1
	if sep == '|' {
		root.Kind = KindChoice
	}
	if single {
		return root.Children[0], nil, nil
	}
	p.parseQuantifier(root)
	return root, nil, nil
}

// parseQuantifier consumes an optional * + ? suffix.
func (p *dtdParser) parseQuantifier(m *ContentModel) {
	if p.eof() {
		return
	}
	switch p.src[p.pos] {
	case '*':
		m.Min, m.Max = 0, -1
		p.pos++
	case '+':
		m.Min, m.Max = 1, -1
		p.pos++
	case '?':
		m.Min, m.Max = 0, 1
		p.pos++
	default:
		m.Min, m.Max = 1, 1
	}
}

func (p *dtdParser) parseAttListDecl() error {
	name := p.ident()
	if name == "" {
		return fmt.Errorf("missing element name in ATTLIST")
	}
	var decls []AttrDecl
	for {
		p.ws()
		if p.eof() {
			return fmt.Errorf("unterminated ATTLIST for %s", name)
		}
		if p.peek() == '>' {
			p.pos++
			break
		}
		attrName := p.ident()
		if attrName == "" {
			return fmt.Errorf("expected attribute name in ATTLIST for %s", name)
		}
		ad := AttrDecl{Name: attrName}
		p.ws()
		rest := p.rest()
		switch {
		case strings.HasPrefix(rest, "CDATA"):
			p.pos += len("CDATA")
			ad.Type = "CDATA"
		case strings.HasPrefix(rest, "IDREFS"):
			p.pos += len("IDREFS")
			ad.Type = "IDREFS"
		case strings.HasPrefix(rest, "IDREF"):
			p.pos += len("IDREF")
			ad.Type = "IDREF"
		case strings.HasPrefix(rest, "ID"):
			p.pos += len("ID")
			ad.Type = "ID"
		case strings.HasPrefix(rest, "NMTOKENS"):
			p.pos += len("NMTOKENS")
			ad.Type = "NMTOKENS"
		case strings.HasPrefix(rest, "NMTOKEN"):
			p.pos += len("NMTOKEN")
			ad.Type = "NMTOKEN"
		case strings.HasPrefix(rest, "("):
			p.pos++
			ad.Type = "ENUM"
			for {
				p.ws()
				if p.peek() == ')' {
					p.pos++
					break
				}
				v := p.ident()
				if v == "" {
					return fmt.Errorf("expected enumeration value in ATTLIST for %s", name)
				}
				ad.EnumVals = append(ad.EnumVals, v)
				p.ws()
				if p.peek() == '|' {
					p.pos++
				}
			}
		default:
			return fmt.Errorf("unsupported attribute type %q for %s.%s", rest, name, attrName)
		}
		p.ws()
		rest = p.rest()
		switch {
		case strings.HasPrefix(rest, "#REQUIRED"):
			p.pos += len("#REQUIRED")
			ad.Required = true
		case strings.HasPrefix(rest, "#IMPLIED"):
			p.pos += len("#IMPLIED")
			ad.Implied = true
		case strings.HasPrefix(rest, "#FIXED"):
			p.pos += len("#FIXED")
			p.ws()
			val, err := p.quoted()
			if err != nil {
				return err
			}
			ad.Fixed = val
			ad.HasFixed = true
			ad.Default = val
		default:
			val, err := p.quoted()
			if err != nil {
				// An attribute without a default value is valid DTD.
				ad.Implied = true
				break
			}
			ad.Default = val
		}
		decls = append(decls, ad)
	}
	p.gram.AttLists[name] = decls
	return nil
}

func (p *dtdParser) quoted() (string, error) {
	p.ws()
	if p.eof() || (p.peek() != '"' && p.peek() != '\'') {
		return "", fmt.Errorf("expected quoted string at offset %d", p.pos)
	}
	quote := p.peek()
	p.pos++
	start := p.pos
	for !p.eof() && p.src[p.pos] != quote {
		p.pos++
	}
	if p.eof() {
		return "", fmt.Errorf("unterminated string")
	}
	val := p.src[start:p.pos]
	p.pos++
	return val, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// matcher matches a list of child names against a content model. It is
// set-based: every node reports the set of indices reachable after
// consuming its (possibly repeated) unit, chained through sequences and
// choices, with memoization so repetition-heavy models stay polynomial.
type matcher struct {
	names []string
	memo  map[int][]int
}

// ends returns all indices reachable from i by consuming model, honoring
// its repetition quantifier. An index in the result means names[i:index]
// matches the model with some valid repetition count.
func (m *matcher) ends(i int, model *ContentModel) []int {
	key := i*10007 + model.index
	if cached, ok := m.memo[key]; ok {
		return cached
	}

	max := model.Max
	if max < 0 {
		max = len(m.names) - i + 1
	}
	var result []int
	level := map[int]bool{i: true}
	for count := 0; count <= max && len(level) > 0; count++ {
		if count >= model.Min {
			for idx := range level {
				result = append(result, idx)
			}
		}
		next := map[int]bool{}
		for idx := range level {
			for _, e := range m.unitEnds(idx, model) {
				next[e] = true
			}
		}
		level = next
	}
	result = dedupe(result)
	m.memo[key] = result
	return result
}

// unitEnds consumes exactly one unit of model (ignoring its quantifier):
// the end indices reachable after matching the model body once.
func (m *matcher) unitEnds(i int, model *ContentModel) []int {
	switch model.Kind {
	case KindName:
		if i < len(m.names) && m.names[i] == model.Name {
			return []int{i + 1}
		}
		return nil
	case KindSeq:
		cur := map[int]bool{i: true}
		for _, child := range model.Children {
			next := map[int]bool{}
			for idx := range cur {
				for _, e := range m.ends(idx, child) {
					next[e] = true
				}
			}
			cur = next
			if len(cur) == 0 {
				return nil
			}
		}
		return dedupe(keys(cur))
	case KindChoice:
		var res []int
		for _, child := range model.Children {
			res = append(res, m.ends(i, child)...)
		}
		return dedupe(res)
	}
	return nil
}

func dedupe(in []int) []int {
	if len(in) < 2 {
		return in
	}
	sort.Ints(in)
	out := in[:1]
	for _, v := range in[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

func keys(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Validator checks a parsed document against a grammar.
type Validator struct {
	gram     *Grammar
	errors   []string
	ids      map[string]int
	walkPath string
}

// Validate checks every element of doc against g and returns a list of
// human-readable errors (empty when the document is valid).
func Validate(doc *models.XMLDocument, g *Grammar) []string {
	v := &Validator{gram: g, ids: make(map[string]int)}
	if g.RootName != "" {
		if doc == nil || doc.Root == nil || doc.Root.Name != g.RootName {
			v.failf("document root must be <%s>", g.RootName)
		}
	}
	if doc != nil && doc.Root != nil {
		v.checkElement(doc.Root, "")
	}
	return v.errors
}

func (v *Validator) failf(format string, args ...interface{}) {
	v.errors = append(v.errors, fmt.Sprintf(format, args...))
}

func (v *Validator) checkElement(e *models.Element, path string) {
	path = path + "/" + e.Name

	decl, declared := v.gram.Elements[e.Name]
	if !declared {
		v.failf("element <%s> at %s is not declared", e.Name, path)
	} else {
		v.checkContent(e, decl, path)
	}

	for _, a := range v.gram.AttLists[e.Name] {
		v.checkAttr(e, a, path)
	}
	for name := range e.Attributes {
		if !attrDeclared(v.gram.AttLists[e.Name], name) {
			v.failf("attribute %q on <%s> at %s is not declared", name, e.Name, path)
		}
	}

	for _, ch := range e.Children {
		v.checkElement(ch, path)
	}
}

func (v *Validator) checkContent(e *models.Element, decl *ElementDecl, path string) {
	names := make([]string, len(e.Children))
	for i, ch := range e.Children {
		names[i] = ch.Name
	}
	hasText := strings.TrimSpace(e.Text) != ""

	switch {
	case decl.Empty:
		if len(e.Children) > 0 || hasText {
			v.failf("<%s> at %s is declared EMPTY but has content", e.Name, path)
		}
	case decl.Any:
		// ANY accepts any content.
	case decl.Mixed:
		if !decl.PCDATA && hasText {
			v.failf("<%s> at %s is declared mixed but text is not allowed", e.Name, path)
		}
		for _, ch := range e.Children {
			if !contains(decl.Allowed, ch.Name) {
				v.failf("<%s> at %s is not allowed inside mixed <%s>", ch.Name, path, e.Name)
			}
		}
	case decl.Model != nil:
		if hasText && len(e.Children) == 0 && !modelAcceptsText(decl.Model) {
			v.failf("<%s> at %s does not permit text content", e.Name, path)
		}
		m := &matcher{names: names, memo: make(map[int][]int)}
		if !containsInt(m.ends(0, decl.Model), len(names)) {
			v.failf("content of <%s> at %s does not match its declaration", e.Name, path)
		}
	}
}

func (v *Validator) checkAttr(e *models.Element, a AttrDecl, path string) {
	val, present := e.Attributes[a.Name]
	if !present {
		if a.Required {
			v.failf("required attribute %q missing on <%s> at %s", a.Name, e.Name, path)
		}
		if a.HasFixed {
			v.failf("attribute %q on <%s> at %s must be %q", a.Name, e.Name, path, a.Fixed)
		}
		return
	}
	if a.HasFixed && val != a.Fixed {
		v.failf("attribute %q on <%s> at %s must be %q, got %q", a.Name, e.Name, path, a.Fixed, val)
	}
	switch a.Type {
	case "ENUM":
		if !contains(a.EnumVals, val) {
			v.failf("attribute %q on <%s> at %s has invalid value %q", a.Name, e.Name, path, val)
		}
	case "ID":
		if v.ids[val] > 0 {
			v.failf("duplicate ID %q on <%s> at %s", val, e.Name, path)
		}
		v.ids[val]++
	}
}

func attrDeclared(decls []AttrDecl, name string) bool {
	for _, d := range decls {
		if d.Name == name {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func modelAcceptsText(model *ContentModel) bool {
	if model == nil {
		return false
	}
	if model.Kind == KindName {
		return false
	}
	for _, c := range model.Children {
		if modelAcceptsText(c) {
			return true
		}
	}
	return false
}
