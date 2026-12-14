package nbp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRates_Current_TableA(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/rates/A/EUR") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"table": "A", "currency": "euro", "code": "EUR",
			"rates": [{"no":"088/A/NBP/2026","effectiveDate":"2026-05-08","mid":4.2284}]
		}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cr, err := c.Rates.Current(context.Background(), TableA, "EUR")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cr.Code != "EUR" || cr.Currency != "euro" {
		t.Errorf("metadata wrong: %+v", cr)
	}
	if len(cr.Quotations) != 1 || cr.Quotations[0].Mid != 4.2284 {
		t.Errorf("quotations wrong: %+v", cr.Quotations)
	}
}

func TestRates_ArchivalCountryAndSymbol(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"table": "A", "country": "USA", "symbol": "787", "code": "USD",
			"rates": [{"no":"1/A/NBP/2002","effectiveDate":"2002-01-02","mid":3.9480}]
		}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cr, err := c.Rates.Current(context.Background(), TableA, "USD")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cr.Country != "USA" || cr.Symbol != "787" || cr.Code != "USD" {
		t.Errorf("archival metadata not parsed: %+v", cr)
	}
	if cr.Currency != "" {
		t.Errorf("Currency should be empty for archival response, got %q", cr.Currency)
	}
	if len(cr.Quotations) != 1 || cr.Quotations[0].Mid != 3.9480 {
		t.Errorf("quotations wrong: %+v", cr.Quotations)
	}
}

func TestRates_Current_TableC_HasBidAsk(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"table": "C", "currency": "dolar amerykański", "code": "USD",
			"rates": [{"no":"088/C/NBP/2026","effectiveDate":"2026-05-08","bid":3.555,"ask":3.6268}]
		}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	cr, err := c.Rates.Current(context.Background(), TableC, "USD")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cr.Quotations[0].Bid != 3.555 || cr.Quotations[0].Ask != 3.6268 {
		t.Errorf("bid/ask wrong: %+v", cr.Quotations[0])
	}
}

func TestRates_Today(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/rates/A/EUR/today") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"table":"A","currency":"euro","code":"EUR","rates":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Rates.Today(context.Background(), TableA, "EUR"); err != nil {
		t.Fatal(err)
	}
}

func TestRates_OnDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/rates/A/EUR/2026-01-15") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"table":"A","currency":"euro","code":"EUR","rates":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	d := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	if _, err := c.Rates.OnDate(context.Background(), TableA, "EUR", d); err != nil {
		t.Fatal(err)
	}
}

func TestRates_Last(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/rates/A/EUR/last/5") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"table":"A","currency":"euro","code":"EUR","rates":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Rates.Last(context.Background(), TableA, "EUR", 5); err != nil {
		t.Fatal(err)
	}
}

func TestRates_Range(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "/exchangerates/rates/A/EUR/2026-01-01/2026-01-31"
		if !strings.HasSuffix(r.URL.Path, want) {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"table":"A","currency":"euro","code":"EUR","rates":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	if _, err := c.Rates.Range(context.Background(), TableA, "EUR", from, to); err != nil {
		t.Fatal(err)
	}
}

func TestRates_NormalizesCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/EUR") {
			t.Errorf("expected uppercase EUR in path, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"table":"A","currency":"euro","code":"EUR","rates":[]}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Rates.Current(context.Background(), TableA, " eur "); err != nil {
		t.Fatal(err)
	}
}

func TestRates_EmptyCode(t *testing.T) {
	c := NewClient()
	defer c.Close()
	for _, code := range []string{"", "  ", "\t"} {
		if _, err := c.Rates.Current(context.Background(), TableA, code); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("Current(code=%q) expected ErrInvalidArgument, got %v", code, err)
		}
	}
}

func TestRates_InvalidCodeFormat(t *testing.T) {
	c := NewClient()
	defer c.Close()
	for _, code := range []string{"EURO", "US", "E1R", "U/D", "€€€"} {
		if _, err := c.Rates.Current(context.Background(), TableA, code); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("Current(code=%q) expected ErrInvalidArgument, got %v", code, err)
		}
	}
}

func TestRates_LastOutOfRange(t *testing.T) {
	c := NewClient()
	defer c.Close()
	if _, err := c.Rates.Last(context.Background(), TableA, "EUR", 0); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
	if _, err := c.Rates.Last(context.Background(), TableA, "EUR", MaxLastN+1); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestRates_RangeReversed(t *testing.T) {
	c := NewClient()
	defer c.Close()
	from := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := c.Rates.Range(context.Background(), TableA, "EUR", from, to)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
}
