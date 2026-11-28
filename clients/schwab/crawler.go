// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"encoding/gob"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"cloudeng.io/file/content"
	"cloudeng.io/sync/errgroup"
	"cloudeng.io/webapi/operations"
)

// OptionChainContentType is the content.Object Type assigned to crawled
// OptionChain payloads.
const OptionChainContentType = "schwab.com/option-chain"

const defaultCrawlConcurrency = 4

func init() {
	gob.Register(&content.Object[OptionChain, operations.Response]{})
}

// OptionChainCrawlerOptions configures an option chain crawler for a single
// underlying symbol.
type OptionChainCrawlerOptions struct {
	Symbol                 string
	ContractType           string
	IncludeUnderlyingQuote bool
	Strategy               string
	Range                  string
	Entitlement            string
	Concurrency            int
	BaseURL                string
}

// NewOptionChainCrawler creates an operations.Crawler that downloads all
// available option chains (across all expirations and strikes) for the symbol
// configured in opts, reusing the Client's base URL, HTTP client, auth, and
// operations options.
func (c *Client) NewOptionChainCrawler(opts OptionChainCrawlerOptions) (*operations.Crawler[ExpirationChain, OptionChain], error) {
	if opts.BaseURL == "" {
		opts.BaseURL = c.baseURL
	}
	return NewOptionChainCrawler(opts, c.opOpts...)
}

// NewOptionChainCrawler creates an operations.Crawler that scans all option
// expiration dates for opts.Symbol and concurrently fetches the full option
// chain for each expiration.
func NewOptionChainCrawler(opts OptionChainCrawlerOptions, opOpts ...operations.Option) (*operations.Crawler[ExpirationChain, OptionChain], error) {
	if opts.Symbol == "" {
		return nil, errors.New("schwab: symbol must not be empty")
	}
	if opts.BaseURL == "" {
		opts.BaseURL = DefaultBaseURL
	} else {
		opts.BaseURL = strings.TrimRight(opts.BaseURL, "/")
	}
	if opts.ContractType == "" {
		opts.ContractType = "ALL"
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = defaultCrawlConcurrency
	}

	paginator := &expirationPaginator{
		baseURL: opts.BaseURL,
		symbol:  opts.Symbol,
	}
	fetcher := &optionChainFetcher{
		opts: opts,
		ep:   operations.NewEndpoint[OptionChain](opOpts...),
	}
	scanner := operations.NewScanner(paginator, opOpts...)
	return operations.NewCrawler(scanner, fetcher), nil
}

type expirationPaginator struct {
	baseURL string
	symbol  string
}

func (p *expirationPaginator) Next(ctx context.Context, _ ExpirationChain, r *http.Response) (*http.Request, bool, error) {
	if r != nil {
		return nil, true, nil
	}
	q := url.Values{}
	q.Set("symbol", p.symbol)
	u := p.baseURL + marketDataPrefix + "/expirationchain?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, false, err
	}
	return req, false, nil
}

type optionChainFetcher struct {
	opts OptionChainCrawlerOptions
	ep   *operations.Endpoint[OptionChain]
}

func (f *optionChainFetcher) Fetch(ctx context.Context, expChain ExpirationChain, ch chan<- []content.Object[OptionChain, operations.Response]) error {
	total := len(expChain.ExpirationList)
	if total == 0 {
		return nil
	}
	sem := make(chan struct{}, f.opts.Concurrency)
	var g errgroup.T
	for i, exp := range expChain.ExpirationList {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case sem <- struct{}{}:
		}
		g.Go(func() error {
			defer func() { <-sem }()
			obj := f.fetchOne(ctx, exp, i+1, total)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case ch <- []content.Object[OptionChain, operations.Response]{obj}:
				return nil
			}
		})
	}
	return g.Wait()
}

func (f *optionChainFetcher) fetchOne(ctx context.Context, exp Expiration, current, total int) content.Object[OptionChain, operations.Response] {
	obj := content.Object[OptionChain, operations.Response]{
		Type: OptionChainContentType,
	}
	obj.Response.Current = int64(current)
	obj.Response.Total = int64(total)

	q := url.Values{}
	q.Set("symbol", f.opts.Symbol)
	q.Set("contractType", f.opts.ContractType)
	q.Set("fromDate", exp.ExpirationDate)
	q.Set("toDate", exp.ExpirationDate)
	if f.opts.IncludeUnderlyingQuote {
		q.Set("includeUnderlyingQuote", "true")
	}
	setIfNotEmpty(q, "strategy", f.opts.Strategy)
	setIfNotEmpty(q, "range", f.opts.Range)
	setIfNotEmpty(q, "entitlement", f.opts.Entitlement)

	u := f.opts.BaseURL + marketDataPrefix + "/chains?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		obj.Response.Error = content.Error(err)
		return obj
	}
	chain, body, enc, resp, err := f.ep.IssueRequest(ctx, req)
	if err != nil {
		obj.Response.Error = content.Error(err)
		return obj
	}
	obj.Value = chain
	obj.Response.Encoding = enc
	obj.Response.When = time.Now().Truncate(0)
	obj.Response.Bytes = body
	obj.Response.FromHTTPResponse(resp)
	return obj
}
