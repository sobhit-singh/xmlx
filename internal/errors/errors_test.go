package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestXMLError_WithInner(t *testing.T) {
	e := &XMLError{Code: ErrFileNotFound, Message: "missing", Inner: errors.New("no such file")}
	assert.Contains(t, e.Error(), "no such file")
}

func TestXMLError_WithContext(t *testing.T) {
	e := New(ErrParseError, "bad").WithContext("input.xml:12")
	assert.Equal(t, "input.xml:12", e.Context)
	assert.Contains(t, e.Error(), "input.xml:12")
}

func TestXMLError_ImplementsError(t *testing.T) {
	var err error = New(ErrValidation, "nope")
	assert.Equal(t, "[VALIDATION_ERROR] nope", err.Error())
}
