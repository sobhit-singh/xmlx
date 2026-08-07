package executor

import (
	"encoding/xml"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

const cdataMarker = "<![CDATA["

// cdataScanner counts occurrences of "<![CDATA[" in a raw byte stream,
// tracking the tail so markers split across read boundaries still count.
type cdataScanner struct {
	count int
	carry string
}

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

// GetStats analyzes an XML document and returns statistics.
func GetStats(input io.Reader) (*models.XMLStats, error) {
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
				stats.Encoding = parser.DeclEncoding(string(t.Inst))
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
