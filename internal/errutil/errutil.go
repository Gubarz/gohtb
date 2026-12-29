package errutil

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrRateLimited  = errors.New("rate limited")
)

type APIError struct {
	StatusCode int
	Message    string
	Raw        []byte
	Err        error
}

const (
	StatusUnmarshalError = 1001
)

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("status %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("status %d: %v", e.StatusCode, e.Err)
}

func (e *APIError) Unwrap() error {
	return e.Err
}

// Is matches the HTTP status independently of the underlying cause.
func (e *APIError) Is(target error) bool {
	switch e.StatusCode {
	case http.StatusUnauthorized:
		return target == ErrUnauthorized
	case http.StatusForbidden:
		return target == ErrForbidden
	case http.StatusTooManyRequests:
		return target == ErrRateLimited
	}
	return false
}

func UnwrapFailure[T any](err error, raw []byte, status int, constructor func([]byte) T) (T, *APIError) {
	if err != nil {
		if isUnmarshalError(err) {
			// Retain HTTP failures even if the error body cannot be decoded.
			if status < http.StatusBadRequest {
				status = StatusUnmarshalError
			}
			return constructor(raw), &APIError{
				StatusCode: status,
				Message:    "Failed to parse response JSON",
				Raw:        raw,
				Err:        err,
			}
		}

		return constructor(raw), &APIError{
			StatusCode: status,
			Message:    "Request failed",
			Raw:        raw,
			Err:        err,
		}
	}
	switch status {
	case http.StatusUnauthorized:
		return constructor(raw), &APIError{
			StatusCode: status,
			Message:    "Unauthorized",
			Raw:        raw,
			Err:        ErrUnauthorized,
		}
	case http.StatusForbidden:
		return constructor(raw), &APIError{
			StatusCode: status,
			Message:    "Forbidden",
			Raw:        raw,
			Err:        ErrForbidden,
		}
	case http.StatusTooManyRequests:
		return constructor(raw), &APIError{
			StatusCode: status,
			Message:    "Rate limit exceeded",
			Raw:        raw,
			Err:        ErrRateLimited,
		}

	case 500, 502, 503, 504:
		return constructor(raw), &APIError{
			StatusCode: status,
			Message:    "Server error",
			Raw:        raw,
			Err:        fmt.Errorf("server error: %d", status),
		}
	}

	return constructor(raw), &APIError{
		StatusCode: status,
		Message:    "Unknown error",
		Raw:        raw,
		Err:        fmt.Errorf("unknown error: %d", status),
	}
}

func isUnmarshalError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "json:") ||
		strings.Contains(errStr, "unmarshal")
}
