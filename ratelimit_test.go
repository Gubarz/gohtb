package gohtb

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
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

func TestRoundTripCancellationWhileLimited(t *testing.T) {
	for _, name := range []string{"token", "cloudflare", "limiter"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				parent, stop := context.WithCancel(t.Context())
				defer stop()
				limiter := NewRateLimiter(parent, nil)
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

				const delay = 10 * time.Millisecond
				start := time.Now()
				if name == "limiter" {
					time.AfterFunc(delay, stop)
				} else {
					time.AfterFunc(delay, cancel)
				}
				_, err = transport.RoundTrip(req)
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("got %v, want context.Canceled", err)
				}
				if elapsed := time.Since(start); elapsed != delay {
					t.Errorf("returned after %v, want %v", elapsed, delay)
				}
				if limiter.limit.Remaining != 0 {
					t.Fatal("cancellation changed the rate limit budget")
				}
			})
		})
	}
}

func TestConcurrentTokenRefill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := NewRateLimiter(t.Context(), nil)
		const requests = defaultRateLimitBurst + 2
		done := make(chan error, requests)
		for range requests {
			go func() { done <- limiter.BeforeRequest() }()
		}
		start := time.Now()
		for i := range requests {
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			want := time.Duration(max(0, i+1-defaultRateLimitBurst)) * defaultRefillInterval
			if elapsed := time.Since(start); elapsed != want {
				t.Fatalf("request %d completed after %v, want %v", i+1, elapsed, want)
			}
		}
	})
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

type immediateRetry struct{ DefaultRetryPolicy }

func (*immediateRetry) Wait(int) time.Duration { return 0 }

type trackedBody struct {
	*strings.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestRetryDrainsOnlyDiscardedResponse(t *testing.T) {
	for _, tc := range []struct {
		name     string
		proto    int
		size     int
		length   int64
		wantRead int
	}{
		{"small", 1, 10, 10, 10},
		{"unknown length", 1, 8192, -1, 4096},
		{"known large", 1, 8192, 8192, 0},
		{"HTTP/2", 2, 10, 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := &trackedBody{Reader: strings.NewReader(strings.Repeat("x", tc.size))}
			last := &trackedBody{Reader: strings.NewReader("final")}
			calls := 0
			underlying := roundTripFunc(func(*http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					return &http.Response{StatusCode: 503, ProtoMajor: tc.proto, ContentLength: tc.length, Body: first}, nil
				}
				if !first.closed || tc.size-first.Len() != tc.wantRead {
					t.Errorf("before retry: closed = %t, bytes read = %d, want %d", first.closed, tc.size-first.Len(), tc.wantRead)
				}
				return &http.Response{StatusCode: 503, Body: last}, nil
			})
			config := RetryConfig{MaxRetries: 1, RetryPolicy: &immediateRetry{}}
			transport := NewAPITransport(underlying, NewRateLimiter(t.Context(), nil), config, nil)
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.test", nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := transport.RoundTrip(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if calls != 2 || last.closed {
				t.Fatalf("calls = %d, final response closed = %t", calls, last.closed)
			}
			if data, err := io.ReadAll(resp.Body); err != nil || string(data) != "final" {
				t.Errorf("final body = %q, err = %v", data, err)
			}
		})
	}
}

func BenchmarkBeforeRequestContext(b *testing.B) {
	ctx := context.Background()
	limiter := NewRateLimiter(ctx, nil)
	// Measure the path with an available token, excluding refill sleeps.
	limiter.limit = RateLimitInfo{Remaining: 1 << 30, Limit: 1 << 30}
	for b.Loop() {
		if err := limiter.BeforeRequestContext(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func TestCancelRetryWait(t *testing.T) {
	for _, name := range []string{"http failure", "transport timeout"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.test", nil)
				if err != nil {
					t.Fatal(err)
				}
				body := &trackedBody{Reader: strings.NewReader("retry")}
				underlying := roundTripFunc(func(*http.Request) (*http.Response, error) {
					if name == "transport timeout" {
						return nil, context.DeadlineExceeded
					}
					return &http.Response{StatusCode: 503, Body: body}, nil
				})
				tr := NewAPITransport(underlying, NewRateLimiter(t.Context(), nil), RetryConfig{MaxRetries: 1}, nil)
				time.AfterFunc(time.Millisecond, cancel)
				resp, err := tr.RoundTrip(req)
				if resp != nil || !errors.Is(err, context.Canceled) {
					t.Fatalf("got (%v, %v), want (nil, context.Canceled)", resp, err)
				}
				if name == "http failure" && !body.closed {
					t.Fatal("discarded body left open")
				}
			})
		})
	}
}

func TestWithRetryAttemptCount(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []Option
		want int
	}{
		{"default", nil, 5},
		{"disabled", []Option{WithRetry(RetryConfig{})}, 1},
		{"two retries", []Option{WithRetry(RetryConfig{MaxRetries: 2})}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := New("e30.e30.", tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			tr := client.httpClient.Transport.(*APITransport)
			tr.retryConfig.RetryPolicy = &immediateRetry{}
			var calls int
			tr.underlying = roundTripFunc(func(*http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
			})
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.test", nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := tr.RoundTrip(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if calls != tc.want {
				t.Errorf("attempts = %d, want %d", calls, tc.want)
			}
		})
	}
}
