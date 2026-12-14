package nbp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckResponse_Success(t *testing.T) {
	resp := &http.Response{StatusCode: 200, Body: http.NoBody}
	if err := checkResponse(resp); err != nil {
		t.Errorf("unexpected error for 200: %v", err)
	}
}

func TestCheckResponse_NoDataMatchesErrNoData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("404 NotFound - Not Found - Brak danych"))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	_, err := c.Gold.Current(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrNoData) {
		t.Errorf("expected ErrNoData, got %v", err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("ErrNoData should not also match ErrNotFound")
	}
}

func TestCheckResponse_ArchivalNoDataVariants(t *testing.T) {
	for _, body := range []string{
		"404 NotFound - Bark danych",
		"404 NotFound - No data available",
	} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(body))
			}))
			defer srv.Close()

			c := newTestClient(t, srv)

			_, err := c.Tables.OnDate(context.Background(), TableA,
				time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC))
			if !errors.Is(err, ErrNoData) {
				t.Errorf("expected ErrNoData for out-of-archive date, got %v", err)
			}
			if errors.Is(err, ErrNotFound) {
				t.Error("ErrNoData should not also match ErrNotFound")
			}
		})
	}
}

func TestCheckResponse_GenericNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("\ufeff404 NotFound"))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	_, err := c.Gold.Current(context.Background())
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	if errors.Is(err, ErrNoData) {
		t.Error("generic 404 should not match ErrNoData")
	}

	var apiErr *ErrorResponse
	if !errors.As(err, &apiErr) {
		t.Fatal("expected *ErrorResponse")
	}
	if apiErr.Message != "404 NotFound" {
		t.Errorf("BOM not stripped: %q", apiErr.Message)
	}
}

func TestCheckResponse_BadRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("400 BadRequest - Przekroczony limit 93 dni"))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	_, err := c.Gold.Current(context.Background())
	if !errors.Is(err, ErrBadRequest) {
		t.Errorf("expected ErrBadRequest, got %v", err)
	}
}

func TestCheckResponse_RateLimitedAfterRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	_, err := c.Gold.Current(context.Background())
	if !errors.Is(err, ErrRateLimited) {
		t.Errorf("expected ErrRateLimited, got %v", err)
	}
}

func TestErrorResponse_ErrorString(t *testing.T) {
	e := &ErrorResponse{
		StatusCode: 404,
		Message:    "Brak danych",
		Method:     "GET",
		Endpoint:   "/api/cenyzlota",
	}
	got := e.Error()
	want := "nbp: GET /api/cenyzlota: API error (status 404): Brak danych"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestErrorResponse_ErrorStringWithoutContext(t *testing.T) {
	e := &ErrorResponse{StatusCode: 500, Message: "boom"}
	got := e.Error()
	want := "nbp: API error (status 500): boom"
	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestTrimErrorBody(t *testing.T) {
	cases := map[string]string{
		"\ufeff404 NotFound":  "404 NotFound",
		"  Brak danych  \n":   "Brak danych",
		"\ufeff\n  Hello\t\n": "Hello",
		"":                    "",
	}
	for in, want := range cases {
		if got := trimErrorBody(in); got != want {
			t.Errorf("trimErrorBody(%q) = %q, want %q", in, got, want)
		}
	}
}
