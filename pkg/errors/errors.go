package errors

import (
	"fmt"
	"net/http"
)

// Code represents canonical OENEXA platform error codes.
type Code string

const (
	CodeInvalidInput    Code = "OX_INVALID_INPUT"
	CodeUnauthorized    Code = "OX_UNAUTHORIZED"
	CodeForbidden       Code = "OX_FORBIDDEN"
	CodeNotFound        Code = "OX_NOT_FOUND"
	CodeConflict        Code = "OX_CONFLICT"
	CodePolicyViolation Code = "OX_POLICY_VIOLATION"
	CodeInternal        Code = "OX_INTERNAL"
)

// AppError is the unified structured error returned by all OX services.
type AppError struct {
	Code       Code   `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"http_status"`
	TraceID    string `json:"trace_id,omitempty"`
	Cause      error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func New(code Code, msg string, httpStatus int, cause error) *AppError {
	return &AppError{
		Code:       code,
		Message:    msg,
		HTTPStatus: httpStatus,
		Cause:      cause,
	}
}

func InvalidInput(msg string) *AppError {
	return New(CodeInvalidInput, msg, http.StatusBadRequest, nil)
}

func Unauthorized(msg string) *AppError {
	return New(CodeUnauthorized, msg, http.StatusUnauthorized, nil)
}

func Forbidden(msg string) *AppError {
	return New(CodeForbidden, msg, http.StatusForbidden, nil)
}

func NotFound(msg string) *AppError {
	return New(CodeNotFound, msg, http.StatusNotFound, nil)
}

func Conflict(msg string) *AppError {
	return New(CodeConflict, msg, http.StatusConflict, nil)
}

func PolicyViolation(msg string) *AppError {
	return New(CodePolicyViolation, msg, http.StatusUnprocessableEntity, nil)
}

func Internal(msg string, cause error) *AppError {
	return New(CodeInternal, msg, http.StatusInternalServerError, cause)
}
