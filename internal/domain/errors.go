package domain

import (
	"errors"
	"net/http"
)

// AppError carries an HTTP status (Code), a human message, and a stable
// machine-readable Kind the web app maps to its own (Thai) copy.
type AppError struct {
	Code    int
	Message string
	Err     error
	Kind    string
	Fields  []string
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Err }

func NewAppError(code int, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func BadRequest(msg string, err error) *AppError {
	return NewAppError(http.StatusBadRequest, msg, err)
}

func Unauthorized(msg string) *AppError {
	return NewAppError(http.StatusUnauthorized, msg, nil)
}

func Forbidden(msg string) *AppError {
	return NewAppError(http.StatusForbidden, msg, nil)
}

func NotFound(msg string) *AppError {
	return NewAppError(http.StatusNotFound, msg, nil)
}

func Internal(err error) *AppError {
	return NewAppError(http.StatusInternalServerError, "internal server error", err)
}

func ServiceUnavailable(msg string) *AppError {
	return NewAppError(http.StatusServiceUnavailable, msg, nil)
}

// WithKind sets the machine-readable error code returned to clients.
func (e *AppError) WithKind(kind string) *AppError {
	e.Kind = kind
	return e
}

// KindOrDefault returns Kind, falling back to a code derived from the status.
func (e *AppError) KindOrDefault() string {
	if e.Kind != "" {
		return e.Kind
	}
	switch e.Code {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusRequestEntityTooLarge:
		return "too_large"
	case http.StatusTooManyRequests:
		return "rate_limited"
	case http.StatusServiceUnavailable:
		return "unavailable"
	default:
		return "internal"
	}
}

// Invalid reports request fields that failed validation, by their JSON names.
func Invalid(msg string, fields []string, err error) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: msg, Err: err, Kind: "invalid_field", Fields: fields}
}

func Conflict(msg string) *AppError {
	return NewAppError(http.StatusConflict, msg, nil)
}

func TooManyRequests() *AppError {
	return NewAppError(http.StatusTooManyRequests, "too many requests", nil)
}

func AsAppError(err error) (*AppError, bool) {
	var ae *AppError
	return ae, errors.As(err, &ae)
}
