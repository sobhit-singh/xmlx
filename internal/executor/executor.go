package executor

import (
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Executor provides XML execution/analysis services
type Executor struct {
	parser parser.Parser
}

// NewExecutor creates a new executor
func NewExecutor() *Executor {
	return &Executor{
		parser: parser.NewDefaultParser(),
	}
}

var xmlDeclAttrRe = regexp.MustCompile(`(\w+)\s*=\s*"([^"]*)"`)

// cdataScanner counts occurrences of "<![CDATA[" in a raw byte stream,
// tracking the tail so markers split across read boundaries still count.
type cdataScanner struct {
	count int
	carry string
}

const cdataMarker = "<![CDATA["

func (c *cdataScanner) Write(p []byte) (int, error) {
	data := c.carry + string(p)
	c.carry = ""
	if len(data) >= len(cdataMarker) {
		c.count += strings.Count(data, cdataMarker)
		c.carry = data[len(data)-(len(cdataMarker)-1):]
	} else {
		c.carry = data
	}
	return len(p), nil
}

// GetStats analyzes an XML document and returns statistics
func (e *Executor) GetStats(input io.Reader) (*models.XMLStats, error) {
	start := time.Now()
	stats := &models.XMLStats{}

	// File size is only known when the input is a regular file.
	if f, ok := input.(*os.File); ok {
		if fi, err := f.Stat(); err == nil && fi.Mode().IsRegular() {
			stats.FileSize = fi.Size()
		}
	}

	var cdata cdataScanner
	input = io.TeeReader(input, &cdata)

	decoder := parser.NewDecoder(input)

	nodeCount := 0
	attrCount := 0
	maxDepth := 0
	depth := 0

	for {
		token, err := decoder.Token()
		if err != nil && err != io.EOF {
			return nil, errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}
		if err == io.EOF {
			break
		}

		switch t := token.(type) {
		case xml.StartElement:
			depth++
			nodeCount++
			if depth > maxDepth {
				maxDepth = depth
			}
			for _, attr := range t.Attr {
				if attr.Name.Space == "xmlns" || (attr.Name.Space == "" && attr.Name.Local == "xmlns") {
					stats.NamespaceCount++
				} else {
					attrCount++
				}
			}
		case xml.EndElement:
			depth--
		case xml.Comment:
			stats.CommentCount++
		case xml.ProcInst:
			if t.Target == "xml" {
				stats.Encoding = declAttr("encoding", string(t.Inst))
				if stats.Encoding == "" {
					stats.Encoding = "UTF-8"
				}
			} else {
				stats.ProcessingInstructions++
			}
		}
	}

	stats.NodeCount = nodeCount
	stats.AttributeCount = attrCount
	stats.MaxDepth = maxDepth
	stats.CDATACount = cdata.count
	stats.ParseTime = time.Since(start)

	return stats, nil
}

// declAttr extracts a pseudo-attribute value from an XML declaration
// (e.g. encoding="UTF-8" from `version="1.0" encoding="UTF-8"`).
func declAttr(name, decl string) string {
	for _, m := range xmlDeclAttrRe.FindAllStringSubmatch(decl, -1) {
		if m[1] == name {
			return m[2]
		}
	}
	return ""
}

// CountNodes returns the count of nodes matching criteria
func (e *Executor) CountNodes(input io.Reader) (int, error) {
	decoder := parser.NewDecoder(input)
	count := 0

	for {
		token, err := decoder.Token()
		if err != nil && err != io.EOF {
			return 0, errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}
		if err == io.EOF {
			break
		}

		if _, ok := token.(xml.StartElement); ok {
			count++
		}
	}

	return count, nil
}
