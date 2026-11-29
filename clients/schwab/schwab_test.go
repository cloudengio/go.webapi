// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloudeng.io/algo/container/stream"
	"cloudeng.io/file/content"
	"cloudeng.io/webapi/operations"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(status int, body any, headers ...string) *http.Response {
	var b []byte
	if body != nil {
		var err error
		b, err = json.Marshal(body)
		if err != nil {
			panic(err)
		}
	}
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		h.Set(headers[i], headers[i+1])
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     h,
		Body:       io.NopCloser(bytes.NewReader(b)),
	}
}

func routeTransport(t *testing.T, checkAuth bool, routes map[string]roundTripFunc) roundTripFunc {
	t.Helper()
	return func(req *http.Request) (*http.Response, error) {
		if checkAuth {
			if got := req.Header.Get("Authorization"); got != "Bearer test-token" {
				t.Errorf("missing/wrong Authorization header on %s %s: %q", req.Method, req.URL.Path, got)
			}
		}
		key := req.Method + " " + req.URL.Path
		if fn, ok := routes[key]; ok {
			return fn(req)
		}
		// RoundTrip may run on goroutines other than the test's, where
		// t.Fatalf must not be called.
		t.Errorf("unexpected request: %s %s", req.Method, req.URL.String())
		return jsonResponse(http.StatusNotFound, nil), nil
	}
}

func TestAuthenticatorAuthURL(t *testing.T) {
	auth := NewAuthenticator("my-client-id", "my-secret", "https://127.0.0.1:8443/cb")
	u, err := url.Parse(auth.AuthURL("state-123"))
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}
	if got, want := u.Scheme+"://"+u.Host+u.Path, DefaultAuthorizeURL; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	q := u.Query()
	if q.Get("client_id") != "my-client-id" ||
		q.Get("redirect_uri") != "https://127.0.0.1:8443/cb" ||
		q.Get("response_type") != "code" ||
		q.Get("state") != "state-123" {
		t.Fatalf("unexpected query params: %v", q)
	}
}

func mockTokenTransport(t *testing.T, tokenCalls *atomic.Int32) roundTripFunc {
	t.Helper()
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("cid:csec"))
	return func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			t.Errorf("got method %s, want POST", req.Method)
		}
		if got := req.Header.Get("Authorization"); got != wantBasic {
			t.Errorf("got Authorization %q, want %q", got, wantBasic)
		}
		body, _ := io.ReadAll(req.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Errorf("parse form: %v", err)
			return jsonResponse(http.StatusBadRequest, nil), nil
		}
		n := tokenCalls.Add(1)
		switch form.Get("grant_type") {
		case "authorization_code":
			if form.Get("code") != "auth-code-1" || form.Get("redirect_uri") != "https://127.0.0.1/cb" {
				t.Errorf("unexpected form: %v", form)
			}
			return jsonResponse(http.StatusOK, Token{
				AccessToken:  "access-1",
				RefreshToken: "refresh-1",
				TokenType:    "Bearer",
				ExpiresIn:    1800,
			}), nil
		case "refresh_token":
			if form.Get("refresh_token") != "refresh-1" {
				t.Errorf("unexpected refresh_token: %q", form.Get("refresh_token"))
			}
			return jsonResponse(http.StatusOK, Token{
				AccessToken:  fmt.Sprintf("access-%d", n),
				RefreshToken: "refresh-2",
				TokenType:    "Bearer",
				ExpiresIn:    1800,
			}), nil
		default:
			t.Errorf("unexpected grant_type %q", form.Get("grant_type"))
			return jsonResponse(http.StatusBadRequest, nil), nil
		}
	}
}

