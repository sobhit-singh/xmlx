package validator

import (
	"encoding/xml"
	"io"

	"github.com/sobhit-singh/xmlx/internal/errors"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Validator provides XML validation services
type Validator struct {
	options models.ValidateOptions
}

// NewValidator creates a new XML validator
func NewValidator(opts models.ValidateOptions) *Validator {
	return &Validator{options: opts}
}

// Validate checks if XML is well-formed
func (v *Validator) Validate(input io.Reader) error {
	decoder := xml.NewDecoder(input)

	for {
		_, err := decoder.Token()
		if err != nil && err != io.EOF {
			if parseErr, ok := err.(*xml.SyntaxError); ok {
				return errors.New(errors.ErrInvalidXML, "malformed XML").
					WithContext(parseErr.Error())
			}
			return errors.New(errors.ErrParseError, "failed to parse XML").WithContext(err.Error())
		}
		if err == io.EOF {
			break
		}
	}

	return nil
}

// ValidationResult represents the result of validation
type ValidationResult struct {
	Valid    bool
	Errors   []string
	Warnings []string
}

// ValidateStrict performs strict validation
func (v *Validator) ValidateStrict(input io.Reader) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   make([]string, 0),
		Warnings: make([]string, 0),
	}

	decoder := xml.NewDecoder(input)

	for {
		token, err := decoder.Token()
		if err != nil && err != io.EOF {
			result.Valid = false
			if parseErr, ok := err.(*xml.SyntaxError); ok {
				result.Errors = append(result.Errors, parseErr.Error())
			} else {
				result.Errors = append(result.Errors, err.Error())
			}
			break
		}
		if err == io.EOF {
			break
		}

		// Additional validation checks could go here
		switch token.(type) {
		case xml.StartElement:
		case xml.EndElement:
		case xml.CharData:
		}
	}

	return result
}
