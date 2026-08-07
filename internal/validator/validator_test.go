package validator

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/sobhit-singh/xmlx/pkg/models"
	"github.com/stretchr/testify/assert"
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
	var xml strings.Builder
	xml.WriteString(`<catalog>`)
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&xml, `<book id="%d"><title>Book %d</title><price>%d.99</price></book>`, i, i, i)
	}
	xml.WriteString(`</catalog>`)
	v := NewValidator(models.ValidateOptions{})
	data := []byte(xml.String())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := v.Validate(bytes.NewReader(data)); err != nil {
			b.Fatal(err)
		}
	}
}
