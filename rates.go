package nbp

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CurrencyRates is the response shape for single-currency queries against
// NBP. The metadata ([CurrencyRates.Table], [CurrencyRates.Currency],
// [CurrencyRates.Code]) is the same across all entries; per-publication
// values are in [CurrencyRates.Quotations].
type CurrencyRates struct {
	// Table is the single-letter table identifier ("A", "B", or "C")
	// from which these quotations were taken.
	Table string `json:"table"`
	// Currency is the human-readable, Polish-localized currency name.
	// Empty for archival responses that carry [CurrencyRates.Country]
	// and [CurrencyRates.Symbol] instead.
	Currency string `json:"currency,omitempty"`
	// Country is the country name returned in archival responses, e.g.
	// "USA". Modern responses leave this empty.
	Country string `json:"country,omitempty"`
	// Symbol is the numeric currency symbol returned in archival
	// responses, e.g. "787". Modern responses leave this empty.
	Symbol string `json:"symbol,omitempty"`
	// Code is the ISO 4217 currency code (uppercase).
	Code string `json:"code"`
	// Quotations is the list of per-publication rates returned by NBP.
	Quotations []Quotation `json:"rates"`
}

// Quotation is one publication's rate for a single currency. For tables A
// and B [Quotation.Mid] is populated; for table C [Quotation.Bid] and
// [Quotation.Ask] are populated.
type Quotation struct {
	// No is the publication number, e.g. "088/A/NBP/2026".
	No string `json:"no"`
	// EffectiveDate is the publication's effective date in "YYYY-MM-DD"
	// format.
	EffectiveDate string `json:"effectiveDate"`
	// Mid is the average (midpoint) rate. Set for tables A and B.
	Mid float64 `json:"mid,omitempty"`
	// Bid is the buy rate. Set for table C.
	Bid float64 `json:"bid,omitempty"`
	// Ask is the sell rate. Set for table C.
	Ask float64 `json:"ask,omitempty"`
}

// RatesService accesses NBP's per-currency exchange-rate endpoints.
//
// All methods are read-only. Pass one of [TableA], [TableB], [TableC] as the
// table argument and an ISO 4217 currency code (e.g. "EUR", "USD") as code.
// Codes are trimmed, normalized to uppercase, and validated as three ASCII
// letters before being sent.
//
// Access this service through [Client.Rates]. See https://api.nbp.pl/ for
// the upstream API reference.
type RatesService struct {
	client *Client
}

// Current returns the most recent quotation of the given currency in the
// given table. Falls back to the previous publication on weekends/holidays.
func (s *RatesService) Current(ctx context.Context, table TableCode, code string) (*CurrencyRates, error) {
	if err := validateCode(code); err != nil {
		return nil, err
	}
	return s.fetch(ctx,
		fmt.Sprintf("/exchangerates/rates/%s/%s", table, normalizeCode(code)))
}

// Today returns the quotation effective today. Returns [ErrNoData] when no
// table was published for today.
func (s *RatesService) Today(ctx context.Context, table TableCode, code string) (*CurrencyRates, error) {
	if err := validateCode(code); err != nil {
		return nil, err
	}
	return s.fetch(ctx,
		fmt.Sprintf("/exchangerates/rates/%s/%s/today", table, normalizeCode(code)))
}

// OnDate returns the quotation for a specific date. Returns [ErrNoData] if no
// table was published on that date.
func (s *RatesService) OnDate(ctx context.Context, table TableCode, code string, date time.Time) (*CurrencyRates, error) {
	if err := validateCode(code); err != nil {
		return nil, err
	}
	return s.fetch(ctx,
		fmt.Sprintf("/exchangerates/rates/%s/%s/%s",
			table, normalizeCode(code), FormatDate(date)))
}

// Last returns the most recent n quotations, oldest first. n must be in
// [1, MaxLastN]; values outside that range return [ErrInvalidArgument]
// without issuing a request.
func (s *RatesService) Last(ctx context.Context, table TableCode, code string, n int) (*CurrencyRates, error) {
	if err := validateCode(code); err != nil {
		return nil, err
	}
	if n < 1 || n > MaxLastN {
		return nil, fmt.Errorf("%w: n must be in [1, %d], got %d",
			ErrInvalidArgument, MaxLastN, n)
	}
	return s.fetch(ctx,
		fmt.Sprintf("/exchangerates/rates/%s/%s/last/%d",
			table, normalizeCode(code), n))
}

// Range returns quotations between from and to (inclusive). The span must
// not exceed [MaxRangeDays]; longer spans return [ErrBadRequest] from the
// server. Reversed ranges return [ErrInvalidArgument] without issuing a
// request.
func (s *RatesService) Range(ctx context.Context, table TableCode, code string, from, to time.Time) (*CurrencyRates, error) {
	if err := validateCode(code); err != nil {
		return nil, err
	}
	if from.After(to) {
		return nil, fmt.Errorf("%w: from %s is after to %s",
			ErrInvalidArgument, FormatDate(from), FormatDate(to))
	}
	return s.fetch(ctx,
		fmt.Sprintf("/exchangerates/rates/%s/%s/%s/%s",
			table, normalizeCode(code), FormatDate(from), FormatDate(to)))
}

func (s *RatesService) fetch(ctx context.Context, path string) (*CurrencyRates, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var rates CurrencyRates
	if err := s.client.do(req, &rates); err != nil {
		return nil, err
	}
	return &rates, nil
}

func validateCode(code string) error {
	normalized := normalizeCode(code)
	if len(normalized) != 3 {
		return fmt.Errorf("%w: currency code must be a 3-letter ISO 4217 code, got %q",
			ErrInvalidArgument, code)
	}
	for i := 0; i < len(normalized); i++ {
		if normalized[i] < 'A' || normalized[i] > 'Z' {
			return fmt.Errorf("%w: currency code must contain only ASCII letters, got %q",
				ErrInvalidArgument, code)
		}
	}
	return nil
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}
