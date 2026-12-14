package nbp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL     = "https://api.nbp.pl/api"
	defaultUserAgent   = "nbp-exchange-rates-golang"
	defaultHTTPTimeout = 30 * time.Second

	// defaultRateLimit is disabled by default. NBP does not document any
	// per-IP rate limits and does not return X-RateLimit-* headers, so the
	// SDK leaves pacing off. Callers who want to be extra polite can opt in
	// via [WithRateLimit].
	defaultRateLimit  = 0
	maxRetryAfterWait = 60 * time.Second
	maxServerRetries  = 3
	initialRetryWait  = 500 * time.Millisecond

	dateFormat = "2006-01-02"
)

// Client manages communication with the NBP Web API.
//
// A Client is safe for concurrent use across goroutines once it has been
// constructed by [NewClient]. The provided service fields ([Client.Tables],
// [Client.Rates], [Client.Gold]) may be invoked from multiple goroutines
// simultaneously; requests are serialized only by the optional rate limiter.
//
// [Client.Close] is NOT safe to call concurrently with other Client methods.
// It should only be called when no requests are in flight, typically via
// `defer client.Close()` after construction.
type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	userAgent  string

	rateLimiter *rateLimiter

	// Tables provides access to full exchange-rate tables (A/B/C).
	// See [TablesService].
	Tables *TablesService
	// Rates provides access to single-currency exchange rates.
	// See [RatesService].
	Rates *RatesService
	// Gold provides access to NBP gold-price quotations.
	// See [GoldService].
	Gold *GoldService
}

// Option is a functional option for configuring the [Client]. Options are
// applied in order by [NewClient]; later options can override earlier ones.
// Built-in options include [WithBaseURL], [WithHTTPClient], [WithUserAgent]
// and [WithRateLimit].
type Option func(*Client)

// WithBaseURL sets a custom base URL for the API and returns an [Option] that
// can be passed to [NewClient]. This is most commonly used to point the
// [Client] at a mock server during tests; production code should rely on the
// default URL ("https://api.nbp.pl/api").
//
// If baseURL fails to parse, the existing default is preserved.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		u, err := url.Parse(baseURL)
		if err == nil {
			c.baseURL = u
		}
	}
}

// WithHTTPClient sets a custom *http.Client used by the [Client] for all
// outbound requests, and returns an [Option] for [NewClient]. Use this to
// inject custom transports (e.g. for tracing or proxying) or to override the
// default 30-second timeout.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithUserAgent sets a custom User-Agent header sent with every request and
// returns an [Option] for [NewClient]. The default is
// "nbp-exchange-rates-golang"; setting a project-specific value (e.g.
// "my-app/1.0") helps NBP operators identify traffic from your integration.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		c.userAgent = userAgent
	}
}

// WithRateLimit sets the minimum interval between API requests issued by the
// [Client] and returns an [Option] for [NewClient]. The default is 0 (no
// pacing) since NBP does not publish a rate limit. Pass any positive duration
// to enable client-side pacing; pass 0 (or a non-positive duration) to
// disable it.
func WithRateLimit(interval time.Duration) Option {
	return func(c *Client) {
		c.rateLimiter = nil
		if interval > 0 {
			c.rateLimiter = &rateLimiter{interval: interval}
		}
	}
}

// rateLimiter spaces out requests by at least interval. The first request is
// sent immediately; subsequent requests wait for their slot. Waiting honors
// context cancellation.
type rateLimiter struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
}

func (l *rateLimiter) wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		l.mu.Lock()
		now := time.Now()
		if !now.Before(l.next) {
			if err := ctx.Err(); err != nil {
				l.mu.Unlock()
				return err
			}
			l.next = now.Add(l.interval)
			l.mu.Unlock()
			return nil
		}
		wait := l.next.Sub(now)
		l.mu.Unlock()

		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
			timer.Stop()
			// Re-check context and the slot: another waiter may have taken it.
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
}

// NewClient creates a new NBP Web API client.
//
// The NBP Web API is fully public — no API key, OAuth token, or other
// credential is required. The client is therefore constructed without any
// secret arguments.
//
// Defaults applied before opts run:
//   - base URL:     https://api.nbp.pl/api (override with [WithBaseURL])
//   - HTTP timeout: 30 seconds             (override with [WithHTTPClient])
//   - User-Agent:   "nbp-exchange-rates-golang" (override with [WithUserAgent])
//   - rate limit:   disabled                (override with [WithRateLimit])
//
// Each opt is applied in order and may override any default. The returned
// [Client] is ready for concurrent use; call [Client.Close] when done to
// release the optional rate-limiter state.
func NewClient(opts ...Option) *Client {
	baseURL, _ := url.Parse(defaultBaseURL)

	c := &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: defaultHTTPTimeout},
		userAgent:  defaultUserAgent,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.Tables = &TablesService{client: c}
	c.Rates = &RatesService{client: c}
	c.Gold = &GoldService{client: c}

	return c
}

