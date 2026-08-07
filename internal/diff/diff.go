package diff

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/pmezard/go-difflib/difflib"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Options controls what is compared.
type Options struct {
	IgnoreWhitespace bool // trim text content before comparing
	IgnoreComments   bool // skip comment lines
}

// Change is one line-level difference, used for JSON output.
type Change struct {
	Op    string `json:"op"` // "insert", "delete" or "replace"
	LineA int    `json:"lineA,omitempty"`
	LineB int    `json:"lineB,omitempty"`
	TextA string `json:"textA,omitempty"`
	TextB string `json:"textB,omitempty"`
}

// Canonical serializes a document into a formatting-insensitive, line-based
// canonical form: one line per element (attributes sorted), whitespace-only
// text dropped, indentation regenerated from structure. Two documents with
// identical structure, attributes and text produce identical lines.
func Canonical(doc *models.XMLDocument, opts Options) []string {
	if doc == nil || doc.Root == nil {
		return nil
	}
	return canonicalElement(doc.Root, opts, 0)
}

func canonicalElement(e *models.Element, opts Options, depth int) []string {
	if e == nil {
		return nil
	}
	indent := strings.Repeat("  ", depth)
	open := "<" + e.Name + sortedAttrs(e.Attributes) + ">"
	text := e.Text
	if opts.IgnoreWhitespace {
		text = strings.TrimSpace(text)
	}

	var lines []string
	if len(e.Children) == 0 {
		if text != "" {
			return []string{indent + open + text + "</" + e.Name + ">"}
		}
		return []string{indent + "<" + e.Name + sortedAttrs(e.Attributes) + "/>"}
	}

	lines = append(lines, indent+open)
	if text != "" {
		lines = append(lines, indent+"  "+text)
	}
	if !opts.IgnoreComments {
		for _, c := range e.Comments {
			lines = append(lines, indent+"  "+"<!--"+c+"-->")
		}
	}
	for _, ch := range e.Children {
		lines = append(lines, canonicalElement(ch, opts, depth+1)...)
	}
	lines = append(lines, indent+"</"+e.Name+">")
	return lines
}

func sortedAttrs(attrs map[string]string) string {
	if len(attrs) == 0 {
		return ""
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(fmt.Sprintf(" %s=\"%s\"", k, attrs[k]))
	}
	return sb.String()
}

// line is one canonical line annotated with its diff role.
type line struct {
	a, b int    // 0-based line numbers; -1 when absent on that side
	text string // canonical text
	tag  byte   // ' ', '-', '+'
}

func annotate(a, b []string, ops []difflib.OpCode) []line {
	var out []line
	for _, op := range ops {
		switch op.Tag {
		case 'e':
			for i := 0; i < op.I2-op.I1; i++ {
				out = append(out, line{a: op.I1 + i, b: op.J1 + i, text: a[op.I1+i], tag: ' '})
			}
		case 'd':
			for i := op.I1; i < op.I2; i++ {
				out = append(out, line{a: i, b: -1, text: a[i], tag: '-'})
			}
		case 'i':
			for j := op.J1; j < op.J2; j++ {
				out = append(out, line{a: -1, b: j, text: b[j], tag: '+'})
			}
		case 'r':
			for i := op.I1; i < op.I2; i++ {
				out = append(out, line{a: i, b: -1, text: a[i], tag: '-'})
			}
			for j := op.J1; j < op.J2; j++ {
				out = append(out, line{a: -1, b: j, text: b[j], tag: '+'})
			}
		}
	}
	return out
}

func opcodes(a, b []string) []difflib.OpCode {
	return difflib.NewMatcher(a, b).GetOpCodes()
}

