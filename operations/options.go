// Copyright 2023 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package operations

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"cloudeng.io/algo/ratecontrol"
	"cloudeng.io/logging/ctxlog"
	"cloudeng.io/net/http/httpauth"
)

// Signer represents a function that can be used to sign requests, e.g. by
// adding appropriate headers. This is used for operations that require signing
// of requests. Signer is called with the payload to be signed and the header
// to which signature information should be added.
type Signer func(ctx context.Context, header http.Header, payload []byte) error

// Option represents an option that can be used when creating
// new Endpoints and Streams.
type Option func(o *options)

type options struct {
	backoffStatusCodes []int
	rateController     *ratecontrol.Controller
	auth               httpauth.Authorizer
	unmarshal          Unmarshal
	encoding           Encoding
	marshal            Marshal
	marshalEncoding    Encoding
	logger             *slog.Logger
	client             *http.Client
	signer             Signer
	successCodes       []int
	decOpts            []jsontext.Options
	maxResponseBytes   int64
	noRetries          bool
}

func handleOptions(options *options, putPost bool, opts ...Option) {
	for _, fn := range opts {
		fn(options)
	}
	if options.rateController == nil {
		options.rateController = ratecontrol.New()
	}
	if options.unmarshal == nil {
		options.unmarshal = json.Unmarshal
		options.encoding = JSONEncoding
	}
	if options.marshal == nil {
		options.marshal = json.Marshal
		options.marshalEncoding = JSONEncoding
	}
	if options.logger == nil {
		options.logger = slog.New(slog.DiscardHandler)
	}
	if options.client == nil {
		options.client = http.DefaultClient
	}
	if len(options.successCodes) == 0 {
		if putPost {
			options.successCodes = []int{http.StatusOK, http.StatusAccepted}
		} else {
			options.successCodes = []int{http.StatusOK}
		}
	}
}

// WithRateController sets the rate controller to use to enforce rate
// control and backoff. Requests that fail with a retryable network error, or
// with one of statusCodes, are retried according to the rate controller's
// backoff algorithm, eg. ratecontrol.WithExponentialBackoff. If no backoff
// algorithm is configured, which is the default, such requests are not
// retried and the failure is returned immediately.
func WithRateController(rc *ratecontrol.Controller, statusCodes ...int) Option {
	return func(o *options) {
		o.backoffStatusCodes = statusCodes
		o.rateController = rc
	}
}

// WithNoRetries disables all retries: a request is issued at most once and
// any network error, or response with one of the backoff status codes
// configured via WithRateController, is returned immediately as an *Error,
// regardless of the rate controller's backoff. Rate limiting, ie. waiting
// before the request is issued, still applies. Use it for requests that are
// not idempotent, such as those that create orders or make payments, where
// a request that timed out may still have been processed by the server and
// retrying it could repeat the operation.
func WithNoRetries() Option {
	return func(o *options) {
		o.noRetries = true
	}
}

// WithAuth specifies the instance of httpauth.Authorizer to use when making requests.
func WithAuth(a httpauth.Authorizer) Option {
	return func(o *options) {
		o.auth = a
	}
}

// WithLogger specifies the logger to use for logging request and response
// information. If not specified, no logging is performed.
func WithLogger(logger *slog.Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}

// WithHTTPClient specifies the http.Client to use for making requests. If not
// specified, http.DefaultClient is used.
func WithHTTPClient(client *http.Client) Option {
	return func(o *options) {
		o.client = client
	}
}

// WithSigner specifies a Signer function to use for signing requests.
func WithSigner(signer Signer) Option {
	return func(o *options) {
		o.signer = signer
	}
}

// WithSuccessCodes specifies the HTTP status codes that should be considered
// successful responses. If not specified, only http.StatusOK (200) is
// considered a successful response for Get operations and http.StatusOK (200)
// http.StatusAccepted or for Put/Post operations.
func WithSuccessCodes(codes ...int) Option {
	return func(o *options) {
		o.successCodes = slices.Clone(codes)
	}
}

// ErrResponseTooLarge is wrapped by the error returned for a response
// whose body exceeds the limit set by WithMaxResponseBytes.
var ErrResponseTooLarge = errors.New("response body too large")

// WithMaxResponseBytes limits the size of the body of a successful
// response that is read and unmarshaled, ie. by Get, Put, Post and
// IssueRequest; larger responses result in an *Error that wraps
// ErrResponseTooLarge, without the body being read in full. The body of
// an unsuccessful response is always limited to 64KiB. It does not apply
// to the Body returned by IssueStream, which is read by the caller, or
// to a Stream. There is no limit if n is zero or negative, which is the
// default.
func WithMaxResponseBytes(n int64) Option {
	return func(o *options) {
		o.maxResponseBytes = n
	}
}

// Unmarshal represents a function that can be used to unmarshal a response
// body.
type Unmarshal func([]byte, any) error

// Marshal represents a function that can be used to marshal a request body.
type Marshal func(any) ([]byte, error)

// WithUnmarshal specifies a custom unmarshaling function to use for decoding
// response bodies. The default is json.Unmarshal.
func WithUnmarshal(u Unmarshal, e Encoding) Option {
	return func(o *options) {
		o.unmarshal = u
		o.encoding = e
	}
}

// WithMarshal specifies a custom marshaling function to use for encoding
// request bodies. The default is json.Marshal.
func WithMarshal(marshal Marshal, e Encoding) Option {
	return func(o *options) {
		o.marshal = marshal
		o.marshalEncoding = e
	}
}

// WithJSONTextOptions specifies options to configure the jsontext.Decoder
// used by streaming operations.
func WithJSONTextOptions(opts ...jsontext.Options) Option {
	return func(o *options) {
		o.decOpts = append(o.decOpts, opts...)
	}
}

func (o options) isBackoffCode(code int) bool {
	return slices.Contains(o.backoffStatusCodes, code)
}

func isErrorRetryable(err error) (string, bool) {
	if errors.Is(err, context.DeadlineExceeded) {
		return "context.DeadlineExceeded", true
	}
	if nerr, ok := err.(net.Error); ok && nerr.Timeout() {
		return "timeout", true
	}
	if strings.HasSuffix(err.Error(), ": connection reset by peer") {
		return "connection reset by peer", true
	}
	if strings.Contains(err.Error(), "TLS handshake") {
		return "TLS handshake", true
	}
	return "cannot retry", false
}

func (o options) isErrorRetryableAndLog(ctx context.Context, req *http.Request, err error) bool {
	msg, retryable := isErrorRetryable(err)
	grp := slog.Group("req", "url", req.URL, "err", err, "retryable", retryable)
	ctxlog.Info(ctx, msg, grp)
	return retryable
}

func logBackoff(ctx context.Context, msg string, req *http.Request, retries int, took time.Duration, done bool, err error) {
	grp := slog.Group("req", "url", req.URL, "retries", retries, "took", took, "done", done, "err", err)
	ctxlog.Info(ctx, msg, grp)
}

func (o options) isSuccessCode(code int) bool {
	return slices.Contains(o.successCodes, code)
}
