// Gold demonstrates fetching the latest gold price and a 30-day history.
//
// Run with: go run ./examples/gold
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

	current, err := client.Gold.Current(ctx)
	if err != nil {
		log.Fatalf("Gold.Current: %v", err)
	}
	fmt.Printf("Current gold price: %.2f PLN/g (%s)\n\n", current.Price, current.Date)

	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)
	prices, err := client.Gold.Range(ctx, from, to)
	if err != nil {
		log.Fatalf("Gold.Range: %v", err)
	}

	if len(prices) == 0 {
		fmt.Println("No quotations in the requested range.")
		return
	}

	var minP, maxP float64 = prices[0].Price, prices[0].Price
	for _, p := range prices {
		if p.Price < minP {
			minP = p.Price
		}
		if p.Price > maxP {
			maxP = p.Price
		}
	}
	fmt.Printf("Last 30 days: %d quotations, min %.2f PLN/g, max %.2f PLN/g\n",
		len(prices), minP, maxP)
}
