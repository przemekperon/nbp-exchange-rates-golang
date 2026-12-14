package nbp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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

func TestWithHTTPClient_NilIgnored(t *testing.T) {
	c := NewClient(WithHTTPClient(nil))
	defer c.Close()
	if c.httpClient == nil {
		t.Error("nil http.Client should not replace the default client")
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

func TestWithRateLimit_FirstRequestImmediateAndContextAware(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithRateLimit(150*time.Millisecond))

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := c.Gold.Current(ctx); err != nil {
		t.Fatalf("first request should not wait for rate limiter: %v", err)
	}

	c.rateLimiter.mu.Lock()
	nextAfterFirst := c.rateLimiter.next
	c.rateLimiter.mu.Unlock()

	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel2()
	_, err := c.Gold.Current(ctx2)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded while waiting for rate limit, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected 1 request (second canceled before sending), got %d", got)
	}

	c.rateLimiter.mu.Lock()
	nextAfterCancel := c.rateLimiter.next
	c.rateLimiter.mu.Unlock()
	if !nextAfterCancel.Equal(nextAfterFirst) {
		t.Errorf("canceled wait advanced reservation: next changed from %v to %v",
			nextAfterFirst, nextAfterCancel)
	}

	ctx3, cancel3 := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel3()
	if _, err := c.Gold.Current(ctx3); err != nil {
		t.Fatalf("healthy request after cancellation failed: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("expected 2 requests, got %d", got)
	}
}

func TestWithRateLimit_PreCanceledRequestDoesNotConsumeSlot(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithRateLimit(200*time.Millisecond))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.Gold.Current(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Errorf("canceled request should not reach server, got %d calls", got)
	}

	c.rateLimiter.mu.Lock()
	next := c.rateLimiter.next
	c.rateLimiter.mu.Unlock()
	if !next.IsZero() {
		t.Errorf("canceled request consumed a rate-limit slot: next = %v", next)
	}

	// A valid request on a fresh limiter must not wait for the canceled slot.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel2()
	if _, err := c.Gold.Current(ctx2); err != nil {
		t.Fatalf("valid request after pre-canceled call failed: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected 1 call, got %d", got)
	}
}

func TestWithRateLimit_ConcurrentWaitersAreSpaced(t *testing.T) {
	const (
		n        = 3
		interval = 30 * time.Millisecond
	)
	l := &rateLimiter{interval: interval}
	start := time.Now()
	ready := make(chan struct{})
	errs := make(chan error, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ready
			if err := l.wait(context.Background()); err != nil {
				errs <- err
			}
		}()
	}

	close(ready)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("unexpected wait error: %v", err)
	}

	// One immediate grant plus (n-1) spaced slots.
	minElapsed := time.Duration(n-1)*interval - 5*time.Millisecond
	if elapsed := time.Since(start); elapsed < minElapsed {
		t.Errorf("waiters released too early: elapsed %v, want >= %v", elapsed, minElapsed)
	}
}

func TestWithRateLimit_RetryRespectsLimit(t *testing.T) {
	const interval = 100 * time.Millisecond
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithRateLimit(interval))
	start := time.Now()
	if _, err := c.Gold.Current(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed < interval-10*time.Millisecond {
		t.Errorf("retry bypassed rate limiter: elapsed %v, want >= %v",
			elapsed, interval-10*time.Millisecond)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("expected 2 calls, got %d", got)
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
		{" 5 ", 5 * time.Second},
		{"abc", time.Second},
		{"0", 0},
		{"-5", 0},
		{"60", maxRetryAfterWait},
		{"9223372037", maxRetryAfterWait},
		{"999999999999999999999999999999", maxRetryAfterWait},
		{"999999999999999999999999ms", time.Second},
	}
	for _, tt := range tests {
		got := parseRetryAfter(tt.in)
		if got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}

	future := time.Now().UTC().Add(30 * time.Second).Format(http.TimeFormat)
	if got := parseRetryAfter(future); got <= 0 || got > 30*time.Second {
		t.Errorf("parseRetryAfter(HTTP date %q) = %v, want in (0, 30s]", future, got)
	}

	past := time.Now().UTC().Add(-time.Minute).Format(http.TimeFormat)
	if got := parseRetryAfter(past); got != 0 {
		t.Errorf("parseRetryAfter(past HTTP date %q) = %v, want 0", past, got)
	}

	farFuture := time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC).Format(http.TimeFormat)
	if got := parseRetryAfter(farFuture); got != maxRetryAfterWait {
		t.Errorf("parseRetryAfter(far HTTP date %q) = %v, want %v", farFuture, got, maxRetryAfterWait)
	}
}
