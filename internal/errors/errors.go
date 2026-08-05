package errors

import "fmt"

// ErrorCode represents standardized error codes for xmlx
type ErrorCode string

const (
	// Parsing errors
	ErrInvalidXML     ErrorCode = "INVALID_XML"
	ErrParseError     ErrorCode = "PARSE_ERROR"
	ErrMalformedInput ErrorCode = "MALFORMED_INPUT"

	// File errors
	ErrFileNotFound     ErrorCode = "FILE_NOT_FOUND"
	ErrFileRead         ErrorCode = "FILE_READ_ERROR"
	ErrFileWrite        ErrorCode = "FILE_WRITE_ERROR"
	ErrPermissionDenied ErrorCode = "PERMISSION_DENIED"

	// XPath errors
	ErrInvalidXPath    ErrorCode = "INVALID_XPATH"
	ErrXPathEvaluation ErrorCode = "XPATH_EVAL_ERROR"

	// Validation errors
	ErrValidation ErrorCode = "VALIDATION_ERROR"
	ErrSchema     ErrorCode = "SCHEMA_ERROR"

	// Diff errors
	ErrDiffFailed ErrorCode = "DIFF_ERROR"

	// General errors
	ErrInvalidArgument ErrorCode = "INVALID_ARGUMENT"
	ErrNotImplemented  ErrorCode = "NOT_IMPLEMENTED"
	ErrInternal        ErrorCode = "INTERNAL_ERROR"
)

// XMLError represents a structured error from xmlx operations
type XMLError struct {
	Code       ErrorCode
	Message    string
	Inner      error
	LineNum    int
	ColNum     int
	Context    string
	Suggestion string
}

// Error implements the error interface
func (e *XMLError) Error() string {
	msg := fmt.Sprintf("[%s] %s", e.Code, e.Message)
	if e.LineNum > 0 {
		msg += fmt.Sprintf(" (line %d, col %d)", e.LineNum, e.ColNum)
	}
	if e.Inner != nil {
		msg += fmt.Sprintf(": %v", e.Inner)
	}
	return msg
}

// WithSuggestion adds a helpful suggestion to the error
func (e *XMLError) WithSuggestion(s string) *XMLError {
	e.Suggestion = s
	return e
}

// WithContext adds context information to the error
func (e *XMLError) WithContext(ctx string) *XMLError {
	e.Context = ctx
	return e
}

// NewXMLError creates a new XMLError
func NewXMLError(code ErrorCode, message string) *XMLError {
	return &XMLError{
		Code:    code,
		Message: message,
	}
}

// New is a shorthand for NewXMLError
func New(code ErrorCode, message string) *XMLError {
	return NewXMLError(code, message)
}
