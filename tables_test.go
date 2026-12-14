package nbp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTables_Current(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/tables/A") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"table": "A",
			"no": "088/A/NBP/2026",
			"effectiveDate": "2026-05-08",
			"rates": [
				{"currency": "euro", "code": "EUR", "mid": 4.2284},
				{"currency": "dolar amerykański", "code": "USD", "mid": 3.5947}
			]
		}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	tab, err := c.Tables.Current(context.Background(), TableA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.Table != "A" || tab.EffectiveDate != "2026-05-08" {
		t.Errorf("unexpected table: %+v", tab)
	}
	if len(tab.Rates) != 2 {
		t.Fatalf("expected 2 rates, got %d", len(tab.Rates))
	}
	if tab.Rates[0].Code != "EUR" || tab.Rates[0].Mid != 4.2284 {
		t.Errorf("unexpected rate[0]: %+v", tab.Rates[0])
	}
}

func TestTables_ArchivalCountryAndSymbol(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"table": "A",
			"no": "1/A/NBP/2002",
			"effectiveDate": "2002-01-02",
			"rates": [
				{"country": "Australia", "symbol": "781", "code": "AUD", "mid": 2.0227}
			]
		}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	tab, err := c.Tables.Current(context.Background(), TableA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := tab.Rates[0]
	if r.Country != "Australia" || r.Symbol != "781" || r.Code != "AUD" {
		t.Errorf("archival fields not parsed: %+v", r)
	}
	if r.Currency != "" {
		t.Errorf("Currency should be empty for archival response, got %q", r.Currency)
	}
}

func TestTables_Current_TableC_HasBidAsk(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"table": "C", "no": "088/C/NBP/2026",
			"tradingDate": "2026-05-07",
			"effectiveDate": "2026-05-08",
			"rates": [
				{"currency": "dolar amerykański", "code": "USD", "bid": 3.5550, "ask": 3.6268}
			]
		}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	tab, err := c.Tables.Current(context.Background(), TableC)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.TradingDate != "2026-05-07" {
		t.Errorf("TradingDate = %q", tab.TradingDate)
	}
	if tab.Rates[0].Bid != 3.5550 || tab.Rates[0].Ask != 3.6268 {
		t.Errorf("bid/ask not parsed: %+v", tab.Rates[0])
	}
	if tab.Rates[0].Mid != 0 {
		t.Errorf("Mid should be 0 for table C, got %v", tab.Rates[0].Mid)
	}
}

func TestTables_Today(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/tables/A/today") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"table":"A","no":"X","effectiveDate":"2026-05-08","rates":[]}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Tables.Today(context.Background(), TableA); err != nil {
		t.Fatal(err)
	}
}

func TestTables_OnDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/tables/A/2026-01-15") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"table":"A","no":"X","effectiveDate":"2026-01-15","rates":[]}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	d := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	tab, err := c.Tables.OnDate(context.Background(), TableA, d)
	if err != nil {
		t.Fatal(err)
	}
	if tab.EffectiveDate != "2026-01-15" {
		t.Errorf("got %q", tab.EffectiveDate)
	}
}

func TestTables_Last(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/tables/A/last/3") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"table":"A","no":"086/A/NBP/2026","effectiveDate":"2026-05-06","rates":[]},
			{"table":"A","no":"087/A/NBP/2026","effectiveDate":"2026-05-07","rates":[]},
			{"table":"A","no":"088/A/NBP/2026","effectiveDate":"2026-05-08","rates":[]}
		]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	tabs, err := c.Tables.Last(context.Background(), TableA, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs) != 3 {
		t.Errorf("expected 3 tables, got %d", len(tabs))
	}
}

func TestTables_Last_OutOfRange(t *testing.T) {
	c := NewClient()
	defer c.Close()
	cases := []struct {
		table TableCode
		n     int
	}{
		{TableA, 0},
		{TableA, -1},
		{TableA, MaxTableLastN + 1},
		{TableC, MaxTableLastN + 1},
		{TableB, MaxTableBLastN + 1},
		{TableCode("a"), MaxTableLastN + 1},
		{TableCode("b"), MaxTableBLastN + 1},
		{TableCode("c"), MaxTableLastN + 1},
		{TableA, 9999},
	}
	for _, tc := range cases {
		if _, err := c.Tables.Last(context.Background(), tc.table, tc.n); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("Last(%s, n=%d) expected ErrInvalidArgument, got %v", tc.table, tc.n, err)
		}
	}
}

func TestTables_Last_AllowedLimitsPerTable(t *testing.T) {
	cases := []struct {
		table TableCode
		n     int
	}{
		{TableA, MaxTableLastN},
		{TableCode("a"), MaxTableLastN},
		{TableC, MaxTableLastN},
		{TableB, MaxTableBLastN},
		{TableCode("b"), MaxTableBLastN},
	}
	for _, tc := range cases {
		tc := tc
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			want := fmt.Sprintf("/exchangerates/tables/%s/last/%d", tc.table, tc.n)
			if !strings.HasSuffix(r.URL.Path, want) {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		}))
		c := newTestClient(t, srv)
		if _, err := c.Tables.Last(context.Background(), tc.table, tc.n); err != nil {
			t.Errorf("Last(%s, n=%d) unexpected error: %v", tc.table, tc.n, err)
		}
		srv.Close()
	}
}

func TestTables_Range(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/exchangerates/tables/A/2026-01-01/2026-01-05") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	if _, err := c.Tables.Range(context.Background(), TableA, from, to); err != nil {
		t.Fatal(err)
	}
}

func TestTables_Range_Reversed(t *testing.T) {
	c := NewClient()
	defer c.Close()
	from := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := c.Tables.Range(context.Background(), TableA, from, to)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestTables_NoData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("404 NotFound - Brak danych"))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Tables.OnDate(context.Background(), TableA,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, ErrNoData) {
		t.Errorf("expected ErrNoData, got %v", err)
	}
}
