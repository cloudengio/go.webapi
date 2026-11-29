// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"cloudeng.io/algo/ratecontrol"
	"cloudeng.io/file/content"
	"cloudeng.io/webapi/operations"
)

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

var testOrder = Order{OrderType: "MARKET", Session: "NORMAL", Duration: "DAY", OrderStrategyType: "SINGLE"}

func TestOrderGuardDuplicate(t *testing.T) {
	ctx := context.Background()
	var posts atomic.Int32
	c := newTestClient(t, func(*http.Request) (*http.Response, error) {
		posts.Add(1)
		return jsonResponse(http.StatusCreated, nil, "Location", "https://x/orders/1"), nil
	})
	if _, err := c.PlaceOrder(ctx, "HASH1", testOrder); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceOrder(ctx, "HASH1", testOrder); !errors.Is(err, ErrDuplicateOrder) {
		t.Fatalf("got %v, want ErrDuplicateOrder", err)
	}
	// A different order, or the same order for a different account, is allowed.
	other := testOrder
	other.Quantity = 2
	if _, err := c.PlaceOrder(ctx, "HASH1", other); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceOrder(ctx, "HASH2", testOrder); err != nil {
		t.Fatal(err)
	}
	// Forget allows a deliberate resubmission.
	if err := c.OrderGuard().Forget("HASH1", testOrder); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceOrder(ctx, "HASH1", testOrder); err != nil {
		t.Fatal(err)
	}
	if got, want := posts.Load(), int32(4); got != want {
		t.Errorf("got %v posts, want %v", got, want)
	}

	// Replace is guarded separately from place.
	if _, err := c.ReplaceOrder(ctx, "HASH1", 1, testOrder); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReplaceOrder(ctx, "HASH1", 1, testOrder); !errors.Is(err, ErrDuplicateOrder) {
		t.Fatalf("got %v, want ErrDuplicateOrder", err)
	}
	if err := c.OrderGuard().ForgetReplace("HASH1", 1, testOrder); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReplaceOrder(ctx, "HASH1", 1, testOrder); err != nil {
		t.Fatal(err)
	}
}

func TestOrderGuardWindow(t *testing.T) {
	g := NewOrderGuard(time.Minute)
	now := time.Now()
	g.now = func() time.Time { return now }
	if err := g.acquire("k"); err != nil {
		t.Fatal(err)
	}
	if err := g.acquire("k"); !errors.Is(err, ErrDuplicateOrder) {
		t.Fatalf("got %v, want ErrDuplicateOrder", err)
	}
	now = now.Add(time.Minute)
	if err := g.acquire("k"); err != nil {
		t.Fatalf("expected the record to have expired: %v", err)
	}
}

func TestOrderGuardOutcomes(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name        string
		rt          roundTripFunc
		unknown     bool // the error should wrap ErrOrderOutcomeUnknown.
		guardRetain bool // a resubmission should be rejected as a duplicate.
	}{
		{"rejected", func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusBadRequest, nil), nil
		}, false, false},
		{"server error", func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusBadGateway, nil), nil
		}, true, true},
		{"timeout", func(*http.Request) (*http.Response, error) {
			return nil, timeoutError{}
		}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			c := newTestClient(t, func(req *http.Request) (*http.Response, error) {
				calls.Add(1)
				return tc.rt(req)
			})
			_, err := c.PlaceOrder(ctx, "HASH1", testOrder)
			if err == nil {
				t.Fatal("expected an error")
			}
			if got := errors.Is(err, ErrOrderOutcomeUnknown); got != tc.unknown {
				t.Errorf("ErrOrderOutcomeUnknown: got %v, want %v: %v", got, tc.unknown, err)
			}
			if got := calls.Load(); got != 1 {
				t.Errorf("got %v requests, want 1", got)
			}
			_, err = c.PlaceOrder(ctx, "HASH1", testOrder)
			if got := errors.Is(err, ErrDuplicateOrder); got != tc.guardRetain {
				t.Errorf("ErrDuplicateOrder: got %v, want %v: %v", got, tc.guardRetain, err)
			}
		})
	}
}

func TestOrderGuardAuthFailureReleases(t *testing.T) {
	ctx := context.Background()
	hc := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusCreated, nil), nil
	})}
	// No token is available so the request is never sent.
	auth := NewAuthenticator("cid", "csec", "https://127.0.0.1/cb")
	c := New(WithHTTPClient(hc), WithAuth(auth))
	for range 2 {
		_, err := c.PlaceOrder(ctx, "HASH1", testOrder)
		if !errors.Is(err, ErrNoToken) || errors.Is(err, ErrOrderOutcomeUnknown) {
			t.Fatalf("got %v, want ErrNoToken", err)
		}
	}
}

func TestPlaceOrderNotRetried(t *testing.T) {
	ctx := context.Background()
	var calls atomic.Int32
	hc := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return jsonResponse(http.StatusTooManyRequests, nil), nil
	})}
	rc := ratecontrol.New(ratecontrol.WithExponentialBackoff(time.Millisecond, 5, true))
	c := New(WithHTTPClient(hc),
		WithOrderGuard(nil),
		WithOperationOptions(operations.WithRateController(rc, http.StatusTooManyRequests)))
	if _, err := c.PlaceOrder(ctx, "HASH1", testOrder); err == nil {
		t.Fatal("expected an error")
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("got %v requests, want 1", got)
	}
	// Idempotent requests are still retried.
	calls.Store(0)
	if _, err := c.AccountNumbers(ctx); err == nil {
		t.Fatal("expected an error")
	}
	if got := calls.Load(); got <= 1 {
		t.Errorf("got %v requests, want > 1", got)
	}
}

