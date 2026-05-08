# Contributing

Thanks for considering a contribution! This document covers the development workflow for `nbp-exchange-rates-golang`.

## Prerequisites

- Go 1.24 or newer
- `golangci-lint` (for the lint job — `brew install golangci-lint` on macOS)
- `gofmt` and `goimports` (the latter is included in modern Go installations)

## Local development

```bash
go build ./...                 # build
go test -race -cover ./...     # tests + race detector + coverage
go vet ./...                   # static analysis
gofmt -s -w .                  # format
goimports -local github.com/przemekperon/nbp-exchange-rates-golang -w .
golangci-lint run              # full lint pass
```

`go run livecheck.go` performs a read-only smoke test against the live NBP API. NBP requires no credentials, so this is safe to run anywhere with internet access.

## Code style

- Idiomatic Go: short variable names, errors as values, `context.Context` as the first parameter on every public method.
- Every exported symbol must have a godoc comment.
- Keep the package flat — no sub-packages.
- Run `gofmt -s` and `goimports` before committing.

## Dependencies

The runtime has zero external dependencies and is intended to stay that way. Test dependencies are likewise discouraged — `httptest` from the stdlib covers all current needs.

## Testing

- Unit tests live in `*_test.go` next to the code they cover.
- Runnable examples live in `example_test.go` with `// Output:` comments verified by `go test`.
- Manual smoke tests live in `livecheck.go`, guarded by the `//go:build ignore` build tag.
- Add tests for any new public API; cover the success path and at least one error path.

## Commit messages

- Imperative mood ("Add gold-price service" not "Added").
- Short subject line (≤ 70 chars).
- Use the body for the *why*, not the *what*.

## Pull request process

1. Branch from `main`.
2. Add tests and update docs (README/CHANGELOG/godoc as appropriate).
3. Run all checks locally (`build`, `test -race`, `vet`, `golangci-lint`).
4. Open the PR and wait for CI to go green.

## Reporting issues

Include:
- Go version (`go version`)
- OS and architecture
- A minimal reproduction (ideally a test case)
- The full error message
