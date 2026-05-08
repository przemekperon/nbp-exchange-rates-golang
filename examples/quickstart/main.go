// Quickstart demonstrates fetching the latest exchange-rate table A and the
// current gold price from the public NBP Web API.
//
// Run with: go run ./examples/quickstart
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

	tab, err := client.Tables.Current(ctx, nbp.TableA)
	if err != nil {
		log.Fatalf("Tables.Current(A): %v", err)
	}
	fmt.Printf("Table %s effective %s — %d currencies\n",
		tab.Table, tab.EffectiveDate, len(tab.Rates))
	for i, r := range tab.Rates {
		if i >= 5 {
			fmt.Printf("  ... and %d more\n", len(tab.Rates)-5)
			break
		}
		fmt.Printf("  %s (%s): %.4f\n", r.Code, r.Currency, r.Mid)
	}

	gold, err := client.Gold.Current(ctx)
	if err != nil {
		log.Fatalf("Gold.Current: %v", err)
	}
	fmt.Printf("\nGold on %s: %.2f PLN/g\n", gold.Date, gold.Price)
}