func TestAuthenticatorExchangeAndRefresh(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	var tokenCalls atomic.Int32

	store := NewMemoryTokenStore(Token{})
	auth := NewAuthenticator(
		"cid", "csec", "https://127.0.0.1/cb",
		WithAuthHTTPClient(&http.Client{Transport: mockTokenTransport(t, &tokenCalls)}),
		WithTokenStore(store),
		WithTokenSkew(60*time.Second),
	)
	auth.now = func() time.Time { return now }

	ctx := context.Background()
	tok, err := auth.ExchangeCode(ctx, "auth-code-1")
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if tok.AccessToken != "access-1" || tok.RefreshToken != "refresh-1" {
		t.Fatalf("unexpected token: %+v", tok)
	}
	if !tok.ExpiresAt.Equal(now.Add(1800 * time.Second)) {
		t.Fatalf("unexpected ExpiresAt: %v", tok.ExpiresAt)
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com", nil)
	if err := auth.WithAuthorization(ctx, req); err != nil {
		t.Fatalf("WithAuthorization: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer access-1" {
		t.Fatalf("got header %q, want Bearer access-1", got)
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("expected 1 token call, got %d", tokenCalls.Load())
	}

	// Advance clock into skew window and fire concurrent WithAuthorization calls;
	// only one refresh should occur.
	now = now.Add(1750 * time.Second)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			r, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com", nil)
			if err := auth.WithAuthorization(ctx, r); err != nil {
				t.Errorf("concurrent WithAuthorization: %v", err)
				return
			}
			if got := r.Header.Get("Authorization"); got != "Bearer access-2" {
				t.Errorf("got header %q, want Bearer access-2", got)
			}
		})
	}
	wg.Wait()

	if tokenCalls.Load() != 2 {
		t.Fatalf("expected exactly 2 token calls, got %d", tokenCalls.Load())
	}
	stored, err := store.Load(ctx)
	if err != nil || stored.AccessToken != "access-2" || stored.RefreshToken != "refresh-2" {
		t.Fatalf("unexpected stored token: %+v, err=%v", stored, err)
	}
}

func TestAuthenticatorErrors(t *testing.T) {
	ctx := context.Background()
	auth := NewAuthenticator("cid", "csec", "https://127.0.0.1/cb")
	if _, err := auth.ExchangeCode(ctx, ""); err == nil {
		t.Fatal("expected error for empty code")
	}
	if _, err := auth.Refresh(ctx, ""); !errors.Is(err, ErrNoToken) {
		t.Fatalf("got %v, want ErrNoToken", err)
	}
	if _, err := auth.Token(ctx); !errors.Is(err, ErrNoToken) {
		t.Fatalf("got %v, want ErrNoToken", err)
	}
}

func newTestClient(t *testing.T, fn roundTripFunc) *Client {
	t.Helper()
	hc := &http.Client{Transport: fn}
	auth := NewAuthenticator(
		"cid", "csec", "https://127.0.0.1/cb",
		WithTokenStore(NewMemoryTokenStore(Token{
			AccessToken: "test-token",
			ExpiresAt:   time.Now().Add(time.Hour),
		})),
	)
	return New(WithHTTPClient(hc), WithAuth(auth))
}

func mockTraderTransport(t *testing.T) roundTripFunc {
	t.Helper()
	return routeTransport(t, true, map[string]roundTripFunc{
		"GET /trader/v1/accounts/accountNumbers": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, []AccountNumber{{AccountNumber: "1234", HashValue: "HASH1"}}), nil
		},
		"GET /trader/v1/accounts": func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("fields") != "positions" {
				t.Errorf("expected fields=positions, got %q", req.URL.RawQuery)
			}
			return jsonResponse(http.StatusOK, []Account{{SecuritiesAccount: SecuritiesAccount{AccountNumber: "1234"}}}), nil
		},
		"GET /trader/v1/accounts/HASH1": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, Account{SecuritiesAccount: SecuritiesAccount{AccountNumber: "1234"}}), nil
		},
		"GET /trader/v1/orders": func(req *http.Request) (*http.Response, error) {
			q := req.URL.Query()
			if q.Get("status") != "FILLED" {
				t.Errorf("expected status=FILLED, got %q", req.URL.RawQuery)
			}
			for _, k := range []string{"fromEnteredTime", "toEnteredTime"} {
				if _, err := time.Parse(apiTimeLayout, q.Get(k)); err != nil {
					t.Errorf("%v: %q is not in the API time format: %v", k, q.Get(k), err)
				}
			}
			return jsonResponse(http.StatusOK, []Order{{OrderID: 42, Status: "FILLED"}}), nil
		},
		"GET /trader/v1/accounts/HASH1/orders": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, []Order{{OrderID: 43}}), nil
		},
		"GET /trader/v1/accounts/HASH1/orders/43": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, Order{OrderID: 43}), nil
		},
		"POST /trader/v1/accounts/HASH1/orders": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusCreated, nil, "Location", "https://api.schwabapi.com/trader/v1/accounts/HASH1/orders/99"), nil
		},
		"PUT /trader/v1/accounts/HASH1/orders/99": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusCreated, nil, "Location", "https://api.schwabapi.com/trader/v1/accounts/HASH1/orders/100"), nil
		},
		"DELETE /trader/v1/accounts/HASH1/orders/100": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, nil), nil
		},
		"POST /trader/v1/accounts/HASH1/previewOrder": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, PreviewOrderResponse{OrderID: 101}), nil
		},
		"GET /trader/v1/accounts/HASH1/transactions": func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("types") != "TRADE,DIVIDEND_OR_INTEREST" {
				t.Errorf("unexpected types query: %q", req.URL.RawQuery)
			}
			return jsonResponse(http.StatusOK, []Transaction{{ActivityID: 7, Type: "TRADE"}}), nil
		},
		"GET /trader/v1/accounts/HASH1/transactions/7": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, Transaction{ActivityID: 7, Type: "TRADE"}), nil
		},
		"GET /trader/v1/userPreference": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, UserPreference{Accounts: []AccountPreference{{AccountNumber: "1234", PrimaryAccount: true}}}), nil
		},
	})
}

