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

func TestGold_Current(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cenyzlota") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	g, err := c.Gold.Current(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Date != "2026-05-08" || g.Price != 546.29 {
		t.Errorf("unexpected: %+v", g)
	}
}

func TestGold_Today(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cenyzlota/today") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-05-08","cena":546.29}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Gold.Today(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestGold_OnDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cenyzlota/2026-04-01") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"data":"2026-04-01","cena":520.00}]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	g, err := c.Gold.OnDate(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if g.Price != 520.00 {
		t.Errorf("price = %v", g.Price)
	}
}

func TestGold_Last(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cenyzlota/last/3") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"data":"2026-05-06","cena":533.41},
			{"data":"2026-05-07","cena":544.00},
			{"data":"2026-05-08","cena":546.29}
		]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	prices, err := c.Gold.Last(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(prices) != 3 {
		t.Errorf("expected 3, got %d", len(prices))
	}
}

func TestGold_LastOutOfRange(t *testing.T) {
	c := NewClient()
	defer c.Close()
	if _, err := c.Gold.Last(context.Background(), 0); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
	if _, err := c.Gold.Last(context.Background(), MaxLastN+1); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestGold_Range(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cenyzlota/2026-01-01/2026-01-31") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	if _, err := c.Gold.Range(context.Background(), from, to); err != nil {
		t.Fatal(err)
	}
}

func TestGold_RangeReversed(t *testing.T) {
	c := NewClient()
	defer c.Close()
	from := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := c.Gold.Range(context.Background(), from, to)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestGold_EmptyResponseReturnsErrNoData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Gold.Current(context.Background())
	if !errors.Is(err, ErrNoData) {
		t.Errorf("expected ErrNoData, got %v", err)
	}
}
