// Package nbp provides a Go client for the NBP (Narodowy Bank Polski) Web API.
//
// The NBP Web API publishes the official Polish exchange-rate tables (A, B,
// and C) and gold-price quotations. The API is public — no authentication is
// required — and is documented at https://api.nbp.pl/.
//
// # Usage
//
// Construct a [Client] (no API key needed) and call methods on its service
// fields:
//
//	client := nbp.NewClient()
//	defer client.Close()
//
//	// Latest A-table publication (averages of convertible currencies)
//	table, err := client.Tables.Current(ctx, nbp.TableA)
//
//	// Single currency on a specific date
//	rates, err := client.Rates.OnDate(ctx, nbp.TableA, "EUR", time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
//
//	// Gold price for the last 10 publications
//	prices, err := client.Gold.Last(ctx, 10)
//
// # Tables A, B, C
//
// The three tables differ in scope and cadence:
//
//   - [TableA] — average rates of convertible currencies (mid). Published
//     every business day.
//   - [TableB] — average rates of non-convertible and limited-circulation
//     currencies (mid). Published once a week, typically on Wednesdays.
//   - [TableC] — buy/sell rates (bid, ask) of major convertible currencies.
//     Published every business day. The C-table response carries an
//     additional tradingDate field at the table level (not per-currency).
//
// Archival exchange-rate responses (e.g. 2002–2004) carry country and numeric
// symbol fields instead of a localized currency name; [Rate] and
// [CurrencyRates] expose both representations.
//
// # Limits
//
// NBP enforces hard limits on date-bound and "last N" queries:
//
//   - Date ranges (start/end) are capped at 93 days. Larger ranges return
//     HTTP 400 ([ErrBadRequest]).
//   - [TablesService.Last] accepts at most 67 publications for tables A and C
//     ([MaxTableLastN]) and 14 for table B ([MaxTableBLastN]).
//   - [RatesService.Last] and [GoldService.Last] accept at most 255 ([MaxLastN]).
//
// [TablesService.Last], [RatesService.Last], and [GoldService.Last] validate
// these limits locally and return [ErrInvalidArgument] without issuing a
// request.
//
// Historical data goes back to 2002-01-02 for exchange rates and 2013-01-02
// for gold prices.
//
// # Error Handling
//
// NBP returns errors as short plain-text bodies ("404 NotFound - Brak
// danych"), not JSON. The package surfaces them as [*ErrorResponse] with
// status code and verbatim message, and exposes sentinel errors mapped via
// [errors.Is]:
//
//	rates, err := client.Rates.OnDate(ctx, nbp.TableA, "EUR", weekend)
//	switch {
//	case errors.Is(err, nbp.ErrNoData):
//	    // Expected: NBP did not publish on this date (weekend/holiday).
//	case errors.Is(err, nbp.ErrBadRequest):
//	    // Caller-side problem (range too long, bad table letter, ...).
//	case err != nil:
//	    var apiErr *nbp.ErrorResponse
//	    if errors.As(err, &apiErr) {
//	        log.Printf("status=%d msg=%s", apiErr.StatusCode, apiErr.Message)
//	    }
//	}
//
// # Rate Limiting and Retries
//
// NBP does not publish a rate limit and does not return X-RateLimit-*
// headers, so the SDK leaves client-side pacing off by default. Opt in via
// [WithRateLimit] if you want to be cautious. The client retries HTTP 429 and
// 5xx responses transparently:
//
//   - HTTP 429: a single retry honoring the Retry-After header (capped at 60s).
//   - HTTP 5xx: up to 3 attempts total with exponential backoff starting at
//     500ms.
//
// In both cases a canceled or expired [context.Context] aborts pending waits
// and returns the context error.
//
// # Context and Cancellation
//
// Every method on every service takes a [context.Context] as its first
// argument. Canceling the context (or hitting its deadline) aborts any
// pending rate-limit or retry wait and the in-flight HTTP request, and
// propagates the context error to the caller.
//
// # Stability and Versioning
//
// This module follows [Semantic Versioning]. While the major version is 0
// (v0.x), the public API may change in backwards-incompatible ways between
// minor releases. Pin a specific version in your go.mod and consult
// CHANGELOG.md before upgrading.
//
// [Semantic Versioning]: https://semver.org/
package nbp