func TestTraderAccountsAndPreferences(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockTraderTransport(t))

	nums, err := c.AccountNumbers(ctx)
	if err != nil || len(nums) != 1 || nums[0].HashValue != "HASH1" {
		t.Fatalf("AccountNumbers: %+v, err=%v", nums, err)
	}
	accts, err := c.Accounts(ctx, AccountFieldPositions)
	if err != nil || len(accts) != 1 {
		t.Fatalf("Accounts: %+v, err=%v", accts, err)
	}
	acct, err := c.Account(ctx, "HASH1")
	if err != nil || acct.SecuritiesAccount.AccountNumber != "1234" {
		t.Fatalf("Account: %+v, err=%v", acct, err)
	}
	pref, err := c.UserPreferences(ctx)
	if err != nil || len(pref.Accounts) != 1 || !pref.Accounts[0].PrimaryAccount {
		t.Fatalf("UserPreferences: %+v, err=%v", pref, err)
	}
	if _, err := c.Account(ctx, ""); err == nil {
		t.Fatal("expected error for empty accountHash")
	}
}

func TestTraderOrderQueries(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockTraderTransport(t))

	now := time.Now()
	orders, err := c.Orders(ctx, OrdersQuery{MaxResults: 10, Status: "FILLED", FromEnteredTime: now.Add(-time.Hour), ToEnteredTime: now})
	if err != nil || len(orders) != 1 || orders[0].OrderID != 42 {
		t.Fatalf("Orders: %+v, err=%v", orders, err)
	}
	aOrders, err := c.AccountOrders(ctx, "HASH1", OrdersQuery{FromEnteredTime: time.Now().Add(-time.Hour), ToEnteredTime: time.Now()})
	if err != nil || len(aOrders) != 1 || aOrders[0].OrderID != 43 {
		t.Fatalf("AccountOrders: %+v, err=%v", aOrders, err)
	}
	ord, err := c.Order(ctx, "HASH1", 43)
	if err != nil || ord.OrderID != 43 {
		t.Fatalf("Order: %+v, err=%v", ord, err)
	}
}

func TestTraderOrderMutations(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockTraderTransport(t))

	loc, err := c.PlaceOrder(ctx, "HASH1", Order{OrderType: "MARKET", Session: "NORMAL", Duration: "DAY", OrderStrategyType: "SINGLE"})
	if err != nil || !strings.HasSuffix(loc, "/orders/99") {
		t.Fatalf("PlaceOrder: loc=%q, err=%v", loc, err)
	}
	loc, err = c.ReplaceOrder(ctx, "HASH1", 99, Order{OrderType: "LIMIT", Price: 150})
	if err != nil || !strings.HasSuffix(loc, "/orders/100") {
		t.Fatalf("ReplaceOrder: loc=%q, err=%v", loc, err)
	}
	if err := c.CancelOrder(ctx, "HASH1", 100); err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	prev, err := c.PreviewOrder(ctx, "HASH1", Order{OrderType: "MARKET"})
	if err != nil || prev.OrderID != 101 {
		t.Fatalf("PreviewOrder: %+v, err=%v", prev, err)
	}
}

