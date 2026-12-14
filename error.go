package nbp

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Sentinel errors mapped from NBP HTTP status codes. Use [errors.Is] to test
// for them; for full response details use [errors.As] with [*ErrorResponse].
var (
	// ErrBadRequest is returned for HTTP 400 responses — for example an
	// invalid table letter, a date range exceeding 93 days, or malformed
	// query parameters.
	ErrBadRequest = errors.New("nbp: bad request")

	// ErrNoData is returned when NBP responds 404 with a no-data body:
	// "Brak danych", the out-of-archive variant "Bark danych / No data
	// available", or an equivalent no-data message. This is a routine,
	// expected condition (weekend, public holiday, date outside the
	// archive, unknown currency) — distinct from a malformed-URL 404.
	// Callers should branch on it explicitly.
	ErrNoData = errors.New("nbp: no data for the requested date")

	// ErrNotFound is returned for HTTP 404 responses that do not match a
	// no-data body — typically a malformed date format, an unknown path,
	// or a server-side routing miss.
	ErrNotFound = errors.New("nbp: resource not found")

	// ErrRateLimited is returned for HTTP 429 responses after the built-in
	// retry has been exhausted. NBP does not publish a rate limit, so this
	// is unexpected in practice but handled defensively.
	ErrRateLimited = errors.New("nbp: rate limit exceeded")

	// ErrServerError is returned for HTTP 5xx responses after retries have
	// been exhausted.
	ErrServerError = errors.New("nbp: server error")
)

// ErrorResponse captures the details of a non-2xx HTTP response from the NBP
// API. NBP returns errors as plain text (Content-Type: text/plain) in a
// bilingual format such as
// "404 NotFound - Not Found - Brak danych", which is preserved verbatim in
// [ErrorResponse.Message].
type ErrorResponse struct {
	// Response is the original *http.Response. The body has already been
	// consumed and closed by the time the caller observes this error.
	Response *http.Response `json:"-"`
	// StatusCode is the HTTP status code (e.g. 400, 404, 500).
	StatusCode int `json:"status_code"`
	// Message is the response body verbatim (trimmed of surrounding
	// whitespace and any leading UTF-8 BOM).
	Message string `json:"message"`
	// Method is the HTTP method of the original request (GET, etc.).
	Method string `json:"-"`
	// Endpoint is the path of the original request, without the query
	// string.
	Endpoint string `json:"-"`
}

// Error implements the error interface.
func (e *ErrorResponse) Error() string {
	if e.Method != "" && e.Endpoint != "" {
		return fmt.Sprintf("nbp: %s %s: API error (status %d): %s",
			e.Method, e.Endpoint, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("nbp: API error (status %d): %s", e.StatusCode, e.Message)
}

// Is supports [errors.Is] by mapping the HTTP status code (and, for 404s, the
// response body) to the package-level sentinel errors.
func (e *ErrorResponse) Is(target error) bool {
	switch e.StatusCode {
	case http.StatusBadRequest:
		return target == ErrBadRequest
	case http.StatusNotFound:
		if isNoDataMessage(e.Message) {
			return target == ErrNoData
		}
		return target == ErrNotFound
	case http.StatusTooManyRequests:
		return target == ErrRateLimited
	}
	if e.StatusCode >= 500 {
		return target == ErrServerError
	}
	return false
}

// checkResponse converts a non-2xx *http.Response into an [*ErrorResponse].
// It reads and trims the body (NBP error bodies are short plain text,
// sometimes prefixed with a UTF-8 BOM) and uses it verbatim as the message.
func checkResponse(r *http.Response) error {
	if r.StatusCode >= 200 && r.StatusCode <= 299 {
		return nil
	}

	errResp := &ErrorResponse{
		Response:   r,
		StatusCode: r.StatusCode,
	}

	if r.Request != nil {
		errResp.Method = r.Request.Method
		errResp.Endpoint = r.Request.URL.Path
	}

	data, err := io.ReadAll(r.Body)
	if err == nil && len(data) > 0 {
		errResp.Message = trimErrorBody(string(data))
	}

	if errResp.Message == "" {
		errResp.Message = http.StatusText(r.StatusCode)
	}

	return errResp
}

// trimErrorBody strips the optional UTF-8 BOM and surrounding whitespace
// from an NBP plain-text error body.
func trimErrorBody(s string) string {
	const bom = "\ufeff"
	s = strings.TrimPrefix(s, bom)
	return strings.TrimSpace(s)
}

// isNoDataMessage reports whether the error body matches NBP's
// "Brak danych" / "Not Found - Brak danych" pattern, which signals that no
// publication exists for the requested date (rather than a routing miss).
//
// Out-of-archive dates are returned by NBP as
// "404 NotFound - Bark danych / No data available" (sic, with the upstream
// typo "Bark"), so both variants and the English phrase are recognized.
func isNoDataMessage(msg string) bool {
	return strings.Contains(msg, "Brak danych") ||
		strings.Contains(msg, "Bark danych") ||
		strings.Contains(msg, "No data available")
}
