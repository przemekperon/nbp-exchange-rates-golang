package nbp

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// GoldPrice is one NBP gold-price quotation. The price is expressed in PLN
// per gram of pure (1000 fineness) gold.
type GoldPrice struct {
	// Date is the publication's effective date in "YYYY-MM-DD" format.
	// The underlying NBP field is "data".
	Date string `json:"data"`
	// Price is the price in PLN of one gram of pure (1000 fineness) gold.
	// The underlying NBP field is "cena".
	Price float64 `json:"cena"`
}

// GoldService accesses NBP's gold-price quotations.
//
// All methods are read-only. Quotations are available from 2013-01-02
// onwards. Access this service through [Client.Gold]. See
// https://api.nbp.pl/ for the upstream API reference.
type GoldService struct {
	client *Client
}

// Current returns the most recent gold price. Falls back to the previous
// publication on weekends/holidays.
func (s *GoldService) Current(ctx context.Context) (*GoldPrice, error) {
	return s.fetchSingle(ctx, "/cenyzlota")
}

// Today returns today's gold price. Returns [ErrNoData] when no quotation
// was published for the current date.
func (s *GoldService) Today(ctx context.Context) (*GoldPrice, error) {
	return s.fetchSingle(ctx, "/cenyzlota/today")
}

// OnDate returns the gold price for a specific date. Returns [ErrNoData] if
// no quotation was published on that date.
func (s *GoldService) OnDate(ctx context.Context, date time.Time) (*GoldPrice, error) {
	return s.fetchSingle(ctx, fmt.Sprintf("/cenyzlota/%s", FormatDate(date)))
}

// Last returns the most recent n gold prices, oldest first. n must be in
// [1, MaxLastN]; values outside that range return [ErrInvalidArgument]
// without issuing a request.
func (s *GoldService) Last(ctx context.Context, n int) ([]GoldPrice, error) {
	if n < 1 || n > MaxLastN {
		return nil, fmt.Errorf("%w: n must be in [1, %d], got %d",
			ErrInvalidArgument, MaxLastN, n)
	}
	return s.fetchList(ctx, fmt.Sprintf("/cenyzlota/last/%d", n))
}

// Range returns gold prices between from and to (inclusive). The span must
// not exceed [MaxRangeDays]; longer spans return [ErrBadRequest] from the
// server. Reversed ranges return [ErrInvalidArgument] without issuing a
// request.
func (s *GoldService) Range(ctx context.Context, from, to time.Time) ([]GoldPrice, error) {
	if from.After(to) {
		return nil, fmt.Errorf("%w: from %s is after to %s",
			ErrInvalidArgument, FormatDate(from), FormatDate(to))
	}
	return s.fetchList(ctx,
		fmt.Sprintf("/cenyzlota/%s/%s", FormatDate(from), FormatDate(to)))
}

func (s *GoldService) fetchSingle(ctx context.Context, path string) (*GoldPrice, error) {
	prices, err := s.fetchList(ctx, path)
	if err != nil {
		return nil, err
	}
	if len(prices) == 0 {
		return nil, ErrNoData
	}
	return &prices[0], nil
}

func (s *GoldService) fetchList(ctx context.Context, path string) ([]GoldPrice, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var prices []GoldPrice
	if err := s.client.do(req, &prices); err != nil {
		return nil, err
	}
	return prices, nil
}