func TestTraderTransactions(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockTraderTransport(t))

	txs, err := c.Transactions(ctx, "HASH1", TransactionsQuery{
		StartDate: time.Now().Add(-24 * time.Hour),
		EndDate:   time.Now(),
		Types:     []string{"TRADE", "DIVIDEND_OR_INTEREST"},
		Symbol:    "AAPL",
	})
	if err != nil || len(txs) != 1 || txs[0].ActivityID != 7 {
		t.Fatalf("Transactions: %+v, err=%v", txs, err)
	}
	tx, err := c.Transaction(ctx, "HASH1", 7)
	if err != nil || tx.ActivityID != 7 {
		t.Fatalf("Transaction: %+v, err=%v", tx, err)
	}
}

func mockMarketDataTransport(t *testing.T) roundTripFunc {
	t.Helper()
	return routeTransport(t, false, map[string]roundTripFunc{
		"GET /marketdata/v1/quotes": func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("symbols") != "AAPL,MSFT" {
				t.Errorf("unexpected symbols: %q", req.URL.RawQuery)
			}
			return jsonResponse(http.StatusOK, map[string]QuoteResponse{
				"AAPL": {Symbol: "AAPL", Quote: &Quote{LastPrice: 200.5}},
			}), nil
		},
		"GET /marketdata/v1/AAPL/quotes": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, map[string]QuoteResponse{
				"AAPL": {Symbol: "AAPL", Quote: &Quote{LastPrice: 201.0}},
			}), nil
		},
		"GET /marketdata/v1/chains": func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("symbol") != "AAPL" || req.URL.Query().Get("contractType") != "CALL" {
				t.Errorf("unexpected chains query: %q", req.URL.RawQuery)
			}
			return jsonResponse(http.StatusOK, OptionChain{Symbol: "AAPL", Status: "SUCCESS"}), nil
		},
		"GET /marketdata/v1/expirationchain": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, ExpirationChain{ExpirationList: []Expiration{{ExpirationDate: "2026-12-18"}}}), nil
		},
		"GET /marketdata/v1/pricehistory": func(req *http.Request) (*http.Response, error) {
			if req.URL.Query().Get("symbol") != "AAPL" || req.URL.Query().Get("needExtendedHoursData") != "true" {
				t.Errorf("unexpected pricehistory query: %q", req.URL.RawQuery)
			}
			return jsonResponse(http.StatusOK, PriceHistory{Symbol: "AAPL", Candles: []Candle{{Close: 200}}}), nil
		},
		"GET /marketdata/v1/markets": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, map[string]map[string]MarketHours{
				"equity": {"EQ": {MarketType: "EQUITY", IsOpen: true}},
			}), nil
		},
		"GET /marketdata/v1/markets/equity": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, map[string]map[string]MarketHours{
				"equity": {"EQ": {MarketType: "EQUITY", IsOpen: true}},
			}), nil
		},
		"GET /marketdata/v1/movers/$SPX": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, MoversResponse{Screeners: []Screener{{Symbol: "NVDA"}}}), nil
		},
		"GET /marketdata/v1/instruments": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, InstrumentsResponse{Instruments: []MarketInstrument{{Symbol: "AAPL"}}}), nil
		},
		"GET /marketdata/v1/instruments/037833100": func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, InstrumentsResponse{Instruments: []MarketInstrument{{CUSIP: "037833100", Symbol: "AAPL"}}}), nil
		},
	})
}

