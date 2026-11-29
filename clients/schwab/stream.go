// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"iter"

	"cloudeng.io/algo/container/stream"
)

// OptionChains returns an iterator over OptionChain results for query.
//
// When query already bounds the expirations requested (via FromDate, ToDate
// or ExpMonth), OptionChains performs a single direct OptionChain lookup and
// yields that result. Otherwise, it transparently fetches all expiration dates
// via OptionExpirationChain and streams the OptionChain for each expiration
// using cloudeng.io/algo/container/stream (supporting stream.WithConcurrency,
// stream.WithPrefetch, and stream.WithBatchSize).
func (c *Client) OptionChains(ctx context.Context, query OptionChainQuery, opts ...stream.Option) iter.Seq2[OptionChain, error] {
	return func(yield func(OptionChain, error) bool) {
		sc := c.OptionChainScanner(ctx, query, opts...)
		defer func() { _ = sc.Close() }()
		for sc.Scan(ctx) {
			if !yield(sc.Data(), nil) {
				return
			}
		}
		if err := sc.Err(); err != nil {
			yield(OptionChain{}, err)
		}
	}
}

// OptionChainScanner returns a *stream.Scanner[OptionChain] for query, see
// OptionChains. ctx is used to look up the expiration dates for an unbounded
// query, which happens on the first call to Scan, and must remain valid for as
// long as the scanner is used; the option chains themselves are fetched using
// the context passed to Scan. Callers must call Close on the returned scanner
// when done.
func (c *Client) OptionChainScanner(ctx context.Context, query OptionChainQuery, opts ...stream.Option) *stream.Scanner[OptionChain] {
	if query.ContractType == "" {
		query.ContractType = "ALL"
	}
	if isBoundedOptionChainQuery(query) {
		// A PopN is only called by one goroutine at a time.
		done := false
		return stream.NewScanner(func(ctx context.Context, items []OptionChain) (int, bool, error) {
			if done {
				return 0, true, nil
			}
			done = true
			chain, err := c.OptionChain(ctx, query)
			if err != nil {
				return 0, true, err
			}
			items[0] = chain
			return 1, true, nil
		}, opts...)
	}

	expScanner := c.expirationScanner(ctx, query.Symbol, opts...)
	return stream.Map(expScanner, func(ctx context.Context, exp Expiration) (OptionChain, error) {
		q := query
		q.FromDate = exp.ExpirationDate
		q.ToDate = exp.ExpirationDate
		return c.OptionChain(ctx, q)
	}, opts...)
}

// isBoundedOptionChainQuery reports whether q restricts the expirations
// returned, in which case a single request suffices.
func isBoundedOptionChainQuery(q OptionChainQuery) bool {
	return q.FromDate != "" || q.ToDate != "" || q.ExpMonth != ""
}

// expirationScanner returns a scanner over the expirations for symbol, which
// are looked up, using ctx, on its first call. stream.Map scans its input with
// a context of its own, so ctx is used rather than that passed to the PopN
// to honor the caller's deadline and values.
func (c *Client) expirationScanner(ctx context.Context, symbol string, opts ...stream.Option) *stream.Scanner[Expiration] {
	var (
		loaded bool
		exps   []Expiration
		idx    int
	)
	// A PopN is only called by one goroutine at a time.
	return stream.NewScanner(func(_ context.Context, items []Expiration) (int, bool, error) {
		if !loaded {
			loaded = true
			res, err := c.OptionExpirationChain(ctx, symbol)
			if err != nil {
				return 0, true, err
			}
			exps = res.ExpirationList
		}
		if idx >= len(exps) {
			return 0, true, nil
		}
		n := copy(items, exps[idx:])
		idx += n
		return n, idx >= len(exps), nil
	}, opts...)
}
