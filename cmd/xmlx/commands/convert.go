package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/conversion"
	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// NewConvertCommand creates the convert subcommand
func NewConvertCommand() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "convert <json|yaml|csv|xml> [file]",
		Short: "Convert XML to other formats",
		Long: `Convert translates XML documents to JSON, YAML, or CSV, and JSON back
to XML.

XML to JSON mapping (the standard convention):
  - Attributes become keys prefixed with "@" (e.g. <book id="1"> -> "@id")
  - Text content becomes the "#text" key when mixed with attributes or
    child elements; a text-only leaf becomes a plain string
  - Repeated child element names become JSON arrays
  - The document is wrapped in its root element name: {"root": ...}

  xmlx convert json input.xml
  xmlx convert yaml input.xml
  xmlx convert csv input.xml      # root's children become CSV records
  xmlx convert xml input.json     # JSON back to XML (inverse mapping)`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			format := strings.ToLower(args[0])
			switch format {
			case "json", "yaml", "csv":
				return convertFromXML(cmd, args[1:], format, output, start)
			case "xml":
				return convertToXML(cmd, args[1:], output, start)
			default:
				return fmt.Errorf("unsupported format %q (use json, yaml, csv, or xml)", args[0])
			}
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: stdout)")
	return cmd
}

func convertFromXML(cmd *cobra.Command, args []string, format, output string, start time.Time) error {
	return withParsedDoc(cmd, args, func(doc *models.XMLDocument) error {
		var (
			data []byte
			err  error
		)
		switch format {
		case "json":
			data, err = conversion.XMLToJSON(doc)
		case "yaml":
			data, err = conversion.XMLToYAML(doc)
		case "csv":
			data, err = conversion.XMLToCSV(doc)
		}
		if err != nil {
			return err
		}
		if werr := writeOutput(cmd, data, output); werr != nil {
			return werr
		}
		summaryf(cmd, "converted to %s (%s) in %s", ux.Magenta(strings.ToUpper(format)), ux.HumanBytes(int64(len(data))), ux.Cyan(ux.Duration(time.Since(start))))
		return nil
	})
}

func convertToXML(cmd *cobra.Command, args []string, output string, start time.Time) error {
	data, err := readInput(args)
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	doc, err := conversion.JSONToXML(data)
	if err != nil {
		return err
	}
	out, err := serializer.Serialize(doc.Root, serializer.Options{
		Indent:      "  ",
		SortAttrs:   true,
		Declaration: true,
		Version:     "1.0",
		Encoding:    "UTF-8",
	})
	if err != nil {
		return err
	}
	out = append(out, '\n')
	if werr := writeOutput(cmd, out, output); werr != nil {
		return werr
	}
	summaryf(cmd, "converted to XML (%s) in %s", ux.HumanBytes(int64(len(out))), ux.Cyan(ux.Duration(time.Since(start))))
	return nil
}
