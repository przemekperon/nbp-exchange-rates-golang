package nbp_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"time"

	nbp "github.com/przemekperon/nbp-exchange-rates-golang"
)

// newMockClient builds a Client wired to a mock httptest server. Callers must
// defer both srv.Close() and client.Close().
func newMockClient(handler http.HandlerFunc) (*nbp.Client, *httptest.Server) {
	srv := httptest.NewServer(handler)
	client := nbp.NewClient(nbp.WithBaseURL(srv.URL))
	return client, srv
}

// jsonHandler returns an http.HandlerFunc that always replies 200 OK with
// the given JSON body.
func jsonHandler(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, body)
	}
}

func ExampleNewClient() {
	client, srv := newMockClient(jsonHandler(`[{"data":"2026-05-08","cena":546.29}]`))
	defer srv.Close()
	defer client.Close()

	price, err := client.Gold.Current(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s: %.2f PLN/g\n", price.Date, price.Price)
	// Output: 2026-05-08: 546.29 PLN/g
}

func ExampleTablesService_Current() {
	body := `[{
		"table": "A", "no": "088/A/NBP/2026", "effectiveDate": "2026-05-08",
		"rates": [
			{"currency":"euro","code":"EUR","mid":4.2284},
			{"currency":"dolar amerykański","code":"USD","mid":3.5947}
		]
	}]`
	client, srv := newMockClient(jsonHandler(body))
	defer srv.Close()
	defer client.Close()

	tab, err := client.Tables.Current(context.Background(), nbp.TableA)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Table %s (%s) — %d currencies\n", tab.Table, tab.EffectiveDate, len(tab.Rates))
	for _, r := range tab.Rates {
		fmt.Printf("  %s: %.4f\n", r.Code, r.Mid)
	}
	// Output:
	// Table A (2026-05-08) — 2 currencies
	//   EUR: 4.2284
	//   USD: 3.5947
}

func ExampleTablesService_Last() {
	body := `[
		{"table":"A","no":"086/A/NBP/2026","effectiveDate":"2026-05-06","rates":[]},
		{"table":"A","no":"087/A/NBP/2026","effectiveDate":"2026-05-07","rates":[]},
		{"table":"A","no":"088/A/NBP/2026","effectiveDate":"2026-05-08","rates":[]}
	]`
	client, srv := newMockClient(jsonHandler(body))
	defer srv.Close()
	defer client.Close()

	tabs, err := client.Tables.Last(context.Background(), nbp.TableA, 3)
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range tabs {
		fmt.Println(t.EffectiveDate, t.No)
	}
	// Output:
	// 2026-05-06 086/A/NBP/2026
	// 2026-05-07 087/A/NBP/2026
	// 2026-05-08 088/A/NBP/2026
}

func ExampleRatesService_Current() {
	body := `{
		"table":"A","currency":"euro","code":"EUR",
		"rates":[{"no":"088/A/NBP/2026","effectiveDate":"2026-05-08","mid":4.2284}]
	}`
	client, srv := newMockClient(jsonHandler(body))
	defer srv.Close()
	defer client.Close()

	rates, err := client.Rates.Current(context.Background(), nbp.TableA, "EUR")
	if err != nil {
		log.Fatal(err)
	}
	q := rates.Quotations[0]
	fmt.Printf("1 %s = %.4f PLN (%s)\n", rates.Code, q.Mid, q.EffectiveDate)
	// Output: 1 EUR = 4.2284 PLN (2026-05-08)
}

func ExampleRatesService_Range() {
	body := `{
		"table":"A","currency":"euro","code":"EUR",
		"rates":[
			{"no":"001/A/NBP/2025","effectiveDate":"2025-01-02","mid":4.2668},
			{"no":"002/A/NBP/2025","effectiveDate":"2025-01-03","mid":4.2718}
		]
	}`
	client, srv := newMockClient(jsonHandler(body))
	defer srv.Close()
	defer client.Close()

	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	rates, err := client.Rates.Range(context.Background(), nbp.TableA, "EUR", from, to)
	if err != nil {
		log.Fatal(err)
	}
	for _, q := range rates.Quotations {
		fmt.Printf("%s: %.4f\n", q.EffectiveDate, q.Mid)
	}
	// Output:
	// 2025-01-02: 4.2668
	// 2025-01-03: 4.2718
}

func ExampleGoldService_Current() {
	client, srv := newMockClient(jsonHandler(`[{"data":"2026-05-08","cena":546.29}]`))
	defer srv.Close()
	defer client.Close()

	price, err := client.Gold.Current(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Gold on %s: %.2f PLN/g\n", price.Date, price.Price)
	// Output: Gold on 2026-05-08: 546.29 PLN/g
}

func Example_errorHandlingNoData() {
	handler := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, "404 NotFound - Not Found - Brak danych")
	}
	client, srv := newMockClient(handler)
	defer srv.Close()
	defer client.Close()

	weekend := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC) // Sunday
	_, err := client.Tables.OnDate(context.Background(), nbp.TableA, weekend)

	switch {
	case errors.Is(err, nbp.ErrNoData):
		fmt.Println("no data — likely weekend or holiday")
	case errors.Is(err, nbp.ErrBadRequest):
		fmt.Println("bad request")
	case err != nil:
		var apiErr *nbp.ErrorResponse
		if errors.As(err, &apiErr) {
			fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
		}
	}
	// Output: no data — likely weekend or holiday
}

func ExampleString() {
	name := nbp.String("euro")
	fmt.Println(*name)
	// Output: euro
}

func ExampleFormatDate() {
	d := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
	fmt.Println(nbp.FormatDate(d))
	// Output: 2026-05-08
}
