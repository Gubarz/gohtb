package common

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gubarz/gohtb/internal/errutil"
)

// Model the generated response shape without importing a particular schema.
type testResponse struct {
	JSON200 *string
	JSON403 *string
}

func TestParseStatus(t *testing.T) {
	parse := func(resp *http.Response) (*testResponse, error) {
		message := http.StatusText(resp.StatusCode)
		if resp.StatusCode == http.StatusOK {
			return &testResponse{JSON200: &message}, nil
		}
		return &testResponse{JSON403: &message}, nil
	}

	_, meta, err := Parse(&http.Response{StatusCode: http.StatusOK}, parse)
	if err != nil || meta.StatusCode != http.StatusOK {
		t.Fatalf("success: status = %d, err = %v", meta.StatusCode, err)
	}

	for _, tc := range []struct {
		resp *http.Response
		want int
	}{
		{&http.Response{StatusCode: http.StatusForbidden}, http.StatusForbidden},
		{nil, -1},
	} {
		_, meta, err := Parse(tc.resp, parse)
		var apiErr *errutil.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.want || meta.StatusCode != tc.want {
			t.Errorf("want status %d in metadata and API error, got %d and %v", tc.want, meta.StatusCode, err)
		}
	}
}

type statusValue struct{}

func (statusValue) StatusCode() int { return http.StatusCreated }

func TestSafeStatusMethod(t *testing.T) {
	if got := SafeStatus(statusValue{}); got != http.StatusCreated {
		t.Errorf("value receiver: got %d", got)
	}
	if got := SafeStatus((*statusValue)(nil)); got != -1 {
		t.Errorf("nil pointer: got %d", got)
	}
}

func TestParseSuccessRange(t *testing.T) {
	type result struct{ JSON2XX *string }
	parse := func(*http.Response) (*result, error) { return &result{JSON2XX: new(string)}, nil }
	if _, _, err := Parse(&http.Response{StatusCode: http.StatusAccepted}, parse); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Parse(&http.Response{StatusCode: http.StatusBadRequest}, parse); err == nil {
		t.Fatal("accepted a 400 response with a success field")
	}
}

func TestParsePreservesBodyAndMetadata(t *testing.T) {
	const raw = `{"message":"ok"}`
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Cf-Ray": {"example"}},
		Body:       io.NopCloser(strings.NewReader(raw)),
	}
	parsed, meta, err := Parse(resp, func(r *http.Response) (*testResponse, error) {
		defer r.Body.Close()
		body, err := io.ReadAll(r.Body)
		value := string(body)
		return &testResponse{JSON200: &value}, err
	})
	if err != nil {
		t.Fatal(err)
	}
	if *parsed.JSON200 != raw || string(meta.Raw) != raw || meta.CFRay != "example" || meta.Headers.Get("CF-Ray") != "example" {
		t.Errorf("parsed body = %q, metadata = %+v", *parsed.JSON200, meta)
	}
}

func BenchmarkParse(b *testing.B) {
	// Isolate the shared parser from schema-specific JSON decoding.
	parse := func(r *http.Response) (*testResponse, error) {
		return &testResponse{JSON200: new(string)}, r.Body.Close()
	}
	for b.Loop() {
		resp := &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"message":"ok"}`)),
		}
		if _, _, err := Parse(resp, parse); err != nil {
			b.Fatal(err)
		}
	}
}
