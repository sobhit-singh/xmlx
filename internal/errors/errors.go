package errors

import "fmt"

// ErrorCode represents standardized error codes for xmlx
type ErrorCode string

const (
	ErrInvalidXML      ErrorCode = "INVALID_XML"
	ErrParseError      ErrorCode = "PARSE_ERROR"
	ErrFileNotFound    ErrorCode = "FILE_NOT_FOUND"
	ErrFileRead        ErrorCode = "FILE_READ_ERROR"
	ErrInvalidXPath    ErrorCode = "INVALID_XPATH"
	ErrXPathEvaluation ErrorCode = "XPATH_EVAL_ERROR"
	ErrValidation      ErrorCode = "VALIDATION_ERROR"
)

// XMLError represents a structured error from xmlx operations
type XMLError struct {
	Code    ErrorCode
	Message string
	Inner   error
	Context string
}

// Error implements the error interface
func (e *XMLError) Error() string {
	msg := fmt.Sprintf("[%s] %s", e.Code, e.Message)
	if e.Context != "" {
		msg += ": " + e.Context
	}
	if e.Inner != nil {
		msg += fmt.Sprintf(": %v", e.Inner)
	}
	return msg
}

// WithContext adds context information to the error
func (e *XMLError) WithContext(ctx string) *XMLError {
	e.Context = ctx
	return e
}

// New creates an XMLError
func New(code ErrorCode, message string) *XMLError {
	return &XMLError{Code: code, Message: message}
}
