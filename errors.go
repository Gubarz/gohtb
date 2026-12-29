package gohtb

import (
	"errors"

	"github.com/gubarz/gohtb/internal/errutil"
)

type APIError = errutil.APIError

// Use errors.Is to match HTTP failures, even when the API error wraps a parser error.
var (
	ErrUnauthorized = errutil.ErrUnauthorized
	ErrForbidden    = errutil.ErrForbidden
	ErrRateLimited  = errutil.ErrRateLimited
)

func AsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	ok := errors.As(err, &apiErr)
	return apiErr, ok
}
