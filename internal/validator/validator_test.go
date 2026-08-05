package validator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xmlx/xmlx/pkg/models"
)

func TestValidator_ValidValid(t *testing.T) {
	xml := `<?xml version="1.0"?><root><element>text</element></root>`

	v := NewValidator(models.ValidateOptions{})
	err := v.Validate(strings.NewReader(xml))

	assert.NoError(t, err)
}

func TestValidator_ValidInvalid(t *testing.T) {
	xml := `<?xml version="1.0"?><root><element>text</element></root>`

	v := NewValidator(models.ValidateOptions{})
	err := v.Validate(strings.NewReader(xml))

	assert.NoError(t, err)
}

func TestValidator_ValidateStrictValid(t *testing.T) {
	xml := `<?xml version="1.0"?><root><element>text</element></root>`

	v := NewValidator(models.ValidateOptions{Strict: true})
	result := v.ValidateStrict(strings.NewReader(xml))

	assert.True(t, result.Valid)
	assert.Len(t, result.Errors, 0)
}

func TestValidator_MalformedXML(t *testing.T) {
	xml := `<root><unclosed></root>`

	v := NewValidator(models.ValidateOptions{})
	err := v.Validate(strings.NewReader(xml))

	assert.Error(t, err)
}

func TestValidator_InvalidXMLCode(t *testing.T) {
	xml := `<root><unclosed></root>`

	v := NewValidator(models.ValidateOptions{})
	err := v.Validate(strings.NewReader(xml))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "INVALID_XML")
}

func TestValidator_ValidateStrictMalformed(t *testing.T) {
	xml := `<root><unclosed></root>`

	v := NewValidator(models.ValidateOptions{Strict: true})
	result := v.ValidateStrict(strings.NewReader(xml))

	assert.False(t, result.Valid)
	assert.NotEmpty(t, result.Errors)
}

func TestValidator_ValidateStrictEmptyDocument(t *testing.T) {
	v := NewValidator(models.ValidateOptions{Strict: true})
	result := v.ValidateStrict(strings.NewReader(""))

	assert.True(t, result.Valid)
	assert.Empty(t, result.Errors)
}

func BenchmarkValidate(b *testing.B) {
	xml := `<?xml version="1.0"?><root><element>text</element></root>`
	v := NewValidator(models.ValidateOptions{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.Validate(strings.NewReader(xml))
	}
}
