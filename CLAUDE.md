# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go client library for the NBP (Narodowy Bank Polski) Web API at `https://api.nbp.pl`. Flat package structure under `github.com/przemekperon/nbp-exchange-rates-golang`. The API is public — no credentials are required.

## Build & Run Commands

```bash
go build ./...          # build all packages
go test ./...           # run all tests
go test -run TestName   # run a single test by name
go vet ./...            # static analysis
go run livecheck.go     # manual smoke test against live NBP API
```

## Architecture

- Single `nbp` package (flat structure, no sub-packages)
- `Client` struct with service fields (`Tables`, `Rates`, `Gold`)
- Each resource is a separate `*Service` type with read-only methods
- All methods accept `context.Context` as first parameter
- Zero external dependencies (pure stdlib)
- No authentication — `NewClient()` takes no API key
- Base URL: `https://api.nbp.pl/api`
- All requests pin `format=json`; XML negotiation is not exposed

## Method conventions per service

Each service exposes the same five read methods, mapped to NBP path patterns:

| Method | Path pattern |
|--------|--------------|
| `Current(ctx, ...)` | `.../`  (last published, falls back across weekends) |
| `Today(ctx, ...)` | `.../today/` (404 ErrNoData if not yet published) |
| `OnDate(ctx, ..., time.Time)` | `.../{date}/` |
| `Last(ctx, ..., n)` | `.../last/{n}/` (n in [1, 255]) |
| `Range(ctx, ..., from, to)` | `.../{from}/{to}/` (≤ 93 days) |

## Error handling

NBP returns plain-text error bodies (not JSON). `error.go` reads them verbatim into `ErrorResponse.Message`. The 404 case is split based on body content:

- `404` containing `"Brak danych"` → `ErrNoData` (routine, expected on weekends/holidays)
- `404` otherwise → `ErrNotFound` (typically a malformed date)
- `400` → `ErrBadRequest`
- `429` (after retry) → `ErrRateLimited`
- `5xx` (after retries) → `ErrServerError`
- Local validation failures (empty currency code, reversed date range, n out of [1, 255]) → `ErrInvalidArgument`
