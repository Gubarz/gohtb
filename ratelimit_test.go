package gohtb

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRateLimiterStructuredLogs(t *testing.T) {
	var buf strings.Builder
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	limiter := NewRateLimiter(t.Context(), logger)
	limiter.AfterResponse(&http.Response{Header: http.Header{
		"X-Ratelimit-Remaining": {"3"},
		"X-Ratelimit-Limit":     {"7"},
	}})
	limiter.AfterResponse(&http.Response{})
	limiter.AfterResponse(&http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Server": {"cloudflare"}},
	})
	logs := buf.String()
	if strings.Contains(logs, "!BADKEY") || strings.Contains(logs, "%") ||
		!strings.Contains(logs, "remaining=3") || !strings.Contains(logs, "limit=7") ||
		!strings.Contains(logs, "wait_duration=10s") {
		t.Errorf("unexpected structured logs:\n%s", logs)
	}
}

type waitLogger struct {
	NoopLogger
	cancel context.CancelFunc
}

// Cancel only once the limiter has decided it needs to wait.
func (l waitLogger) Debug(string, ...any) { l.cancel() }

func TestRoundTripCancellationWhileLimited(t *testing.T) {
	for _, name := range []string{"token", "cloudflare", "limiter"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			parent, stop := context.WithCancel(t.Context())
			defer stop()
			logger := waitLogger{cancel: cancel}
			if name == "limiter" {
				logger.cancel = stop
			}
			limiter := NewRateLimiter(parent, logger)
			if name == "token" {
				limiter.limit.Remaining = 0
			} else {
				limiter.AfterResponse(&http.Response{
					StatusCode: http.StatusTooManyRequests,
					Header:     http.Header{"Server": {"cloudflare"}},
				})
			}
			transport := NewAPITransport(roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("canceled request reached the underlying transport")
			}), limiter, RetryConfig{}, nil)
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.test", nil)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, err := transport.RoundTrip(req)
				done <- err
			}()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("got %v, want context.Canceled", err)
				}
				if limiter.limit.Remaining != 0 {
					t.Fatal("cancellation changed the rate limit budget")
				}
			case <-time.After(time.Second):
				t.Fatal("limiter did not wake on cancellation")
			}
		})
	}
}

func TestExpiredRequestDoesNotConsumeToken(t *testing.T) {
	limiter := NewRateLimiter(t.Context(), nil)
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	if err := limiter.BeforeRequestContext(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
	if limiter.limit.Remaining != defaultRateLimitBurst {
		t.Fatal("expired request consumed a token")
	}
}
