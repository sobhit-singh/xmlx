package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Renderer provides output rendering services
type Renderer struct {
	output *models.Output
}

// NewRenderer creates a new renderer
func NewRenderer(output *models.Output) *Renderer {
	if output == nil {
		output = &models.Output{
			Writer:       io.Discard,
			Format:       "text",
			ColorEnabled: true,
			JSONIndent:   2,
		}
	}
	return &Renderer{output: output}
}

// RenderTable renders data as a table
func (r *Renderer) RenderTable(headers []string, rows [][]string) error {
	if r.output.Quiet {
		return nil
	}

	if r.output.Format == "json" {
		return r.renderTableJSON(headers, rows)
	}

	t := table.NewWriter()
	t.SetOutputMirror(r.output.Writer)

	headerInterface := make([]interface{}, len(headers))
	for i, h := range headers {
		headerInterface[i] = h
	}
	t.AppendHeader(headerInterface)

	for _, row := range rows {
		rowInterface := make([]interface{}, len(row))
		for i, cell := range row {
			rowInterface[i] = cell
		}
		t.AppendRow(rowInterface)
	}

	t.Render()
	return nil
}

// renderTableJSON renders a table as JSON
func (r *Renderer) renderTableJSON(headers []string, rows [][]string) error {
	data := make([]map[string]interface{}, len(rows))
	for i, row := range rows {
		entry := make(map[string]interface{})
		for j, header := range headers {
			if j < len(row) {
				entry[header] = row[j]
			}
		}
		data[i] = entry
	}
	return r.RenderJSON(data)
}

// RenderJSON renders data as JSON
func (r *Renderer) RenderJSON(data interface{}) error {
	if r.output.Quiet {
		return nil
	}

	encoder := json.NewEncoder(r.output.Writer)
	encoder.SetIndent("", strings.Repeat(" ", r.output.JSONIndent))
	return encoder.Encode(data)
}

// RenderText renders plain text
func (r *Renderer) RenderText(text string) error {
	if r.output.Quiet {
		return nil
	}

	_, err := fmt.Fprintln(r.output.Writer, text)
	return err
}

// RenderStats renders statistics as formatted output
func (r *Renderer) RenderStats(stats *models.XMLStats) error {
	if r.output.Format == "json" {
		return r.RenderJSON(stats)
	}

	headers := []string{"Metric", "Value"}
	rows := [][]string{
		{"File Size", fmt.Sprintf("%d bytes", stats.FileSize)},
		{"Encoding", stats.Encoding},
		{"Node Count", fmt.Sprintf("%d", stats.NodeCount)},
		{"Attribute Count", fmt.Sprintf("%d", stats.AttributeCount)},
		{"Namespace Count", fmt.Sprintf("%d", stats.NamespaceCount)},
		{"Comment Count", fmt.Sprintf("%d", stats.CommentCount)},
		{"CDATA Count", fmt.Sprintf("%d", stats.CDATACount)},
		{"Processing Instructions", fmt.Sprintf("%d", stats.ProcessingInstructions)},
		{"Max Depth", fmt.Sprintf("%d", stats.MaxDepth)},
		{"Parse Time", fmt.Sprintf("%v", stats.ParseTime)},
	}

	return r.RenderTable(headers, rows)
}
