package formatter

import (
	"encoding/xml"
	"io"
	"strings"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Formatter provides XML formatting services
type Formatter struct {
	indentSize       int
	useSpaces        bool
	preserveEncoding bool
}

// NewFormatter creates a new XML formatter
func NewFormatter(opts models.FormatOptions) *Formatter {
	if opts.IndentSize == 0 {
		opts.IndentSize = 2
	}
	return &Formatter{
		indentSize:       opts.IndentSize,
		useSpaces:        opts.UseSpaces,
		preserveEncoding: opts.PreserveEncoding,
	}
}

// Format prettifies XML
func (f *Formatter) Format(input io.Reader, output io.Writer) error {
	decoder := xml.NewDecoder(input)
	encoder := xml.NewEncoder(output)
	encoder.Indent("", f.getIndent())

	for {
		token, err := decoder.Token()
		if err != nil && err != io.EOF {
			return errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}
		if err == io.EOF {
			break
		}

		// Drop whitespace-only text nodes; the encoder emits its own
		// indentation, so preserving them would double-indent the output.
		if charData, ok := token.(xml.CharData); ok {
			if strings.TrimSpace(string(charData)) == "" {
				continue
			}
		}

		if err := encoder.EncodeToken(token); err != nil {
			return errors.New(errors.ErrParseError, "failed to encode XML").WithContext(err.Error())
		}
	}

	if err := encoder.Flush(); err != nil {
		return errors.New(errors.ErrParseError, "failed to flush encoder").WithContext(err.Error())
	}

	return nil
}

// Minify removes unnecessary whitespace
func (f *Formatter) Minify(input io.Reader, output io.Writer) error {
	decoder := xml.NewDecoder(input)
	encoder := xml.NewEncoder(output)

	for {
		token, err := decoder.Token()
		if err != nil && err != io.EOF {
			return errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}
		if err == io.EOF {
			break
		}

		// Skip whitespace-only text nodes
		if charData, ok := token.(xml.CharData); ok {
			if strings.TrimSpace(string(charData)) == "" {
				continue
			}
		}

		if err := encoder.EncodeToken(token); err != nil {
			return errors.New(errors.ErrParseError, "failed to encode XML").WithContext(err.Error())
		}
	}

	if err := encoder.Flush(); err != nil {
		return errors.New(errors.ErrParseError, "failed to flush encoder").WithContext(err.Error())
	}

	return nil
}

// getIndent returns the indentation string
func (f *Formatter) getIndent() string {
	if f.useSpaces {
		return strings.Repeat(" ", f.indentSize)
	}
	return "\t"
}
