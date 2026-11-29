// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Quotes returns quotes for one or more symbols.
func (c *Client) Quotes(ctx context.Context, symbols []string, opts QuotesQuery) (map[string]QuoteResponse, error) {
	if len(symbols) == 0 {
		return nil, errors.New("schwab: at least one symbol is required")
	}
	q := url.Values{}
	q.Set("symbols", strings.Join(symbols, ","))
	if len(opts.Fields) > 0 {
		q.Set("fields", strings.Join(opts.Fields, ","))
	}
	if opts.Indicative {
		q.Set("indicative", "true")
	}
	return doGet[map[string]QuoteResponse](ctx, c, marketDataPrefix+"/quotes", q)
}

// Quote returns a quote for a single symbol.
func (c *Client) Quote(ctx context.Context, symbol string, fields ...string) (map[string]QuoteResponse, error) {
	if symbol == "" {
		return nil, errors.New("schwab: symbol must not be empty")
	}
	q := url.Values{}
	if len(fields) > 0 {
		q.Set("fields", strings.Join(fields, ","))
	}
	path := fmt.Sprintf("%s/%s/quotes", marketDataPrefix, url.PathEscape(symbol))
	return doGet[map[string]QuoteResponse](ctx, c, path, q)
}

// OptionChain returns the option chain matching opts.
func (c *Client) OptionChain(ctx context.Context, opts OptionChainQuery) (OptionChain, error) {
	if opts.Symbol == "" {
		return OptionChain{}, errors.New("schwab: symbol must not be empty")
	}
	return doGet[OptionChain](ctx, c, marketDataPrefix+"/chains", opts.values())
}

// values returns the query parameters for the /chains endpoint.
func (opts OptionChainQuery) values() url.Values {
	q := url.Values{}
	q.Set("symbol", opts.Symbol)
	setIfNotEmpty(q, "contractType", opts.ContractType)
	setIfPositive(q, "strikeCount", opts.StrikeCount)
	if opts.IncludeUnderlyingQuote {
		q.Set("includeUnderlyingQuote", "true")
	}
	setIfNotEmpty(q, "strategy", opts.Strategy)
	setIfPositiveFloat(q, "interval", opts.Interval)
	setIfPositiveFloat(q, "strike", opts.Strike)
	setIfNotEmpty(q, "range", opts.Range)
	setIfNotEmpty(q, "fromDate", opts.FromDate)
	setIfNotEmpty(q, "toDate", opts.ToDate)
	setIfPositiveFloat(q, "volatility", opts.Volatility)
	setIfPositiveFloat(q, "underlyingPrice", opts.UnderlyingPrice)
	setIfPositiveFloat(q, "interestRate", opts.InterestRate)
	setIfPositive(q, "daysToExpiration", opts.DaysToExpiration)
	setIfNotEmpty(q, "expMonth", opts.ExpMonth)
	setIfNotEmpty(q, "optionType", opts.OptionType)
	setIfNotEmpty(q, "entitlement", opts.Entitlement)
	return q
}

// OptionExpirationChain returns option expiration dates for symbol.
func (c *Client) OptionExpirationChain(ctx context.Context, symbol string) (ExpirationChain, error) {
	if symbol == "" {
		return ExpirationChain{}, errors.New("schwab: symbol must not be empty")
	}
	q := url.Values{}
	q.Set("symbol", symbol)
	return doGet[ExpirationChain](ctx, c, marketDataPrefix+"/expirationchain", q)
}

