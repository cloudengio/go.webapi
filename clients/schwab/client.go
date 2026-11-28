// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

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

// WithAuth sets the operations.Auth implementation (such as *Authenticator)
// used to authorize API requests.
func WithAuth(auth operations.Auth) Option {
	return func(c *Client) {
		if auth != nil {
			c.opOpts = append(c.opOpts, operations.WithAuth(auth))
		}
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
func WithOperationOptions(opts ...operations.Option) Option {
	return func(c *Client) {
		c.opOpts = append(c.opOpts, opts...)
	}
}

// Client is a client for the Charles Schwab Developer API for Individuals.
type Client struct {
	baseURL string
	opOpts  []operations.Option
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
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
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
	res, _, _, err := ep.Get(ctx, c.endpointURL(path, query))
	if err != nil {
		var zero T
		return zero, err
	}
	return res, nil
}

func doMutate[Req, Resp any](ctx context.Context, c *Client, method, path string, body Req) (Resp, *http.Response, error) {
	ep := operations.NewPutEndpoint[Req, Resp](c.opOpts...)
	req, err := http.NewRequestWithContext(ctx, method, c.endpointURL(path, nil), nil)
	if err != nil {
		var zero Resp
		return zero, nil, fmt.Errorf("creating %s request: %w", method, err)
	}
	res, _, _, resp, err := ep.IssueRequest(ctx, req, body)
	if err != nil {
		var zero Resp
		return zero, resp, err
	}
	return res, resp, nil
}

func doDelete(ctx context.Context, c *Client, path string) error {
	ep := operations.NewEndpoint[struct{}](c.opOpts...)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.endpointURL(path, nil), nil)
	if err != nil {
		return fmt.Errorf("creating DELETE request: %w", err)
	}
	_, _, _, _, err = ep.IssueRequest(ctx, req)
	return err
}
