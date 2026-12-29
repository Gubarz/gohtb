package testutil

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	v1client "github.com/gubarz/gohtb/httpclient/experience"
	v4client "github.com/gubarz/gohtb/httpclient/v4"
	v5client "github.com/gubarz/gohtb/httpclient/v5"
	"github.com/gubarz/gohtb/internal/logging"
	"github.com/gubarz/gohtb/internal/service"
	"github.com/stretchr/testify/require"
)

// DoFunc lets generated clients run against an in-memory response.
type DoFunc func(*http.Request) (*http.Response, error)

func (f DoFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

type TestLimiter struct{}

func (l *TestLimiter) Wrap(ctx context.Context) context.Context { return ctx }

type TestServiceClient struct {
	v4         v4client.ClientInterface
	v5         v5client.ClientInterface
	experience v1client.ClientInterface
}

var _ service.Client = (*TestServiceClient)(nil)

func (c *TestServiceClient) V4() v4client.ClientInterface           { return c.v4 }
func (c *TestServiceClient) V5() v5client.ClientInterface           { return c.v5 }
func (c *TestServiceClient) ExperienceV1() v1client.ClientInterface { return c.experience }
func (c *TestServiceClient) Limiter() interface {
	Wrap(context.Context) context.Context
} {
	return &TestLimiter{}
}
func (c *TestServiceClient) Logger() logging.Logger { return logging.NoopLogger{} }

// NewTestServiceClient routes all three API clients through the supplied HTTP doer.
func NewTestServiceClient(t testing.TB, server string, doer v4client.HttpRequestDoer, opts ...v4client.ClientOption) *TestServiceClient {
	t.Helper()
	v4, err := v4client.NewClient(server, append([]v4client.ClientOption{v4client.WithHTTPClient(doer)}, opts...)...)
	require.NoError(t, err)
	v5, err := v5client.NewClient(server, v5client.WithHTTPClient(doer))
	require.NoError(t, err)
	experience, err := v1client.NewClient(server, v1client.WithHTTPClient(doer))
	require.NoError(t, err)
	return &TestServiceClient{v4: v4, v5: v5, experience: experience}
}

func NewTestServerAndClient(t *testing.T, handler http.HandlerFunc, opts ...v4client.ClientOption) (*httptest.Server, *TestServiceClient, func()) {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)
	return ts, NewTestServiceClient(t, ts.URL, ts.Client(), opts...), ts.Close
}

func WithAcceptJSONRequestEditor() v4client.RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Accept", "application/json")
		return nil
	}
}

func NewJSONSuccessHandler(t *testing.T, expectedPath string, responseBody []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(responseBody)
	}
}

func NewJSONErrorHandler(t *testing.T, expectedPath string, statusCode int, responseBody []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write(responseBody)
	}
}
