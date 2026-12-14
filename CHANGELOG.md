# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.1.0] - 2026-12-14

### Added

- Initial implementation of the NBP Web API client.
- `TablesService` covering tables A, B, C with `Current`, `Today`, `OnDate`, `Last`, `Range` methods.
- `RatesService` for single-currency queries with the same five methods.
- `GoldService` for NBP gold-price quotations with the same five methods.
- Sentinel errors: `ErrNoData`, `ErrNotFound`, `ErrBadRequest`, `ErrRateLimited`, `ErrServerError`, `ErrInvalidArgument`.
- `ErrorResponse` type carrying status, message, method, and endpoint; archival `Country`/`Symbol` fields on `Rate` and `CurrencyRates`.
- Built-in retry logic for HTTP 429 (Retry-After aware) and 5xx (exponential backoff, 3 attempts).
- Optional client-side rate limiting via `WithRateLimit` (disabled by default, context-aware, first request sent immediately).
- Per-table `Last` limits (`MaxTableLastN` for A/C, `MaxTableBLastN` for B) validated locally.
- Pointer helpers (`String`, `Int`, `Float64`, `Bool`, `Time`) and date helpers (`FormatDate`, `ParseDate`).
- Runnable godoc examples (`example_test.go`) and manual smoke test (`livecheck.go`).
- CI workflows: matrix `go test` on Linux/macOS/Windows × Go 1.24/oldstable/stable, golangci-lint, CodeQL, govulncheck.

### Notes

- The runtime has zero external dependencies and is built on the Go standard library only.

[1.1.0]: https://github.com/przemekperon/nbp-exchange-rates-golang/releases/tag/v1.1.0
