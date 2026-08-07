package models

import (
	"io"
	"time"
)

// XMLDocument represents a parsed XML document
type XMLDocument struct {
	Root       *Element
	Encoding   string
	Version    string
	Standalone bool
	DocType    string
	Comments   []string
	PIs        []ProcessingInstruction
}

// ProcessingInstruction represents an XML processing instruction
type ProcessingInstruction struct {
	Target string
	Value  string
}

// Element represents an XML element
type Element struct {
	Name         string
	Prefix       string
	NamespaceURI string
	Namespaces   map[string]string // in-scope xmlns declarations (prefix -> URI)
	Attributes   map[string]string
	Children     []*Element
	Text         string
	Parent       *Element
	Depth        int
	Index        int // position among siblings
	Comments     []string
}

// XMLStats represents statistics about an XML document
type XMLStats struct {
	FileSize               int64
	Encoding               string
	NodeCount              int
	AttributeCount         int
	NamespaceCount         int
	CommentCount           int
	CDATACount             int
	ProcessingInstructions int
	MaxDepth               int
	ParseTime              time.Duration
}

// FormatOptions specifies formatting preferences
type FormatOptions struct {
	IndentSize          int
	UseSpaces           bool
	PreserveEncoding    bool
	PreserveLineEndings bool
	RemoveEmptyLines    bool
}

// ValidateOptions specifies validation preferences
type ValidateOptions struct {
	Strict     bool
	CheckDTD   bool
	CheckXSD   bool
	SchemaPath string
}

// DiffOptions specifies diff preferences
type DiffOptions struct {
	IgnoreFormatting bool
	IgnoreWhitespace bool
	IgnoreComments   bool
	Semantic         bool
	OutputFormat     string // "unified", "side-by-side", "json"
}

// XPathOptions specifies XPath query options
type XPathOptions struct {
	Namespaces   map[string]string
	SingleResult bool
	JSONOutput   bool
}

// SearchOptions specifies search preferences
type SearchOptions struct {
	SearchText       bool
	SearchAttributes bool
	SearchNodeNames  bool
	Recursive        bool
	CaseSensitive    bool
	Regex            bool
	Include          []string // glob patterns
	Exclude          []string // glob patterns
}

// Output represents the output configuration
type Output struct {
	Writer       io.Writer
	Format       string // "text", "json", "yaml"
	ColorEnabled bool
	Quiet        bool
	Verbose      bool
	Debug        bool
	JSONIndent   int
}

// CommandContext holds context for command execution
type CommandContext struct {
	Output  *Output
	Verbose bool
	Debug   bool
	Quiet   bool
}
