// Package httpapi implements the strict server of api/openapi.yaml: the request
// pipeline in handler.go, the RFC 9457 Problem plumbing in problem.go, and one
// file per resource of the Instance (A-7).
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"microjira/internal/apigen"
)

// Error is the one server-side error type: it carries everything the RFC 9457
// Problem of A-7 needs, and nothing else. Every handler answers with an *Error
// through WriteProblem, so the wire format has one implementation.
type Error struct {
	Status            int
	Code              apigen.ErrorCode
	Fields            map[string]apigen.FieldCode // validation_failed only
	CurrentVersion    *int64                      // version_conflict only
	RetryAfterSeconds int32                       // too_many_attempts only
}

var _ error = (*Error)(nil)

// Error returns "<status> <code>", which is all a log line needs.
func (e *Error) Error() string {
	return strconv.Itoa(e.Status) + " " + string(e.Code)
}

// NewError builds the error of one status and one code.
func NewError(status int, code apigen.ErrorCode) *Error {
	return &Error{Status: status, Code: code}
}

// NotFound is the 404 not_found of any missing resource.
func NotFound() *Error {
	return NewError(http.StatusNotFound, apigen.ErrorCodeNotFound)
}

// Conflict is the 409 with one of the conflict codes of A-7.
func Conflict(code apigen.ErrorCode) *Error {
	return NewError(http.StatusConflict, code)
}

// VersionConflict is the 409 version_conflict of P-15, carrying the version the
// server holds now.
func VersionConflict(current int64) *Error {
	err := Conflict(apigen.ErrorCodeVersionConflict)
	err.CurrentVersion = &current

	return err
}

// Validation is the 400 validation_failed. A nil or empty fields map leaves the
// `errors` member out of the body.
func Validation(fields map[string]apigen.FieldCode) *Error {
	return &Error{Status: http.StatusBadRequest, Code: apigen.ErrorCodeValidationFailed, Fields: fields}
}

// TooManyAttempts is the 429 of the login throttle (A-8, P-17).
func TooManyAttempts(retryAfterSeconds int32) *Error {
	return &Error{
		Status:            http.StatusTooManyRequests,
		Code:              apigen.ErrorCodeTooManyAttempts,
		RetryAfterSeconds: retryAfterSeconds,
	}
}

// ErrNotImplemented is the 501 of every operation whose task is not done yet.
var ErrNotImplemented = NewError(http.StatusNotImplemented, apigen.ErrorCodeNotImplemented)

// ErrUnauthorized is the 401 of every request without a valid session (007).
var ErrUnauthorized = NewError(http.StatusUnauthorized, apigen.ErrorCodeUnauthorized)

// WriteProblem writes err as an RFC 9457 Problem (A-7): with the *Error it
// carries, or as 500 internal when it carries none. Validation failures are not
// logged; the access log shows the 400.
func WriteProblem(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *Error

	if !errors.As(err, &apiErr) {
		slog.ErrorContext(r.Context(), "api error", "method", r.Method, "path", r.URL.Path, "err", err)

		apiErr = NewError(http.StatusInternalServerError, apigen.ErrorCodeInternal)
	}

	body := apigen.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(apiErr.Status),
		Status: int32(apiErr.Status),
		Code:   apiErr.Code,
	}
	if len(apiErr.Fields) > 0 {
		body.Errors = &apiErr.Fields
	}
	if apiErr.CurrentVersion != nil {
		body.CurrentVersion = apiErr.CurrentVersion
	}
	if apiErr.RetryAfterSeconds > 0 {
		retryAfter := apiErr.RetryAfterSeconds
		body.RetryAfterSeconds = &retryAfter
		w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter)))
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(apiErr.Status)

	_ = json.NewEncoder(w).Encode(body)
}