func TestUnauthorizedInvalidatesToken(t *testing.T) {
	ctx := context.Background()
	var tokenCalls atomic.Int32
	auth := NewAuthenticator("cid", "csec", "https://127.0.0.1/cb",
		WithAuthHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			tokenCalls.Add(1)
			return jsonResponse(http.StatusOK, Token{AccessToken: "fresh", ExpiresIn: 1800}), nil
		})}),
		WithTokenStore(NewMemoryTokenStore(Token{AccessToken: "revoked", RefreshToken: "r"})))
	hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "Bearer fresh" {
			return jsonResponse(http.StatusUnauthorized, nil), nil
		}
		return jsonResponse(http.StatusOK, []AccountNumber{{HashValue: "H"}}), nil
	})}
	c := New(WithHTTPClient(hc), WithAuth(auth))
	nums, err := c.AccountNumbers(ctx)
	if err != nil || len(nums) != 1 {
		t.Fatalf("AccountNumbers: %v, %v", nums, err)
	}
	if got := tokenCalls.Load(); got != 1 {
		t.Errorf("got %v token refreshes, want 1", got)
	}
	tok, err := auth.Token(ctx)
	if err != nil || tok.AccessToken != "fresh" || tok.RefreshToken != "r" {
		t.Errorf("unexpected token: %+v, %v", tok, err)
	}
}

func TestRefreshRetainsRefreshToken(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryTokenStore(Token{})
	auth := NewAuthenticator("cid", "csec", "https://127.0.0.1/cb",
		WithAuthHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusOK, Token{AccessToken: "a2", ExpiresIn: 1800}), nil
		})}),
		WithTokenStore(store))
	tok, err := auth.Refresh(ctx, "r1")
	if err != nil || tok.RefreshToken != "r1" {
		t.Fatalf("Refresh: %+v, %v", tok, err)
	}
	if stored, _ := store.Load(ctx); stored.RefreshToken != "r1" {
		t.Errorf("stored refresh token: got %q, want r1", stored.RefreshToken)
	}
}

func TestTraderQueryValidation(t *testing.T) {
	ctx := context.Background()
	c := newTestClient(t, mockTraderTransport(t))
	if _, err := c.Orders(ctx, OrdersQuery{}); err == nil {
		t.Error("expected an error for missing entered times")
	}
	now := time.Now()
	if _, err := c.Transactions(ctx, "HASH1", TransactionsQuery{Types: []string{"TRADE"}}); err == nil {
		t.Error("expected an error for missing dates")
	}
	if _, err := c.Transactions(ctx, "HASH1", TransactionsQuery{StartDate: now, EndDate: now}); err == nil {
		t.Error("expected an error for missing types")
	}
	if got, want := formatAPITime(time.Date(2024, 3, 29, 1, 2, 3, 4e6, time.FixedZone("x", 3600))), "2024-03-29T00:02:03.004Z"; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestOptionChainCrawlerCancel is a regression test for Fetch returning,
// and the crawler closing its channel, whilst fetches were still running.
func TestOptionChainCrawlerCancel(t *testing.T) {
	for range 20 {
		ctx, cancel := context.WithCancel(context.Background())
		started := make(chan struct{}, 10)
		c := newTestClient(t, func(req *http.Request) (*http.Response, error) {
			if req.URL.Path == "/marketdata/v1/expirationchain" {
				return jsonResponse(http.StatusOK, ExpirationChain{ExpirationList: []Expiration{
					{ExpirationDate: "a"}, {ExpirationDate: "b"}, {ExpirationDate: "c"}}}), nil
			}
			started <- struct{}{}
			<-req.Context().Done()
			return nil, req.Context().Err()
		})
		cr, err := c.NewOptionChainCrawler(OptionChainCrawlerOptions{
			OptionChainQuery: OptionChainQuery{Symbol: "X"},
			Concurrency:      1,
		})
		if err != nil {
			t.Fatal(err)
		}
		go func() { <-started; cancel() }()
		ch := make(chan []content.Object[OptionChain, operations.Response])
		done := make(chan struct{})
		go func() {
			for range ch { //nolint:revive // drain
			}
			close(done)
		}()
		if err := cr.Run(ctx, ch); !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want context.Canceled", err)
		}
		<-done
		cancel()
	}
}

func TestOptionChainsStrikeCountNotBounded(t *testing.T) {
	ctx := context.Background()
	var expCalls atomic.Int32
	c := newTestClient(t, routeTransport(t, false, map[string]roundTripFunc{
		"GET /marketdata/v1/expirationchain": func(*http.Request) (*http.Response, error) {
			expCalls.Add(1)
			return jsonResponse(http.StatusOK, ExpirationChain{ExpirationList: []Expiration{{ExpirationDate: "2026-12-18"}}}), nil
		},
		"GET /marketdata/v1/chains": func(req *http.Request) (*http.Response, error) {
			if q := req.URL.Query(); q.Get("strikeCount") != "5" || q.Get("fromDate") != "2026-12-18" {
				t.Errorf("unexpected chains query: %q", req.URL.RawQuery)
			}
			return jsonResponse(http.StatusOK, OptionChain{Symbol: "AAPL"}), nil
		},
	}))
	for _, err := range c.OptionChains(ctx, OptionChainQuery{Symbol: "AAPL", StrikeCount: 5}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if expCalls.Load() != 1 {
		t.Errorf("expected expirations to be looked up")
	}
}
