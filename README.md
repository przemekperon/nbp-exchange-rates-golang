# nbp-exchange-rates-golang

[![CI](https://github.com/przemekperon/nbp-exchange-rates-golang/actions/workflows/ci.yml/badge.svg)](https://github.com/przemekperon/nbp-exchange-rates-golang/actions/workflows/ci.yml)
[![govulncheck](https://github.com/przemekperon/nbp-exchange-rates-golang/actions/workflows/govulncheck.yml/badge.svg)](https://github.com/przemekperon/nbp-exchange-rates-golang/actions/workflows/govulncheck.yml)
[![CodeQL](https://github.com/przemekperon/nbp-exchange-rates-golang/actions/workflows/codeql.yml/badge.svg)](https://github.com/przemekperon/nbp-exchange-rates-golang/actions/workflows/codeql.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/przemekperon/nbp-exchange-rates-golang.svg)](https://pkg.go.dev/github.com/przemekperon/nbp-exchange-rates-golang)
[![Go Report Card](https://goreportcard.com/badge/github.com/przemekperon/nbp-exchange-rates-golang)](https://goreportcard.com/report/github.com/przemekperon/nbp-exchange-rates-golang)

Go client library for the [NBP Web API](https://api.nbp.pl/) — official exchange-rate tables (A, B, C) and gold-price quotations published by Narodowy Bank Polski.

## Related projects

- [infakt-go-sdk](https://github.com/przemekperon/infakt-go-sdk) - Go client for the inFakt invoicing and accounting API.
- [infakt-dnu-r-raport](https://github.com/przemekperon/infakt-dnu-r-raport) - CLI that uses this library to convert invoice amounts to PLN for a DNU-R report.

## Features

- Read access to exchange-rate tables A, B, C (current, today, on-date, last N, date range)
- Read access to single-currency rates with table-aware Bid/Ask/Mid fields
- Read access to NBP gold-price quotations
- `time.Time` accepted everywhere — no manual date formatting
- Distinguishes "no data" (weekend/holiday) from generic 404 via `ErrNoData`
- Built-in retries for HTTP 429 (Retry-After aware) and 5xx (exponential backoff)
- Optional client-side rate limiting
- Zero external dependencies (pure stdlib)
- No API key required — NBP is fully public

## Requirements

- Go 1.24+
- Module path: `github.com/przemekperon/nbp-exchange-rates-golang`
- Zero external runtime dependencies — only the Go standard library

## Installation

```bash
go get github.com/przemekperon/nbp-exchange-rates-golang
```

## Documentation

- API reference for this SDK on [pkg.go.dev](https://pkg.go.dev/github.com/przemekperon/nbp-exchange-rates-golang)
- Official NBP Web API reference: <https://api.nbp.pl/>

## Quick Start

```go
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
    ctx := context.Background()

    // Latest table A — average rates of convertible currencies
    table, err := client.Tables.Current(ctx, nbp.TableA)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Table %s effective %s — %d currencies\n",
        table.Table, table.EffectiveDate, len(table.Rates))

    // Single currency on a specific date
    d := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
    rates, err := client.Rates.OnDate(ctx, nbp.TableA, "EUR", d)
    if err != nil {
        log.Fatal(err)
    }
    for _, q := range rates.Quotations {
        fmt.Printf("1 EUR = %.4f PLN on %s\n", q.Mid, q.EffectiveDate)
    }

    // Last 5 gold-price quotations
    gold, err := client.Gold.Last(ctx, 5)
    if err != nil {
        log.Fatal(err)
    }
    for _, g := range gold {
        fmt.Printf("Gold on %s: %.2f PLN/g\n", g.Date, g.Price)
    }
}
```

## Configuration

Functional options on `NewClient` cover the common knobs:

```go
client := nbp.NewClient(
    nbp.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
    nbp.WithRateLimit(200 * time.Millisecond),
    nbp.WithUserAgent("my-app/1.0"),
)
```

See [pkg.go.dev](https://pkg.go.dev/github.com/przemekperon/nbp-exchange-rates-golang#Option) for the full list of options.

## Resources

| Resource | Service | Operations |
|----------|---------|------------|
| Tables (A/B/C) | `client.Tables` | Current, Today, OnDate, Last, Range |
| Single currency | `client.Rates` | Current, Today, OnDate, Last, Range |
| Gold price | `client.Gold` | Current, Today, OnDate, Last, Range |

## Tables A, B, C

| Table | Cadence | Fields | Description |
|-------|---------|--------|-------------|
| `nbp.TableA` | every business day | `Mid` | average rates of convertible currencies |
| `nbp.TableB` | once a week (Wed) | `Mid` | average rates of non-convertible currencies |
| `nbp.TableC` | every business day | `Bid`, `Ask`, plus `TradingDate` at the table level | buy/sell rates of major convertible currencies |

The C-table response carries a `TradingDate` field on the table itself; per-quotation entries do not.

Archival exchange-rate responses (e.g. 2002–2004) use `country` and numeric `symbol` fields instead of a localized `currency` name. `Rate` and `CurrencyRates` expose both sets of fields.

## Limits

| Limit | Value | Constant |
|-------|-------|----------|
| Date range span | 93 days | `nbp.MaxRangeDays` |
| `Tables.Last` (tables A and C) | 67 | `nbp.MaxTableLastN` |
| `Tables.Last` (table B) | 14 | `nbp.MaxTableBLastN` |
| `Rates.Last` / `Gold.Last` | 255 | `nbp.MaxLastN` |

`Last` limits and reversed ranges are validated locally (`ErrInvalidArgument`). Date ranges longer than 93 days are rejected by NBP with `ErrBadRequest`.

Date data goes back to 2002-01-02 for exchange rates and 2013-01-02 for gold prices.

## Error Handling

Use sentinel errors with `errors.Is`, or `errors.As` to inspect the full response:

```go
_, err := client.Tables.OnDate(ctx, nbp.TableA, weekend)
switch {
case errors.Is(err, nbp.ErrNoData):
    // Expected — NBP did not publish on weekends/holidays.
case errors.Is(err, nbp.ErrBadRequest):
    // Client-side problem (range > 93 days, bad table letter, ...).
case err != nil:
    var apiErr *nbp.ErrorResponse
    if errors.As(err, &apiErr) {
        log.Printf("status=%d msg=%s", apiErr.StatusCode, apiErr.Message)
    }
}
```

Sentinel errors: `ErrNoData`, `ErrNotFound`, `ErrBadRequest`, `ErrRateLimited`, `ErrServerError`, `ErrInvalidArgument`. See [pkg.go.dev](https://pkg.go.dev/github.com/przemekperon/nbp-exchange-rates-golang#pkg-variables) for details.

## Context Support

Every service method takes a `context.Context` as its first argument. Canceling the context — or letting its deadline expire — aborts any pending rate-limit or retry wait and the in-flight HTTP request, and returns the context error to the caller.

## Versioning

This module follows [Semantic Versioning](https://semver.org/). Backwards-incompatible changes are reserved for new major versions. Pin a specific version in your `go.mod` and consult [CHANGELOG.md](CHANGELOG.md) before upgrading.

## Testing

Run unit tests and runnable examples (which use `httptest.NewServer`, no real API):

```bash
go test ./...
```

The repository also contains `livecheck.go`, a manual smoke-test program excluded from normal builds with the `//go:build ignore` constraint. It hits the live NBP API directly:

```bash
go run livecheck.go
```

NBP requires no credentials, so this is safe to run anywhere with internet access.

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow, coding style, and PR checklist.

## Security

To report a security issue, see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
