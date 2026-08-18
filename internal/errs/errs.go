package errs

import (
	"fmt"
	"net/http"
)

// Code is a stable business error code.
type Code string

const (
	CodeInvalidInput    Code = "INVALID_INPUT"
	CodeUnauthorized    Code = "UNAUTHORIZED"
	CodeForbidden       Code = "FORBIDDEN"
	CodeNotFound        Code = "NOT_FOUND"
	CodeConflict        Code = "CONFLICT"
	CodeValidationError Code = "VALIDATION_ERROR"
	CodeInternal        Code = "INTERNAL_ERROR"
)

// Error carries a stable business code, message and optional field details.
type Error struct {
	Code    Code           `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
	Status  int            `json:"-"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(status int, code Code, message string) *Error {
	return &Error{Code: code, Message: message, Status: status}
}

func Validation(details map[string]any) *Error {
	return &Error{Code: CodeValidationError, Message: "validation failed", Details: details, Status: http.StatusBadRequest}
}

func InvalidInput(message string) *Error {
	return New(http.StatusBadRequest, CodeInvalidInput, message)
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, CodeUnauthorized, message)
}

func Forbidden(message string) *Error {
	return New(http.StatusForbidden, CodeForbidden, message)
}

func NotFound(entity string) *Error {
	return New(http.StatusNotFound, CodeNotFound, entity+" not found")
}

func Conflict(message string) *Error {
	return New(http.StatusConflict, CodeConflict, message)
}

func Internal(err error) *Error {
	return New(http.StatusInternalServerError, CodeInternal, err.Error())
}
