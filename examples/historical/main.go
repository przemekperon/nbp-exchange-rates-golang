// Historical demonstrates fetching a date-range of EUR quotations and the
// last 5 USD quotations from table A.
//
// Run with: go run ./examples/historical
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	nbp "github.com/przemekperon/nbp-exchange-rates-golang"
)

func main() {
	client := nbp.NewClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	to := time.Now().UTC()
	from := to.AddDate(0, 0, -14)

	eur, err := client.Rates.Range(ctx, nbp.TableA, "EUR", from, to)
	if err != nil {
		log.Fatalf("Rates.Range(EUR): %v", err)
	}
	fmt.Printf("EUR quotations between %s and %s:\n",
		nbp.FormatDate(from), nbp.FormatDate(to))
	for _, q := range eur.Quotations {
		fmt.Printf("  %s: %.4f\n", q.EffectiveDate, q.Mid)
	}

	usd, err := client.Rates.Last(ctx, nbp.TableA, "USD", 5)
	if err != nil {
		log.Fatalf("Rates.Last(USD, 5): %v", err)
	}
	fmt.Printf("\nLast 5 USD quotations:\n")
	for _, q := range usd.Quotations {
		fmt.Printf("  %s: %.4f\n", q.EffectiveDate, q.Mid)
	}
}
