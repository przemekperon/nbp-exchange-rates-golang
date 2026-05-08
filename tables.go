package nbp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// TableCode identifies one of NBP's three exchange-rate tables.
type TableCode string

// Exchange-rate tables published by NBP. Pass these constants to methods on
// [TablesService] and [RatesService].
const (
	// TableA — average rates of convertible currencies. Published every
	// business day. Entries carry the [Rate.Mid] field.
	TableA TableCode = "A"

	// TableB — average rates of non-convertible and limited-circulation
	// currencies. Published once a week, typically on Wednesdays. Entries
	// carry the [Rate.Mid] field.
	TableB TableCode = "B"

	// TableC — buy/sell rates of major convertible currencies. Published
	// every business day. Entries carry [Rate.Bid] and [Rate.Ask]; the
	// table response carries an additional [Table.TradingDate].
	TableC TableCode = "C"
)

// MaxRangeDays is the largest allowed span for date-range queries against
// NBP. Exceeding it produces a 400 ([ErrBadRequest]).
const MaxRangeDays = 93

// MaxLastN is the largest allowed value for the "last N publications"
// queries. Exceeding it produces a 400 ([ErrBadRequest]).
const MaxLastN = 255

// ErrInvalidArgument is returned by methods that validate their arguments
// before issuing a request — for example, an empty currency code or a
// reversed date range.
var ErrInvalidArgument = errors.New("nbp: invalid argument")

// Table is a single publication of an NBP exchange-rate table. It contains
// every currency quoted in the table on the given effective date.
//
// For tables A and B, the entries in [Table.Rates] populate [Rate.Mid]; for
// table C they populate [Rate.Bid] and [Rate.Ask]. [Table.TradingDate] is
// only populated for table C.
type Table struct {
	// Table is the single-letter table identifier ("A", "B", or "C").
	Table string `json:"table"`
	// No is the publication number, e.g. "088/A/NBP/2026".
	No string `json:"no"`
	// TradingDate is the trading date in "YYYY-MM-DD" format. Set only
	// for table C.
	TradingDate string `json:"tradingDate,omitempty"`
	// EffectiveDate is the publication's effective date in "YYYY-MM-DD"
	// format.
	EffectiveDate string `json:"effectiveDate"`
	// Rates is the list of currency entries in this publication.
	Rates []Rate `json:"rates"`
}

// Rate is one currency entry within a [Table]. Tables A/B populate [Rate.Mid];
// table C populates [Rate.Bid] and [Rate.Ask].
type Rate struct {
	// Currency is the human-readable currency name, e.g. "euro" or
	// "dolar amerykański". The names come from NBP and are localized in
	// Polish.
	Currency string `json:"currency"`
	// Code is the ISO 4217 currency code, e.g. "EUR" or "USD".
	Code string `json:"code"`
	// Mid is the average (midpoint) rate. Set for tables A and B.
	Mid float64 `json:"mid,omitempty"`
	// Bid is the buy rate. Set for table C.
	Bid float64 `json:"bid,omitempty"`
	// Ask is the sell rate. Set for table C.
	Ask float64 `json:"ask,omitempty"`
}

// TablesService accesses NBP's full exchange-rate tables.
//
// All methods are read-only. Pass one of [TableA], [TableB], [TableC] as the
// table argument.
//
// Access this service through [Client.Tables]. See https://api.nbp.pl/ for
// the upstream API reference.
type TablesService struct {
	client *Client
}

// Current returns the most recent publication of the given table.
//
// Unlike [TablesService.Today], this method falls back to the previous
// publication on weekends, holidays, or before today's table is published.
// It is the recommended way to fetch "the current rate".
func (s *TablesService) Current(ctx context.Context, table TableCode) (*Table, error) {
	return s.fetchSingle(ctx, fmt.Sprintf("/exchangerates/tables/%s", table))
}

// Today returns the publication effective today. Returns [ErrNoData] when
// NBP has not published a table for the current date (typical on weekends,
// holidays, or before the daily fixing).
func (s *TablesService) Today(ctx context.Context, table TableCode) (*Table, error) {
	return s.fetchSingle(ctx, fmt.Sprintf("/exchangerates/tables/%s/today", table))
}

// OnDate returns the publication for a specific date. Returns [ErrNoData] if
// no table was published on that date.
func (s *TablesService) OnDate(ctx context.Context, table TableCode, date time.Time) (*Table, error) {
	return s.fetchSingle(ctx,
		fmt.Sprintf("/exchangerates/tables/%s/%s", table, FormatDate(date)))
}

// Last returns the most recent n publications, oldest first. n must be in
// the range [1, MaxLastN]; values outside that range return
// [ErrInvalidArgument] without issuing a request.
func (s *TablesService) Last(ctx context.Context, table TableCode, n int) ([]Table, error) {
	if n < 1 || n > MaxLastN {
		return nil, fmt.Errorf("%w: n must be in [1, %d], got %d",
			ErrInvalidArgument, MaxLastN, n)
	}
	return s.fetchList(ctx,
		fmt.Sprintf("/exchangerates/tables/%s/last/%d", table, n))
}

// Range returns publications between from and to (inclusive). The span must
// not exceed [MaxRangeDays]; longer spans return [ErrBadRequest] from the
// server. Reversed ranges (from after to) return [ErrInvalidArgument]
// without issuing a request.
func (s *TablesService) Range(ctx context.Context, table TableCode, from, to time.Time) ([]Table, error) {
	if from.After(to) {
		return nil, fmt.Errorf("%w: from %s is after to %s",
			ErrInvalidArgument, FormatDate(from), FormatDate(to))
	}
	return s.fetchList(ctx,
		fmt.Sprintf("/exchangerates/tables/%s/%s/%s",
			table, FormatDate(from), FormatDate(to)))
}

func (s *TablesService) fetchSingle(ctx context.Context, path string) (*Table, error) {
	tables, err := s.fetchList(ctx, path)
	if err != nil {
		return nil, err
	}
	if len(tables) == 0 {
		return nil, ErrNoData
	}
	return &tables[0], nil
}

func (s *TablesService) fetchList(ctx context.Context, path string) ([]Table, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var tables []Table
	if err := s.client.do(req, &tables); err != nil {
		return nil, err
	}
	return tables, nil
}