// Close releases resources associated with the Client.
// It disables the internal rate limiter if one was enabled. After Close,
// the Client should not be used.
func (c *Client) Close() {
	c.rateLimiter = nil
}

// newRequest creates an API request. Path is joined with the base URL; the
// SDK always asks for JSON via the format query parameter.
func (c *Client) newRequest(ctx context.Context, method, path string) (*http.Request, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	u := *c.baseURL
	u.Path = strings.TrimSuffix(u.Path, "/") + path
	u.RawQuery = "format=json"

	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	return req, nil
}

// do sends an API request and decodes the JSON response into v.
// It applies optional rate limiting, handles HTTP 429 responses with a single
// Retry-After-aware retry, and retries server errors (5xx) with exponential
// backoff (max 3 attempts).
func (c *Client) do(req *http.Request, v interface{}) error {
	resp, err := c.executeWithRetry(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if err := checkResponse(resp); err != nil {
		return err
	}

	if v != nil {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("nbp: %s %s: failed to read response body: %w",
				req.Method, req.URL.Path, err)
		}
		if err := json.Unmarshal(data, v); err != nil {
			return fmt.Errorf("nbp: %s %s: failed to decode response: %w",
				req.Method, req.URL.Path, err)
		}
	}

	return nil
}

// executeWithRetry performs the HTTP request with retry logic for 429 and 5xx.
// Every attempt, including retries, goes through the optional rate limiter.
func (c *Client) executeWithRetry(req *http.Request) (*http.Response, error) {
	resp, err := c.doHTTP(req)
	if err != nil {
		return nil, fmt.Errorf("nbp: %s %s: request failed: %w",
			req.Method, req.URL.Path, err)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		wait := parseRetryAfter(resp.Header.Get("Retry-After"))
		if wait > maxRetryAfterWait {
			wait = maxRetryAfterWait
		}

		select {
		case <-time.After(wait):
		case <-req.Context().Done():
			_ = resp.Body.Close()
			return nil, req.Context().Err()
		}

		_ = resp.Body.Close()
		resp, err = c.doHTTP(req)
		if err != nil {
			return nil, fmt.Errorf("nbp: %s %s: retry request failed: %w",
				req.Method, req.URL.Path, err)
		}
	}

	if resp.StatusCode >= 500 {
		wait := initialRetryWait
		for attempt := 1; attempt < maxServerRetries; attempt++ {
			select {
			case <-time.After(wait):
			case <-req.Context().Done():
				_ = resp.Body.Close()
				return nil, req.Context().Err()
			}

			_ = resp.Body.Close()
			resp, err = c.doHTTP(req)
			if err != nil {
				return nil, fmt.Errorf("nbp: %s %s: retry request failed (attempt %d): %w",
					req.Method, req.URL.Path, attempt+1, err)
			}

			if resp.StatusCode < 500 {
				break
			}

			wait *= 2
		}
	}

	return resp, nil
}

func (c *Client) doHTTP(req *http.Request) (*http.Response, error) {
	if c.rateLimiter != nil {
		if err := c.rateLimiter.wait(req.Context()); err != nil {
			return nil, err
		}
	}
	return c.httpClient.Do(req)
}

// parseRetryAfter parses the Retry-After header value into a duration. It
// accepts both delay-seconds and HTTP-date forms (RFC 9110) and caps the
// result at [maxRetryAfterWait].
func parseRetryAfter(val string) time.Duration {
	val = strings.TrimSpace(val)
	if val == "" {
		return time.Second
	}

	if isIntegerLiteral(val) {
		seconds, err := strconv.ParseInt(val, 10, 64)
		switch {
		case err == nil:
			if seconds <= 0 {
				return 0
			}
			if seconds > int64(maxRetryAfterWait/time.Second) {
				return maxRetryAfterWait
			}
			return time.Duration(seconds) * time.Second
		case strings.HasPrefix(val, "-"):
			return 0
		default:
			return maxRetryAfterWait
		}
	}

	if t, err := http.ParseTime(val); err == nil {
		wait := time.Until(t)
		if wait <= 0 {
			return 0
		}
		if wait > maxRetryAfterWait {
			return maxRetryAfterWait
		}
		return wait
	}

	return time.Second
}

func isIntegerLiteral(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
