package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_ErrorFormat(t *testing.T) {
	e := New(ErrParseError, "failed to parse XML")
	assert.Equal(t, "[PARSE_ERROR] failed to parse XML", e.Error())
}

func TestXMLError_WithInner(t *testing.T) {
	e := &XMLError{Code: ErrFileNotFound, Message: "missing", Inner: errors.New("no such file")}
	assert.Equal(t, "[FILE_NOT_FOUND] missing: no such file", e.Error())
}

func TestXMLError_WithLineColumn(t *testing.T) {
	e := &XMLError{Code: ErrInvalidXML, Message: "bad", LineNum: 3, ColNum: 7}
	assert.Equal(t, "[INVALID_XML] bad (line 3, col 7)", e.Error())
}

func TestXMLError_SuggestionAndContext(t *testing.T) {
	e := New(ErrInvalidXPath, "bad expression")
	e = e.WithSuggestion("check your syntax").WithContext("input.xml:12")
	assert.Equal(t, "check your syntax", e.Suggestion)
	assert.Equal(t, "input.xml:12", e.Context)
	var target *XMLError
	assert.True(t, errors.As(e, &target))
}

func TestXMLError_ImplementsError(t *testing.T) {
	var err error = New(ErrInternal, "boom")
	assert.NotNil(t, err)
}

func TestNewXMLError_EmptyLineNotPrinted(t *testing.T) {
	e := NewXMLError(ErrValidation, "nope")
	assert.Equal(t, "[VALIDATION_ERROR] nope", e.Error())
}
