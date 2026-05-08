# Examples

Runnable example programs for `nbp-exchange-rates-golang`. Each performs read-only HTTP requests against the public NBP Web API; no credentials are required.

| Example | What it shows |
|---------|---------------|
| [`quickstart`](quickstart) | Latest table A + current gold price |
| [`historical`](historical) | 14-day EUR range + last 5 USD quotations |
| [`gold`](gold) | Current gold price + 30-day min/max |
| [`error-handling`](error-handling) | `ErrNoData`, `ErrBadRequest`, `ErrInvalidArgument` and `*ErrorResponse` patterns |

## Running

```bash
go run ./examples/quickstart
go run ./examples/historical
go run ./examples/gold
go run ./examples/error-handling
```