func TestMarketDataQuotesAndHistory(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockMarketDataTransport(t))

	quotes, err := c.Quotes(ctx, []string{"AAPL", "MSFT"}, QuotesQuery{Fields: []string{"quote"}, Indicative: true})
	if err != nil || quotes["AAPL"].Quote.LastPrice != 200.5 {
		t.Fatalf("Quotes: %+v, err=%v", quotes, err)
	}
	quote, err := c.Quote(ctx, "AAPL", "quote")
	if err != nil || quote["AAPL"].Quote.LastPrice != 201.0 {
		t.Fatalf("Quote: %+v, err=%v", quote, err)
	}
	chain, err := c.OptionChain(ctx, OptionChainQuery{Symbol: "AAPL", ContractType: "CALL", StrikeCount: 5, IncludeUnderlyingQuote: true})
	if err != nil || chain.Status != "SUCCESS" {
		t.Fatalf("OptionChain: %+v, err=%v", chain, err)
	}
	exp, err := c.OptionExpirationChain(ctx, "AAPL")
	if err != nil || len(exp.ExpirationList) != 1 {
		t.Fatalf("OptionExpirationChain: %+v, err=%v", exp, err)
	}
	ext := true
	hist, err := c.PriceHistory(ctx, PriceHistoryQuery{
		Symbol:                "AAPL",
		PeriodType:            "day",
		Period:                1,
		FrequencyType:         "minute",
		Frequency:             5,
		StartDate:             time.UnixMilli(1700000000000),
		EndDate:               time.UnixMilli(1700003600000),
		NeedExtendedHoursData: &ext,
	})
	if err != nil || len(hist.Candles) != 1 || hist.Candles[0].Close != 200 {
		t.Fatalf("PriceHistory: %+v, err=%v", hist, err)
	}
	if _, err := c.Quotes(ctx, nil, QuotesQuery{}); err == nil {
		t.Fatal("expected error for empty symbols")
	}
}

func TestMarketDataMarketsMoversInstruments(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockMarketDataTransport(t))

	mkts, err := c.Markets(ctx, []string{"equity"}, "2026-11-28")
	if err != nil || !mkts["equity"]["EQ"].IsOpen {
		t.Fatalf("Markets: %+v, err=%v", mkts, err)
	}
	mkt, err := c.Market(ctx, "equity", "2026-11-28")
	if err != nil || !mkt["equity"]["EQ"].IsOpen {
		t.Fatalf("Market: %+v, err=%v", mkt, err)
	}
	freq := 0
	movers, err := c.Movers(ctx, "$SPX", MoversQuery{Sort: "VOLUME", Frequency: &freq})
	if err != nil || len(movers.Screeners) != 1 || movers.Screeners[0].Symbol != "NVDA" {
		t.Fatalf("Movers: %+v, err=%v", movers, err)
	}
	insts, err := c.Instruments(ctx, "AAPL", "symbol-search")
	if err != nil || len(insts.Instruments) != 1 {
		t.Fatalf("Instruments: %+v, err=%v", insts, err)
	}
	byCUSIP, err := c.InstrumentByCUSIP(ctx, "037833100")
	if err != nil || byCUSIP.Instruments[0].CUSIP != "037833100" {
		t.Fatalf("InstrumentByCUSIP: %+v, err=%v", byCUSIP, err)
	}
}

func TestHTTPErrorPropagation(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusUnauthorized, map[string]string{"message": "unauthorized"}), nil
	})
	if _, err := c.AccountNumbers(ctx); err == nil {
		t.Fatal("expected error on 401 response")
	}
}

