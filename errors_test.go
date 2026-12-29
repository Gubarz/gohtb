package gohtb_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/gubarz/gohtb"
	"github.com/gubarz/gohtb/internal/errutil"
)

func TestHTTPErrorSentinels(t *testing.T) {
	cases := []struct {
		status   int
		sentinel error
	}{
		{http.StatusUnauthorized, gohtb.ErrUnauthorized},
		{http.StatusForbidden, gohtb.ErrForbidden},
		{http.StatusTooManyRequests, gohtb.ErrRateLimited},
	}
	for _, tc := range cases {
		for _, cause := range []error{nil, errors.New("request failed"), errors.New("json: invalid error body")} {
			_, apiErr := errutil.UnwrapFailure(cause, nil, tc.status, func([]byte) struct{} { return struct{}{} })
			err := fmt.Errorf("service: %w", apiErr)
			for _, target := range cases {
				if errors.Is(err, target.sentinel) != (tc.status == target.status) {
					t.Errorf("status %d, cause %v: unexpected match result for %v", tc.status, cause, target.sentinel)
				}
			}
			if cause != nil && !errors.Is(err, cause) {
				t.Errorf("status %d: lost cause %v", tc.status, cause)
			}
		}
	}
}
