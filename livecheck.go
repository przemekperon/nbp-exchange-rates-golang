//go:build ignore

// Live verification of the NBP Web API. Invoke with:
//
//	go run livecheck.go
//
// Performs only GET requests against the public NBP API; no credentials
// required. Set NBP_BASE_URL to override the default base URL (e.g. for a
// staging environment).
//
// Excluded from normal builds via the //go:build ignore tag.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	nbp "github.com/przemekperon/nbp-exchange-rates-golang"
)

var passed, failed int

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	opts := []nbp.Option{nbp.WithUserAgent("nbp-exchange-rates-golang-live-verify/0.1")}
	if base := os.Getenv("NBP_BASE_URL"); base != "" {
		opts = append(opts, nbp.WithBaseURL(base))
	}

	client := nbp.NewClient(opts...)
	defer client.Close()

	fmt.Println("== Step 1: Tables.Current(A) ==")
	check("Tables.Current(A)", func() error {
		tab, err := client.Tables.Current(ctx, nbp.TableA)
		if err != nil {
			return err
		}
		fmt.Printf("  no=%s effective=%s currencies=%d\n",
			tab.No, tab.EffectiveDate, len(tab.Rates))
		for i, r := range tab.Rates {
			if i >= 3 {
				break
			}
			fmt.Printf("    %s (%s): %.4f\n", r.Code, r.Currency, r.Mid)
		}
		return nil
	})

	fmt.Println("\n== Step 2: Tables.Current(B) ==")
	check("Tables.Current(B)", func() error {
		tab, err := client.Tables.Current(ctx, nbp.TableB)
		if err != nil {
			return err
		}
		fmt.Printf("  no=%s effective=%s currencies=%d\n",
			tab.No, tab.EffectiveDate, len(tab.Rates))
		return nil
	})

	fmt.Println("\n== Step 3: Tables.Current(C) — bid/ask + tradingDate ==")
	check("Tables.Current(C)", func() error {
		tab, err := client.Tables.Current(ctx, nbp.TableC)
		if err != nil {
			return err
		}
		fmt.Printf("  no=%s effective=%s trading=%s currencies=%d\n",
			tab.No, tab.EffectiveDate, tab.TradingDate, len(tab.Rates))
		for i, r := range tab.Rates {
			if i >= 3 {
				break
			}
			fmt.Printf("    %s: bid=%.4f ask=%.4f\n", r.Code, r.Bid, r.Ask)
		}
		return nil
	})

	fmt.Println("\n== Step 4: Tables.Last(A, 3) ==")
	check("Tables.Last(A, 3)", func() error {
		tabs, err := client.Tables.Last(ctx, nbp.TableA, 3)
		if err != nil {
			return err
		}
		for _, t := range tabs {
			fmt.Printf("  %s %s\n", t.EffectiveDate, t.No)
		}
		return nil
	})

	fmt.Println("\n== Step 5: Rates.Current(A, EUR) ==")
	check("Rates.Current(A, EUR)", func() error {
		r, err := client.Rates.Current(ctx, nbp.TableA, "EUR")
		if err != nil {
			return err
		}
		for _, q := range r.Quotations {
			fmt.Printf("  %s %s mid=%.4f\n", q.EffectiveDate, q.No, q.Mid)
		}
		return nil
	})

	fmt.Println("\n== Step 6: Rates.Current(C, USD) — bid/ask ==")
	check("Rates.Current(C, USD)", func() error {
		r, err := client.Rates.Current(ctx, nbp.TableC, "USD")
		if err != nil {
			return err
		}
		for _, q := range r.Quotations {
			fmt.Printf("  %s %s bid=%.4f ask=%.4f\n",
				q.EffectiveDate, q.No, q.Bid, q.Ask)
		}
		return nil
	})

	fmt.Println("\n== Step 7: Rates.Last(A, USD, 5) ==")
	check("Rates.Last(A, USD, 5)", func() error {
		r, err := client.Rates.Last(ctx, nbp.TableA, "USD", 5)
		if err != nil {
			return err
		}
		fmt.Printf("  table=%s code=%s entries=%d\n", r.Table, r.Code, len(r.Quotations))
		for _, q := range r.Quotations {
			fmt.Printf("    %s mid=%.4f\n", q.EffectiveDate, q.Mid)
		}
		return nil
	})

	fmt.Println("\n== Step 8: Rates.Range(A, EUR, 7 days) ==")
	check("Rates.Range(A, EUR, 7 days)", func() error {
		to := time.Now().UTC()
		from := to.AddDate(0, 0, -7)
		r, err := client.Rates.Range(ctx, nbp.TableA, "EUR", from, to)
		if err != nil {
			return err
		}
		fmt.Printf("  %d quotations between %s and %s\n",
			len(r.Quotations), nbp.FormatDate(from), nbp.FormatDate(to))
		return nil
	})

	fmt.Println("\n== Step 9: Gold.Current ==")
	check("Gold.Current", func() error {
		g, err := client.Gold.Current(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("  %s: %.2f PLN/g\n", g.Date, g.Price)
		return nil
	})

	fmt.Println("\n== Step 10: Gold.Last(5) ==")
	check("Gold.Last(5)", func() error {
		prices, err := client.Gold.Last(ctx, 5)
		if err != nil {
			return err
		}
		for _, p := range prices {
			fmt.Printf("  %s: %.2f\n", p.Date, p.Price)
		}
		return nil
	})

	fmt.Println("\n== Step 11: Gold.Range(7 days) ==")
	check("Gold.Range(7 days)", func() error {
		to := time.Now().UTC()
		from := to.AddDate(0, 0, -7)
		prices, err := client.Gold.Range(ctx, from, to)
		if err != nil {
			return err
		}
		fmt.Printf("  %d quotations\n", len(prices))
		return nil
	})

	fmt.Println("\n== Step 12: weekend → ErrNoData ==")
	checkErr := func(name string, want error, fn func() error) {
		err := fn()
		if errors.Is(err, want) {
			passed++
			fmt.Printf("  ✓ %s OK (got %v)\n", name, want)
			return
		}
		failed++
		fmt.Printf("  ✗ %s FAILED: expected %v, got %v\n", name, want, err)
	}
	checkErr("OnDate(weekend)=ErrNoData", nbp.ErrNoData, func() error {
		// 2025-01-05 was a Sunday.
		_, err := client.Tables.OnDate(ctx, nbp.TableA,
			time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC))
		return err
	})

	fmt.Println("\n== Step 13: range > 93 days → ErrBadRequest ==")
	checkErr("Range(>93d)=ErrBadRequest", nbp.ErrBadRequest, func() error {
		from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
		_, err := client.Tables.Range(ctx, nbp.TableA, from, to)
		return err
	})

	fmt.Println("\n== Step 14: unknown currency → ErrNoData ==")
	checkErr("Rates.Current(A, XYZ)=ErrNoData", nbp.ErrNoData, func() error {
		_, err := client.Rates.Current(ctx, nbp.TableA, "XYZ")
		return err
	})

	fmt.Printf("\n=== Summary: %d passed, %d failed ===\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func check(name string, fn func() error) {
	if err := fn(); err != nil {
		failed++
		fmt.Printf("  ✗ %s FAILED: %v\n", name, err)
		return
	}
	passed++
	fmt.Printf("  ✓ %s OK\n", name)
}
