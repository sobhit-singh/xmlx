package commands

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/sobhit-singh/xmlx/internal/dtd"
	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/internal/ux"
	"github.com/sobhit-singh/xmlx/internal/validator"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

var doctypeRootRe = regexp.MustCompile(`DOCTYPE\s+([A-Za-z_:][A-Za-z0-9_:.-]*)`)

// NewValidateCommand creates the validate subcommand
func NewValidateCommand() *cobra.Command {
	var (
		strict  bool
		dtdFile string
	)

	cmd := &cobra.Command{
		Use:   "validate [file...]",
		Short: "Validate well-formed XML",
		Long: `Validate checks whether XML files are well-formed.

With --strict, documents carrying a DOCTYPE with an internal DTD subset are
also validated against that grammar (element structure, required attributes,
enumerations, ID uniqueness). Use --dtd FILE to validate against an external
DTD instead.

Note: XSD and RelaxNG validation are planned, not yet implemented.

Examples:
  xmlx validate input.xml
  xmlx validate --strict input.xml
  xmlx validate --dtd schema.dtd input.xml
  xmlx validate *.xml
  cat input.xml | xmlx validate`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()

			// External DTD grammar, loaded once.
			var external *dtd.Grammar
			if dtdFile != "" {
				data, err := os.ReadFile(dtdFile)
				if err != nil {
					return fmt.Errorf("failed to read DTD %s: %w", dtdFile, err)
				}
				external, err = dtd.ParseSubset(string(data))
				if err != nil {
					return fmt.Errorf("failed to parse DTD %s: %w", dtdFile, err)
				}
			}

			type result struct {
				name string
				ok   bool
				errs []string
			}

			var results []result
			if len(args) == 0 {
				ok, errs := validateStream(os.Stdin, strict, external)
				results = append(results, result{name: "stdin", ok: ok, errs: errs})
			} else {
				for _, f := range args {
					data, err := os.ReadFile(f)
					if err != nil {
						results = append(results, result{name: f, ok: false, errs: []string{err.Error()}})
						continue
					}
					ok, errs := validateBytes(data, strict, external)
					results = append(results, result{name: f, ok: ok, errs: errs})
				}
			}

			w := cmd.OutOrStdout()
			failed := 0
			for _, r := range results {
				if r.ok {
					fmt.Fprintf(w, "OK    %s\n", r.name)
				} else {
					failed++
					fmt.Fprintf(w, "ERROR %s: %s\n", r.name, strings.Join(r.errs, "; "))
				}
			}
			fmt.Fprintf(w, "%d file(s) validated, %d failed\n", len(results), failed)
			summaryf(cmd, "validated %s in %s", ux.Count(len(results)), ux.Cyan(ux.Duration(time.Since(start))))

			if failed > 0 {
				return errors.New(errors.ErrInvalidXML, fmt.Sprintf("%d of %d file(s) failed validation", failed, len(results)))
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&strict, "strict", false, "Also validate against the document's DTD (when present)")
	cmd.Flags().StringVar(&dtdFile, "dtd", "", "Validate against an external DTD file")
	return cmd
}

// validateStream validates XML from an arbitrary reader (stdin).
func validateStream(r *os.File, strict bool, external *dtd.Grammar) (bool, []string) {
	data, err := readAll(r)
	if err != nil {
		return false, []string{err.Error()}
	}
	return validateBytes(data, strict, external)
}

// validateBytes validates XML content: well-formedness always, plus DTD
// validation when strict or an external grammar is given.
func validateBytes(data []byte, strict bool, external *dtd.Grammar) (bool, []string) {
	v := validator.NewValidator(models.ValidateOptions{Strict: strict})
	if err := v.Validate(bytes.NewReader(data)); err != nil {
		return false, []string{err.Error()}
	}

	grammar := external
	if grammar == nil && strict {
		doc, perr := parser.NewDefaultParser().Parse(bytes.NewReader(data))
		if perr != nil {
			return false, []string{perr.Error()}
		}
		if subset := internalSubset(doc.DocType); subset != "" {
			g, derr := dtd.ParseSubset(subset)
			if derr != nil {
				return false, []string{fmt.Sprintf("invalid DTD: %s", derr)}
			}
			if m := doctypeRootRe.FindStringSubmatch(doc.DocType); m != nil {
				g.RootName = m[1]
			}
			grammar = g
		} else if doc.DocType != "" {
			// DOCTYPE without an internal subset: nothing to validate against.
			return true, nil
		}
	}

	if grammar != nil {
		doc, perr := parser.NewDefaultParser().Parse(bytes.NewReader(data))
		if perr != nil {
			return false, []string{perr.Error()}
		}
		errs := dtd.Validate(doc, grammar)
		if len(errs) > 0 {
			return false, errs
		}
	}
	return true, nil
}

// internalSubset extracts the contents of a DOCTYPE's internal subset, or ""
// when there is none.
func internalSubset(doctype string) string {
	open := strings.Index(doctype, "[")
	if open < 0 {
		return ""
	}
	closeIdx := strings.LastIndex(doctype, "]")
	if closeIdx <= open {
		return ""
	}
	return doctype[open+1 : closeIdx]
}

// readAll reads the full contents of r.
func readAll(r *os.File) ([]byte, error) {
	return io.ReadAll(r)
}
