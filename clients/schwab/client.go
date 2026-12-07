// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"cloudeng.io/net/http/httpauth"
	"cloudeng.io/webapi/operations"
)

const (
	// DefaultBaseURL is the base URL for the Schwab Developer API.
	DefaultBaseURL = "https://api.schwabapi.com"

	traderPrefix     = "/trader/v1"
	marketDataPrefix = "/marketdata/v1"
)

// Option configures a Client.
type Option func(c *Client)

// WithHTTPClient sets the underlying HTTP client used by the Schwab client.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.opOpts = append(c.opOpts, operations.WithHTTPClient(client))
		}
	}
}

// WithAuth sets the httpauth.Authorizer implementation (such as *Authenticator)
// used to authorize API requests.
//
// If auth also implements Invalidate() (as *Authenticator does), it is called
// when a request is rejected with 401 Unauthorized so that the next request
// obtains a fresh access token; idempotent requests (GET and DELETE) are then
// retried once.
func WithAuth(auth httpauth.Authorizer) Option {
	return func(c *Client) {
		if auth != nil {
			c.auth = auth
		}
	}
}

// WithOrderGuard sets the OrderGuard used by PlaceOrder and ReplaceOrder to
// reject duplicate order submissions. By default, a Client uses
// NewOrderGuard(DefaultDuplicateOrderWindow). Passing nil disables the guard.
func WithOrderGuard(g *OrderGuard) Option {
	return func(c *Client) {
		c.orderGuard = g
	}
}

// WithBaseURL overrides the Schwab API base URL (default DefaultBaseURL).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithLogger sets the logger used by underlying operations endpoints.
func WithLogger(logger *slog.Logger) Option {
	return func(c *Client) {
		if logger != nil {
			c.opOpts = append(c.opOpts, operations.WithLogger(logger))
		}
	}
}

// WithOperationOptions appends raw cloudeng.io/webapi/operations.Option values
// (such as operations.WithRateController) to the underlying endpoint options.
// Requests that place or replace orders are always issued with
// operations.WithNoRetries, regardless of any rate controller backoff
// configured here, so that a request that timed out, but may nonetheless have
// been processed by Schwab, is never resent automatically.
func WithOperationOptions(opts ...operations.Option) Option {
	return func(c *Client) {
		c.opOpts = append(c.opOpts, opts...)
	}
}

// Client is a client for the Charles Schwab Developer API for Individuals.
type Client struct {
	baseURL    string
	opOpts     []operations.Option
	auth       httpauth.Authorizer
	orderGuard *OrderGuard
}

// New creates a new Schwab API Client.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL: DefaultBaseURL,
		opOpts: []operations.Option{
			operations.WithSuccessCodes(
				http.StatusOK,
				http.StatusCreated,
				http.StatusAccepted,
				http.StatusNoContent,
			),
		},
		orderGuard: NewOrderGuard(DefaultDuplicateOrderWindow),
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.auth != nil {
		c.opOpts = append(c.opOpts, operations.WithAuth(&clientAuth{auth: c.auth}))
	}
	return c
}

// OrderGuard returns the OrderGuard used by the client, or nil if
// duplicate order detection is disabled.
func (c *Client) OrderGuard() *OrderGuard {
	return c.orderGuard
}

// clientAuth wraps the configured httpauth.Authorizer so that a failure to
// authorize a request, which happens before the request is sent, can be
// distinguished from a failure to complete it.
type clientAuth struct {
	auth httpauth.Authorizer
}

func (a *clientAuth) WithAuthorization(ctx context.Context, req *http.Request) error {
	if err := a.auth.WithAuthorization(ctx, req); err != nil {
		return &authError{err: err}
	}
	return nil
}

// authError is returned when a request could not be authorized and was
// therefore never sent.
type authError struct {
	err error
}

func (e *authError) Error() string { return e.err.Error() }
func (e *authError) Unwrap() error { return e.err }

// invalidateOnUnauthorized calls Invalidate on the configured auth, if it
// supports it, when err reports a 401 response. It reports whether it did so.
func (c *Client) invalidateOnUnauthorized(err error) bool {
	var oerr *operations.Error
	if !errors.As(err, &oerr) || oerr.StatusCode != http.StatusUnauthorized {
		return false
	}
	inv, ok := c.auth.(interface{ Invalidate() })
	if !ok {
		return false
	}
	inv.Invalidate()
	return true
}

func (c *Client) endpointURL(path string, query url.Values) string {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return u
}

func doGet[T any](ctx context.Context, c *Client, path string, query url.Values) (T, error) {
	ep := operations.NewEndpoint[T](c.opOpts...)
	u := c.endpointURL(path, query)
	res, _, _, err := ep.Get(ctx, u)
	if err != nil && c.invalidateOnUnauthorized(err) {
		res, _, _, err = ep.Get(ctx, u)
	}
	if err != nil {
		var zero T
		return zero, err
	}
	return res, nil
}

// doMutate issues a request with a body. Unless retry is true, the request
// is issued at most once (see operations.WithNoRetries) and is not resent
// after a 401 response.
func doMutate[Req, Resp any](ctx context.Context, c *Client, method, path string, body Req, retry bool) (Resp, *http.Response, error) {
	opts := c.opOpts
	if !retry {
		opts = append(slices.Clip(opts), operations.WithNoRetries())
	}
	ep := operations.NewPutEndpoint[Req, Resp](opts...)
	issue := func() (Resp, *http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, method, c.endpointURL(path, nil), nil)
		if err != nil {
			var zero Resp
			return zero, nil, fmt.Errorf("creating %s request: %w", method, err)
		}
		res, _, _, resp, err := ep.IssueRequest(ctx, req, body)
		return res, resp, err
	}
	res, resp, err := issue()
	if err != nil && c.invalidateOnUnauthorized(err) && retry {
		res, resp, err = issue()
	}
	if err != nil {
		var zero Resp
		return zero, resp, err
	}
	return res, resp, nil
}

func doDelete(ctx context.Context, c *Client, path string) error {
	ep := operations.NewEndpoint[struct{}](c.opOpts...)
	issue := func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.endpointURL(path, nil), nil)
		if err != nil {
			return fmt.Errorf("creating DELETE request: %w", err)
		}
		_, _, _, _, err = ep.IssueRequest(ctx, req)
		return err
	}
	err := issue()
	if err != nil && c.invalidateOnUnauthorized(err) {
		err = issue()
	}
	return err
}

// accountPath returns the trader API path for accountHash followed by
// suffix, which must be empty or start with "/".
func accountPath(accountHash, suffix string) (string, error) {
	if accountHash == "" {
		return "", errors.New("schwab: accountHash must not be empty")
	}
	return traderPrefix + "/accounts/" + url.PathEscape(accountHash) + suffix, nil
}
