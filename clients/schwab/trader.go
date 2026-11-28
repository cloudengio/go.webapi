// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"errors"
	"fmt"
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
	if accountHash == "" {
		return Account{}, errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s", traderPrefix, url.PathEscape(accountHash))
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
func (c *Client) Orders(ctx context.Context, opts OrdersQuery) ([]Order, error) {
	return doGet[[]Order](ctx, c, traderPrefix+"/orders", opts.values())
}

// AccountOrders returns orders for accountHash matching opts.
func (c *Client) AccountOrders(ctx context.Context, accountHash string, opts OrdersQuery) ([]Order, error) {
	if accountHash == "" {
		return nil, errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/orders", traderPrefix, url.PathEscape(accountHash))
	return doGet[[]Order](ctx, c, path, opts.values())
}

func (o OrdersQuery) values() url.Values {
	q := url.Values{}
	if o.MaxResults > 0 {
		q.Set("maxResults", strconv.Itoa(o.MaxResults))
	}
	if !o.FromEnteredTime.IsZero() {
		q.Set("fromEnteredTime", o.FromEnteredTime.UTC().Format(time.RFC3339))
	}
	if !o.ToEnteredTime.IsZero() {
		q.Set("toEnteredTime", o.ToEnteredTime.UTC().Format(time.RFC3339))
	}
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	return q
}

// Order returns a specific order by orderID for accountHash.
func (c *Client) Order(ctx context.Context, accountHash string, orderID int64) (Order, error) {
	if accountHash == "" {
		return Order{}, errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/orders/%d", traderPrefix, url.PathEscape(accountHash), orderID)
	return doGet[Order](ctx, c, path, nil)
}

// PlaceOrder submits a new order for accountHash and returns the Location
// header (or order ID suffix) returned by the API, if present.
func (c *Client) PlaceOrder(ctx context.Context, accountHash string, order Order) (string, error) {
	if accountHash == "" {
		return "", errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/orders", traderPrefix, url.PathEscape(accountHash))
	_, resp, err := doMutate[Order, struct{}](ctx, c, http.MethodPost, path, order)
	if err != nil {
		return "", err
	}
	if resp != nil {
		return resp.Header.Get("Location"), nil
	}
	return "", nil
}

// ReplaceOrder replaces an existing order on accountHash and returns the
// Location header returned by the API, if present.
func (c *Client) ReplaceOrder(ctx context.Context, accountHash string, orderID int64, order Order) (string, error) {
	if accountHash == "" {
		return "", errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/orders/%d", traderPrefix, url.PathEscape(accountHash), orderID)
	_, resp, err := doMutate[Order, struct{}](ctx, c, http.MethodPut, path, order)
	if err != nil {
		return "", err
	}
	if resp != nil {
		return resp.Header.Get("Location"), nil
	}
	return "", nil
}

// CancelOrder cancels an open order on accountHash.
func (c *Client) CancelOrder(ctx context.Context, accountHash string, orderID int64) error {
	if accountHash == "" {
		return errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/orders/%d", traderPrefix, url.PathEscape(accountHash), orderID)
	return doDelete(ctx, c, path)
}

// PreviewOrder previews an order for accountHash without placing it.
func (c *Client) PreviewOrder(ctx context.Context, accountHash string, order Order) (PreviewOrderResponse, error) {
	if accountHash == "" {
		return PreviewOrderResponse{}, errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/previewOrder", traderPrefix, url.PathEscape(accountHash))
	res, _, err := doMutate[Order, PreviewOrderResponse](ctx, c, http.MethodPost, path, order)
	return res, err
}

// Transactions returns transactions for accountHash matching opts.
func (c *Client) Transactions(ctx context.Context, accountHash string, opts TransactionsQuery) ([]Transaction, error) {
	if accountHash == "" {
		return nil, errors.New("schwab: accountHash must not be empty")
	}
	q := url.Values{}
	if !opts.StartDate.IsZero() {
		q.Set("startDate", opts.StartDate.UTC().Format(time.RFC3339))
	}
	if !opts.EndDate.IsZero() {
		q.Set("endDate", opts.EndDate.UTC().Format(time.RFC3339))
	}
	if opts.Symbol != "" {
		q.Set("symbol", opts.Symbol)
	}
	if len(opts.Types) > 0 {
		q.Set("types", strings.Join(opts.Types, ","))
	}
	path := fmt.Sprintf("%s/accounts/%s/transactions", traderPrefix, url.PathEscape(accountHash))
	return doGet[[]Transaction](ctx, c, path, q)
}

// Transaction returns a single transaction by transactionID for accountHash.
func (c *Client) Transaction(ctx context.Context, accountHash string, transactionID int64) (Transaction, error) {
	if accountHash == "" {
		return Transaction{}, errors.New("schwab: accountHash must not be empty")
	}
	path := fmt.Sprintf("%s/accounts/%s/transactions/%d", traderPrefix, url.PathEscape(accountHash), transactionID)
	return doGet[Transaction](ctx, c, path, nil)
}

// UserPreferences returns the authenticated user's preferences and streamer info.
func (c *Client) UserPreferences(ctx context.Context) (UserPreference, error) {
	return doGet[UserPreference](ctx, c, traderPrefix+"/userPreference", nil)
}