// Unified renders the diff in unified format (standard `diff -u` shape).
// The unified renderer is ours: pmezard/go-difflib's WriteUnifiedDiff omits
// the end-of-line after context and change lines, mangling every line.
func Unified(a, b *models.XMLDocument, opts Options, fromFile, toFile string) (string, error) {
	aLines := Canonical(a, opts)
	bLines := Canonical(b, opts)
	expanded := annotate(aLines, bLines, opcodes(aLines, bLines))

	var sb strings.Builder
	changed := false
	for _, l := range expanded {
		if l.tag != ' ' {
			changed = true
			break
		}
	}
	if !changed {
		return "", nil
	}
	sb.WriteString("--- " + fromFile + "\n")
	sb.WriteString("+++ " + toFile + "\n")
	for _, hunk := range groupHunks(expanded, 3) {
		aDisp, aCount, bDisp, bCount := hunkRange(hunk)
		sb.WriteString(fmt.Sprintf("@@ -%s +%s @@\n", unifiedRange(aDisp, aCount), unifiedRange(bDisp, bCount)))
		for _, l := range hunk {
			switch l.tag {
			case ' ':
				sb.WriteString(" " + l.text)
			case '-':
				sb.WriteString("-" + l.text)
			case '+':
				sb.WriteString("+" + l.text)
			}
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}

// groupHunks groups annotated lines into hunks: each change region plus up
// to ctx lines of context before and after; regions closer than 2*ctx lines
// are merged into a single hunk.
func groupHunks(lines []line, ctx int) [][]line {
	var hunks [][]line
	i := 0
	for i < len(lines) {
		if lines[i].tag == ' ' {
			i++
			continue
		}
		start := i
		end := i
		for end < len(lines) && lines[end].tag != ' ' {
			end++
		}
		// merge while the next change is within 2*ctx lines
		for {
			ctxEnd := end
			for ctxEnd < len(lines) && ctxEnd-end < 2*ctx && lines[ctxEnd].tag == ' ' {
				ctxEnd++
			}
			if ctxEnd < len(lines) && lines[ctxEnd].tag != ' ' {
				end = ctxEnd
				for end < len(lines) && lines[end].tag != ' ' {
					end++
				}
				continue
			}
			// final: include up to ctx context lines after the change
			trail := end
			for trail < len(lines) && trail-end < ctx && lines[trail].tag == ' ' {
				trail++
			}
			hunks = append(hunks, lines[maxInt(0, start-ctx):trail])
			i = trail
			break
		}
	}
	return hunks
}

// hunkRange computes the 1-based display range of a hunk on each side.
func hunkRange(hunk []line) (aDisp, aCount, bDisp, bCount int) {
	first := hunk[0]
	aStart, bStart := first.a, first.b
	if aStart < 0 {
		aStart = first.b
	}
	if bStart < 0 {
		bStart = first.a
	}
	for _, l := range hunk {
		if l.a >= 0 {
			aCount++
		}
		if l.b >= 0 {
			bCount++
		}
	}
	aDisp, bDisp = aStart+1, bStart+1
	if aCount == 0 {
		aDisp = bStart
	}
	if bCount == 0 {
		bDisp = aStart
	}
	return aDisp, aCount, bDisp, bCount
}

// unifiedRange renders "N" or "N,M" per the unified diff spec (count is
// omitted when 1, always shown when 0).
func unifiedRange(start, count int) string {
	if count == 1 {
		return strconv.Itoa(start)
	}
	return fmt.Sprintf("%d,%d", start, count)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// SideBySide renders the diff in two-column form, truncating each column
// to width characters.
func SideBySide(a, b *models.XMLDocument, opts Options, width int) (string, error) {
	aLines := Canonical(a, opts)
	bLines := Canonical(b, opts)
	expanded := annotate(aLines, bLines, opcodes(aLines, bLines))

	var sb strings.Builder
	for _, l := range expanded {
		var left, right string
		switch l.tag {
		case ' ':
			left, right = aLines[l.a], bLines[l.b]
		case '-':
			left, right = aLines[l.a], ""
		case '+':
			left, right = "", bLines[l.b]
		}
		sb.WriteString(padColumn(left, width))
		sb.WriteString(" | ")
		sb.WriteString(padColumn(right, width))
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

// Changes returns the JSON-friendly list of differences.
func Changes(a, b *models.XMLDocument, opts Options) ([]Change, error) {
	aLines := Canonical(a, opts)
	bLines := Canonical(b, opts)
	expanded := annotate(aLines, bLines, opcodes(aLines, bLines))

	var out []Change
	for _, l := range expanded {
		if l.tag == ' ' {
			continue
		}
		c := Change{LineA: l.a + 1, LineB: l.b + 1}
		if l.tag == '-' {
			c.Op = "delete"
			c.TextA = l.text
		} else {
			c.Op = "insert"
			c.TextB = l.text
		}
		out = append(out, c)
	}
	return out, nil
}

// Line is one annotated line of a diff, for interactive renderers.
type Line struct {
	A, B int    // 0-based line numbers on each side; -1 when absent
	Text string // canonical text
	Tag  byte   // ' ' unchanged, '-' removed, '+' added
}

// Lines annotates the canonical forms of a and b into a single sequence.
func Lines(a, b *models.XMLDocument, opts Options) []Line {
	aLines := Canonical(a, opts)
	bLines := Canonical(b, opts)
	src := annotate(aLines, bLines, opcodes(aLines, bLines))
	out := make([]Line, len(src))
	for i, l := range src {
		out[i] = Line{A: l.a, B: l.b, Text: l.text, Tag: l.tag}
	}
	return out
}

func padColumn(s string, width int) string {
	if width <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) > width {
		return string(r[:width-1]) + "…"
	}
	return s + strings.Repeat(" ", width-len(r))
}
