// Package apierr carries machine-readable application errors (status, code,
// message) from services to handlers. Codes are stable snake_case strings
// per architecture/03_API_CONTRACT.md, plus the Phase 1 account-state codes
// ACCOUNT_PENDING / ACCOUNT_DISABLED / INVALID_CREDENTIALS.
package apierr

import (
	"errors"
	"log"
	"net/http"

	"aetherdrive/internal/pkg/response"
)

// Error is a typed HTTP-aware application error.
type Error struct {
	Status         int
	Code           string
	Message        string
	RetryAfterSecs int // >0 only for ACCOUNT_LOCKED (429)
}

// Locked builds a 429 ACCOUNT_LOCKED error with retry_after_secs.
func Locked(message string, retryAfterSecs int) *Error {
	return &Error{Status: 429, Code: "ACCOUNT_LOCKED", Message: message, RetryAfterSecs: retryAfterSecs}
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// New builds an *Error.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// Common constructors (statuses mirror the contract's code→status table).
func BadRequest(code, message string) *Error {
	return New(http.StatusBadRequest, code, message)
}
func Unauthorized(code, message string) *Error {
	return New(http.StatusUnauthorized, code, message)
}
func Forbidden(code, message string) *Error {
	return New(http.StatusForbidden, code, message)
}
func NotFound(code, message string) *Error {
	return New(http.StatusNotFound, code, message)
}
func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

// Internal wraps an unexpected error as a 500 without leaking details.
// The original error is for server-side logging only.
func Internal(err error) *Error {
	return New(http.StatusInternalServerError, "internal", "internal server error")
}

// FromError converts any error into an *Error, defaulting to 500 internal.
func FromError(err error) *Error {
	var ae *Error
	if errors.As(err, &ae) {
		return ae
	}
	return Internal(err)
}

// Write emits the canonical error envelope for any error. Unexpected (5xx)
// errors are logged server-side so no failure is ever silent.
func Write(w http.ResponseWriter, err error) {
	ae := FromError(err)
	if ae.Status >= http.StatusInternalServerError {
		log.Printf("apierr: %d %s: %v", ae.Status, ae.Code, err)
	}
	if ae.RetryAfterSecs > 0 {
		response.FailRetry(w, ae.Status, ae.Code, ae.Message, ae.RetryAfterSecs)
		return
	}
	response.Fail(w, ae.Status, ae.Code, ae.Message)
}
