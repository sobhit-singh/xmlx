package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/serializer"
	"github.com/sobhit-singh/xmlx/internal/split"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// NewSplitCommand creates the split subcommand
func NewSplitCommand() *cobra.Command {
	var (
		chunks    int
		maxPer    int
		outputDir string
		prefix    string
		minify    bool
	)

	cmd := &cobra.Command{
		Use:   "split [file]",
		Short: "Split a large XML document into chunks",
		Long: `Split divides the children of a document's root element across multiple
XML files. The root element (with its attributes and namespace
declarations) is repeated in every chunk.

Examples:
  xmlx split --chunks 4 big.xml
  xmlx split --max 1000 big.xml --output-dir chunks --prefix batch-
  cat big.xml | xmlx split --chunks 2`,
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			return withParsedDoc(cmd, args, func(doc *models.XMLDocument) error {
				docs, err := split.Split(doc, split.Options{Chunks: chunks, MaxPerChunk: maxPer})
				if err != nil {
					return err
				}
				w := cmd.OutOrStdout()
				for i, part := range docs {
					data, err := serializer.Serialize(part.Root, serializer.Options{
						Indent:      indentFor(minify),
						SortAttrs:   true,
						Declaration: i == 0,
						Version:     part.Version,
						Encoding:    part.Encoding,
					})
					if err != nil {
						return err
					}
					path := filepath.Join(outputDir, fmt.Sprintf("%s%d.xml", prefix, i+1))
					if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
						return err
					}
					fmt.Fprintf(w, "%s\n", path)
				}
				summaryf(cmd, "split into %s in %s", ux.Count(len(docs)), ux.Cyan(ux.Duration(time.Since(start))))
				return nil
			})
		},
	}

	cmd.Flags().IntVar(&chunks, "chunks", 0, "Number of output documents")
	cmd.Flags().IntVar(&maxPer, "max", 0, "Maximum children per output document")
	cmd.Flags().StringVar(&outputDir, "output-dir", ".", "Directory for chunk files")
	cmd.Flags().StringVar(&prefix, "prefix", "chunk-", "Prefix for chunk file names")
	cmd.Flags().BoolVar(&minify, "minify", false, "Minified output")
	return cmd
}
