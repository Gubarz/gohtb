package gohtb

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func TestWithDebug(t *testing.T) {
	for _, tc := range []struct {
		name      string
		opt       Option
		wantDebug bool
	}{
		{"default", nil, false},
		{"disabled", WithDebug(false), false},
		{"enabled", WithDebug(true), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf strings.Builder
			logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
			var opts []Option
			if tc.opt != nil {
				opts = append(opts, tc.opt)
			}
			client, err := New("e30.e30.", append(opts, WithLogger(logger))...)
			if err != nil {
				t.Fatal(err)
			}
			client.rateLimiter.AfterResponse(&http.Response{})
			client.httpClient.Transport.(*APITransport).logger.Debug("transport event")
			client.logger.Info("info event")
			logs := buf.String()
			for _, msg := range []string{"Setting up default", "Rate limit headers missing", "transport event"} {
				if strings.Contains(logs, msg) != tc.wantDebug {
					t.Errorf("unexpected debug output for %q: %s", msg, logs)
				}
			}
			if !strings.Contains(logs, "info event") {
				t.Error("info event was suppressed")
			}
		})
	}
}
