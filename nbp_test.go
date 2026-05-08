package nbp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient builds a Client wired to the given mock server with rate
// limiting disabled, suitable for fast unit tests.
func newTestClient(t *testing.T, srv *httptest.Server, opts ...Option) *Client {
	t.Helper()
	all := append([]Option{WithBaseURL(srv.URL), WithRateLimit(0)}, opts...)
	c := NewClient(all...)
	t.Cleanup(c.Close)
	return c
}

func TestNewClient_Defaults(t *testing.T) {
	c := NewClient()
	defer c.Close()

	if c.baseURL.String() != defaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, defaultBaseURL)
	}
	if c.userAgent != defaultUserAgent {
		t.Errorf("userAgent = %q, want %q", c.userAgent, defaultUserAgent)
	}
	if c.rateLimiter != nil {
		t.Error("rate limiter should be disabled by default")
	}
	if c.Tables == nil || c.Rates == nil || c.Gold == nil {
		t.Error("services not initialized")
	}
}

func TestWithBaseURL(t *testing.T) {
	c := NewClient(WithBaseURL("https://example.com/api"))
	defer c.Close()
	if c.baseURL.String() != "https://example.com/api" {
		t.Errorf("baseURL = %q", c.baseURL)
	}
}

func TestWithBaseURL_InvalidPreservesDefault(t *testing.T) {
	c := NewClient(WithBaseURL("://bad-url"))
	defer c.Close()
	if c.baseURL.String() != defaultBaseURL {
		t.Errorf("expected default baseURL preserved, got %q", c.baseURL)
	}
}

func TestWithUserAgent(t *testing.T) {
	c := NewClient(WithUserAgent("my-app/2.0"))
	defer c.Close()
	if c.userAgent != "my-app/2.0" {
		t.Errorf("userAgent = %q", c.userAgent)
	}
}

func TestWithHTTPClient(t *testing.T) {
	custom := &http.Client{Timeout: time.Second}
	c := NewClient(WithHTTPClient(custom))
	defer c.Close()
	if c.httpClient != custom {
		t.Error("httpClient not set")
	}
}

func TestWithRateLimit_Enable(t *testing.T) {
	c := NewClient(WithRateLimit(time.Millisecond))
	defer c.Close()
	if c.rateLimiter == nil {
		t.Error("rate limiter not enabled")
	}
}

func TestWithRateLimit_DisableOverridesEarlier(t *testing.T) {
	c := NewClient(WithRateLimit(time.Millisecond), WithRateLimit(0))
	defer c.Close()
	if c.rateLimiter != nil {
		t.Error("rate limiter should be disabled")
	}
}

func TestNewRequest_FormatJSONAndPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cenyzlota") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("format") != "json" {
			t.Errorf("missing format=json, got %q", r.URL.RawQuery)
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("Accept header missing, got %q", r.Header.Get("Accept"))
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent header missing")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Gold.Current(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDo_RetryOn5xxThenSucceeds(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n < 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv,
		WithHTTPClient(&http.Client{Timeout: 5 * time.Second}))

	price, err := c.Gold.Current(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if price.Price != 546.29 {
		t.Errorf("price = %v, want 546.29", price.Price)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("expected 2 calls (1 fail + 1 retry), got %d", got)
	}
}

func TestDo_RetryOn5xxExhausted(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	_, err := c.Gold.Current(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrServerError) {
		t.Errorf("expected ErrServerError, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != maxServerRetries {
		t.Errorf("expected %d calls, got %d", maxServerRetries, got)
	}
}

func TestDo_Retry429HonorsRetryAfter(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	if _, err := c.Gold.Current(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("expected 2 calls, got %d", got)
	}
}

func TestDo_ContextCanceledDuringRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := c.Gold.Current(ctx)
	if err == nil {
		t.Fatal("expected error from context cancellation")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Errorf("expected context error, got %v", err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		in   string
		want time.Duration
	}{
		{"", time.Second},
		{"5", 5 * time.Second},
		{"abc", time.Second},
		{"0", 0},
	}
	for _, tt := range tests {
		got := parseRetryAfter(tt.in)
		if got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
