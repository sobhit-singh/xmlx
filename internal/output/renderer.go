package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/sobhit-singh/xmlx/internal/ux"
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

	var b strings.Builder
	write := func(format string, args ...interface{}) {
		fmt.Fprintf(&b, format, args...)
		b.WriteString("\n")
	}

	b.WriteString(ux.Bold(ux.Cyan("XML Statistics")))
	b.WriteString("\n")
	b.WriteString(ux.Dim(strings.Repeat("─", 44)))
	b.WriteString("\n")

	// Document
	write(ux.Bold("Document"))
	write("  %-16s %s", ux.Bold("File size"), ux.HumanBytes(stats.FileSize))
	write("  %-16s %s", ux.Bold("Encoding"), stats.Encoding)

	// Structure
	write("")
	write(ux.Bold("Structure"))
	write("  %-16s %s", ux.Bold("Elements"), ux.Count(stats.NodeCount))
	write("  %-16s %s", ux.Bold("Attributes"), ux.Count(stats.AttributeCount))
	write("  %-16s %s", ux.Bold("Namespaces"), ux.Count(stats.NamespaceCount))
	write("  %-16s %s", ux.Bold("Max depth"), ux.Count(stats.MaxDepth))

	// Content
	write("")
	write(ux.Bold("Content"))
	write("  %-16s %s", ux.Bold("Comments"), ux.Count(stats.CommentCount))
	write("  %-16s %s", ux.Bold("CDATA sections"), ux.Count(stats.CDATACount))
	write("  %-16s %s", ux.Bold("PIs"), ux.Count(stats.ProcessingInstructions))

	// Performance
	write("")
	write(ux.Bold("Performance"))
	write("  %-16s %s", ux.Bold("Parse time"), ux.Cyan(ux.Duration(stats.ParseTime)))
	throughput := "—"
	if stats.FileSize > 0 && stats.ParseTime > 0 {
		throughput = ux.Green(fmt.Sprintf("%s/s", ux.HumanBytes(int64(float64(stats.FileSize)/stats.ParseTime.Seconds()))))
	}
	write("  %-16s %s", ux.Bold("Throughput"), throughput)
	if stats.NodeCount > 0 && stats.ParseTime > 0 {
		write("  %-16s %s", ux.Bold("Elements/s"), ux.Green(ux.Count(int(float64(stats.NodeCount)/stats.ParseTime.Seconds()))))
	}

	if r.output.Quiet {
		return nil
	}
	_, err := io.WriteString(r.output.Writer, b.String())
	return err
}