func TestOptionChainCrawler(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, routeTransport(t, false, map[string]roundTripFunc{
		"GET /marketdata/v1/expirationchain": func(req *http.Request) (*http.Response, error) {
			if got := req.URL.Query().Get("symbol"); got != "AAPL" {
				t.Errorf("got symbol %q, want AAPL", got)
			}
			return jsonResponse(http.StatusOK, ExpirationChain{
				ExpirationList: []Expiration{
					{ExpirationDate: "2026-12-18"},
					{ExpirationDate: "2027-01-15"},
				},
			}), nil
		},
		"GET /marketdata/v1/chains": func(req *http.Request) (*http.Response, error) {
			q := req.URL.Query()
			if q.Get("fromDate") != q.Get("toDate") || q.Get("contractType") != "ALL" {
				t.Errorf("unexpected chains query: %q", req.URL.RawQuery)
			}
			exp := q.Get("fromDate")
			return jsonResponse(http.StatusOK, OptionChain{
				Symbol: "AAPL",
				Status: "SUCCESS",
				CallExpDateMap: map[string]map[string][]OptionContract{
					exp: {"200.0": {{Symbol: "AAPL_" + exp + "_C200", PutCall: "CALL", StrikePrice: 200}}},
				},
			}), nil
		},
	}))

	crawler, err := c.NewOptionChainCrawler(OptionChainCrawlerOptions{
		OptionChainQuery: OptionChainQuery{Symbol: "AAPL", IncludeUnderlyingQuote: true},
		Concurrency:      2,
	})
	if err != nil {
		t.Fatalf("NewOptionChainCrawler: %v", err)
	}

	var mu sync.Mutex
	gotExps := map[string]bool{}
	err = operations.RunCrawl(ctx, crawler, func(_ context.Context, objs []content.Object[OptionChain, operations.Response]) error {
		mu.Lock()
		defer mu.Unlock()
		for _, obj := range objs {
			if obj.Type != OptionChainContentType {
				t.Errorf("got type %q, want %q", obj.Type, OptionChainContentType)
			}
			if obj.Response.Error != nil {
				t.Errorf("unexpected object error: %v", obj.Response.Error)
			}
			for exp := range obj.Value.CallExpDateMap {
				gotExps[exp] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("RunCrawl: %v", err)
	}
	if !gotExps["2026-12-18"] || !gotExps["2027-01-15"] || len(gotExps) != 2 {
		t.Fatalf("unexpected crawled expirations: %v", gotExps)
	}

	if _, err := c.NewOptionChainCrawler(OptionChainCrawlerOptions{}); err == nil {
		t.Fatal("expected error for empty symbol")
	}
}

func TestOptionChainsStream(t *testing.T) {
	ctx := context.Background()
	var expCalls atomic.Int32
	c := newTestClient(t, routeTransport(t, false, map[string]roundTripFunc{
		"GET /marketdata/v1/expirationchain": func(*http.Request) (*http.Response, error) {
			expCalls.Add(1)
			return jsonResponse(http.StatusOK, ExpirationChain{
				ExpirationList: []Expiration{
					{ExpirationDate: "2026-12-18"},
					{ExpirationDate: "2027-01-15"},
				},
			}), nil
		},
		"GET /marketdata/v1/chains": func(req *http.Request) (*http.Response, error) {
			exp := req.URL.Query().Get("fromDate")
			return jsonResponse(http.StatusOK, OptionChain{
				Symbol: "AAPL",
				Status: "SUCCESS",
				CallExpDateMap: map[string]map[string][]OptionContract{
					exp: {"200.0": {{Symbol: "AAPL_" + exp + "_C200"}}},
				},
			}), nil
		},
	}))

	// Unbounded query: scans expirations and streams each chain.
	gotExps := map[string]bool{}
	for chain, err := range c.OptionChains(ctx, OptionChainQuery{Symbol: "AAPL"}, stream.WithConcurrency(2)) {
		if err != nil {
			t.Fatalf("OptionChains: %v", err)
		}
		for exp := range chain.CallExpDateMap {
			gotExps[exp] = true
		}
	}
	if expCalls.Load() != 1 || len(gotExps) != 2 || !gotExps["2026-12-18"] || !gotExps["2027-01-15"] {
		t.Fatalf("unexpected stream result: expCalls=%d gotExps=%v", expCalls.Load(), gotExps)
	}

	// Bounded query: skips expirationchain and calls /chains directly once.
	count := 0
	for chain, err := range c.OptionChains(ctx, OptionChainQuery{Symbol: "AAPL", FromDate: "2026-12-18", ToDate: "2026-12-18"}) {
		if err != nil {
			t.Fatalf("bounded OptionChains: %v", err)
		}
		if chain.Symbol != "AAPL" {
			t.Fatalf("unexpected symbol %q", chain.Symbol)
		}
		count++
	}
	if expCalls.Load() != 1 || count != 1 {
		t.Fatalf("expected 1 direct chain call (expCalls=%d, count=%d)", expCalls.Load(), count)
	}

	// Empty symbol error propagates through the iterator.
	var gotErr error
	for _, err := range c.OptionChains(ctx, OptionChainQuery{}) {
		gotErr = err
	}
	if gotErr == nil {
		t.Fatal("expected error for empty symbol")
	}
}
