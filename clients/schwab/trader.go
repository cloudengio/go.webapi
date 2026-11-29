// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// AccountNumbers returns the mapping of plain account numbers to encrypted
// account hash values for all linked accounts.
func (c *Client) AccountNumbers(ctx context.Context) ([]AccountNumber, error) {
	return doGet[[]AccountNumber](ctx, c, traderPrefix+"/accounts/accountNumbers", nil)
}

// Accounts returns details (and optionally positions) for all linked accounts.
func (c *Client) Accounts(ctx context.Context, fields ...AccountField) ([]Account, error) {
	return doGet[[]Account](ctx, c, traderPrefix+"/accounts", accountFieldsQuery(fields))
}

// Account returns details (and optionally positions) for the specified
// encrypted accountHash.
func (c *Client) Account(ctx context.Context, accountHash string, fields ...AccountField) (Account, error) {
	path, err := accountPath(accountHash, "")
	if err != nil {
		return Account{}, err
	}
	return doGet[Account](ctx, c, path, accountFieldsQuery(fields))
}

func accountFieldsQuery(fields []AccountField) url.Values {
	if len(fields) == 0 {
		return nil
	}
	parts := make([]string, len(fields))
	for i, f := range fields {
		parts[i] = string(f)
	}
	q := url.Values{}
	q.Set("fields", strings.Join(parts, ","))
	return q
}

// Orders returns orders across all linked accounts matching opts.
// opts.FromEnteredTime and opts.ToEnteredTime are required by the API.
func (c *Client) Orders(ctx context.Context, opts OrdersQuery) ([]Order, error) {
	q, err := opts.values()
	if err != nil {
		return nil, err
	}
	return doGet[[]Order](ctx, c, traderPrefix+"/orders", q)
}

// AccountOrders returns orders for accountHash matching opts.
// opts.FromEnteredTime and opts.ToEnteredTime are required by the API.
func (c *Client) AccountOrders(ctx context.Context, accountHash string, opts OrdersQuery) ([]Order, error) {
	path, err := accountPath(accountHash, "/orders")
	if err != nil {
		return nil, err
	}
	q, err := opts.values()
	if err != nil {
		return nil, err
	}
	return doGet[[]Order](ctx, c, path, q)
}

// apiTimeLayout is the ISO-8601 format, with milliseconds, used by the
// Trader API for date-time query parameters, eg. 2024-03-29T00:00:00.000Z.
const apiTimeLayout = "2006-01-02T15:04:05.000Z"

func formatAPITime(t time.Time) string {
	return t.UTC().Format(apiTimeLayout)
}

func (o OrdersQuery) values() (url.Values, error) {
	if o.FromEnteredTime.IsZero() || o.ToEnteredTime.IsZero() {
		return nil, errors.New("schwab: FromEnteredTime and ToEnteredTime must be set")
	}
	q := url.Values{}
	if o.MaxResults > 0 {
		q.Set("maxResults", strconv.Itoa(o.MaxResults))
	}
	q.Set("fromEnteredTime", formatAPITime(o.FromEnteredTime))
	q.Set("toEnteredTime", formatAPITime(o.ToEnteredTime))
	setIfNotEmpty(q, "status", o.Status)
	return q, nil
}

func orderPath(accountHash string, orderID int64) (string, error) {
	return accountPath(accountHash, "/orders/"+strconv.FormatInt(orderID, 10))
}

// Order returns a specific order by orderID for accountHash.
func (c *Client) Order(ctx context.Context, accountHash string, orderID int64) (Order, error) {
	path, err := orderPath(accountHash, orderID)
	if err != nil {
		return Order{}, err
	}
	return doGet[Order](ctx, c, path, nil)
}

// PlaceOrder submits a new order for accountHash and returns the Location
// header returned by the API, which is the URL of the new order and ends
// with its order ID.
//
// The request is issued at most once and is never retried automatically.
// If the client has an OrderGuard (the default), an identical order for the
// same account submitted within the guard's window is rejected with
// ErrDuplicateOrder. If the outcome of the request cannot be determined, eg.
// because of a network timeout, the error returned wraps
// ErrOrderOutcomeUnknown and the order may have been placed.
func (c *Client) PlaceOrder(ctx context.Context, accountHash string, order Order) (string, error) {
	path, err := accountPath(accountHash, "/orders")
	if err != nil {
		return "", err
	}
	return c.guardOrder("place", accountHash, 0, order, func() (string, error) {
		_, resp, err := doMutate[Order, struct{}](ctx, c, http.MethodPost, path, order, false)
		if err != nil {
			return "", err
		}
		return resp.Header.Get("Location"), nil
	})
}

// ReplaceOrder replaces an existing order on accountHash and returns the
// Location header returned by the API, which is the URL of the replacement
// order. It is protected against duplicate submission in the same way as
// PlaceOrder.
func (c *Client) ReplaceOrder(ctx context.Context, accountHash string, orderID int64, order Order) (string, error) {
	path, err := orderPath(accountHash, orderID)
	if err != nil {
		return "", err
	}
	return c.guardOrder("replace", accountHash, orderID, order, func() (string, error) {
		_, resp, err := doMutate[Order, struct{}](ctx, c, http.MethodPut, path, order, false)
		if err != nil {
			return "", err
		}
		return resp.Header.Get("Location"), nil
	})
}

// CancelOrder cancels an open order on accountHash.
func (c *Client) CancelOrder(ctx context.Context, accountHash string, orderID int64) error {
	path, err := orderPath(accountHash, orderID)
	if err != nil {
		return err
	}
	return doDelete(ctx, c, path)
}

// PreviewOrder previews an order for accountHash without placing it.
func (c *Client) PreviewOrder(ctx context.Context, accountHash string, order Order) (PreviewOrderResponse, error) {
	path, err := accountPath(accountHash, "/previewOrder")
	if err != nil {
		return PreviewOrderResponse{}, err
	}
	res, _, err := doMutate[Order, PreviewOrderResponse](ctx, c, http.MethodPost, path, order, true)
	return res, err
}

// Transactions returns transactions for accountHash matching opts.
// opts.StartDate, opts.EndDate and opts.Types are required by the API.
func (c *Client) Transactions(ctx context.Context, accountHash string, opts TransactionsQuery) ([]Transaction, error) {
	path, err := accountPath(accountHash, "/transactions")
	if err != nil {
		return nil, err
	}
	if opts.StartDate.IsZero() || opts.EndDate.IsZero() {
		return nil, errors.New("schwab: StartDate and EndDate must be set")
	}
	if len(opts.Types) == 0 {
		return nil, errors.New("schwab: at least one transaction type is required")
	}
	q := url.Values{}
	q.Set("startDate", formatAPITime(opts.StartDate))
	q.Set("endDate", formatAPITime(opts.EndDate))
	setIfNotEmpty(q, "symbol", opts.Symbol)
	q.Set("types", strings.Join(opts.Types, ","))
	return doGet[[]Transaction](ctx, c, path, q)
}

// Transaction returns a single transaction by transactionID for accountHash.
func (c *Client) Transaction(ctx context.Context, accountHash string, transactionID int64) (Transaction, error) {
	path, err := accountPath(accountHash, "/transactions/"+strconv.FormatInt(transactionID, 10))
	if err != nil {
		return Transaction{}, err
	}
	return doGet[Transaction](ctx, c, path, nil)
}

// UserPreferences returns the authenticated user's preferences and streamer info.
func (c *Client) UserPreferences(ctx context.Context) (UserPreference, error) {
	return doGet[UserPreference](ctx, c, traderPrefix+"/userPreference", nil)
}
