// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"cloudeng.io/webapi/operations"
)

// DefaultDuplicateOrderWindow is the period during which an OrderGuard
// created by New rejects a resubmission of an identical order.
const DefaultDuplicateOrderWindow = 2 * time.Minute

var (
	// ErrDuplicateOrder is returned by PlaceOrder and ReplaceOrder when an
	// identical request for the same account was submitted within the
	// OrderGuard's window.
	ErrDuplicateOrder = errors.New("schwab: duplicate order submission")

	// ErrOrderOutcomeUnknown is returned, wrapping the underlying error, by
	// PlaceOrder and ReplaceOrder when the request failed in a way that does
	// not establish whether Schwab processed it, eg. a network timeout or a
	// 5xx response. The order may have been placed: check Orders or
	// AccountOrders before resubmitting, and call OrderGuard.Forget to allow
	// a resubmission within the window.
	ErrOrderOutcomeUnknown = errors.New("schwab: order outcome unknown, the order may have been placed")
)

// OrderGuard provides protection against submitting the same order more than
// once, eg. as a result of a caller retrying after a timeout. It records a
// fingerprint of each order submitted (the account, the operation and the
// JSON encoding of the Order) and rejects an identical submission, with
// ErrDuplicateOrder, until the window has elapsed. A fingerprint is released
// immediately if the request definitely did not result in an order, ie. it
// was never sent or was rejected with a 4xx response, but is retained if the
// outcome is unknown or the order was accepted.
//
// Deliberately placing the same order more than once within the window
// requires calling Forget first. An OrderGuard is safe for concurrent use
// and may be shared by multiple Clients.
type OrderGuard struct {
	window time.Duration
	now    func() time.Time

	mu     sync.Mutex
	recent map[string]time.Time
}

// NewOrderGuard returns an OrderGuard that rejects duplicate orders
// submitted within window of each other.
func NewOrderGuard(window time.Duration) *OrderGuard {
	return &OrderGuard{
		window: window,
		now:    time.Now,
		recent: map[string]time.Time{},
	}
}

// Forget removes the record of order having been placed for accountHash via
// PlaceOrder so that it may be submitted again.
func (g *OrderGuard) Forget(accountHash string, order Order) error {
	key, err := orderKey("place", accountHash, 0, order)
	if err != nil {
		return err
	}
	g.release(key)
	return nil
}

// ForgetReplace removes the record of orderID having been replaced by order
// for accountHash via ReplaceOrder so that it may be submitted again.
func (g *OrderGuard) ForgetReplace(accountHash string, orderID int64, order Order) error {
	key, err := orderKey("replace", accountHash, orderID, order)
	if err != nil {
		return err
	}
	g.release(key)
	return nil
}

func orderKey(op, accountHash string, orderID int64, order Order) (string, error) {
	body, err := json.Marshal(order)
	if err != nil {
		return "", fmt.Errorf("schwab: encoding order: %w", err)
	}
	h := sha256.New()
	h.Write([]byte(op))
	h.Write([]byte{0})
	h.Write([]byte(accountHash))
	h.Write([]byte{0})
	h.Write([]byte(strconv.FormatInt(orderID, 10)))
	h.Write([]byte{0})
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// acquire records key, returning ErrDuplicateOrder if it was recorded
// within the window.
func (g *OrderGuard) acquire(key string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	for k, t := range g.recent {
		if now.Sub(t) >= g.window {
			delete(g.recent, k)
		}
	}
	if t, ok := g.recent[key]; ok {
		return fmt.Errorf("%w: an identical order was submitted at %v; call OrderGuard.Forget to resubmit it", ErrDuplicateOrder, t.Format(time.RFC3339))
	}
	g.recent[key] = now
	return nil
}

func (g *OrderGuard) release(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.recent, key)
}

// orderNotPlaced reports whether err shows that a request definitely did not
// result in an order being placed: it was never sent, or was rejected by
// Schwab with a 4xx response.
func orderNotPlaced(err error) bool {
	var aerr *authError
	if errors.As(err, &aerr) {
		return true
	}
	var oerr *operations.Error
	if !errors.As(err, &oerr) {
		// Errors that are not *operations.Error occur before the request
		// is sent, eg. creating or encoding it, rate control or a done context.
		return true
	}
	return oerr.StatusCode >= http.StatusBadRequest && oerr.StatusCode < http.StatusInternalServerError
}

// guardOrder runs submit under the protection of the client's OrderGuard.
func (c *Client) guardOrder(op, accountHash string, orderID int64, order Order, submit func() (string, error)) (string, error) {
	g := c.orderGuard
	if g == nil {
		loc, err := submit()
		return loc, wrapOrderError(err)
	}
	key, err := orderKey(op, accountHash, orderID, order)
	if err != nil {
		return "", err
	}
	if err := g.acquire(key); err != nil {
		return "", err
	}
	loc, err := submit()
	if err != nil && orderNotPlaced(err) {
		g.release(key)
	}
	return loc, wrapOrderError(err)
}

func wrapOrderError(err error) error {
	if err == nil || orderNotPlaced(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrOrderOutcomeUnknown, err)
}
