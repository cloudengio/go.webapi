// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultAuthorizeURL is the Schwab OAuth 2.0 authorization endpoint.
	DefaultAuthorizeURL = "https://api.schwabapi.com/v1/oauth/authorize"
	// DefaultTokenURL is the Schwab OAuth 2.0 token endpoint.
	DefaultTokenURL = "https://api.schwabapi.com/v1/oauth/token" //nolint:gosec // public OAuth endpoint URL, not a credential

	defaultTokenSkew = 60 * time.Second

	defaultAuthHTTPTimeout = 30 * time.Second
)

// ErrNoToken is returned when no OAuth token or refresh token is available.
var ErrNoToken = errors.New("schwab: no oauth token available")

// Token represents an OAuth 2.0 token set returned by the Schwab token endpoint.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	Scope        string    `json:"scope"`
	IDToken      string    `json:"id_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// Valid reports whether the access token is non-empty and not expired
// at now, accounting for skew. A token with a zero ExpiresAt is treated as
// never expiring; it is only refreshed if it is invalidated, eg. by
// Authenticator.Invalidate following a 401 response.
func (t Token) Valid(now time.Time, skew time.Duration) bool {
	if t.AccessToken == "" {
		return false
	}
	if t.ExpiresAt.IsZero() {
		return true
	}
	return now.Add(skew).Before(t.ExpiresAt)
}

// TokenStore persists OAuth tokens across runs (for example, to a file or keychain).
type TokenStore interface {
	Load(ctx context.Context) (Token, error)
	Save(ctx context.Context, token Token) error
}

// MemoryTokenStore is an in-memory TokenStore safe for concurrent use.
type MemoryTokenStore struct {
	mu    sync.RWMutex
	token Token
}

// NewMemoryTokenStore creates a MemoryTokenStore initialized with token.
func NewMemoryTokenStore(token Token) *MemoryTokenStore {
	return &MemoryTokenStore{token: token}
}

// Load returns the stored token, or ErrNoToken if none has been saved.
func (m *MemoryTokenStore) Load(context.Context) (Token, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.token.AccessToken == "" && m.token.RefreshToken == "" {
		return Token{}, ErrNoToken
	}
	return m.token, nil
}

// Save stores token in memory.
func (m *MemoryTokenStore) Save(_ context.Context, token Token) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.token = token
	return nil
}

// AuthOption configures an Authenticator.
type AuthOption func(a *Authenticator)

// WithAuthHTTPClient sets the HTTP client used for token requests. The
// default is an http.Client with a 30 second timeout.
func WithAuthHTTPClient(client *http.Client) AuthOption {
	return func(a *Authenticator) {
		if client != nil {
			a.httpClient = client
		}
	}
}

// WithAuthorizeURL overrides the OAuth 2.0 authorization endpoint URL.
func WithAuthorizeURL(u string) AuthOption {
	return func(a *Authenticator) {
		a.authorizeURL = strings.TrimRight(u, "/")
	}
}

// WithTokenURL overrides the OAuth 2.0 token endpoint URL.
func WithTokenURL(u string) AuthOption {
	return func(a *Authenticator) {
		a.tokenURL = strings.TrimRight(u, "/")
	}
}

// WithTokenStore sets the TokenStore used to load and persist tokens.
func WithTokenStore(store TokenStore) AuthOption {
	return func(a *Authenticator) {
		a.store = store
	}
}

// WithTokenSkew sets the time buffer before ExpiresAt at which an access
// token is proactively refreshed. Defaults to 60 seconds.
func WithTokenSkew(skew time.Duration) AuthOption {
	return func(a *Authenticator) {
		a.skew = skew
	}
}

// Authenticator implements OAuth 2.0 Authorization Code and Refresh Token flows
// for the Schwab Developer API and satisfies cloudeng.io/net/http/httpauth.Authorizer.
type Authenticator struct {
	clientID     string
	clientSecret string
	redirectURI  string
	authorizeURL string
	tokenURL     string
	httpClient   *http.Client
	store        TokenStore
	skew         time.Duration
	now          func() time.Time

	mu     sync.Mutex
	token  Token
	loaded bool
}

// NewAuthenticator creates an Authenticator for the given Schwab app credentials
// and registered redirect URI.
func NewAuthenticator(clientID, clientSecret, redirectURI string, opts ...AuthOption) *Authenticator {
	a := &Authenticator{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		authorizeURL: DefaultAuthorizeURL,
		tokenURL:     DefaultTokenURL,
		httpClient:   &http.Client{Timeout: defaultAuthHTTPTimeout},
		skew:         defaultTokenSkew,
		now:          time.Now,
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// AuthURL returns the URL to direct the user to in order to authorize the app.
// If state is non-empty, it is included as the OAuth state query parameter.
func (a *Authenticator) AuthURL(state string) string {
	v := url.Values{}
	v.Set("client_id", a.clientID)
	v.Set("redirect_uri", a.redirectURI)
	v.Set("response_type", "code")
	if state != "" {
		v.Set("state", state)
	}
	return a.authorizeURL + "?" + v.Encode()
}

// ExchangeCode exchanges an authorization code received at the redirect URI
// for an access and refresh token pair, saving it to the configured TokenStore.
func (a *Authenticator) ExchangeCode(ctx context.Context, code string) (Token, error) {
	if code == "" {
		return Token{}, errors.New("schwab: authorization code must not be empty")
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", a.redirectURI)

	tok, err := a.requestToken(ctx, form)
	if err != nil {
		return Token{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.saveLocked(ctx, tok)
}

// Refresh exchanges refreshToken for a new access token (and potentially
// a rotated refresh token), saving it to the configured TokenStore.
func (a *Authenticator) Refresh(ctx context.Context, refreshToken string) (Token, error) {
	if refreshToken == "" {
		return Token{}, ErrNoToken
	}
	tok, err := a.refresh(ctx, refreshToken)
	if err != nil {
		return Token{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.saveLocked(ctx, tok)
}

// Token returns a valid access token, loading from TokenStore and refreshing
// if the access token is expired or within the configured skew window.
func (a *Authenticator) Token(ctx context.Context) (Token, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.loaded && a.store != nil {
		tok, err := a.store.Load(ctx)
		if err != nil && !errors.Is(err, ErrNoToken) {
			return Token{}, fmt.Errorf("schwab: loading token: %w", err)
		}
		if err == nil {
			a.token = tok
		}
		a.loaded = true
	}

	if a.token.Valid(a.now(), a.skew) {
		return a.token, nil
	}
	if a.token.RefreshToken == "" {
		return Token{}, ErrNoToken
	}

	tok, err := a.refresh(ctx, a.token.RefreshToken)
	if err != nil {
		return Token{}, err
	}
	return a.saveLocked(ctx, tok)
}

// Invalidate discards the current access token, but not the refresh token,
// so that the next call to Token obtains a new access token. It is called by
// Client when a request is rejected with 401 Unauthorized, eg. because the
// access token was revoked before its expiry time.
func (a *Authenticator) Invalidate() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.token.AccessToken = ""
	a.token.ExpiresAt = time.Time{}
}

// WithAuthorization implements httpauth.Authorizer by setting the Bearer token
// on req, refreshing the token first if necessary.
func (a *Authenticator) WithAuthorization(ctx context.Context, req *http.Request) error {
	tok, err := a.Token(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	return nil
}

func (a *Authenticator) saveLocked(ctx context.Context, tok Token) (Token, error) {
	a.token = tok
	a.loaded = true
	if a.store != nil {
		if err := a.store.Save(ctx, tok); err != nil {
			return tok, fmt.Errorf("schwab: saving token: %w", err)
		}
	}
	return tok, nil
}

// refresh exchanges refreshToken for a new token. The returned token retains
// refreshToken if the server does not issue a new one.
func (a *Authenticator) refresh(ctx context.Context, refreshToken string) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	tok, err := a.requestToken(ctx, form)
	if err != nil {
		return Token{}, err
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = refreshToken
	}
	return tok, nil
}

func (a *Authenticator) requestToken(ctx context.Context, form url.Values) (Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, fmt.Errorf("schwab: creating token request: %w", err)
	}
	req.SetBasicAuth(a.clientID, a.clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return Token{}, fmt.Errorf("schwab: executing token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Token{}, fmt.Errorf("schwab: reading token response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Token{}, fmt.Errorf("schwab: token endpoint returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var tok Token
	if err := json.Unmarshal(body, &tok); err != nil {
		return Token{}, fmt.Errorf("schwab: decoding token response: %w", err)
	}
	if tok.ExpiresIn > 0 {
		tok.ExpiresAt = a.now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	}
	return tok, nil
}
