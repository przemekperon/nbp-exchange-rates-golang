// Error-handling demonstrates how to distinguish NBP error conditions:
// no-data (weekend/holiday) vs bad-request (range > 93 days) vs other.
//
// Run with: go run ./examples/error-handling
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	nbp "github.com/przemekperon/nbp-exchange-rates-golang"
)

func main() {
	client := nbp.NewClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1) Asking for a Sunday — NBP did not publish.
	sunday := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	if _, err := client.Tables.OnDate(ctx, nbp.TableA, sunday); err != nil {
		report("OnDate(Sunday)", err)
	}

	// 2) Range > 93 days — NBP enforces the limit.
	longFrom := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	longTo := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	if _, err := client.Tables.Range(ctx, nbp.TableA, longFrom, longTo); err != nil {
		report("Range(>93d)", err)
	}

	// 3) Unknown currency — NBP returns 404 with "Brak danych".
	if _, err := client.Rates.Current(ctx, nbp.TableA, "XYZ"); err != nil {
		report("Rates.Current(XYZ)", err)
	}

	// 4) Local validation — the SDK rejects bad input before sending.
	if _, err := client.Tables.Last(ctx, nbp.TableA, 9999); err != nil {
		report("Tables.Last(9999)", err)
	}
}

func report(name string, err error) {
	switch {
	case errors.Is(err, nbp.ErrNoData):
		fmt.Printf("[%s] no data — weekend/holiday or unknown currency\n", name)
	case errors.Is(err, nbp.ErrBadRequest):
		fmt.Printf("[%s] bad request — server rejected the parameters\n", name)
	case errors.Is(err, nbp.ErrInvalidArgument):
		fmt.Printf("[%s] invalid argument — caught locally before the request\n", name)
	default:
		var apiErr *nbp.ErrorResponse
		if errors.As(err, &apiErr) {
			fmt.Printf("[%s] API error %d: %s\n", name, apiErr.StatusCode, apiErr.Message)
		} else {
			fmt.Printf("[%s] %v\n", name, err)
		}
	}
}
