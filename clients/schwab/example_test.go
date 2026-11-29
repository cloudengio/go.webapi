// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"

	"cloudeng.io/algo/container/stream"
	"cloudeng.io/file/content"
	"cloudeng.io/webapi/clients/schwab"
	"cloudeng.io/webapi/operations"
)

type exampleRoundTripper func(*http.Request) (*http.Response, error)

func (f exampleRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func exampleClient() *schwab.Client {
	hc := &http.Client{
		Transport: exampleRoundTripper(func(req *http.Request) (*http.Response, error) {
			var body string
			switch req.URL.Path {
			case "/marketdata/v1/expirationchain":
				body = `{"expirationList":[{"expirationDate":"2026-12-18"},{"expirationDate":"2027-01-15"}]}`
			case "/marketdata/v1/chains":
				exp := req.URL.Query().Get("fromDate")
				if exp == "" {
					exp = "2026-12-18"
				}
				body = fmt.Sprintf(
					`{"symbol":"AAPL","status":"SUCCESS","callExpDateMap":{%q:{"200.0":[{"symbol":"AAPL_%s_C200","putCall":"CALL","strikePrice":200}]}}}`,
					exp, exp,
				)
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(bytes.NewReader(nil)),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(body)),
			}, nil
		}),
	}
	auth := schwab.NewAuthenticator(
		"client-id",
		"client-secret",
		"https://127.0.0.1:8443/callback",
		schwab.WithTokenStore(schwab.NewMemoryTokenStore(schwab.Token{
			AccessToken: "example-token",
			ExpiresAt:   time.Now().Add(time.Hour),
		})),
	)
	return schwab.New(schwab.WithHTTPClient(hc), schwab.WithAuth(auth))
}

func ExampleAuthenticator() {
	ctx := context.Background()
	store := schwab.NewMemoryTokenStore(schwab.Token{})
	auth := schwab.NewAuthenticator(
		"your-app-key",
		"your-app-secret",
		"https://127.0.0.1:8443/callback",
		schwab.WithTokenStore(store),
	)

	// 1. Direct the user to auth.AuthURL(state) in a browser and capture the
	//    authorization code returned to the redirect URI.
	_ = auth.AuthURL("csrf-state")

	// 2. Exchange the code once; Authenticator automatically refreshes and
	//    persists tokens via store on subsequent API calls.
	if _, err := auth.ExchangeCode(ctx, "authorization-code"); err != nil {
		return
	}

	client := schwab.New(schwab.WithAuth(auth))
	_, _ = client.AccountNumbers(ctx)
}

func ExampleClient_OptionChain() {
	ctx := context.Background()
	client := exampleClient()

	// Direct single-request lookup (useful when bounded by date or strike count).
	chain, err := client.OptionChain(ctx, schwab.OptionChainQuery{
		Symbol:       "AAPL",
		ContractType: "ALL",
		FromDate:     "2026-12-18",
		ToDate:       "2026-12-18",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	for exp, strikes := range chain.CallExpDateMap {
		for strike, contracts := range strikes {
			fmt.Println(exp, strike, contracts[0].Symbol)
		}
	}
	// Output:
	// 2026-12-18 200.0 AAPL_2026-12-18_C200
}

func ExampleClient_OptionChains() {
	ctx := context.Background()
	client := exampleClient()

	// Stream all expirations and strikes without managing pagination.
	var symbols []string
	for chain, err := range client.OptionChains(ctx, schwab.OptionChainQuery{
		Symbol:                 "AAPL",
		IncludeUnderlyingQuote: true,
	}, stream.WithConcurrency(4)) {
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		for _, strikes := range chain.CallExpDateMap {
			for _, contracts := range strikes {
				for _, c := range contracts {
					symbols = append(symbols, c.Symbol)
				}
			}
		}
	}
	sort.Strings(symbols)
	for _, s := range symbols {
		fmt.Println(s)
	}
	// Output:
	// AAPL_2026-12-18_C200
	// AAPL_2027-01-15_C200
}

func ExampleClient_NewOptionChainCrawler() {
	ctx := context.Background()
	client := exampleClient()

	// Use operations.Crawler when persisting raw responses as content.Object
	// records for offline/local analysis.
	crawler, err := client.NewOptionChainCrawler(schwab.OptionChainCrawlerOptions{
		OptionChainQuery: schwab.OptionChainQuery{Symbol: "AAPL", IncludeUnderlyingQuote: true},
		Concurrency:      4,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var (
		mu      sync.Mutex
		symbols []string
	)
	err = operations.RunCrawl(ctx, crawler, func(_ context.Context, objs []content.Object[schwab.OptionChain, operations.Response]) error {
		mu.Lock()
		defer mu.Unlock()
		for _, obj := range objs {
			if obj.Response.Error != nil {
				return obj.Response.Error
			}
			for _, strikes := range obj.Value.CallExpDateMap {
				for _, contracts := range strikes {
					for _, c := range contracts {
						symbols = append(symbols, c.Symbol)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	sort.Strings(symbols)
	for _, s := range symbols {
		fmt.Println(s)
	}
	// Output:
	// AAPL_2026-12-18_C200
	// AAPL_2027-01-15_C200
}
