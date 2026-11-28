// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"iter"
	"sync"

	"cloudeng.io/algo/container/stream"
)

// OptionChains returns an iterator over OptionChain results for query.
//
// When query already bounds the request (via FromDate, ToDate, ExpMonth, or
// StrikeCount), OptionChains performs a single direct OptionChain lookup and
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

// OptionChainScanner returns a *stream.Scanner[OptionChain] for query.
// Callers must call Close on the returned scanner when done.
func (c *Client) OptionChainScanner(_ context.Context, query OptionChainQuery, opts ...stream.Option) *stream.Scanner[OptionChain] {
	if query.ContractType == "" {
		query.ContractType = "ALL"
	}
	if isBoundedOptionChainQuery(query) {
		var once sync.Once
		return stream.NewScanner(func(ctx context.Context, items []OptionChain) (int, bool, error) {
			var (
				chain OptionChain
				err   error
				ran   bool
			)
			once.Do(func() {
				ran = true
				chain, err = c.OptionChain(ctx, query)
			})
			if !ran || err != nil {
				return 0, true, err
			}
			items[0] = chain
			return 1, true, nil
		}, opts...)
	}

	expScanner := c.expirationScanner(query.Symbol, opts...)
	return stream.Map(expScanner, func(ctx context.Context, exp Expiration) (OptionChain, error) {
		q := query
		q.FromDate = exp.ExpirationDate
		q.ToDate = exp.ExpirationDate
		return c.OptionChain(ctx, q)
	}, opts...)
}

func isBoundedOptionChainQuery(q OptionChainQuery) bool {
	return q.FromDate != "" || q.ToDate != "" || q.ExpMonth != "" || q.StrikeCount > 0
}

func (c *Client) expirationScanner(symbol string, opts ...stream.Option) *stream.Scanner[Expiration] {
	var (
		once sync.Once
		exps []Expiration
		idx  int
	)
	return stream.NewScanner(func(ctx context.Context, items []Expiration) (int, bool, error) {
		var initErr error
		once.Do(func() {
			var res ExpirationChain
			res, initErr = c.OptionExpirationChain(ctx, symbol)
			if initErr == nil {
				exps = res.ExpirationList
			}
		})
		if initErr != nil {
			return 0, true, initErr
		}
		if idx >= len(exps) {
			return 0, true, nil
		}
		n := copy(items, exps[idx:])
		idx += n
		return n, idx >= len(exps), nil
	}, opts...)
}