// PriceHistory returns historical OHLCV candles matching opts.
func (c *Client) PriceHistory(ctx context.Context, opts PriceHistoryQuery) (PriceHistory, error) {
	if opts.Symbol == "" {
		return PriceHistory{}, errors.New("schwab: symbol must not be empty")
	}
	q := url.Values{}
	q.Set("symbol", opts.Symbol)
	setIfNotEmpty(q, "periodType", opts.PeriodType)
	setIfPositive(q, "period", opts.Period)
	setIfNotEmpty(q, "frequencyType", opts.FrequencyType)
	setIfPositive(q, "frequency", opts.Frequency)
	if !opts.StartDate.IsZero() {
		q.Set("startDate", strconv.FormatInt(opts.StartDate.UnixMilli(), 10))
	}
	if !opts.EndDate.IsZero() {
		q.Set("endDate", strconv.FormatInt(opts.EndDate.UnixMilli(), 10))
	}
	if opts.NeedExtendedHoursData != nil {
		q.Set("needExtendedHoursData", strconv.FormatBool(*opts.NeedExtendedHoursData))
	}
	if opts.NeedPreviousClose != nil {
		q.Set("needPreviousClose", strconv.FormatBool(*opts.NeedPreviousClose))
	}
	return doGet[PriceHistory](ctx, c, marketDataPrefix+"/pricehistory", q)
}

// Markets returns market hours for one or more markets (e.g. "equity", "option").
// date is optional in YYYY-MM-DD format.
func (c *Client) Markets(ctx context.Context, markets []string, date string) (map[string]map[string]MarketHours, error) {
	if len(markets) == 0 {
		return nil, errors.New("schwab: at least one market is required")
	}
	q := url.Values{}
	q.Set("markets", strings.Join(markets, ","))
	setIfNotEmpty(q, "date", date)
	return doGet[map[string]map[string]MarketHours](ctx, c, marketDataPrefix+"/markets", q)
}

// Market returns market hours for a single marketID (e.g. "equity", "option").
// date is optional in YYYY-MM-DD format.
func (c *Client) Market(ctx context.Context, marketID, date string) (map[string]map[string]MarketHours, error) {
	if marketID == "" {
		return nil, errors.New("schwab: marketID must not be empty")
	}
	q := url.Values{}
	setIfNotEmpty(q, "date", date)
	path := fmt.Sprintf("%s/markets/%s", marketDataPrefix, url.PathEscape(marketID))
	return doGet[map[string]map[string]MarketHours](ctx, c, path, q)
}

// Movers returns top market movers for an index symbolID (e.g. "$DJI", "$SPX", "$COMPX").
func (c *Client) Movers(ctx context.Context, symbolID string, opts MoversQuery) (MoversResponse, error) {
	if symbolID == "" {
		return MoversResponse{}, errors.New("schwab: symbolID must not be empty")
	}
	q := url.Values{}
	setIfNotEmpty(q, "sort", opts.Sort)
	if opts.Frequency != nil {
		q.Set("frequency", strconv.Itoa(*opts.Frequency))
	}
	path := fmt.Sprintf("%s/movers/%s", marketDataPrefix, url.PathEscape(symbolID))
	return doGet[MoversResponse](ctx, c, path, q)
}

// Instruments searches for instruments matching symbol and projection
// (e.g. "symbol-search", "symbol-regex", "desc-search", "desc-regex", "search", "fundamental").
func (c *Client) Instruments(ctx context.Context, symbol, projection string) (InstrumentsResponse, error) {
	if symbol == "" || projection == "" {
		return InstrumentsResponse{}, errors.New("schwab: symbol and projection must not be empty")
	}
	q := url.Values{}
	q.Set("symbol", symbol)
	q.Set("projection", projection)
	return doGet[InstrumentsResponse](ctx, c, marketDataPrefix+"/instruments", q)
}

// InstrumentByCUSIP returns instrument metadata for cusipID.
func (c *Client) InstrumentByCUSIP(ctx context.Context, cusipID string) (InstrumentsResponse, error) {
	if cusipID == "" {
		return InstrumentsResponse{}, errors.New("schwab: cusipID must not be empty")
	}
	path := fmt.Sprintf("%s/instruments/%s", marketDataPrefix, url.PathEscape(cusipID))
	return doGet[InstrumentsResponse](ctx, c, path, nil)
}

func setIfNotEmpty(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}

func setIfPositive(q url.Values, key string, val int) {
	if val > 0 {
		q.Set(key, strconv.Itoa(val))
	}
}

func setIfPositiveFloat(q url.Values, key string, val float64) {
	if val > 0 {
		q.Set(key, strconv.FormatFloat(val, 'f', -1, 64))
	}
}
