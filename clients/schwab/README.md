# Package [cloudeng.io/webapi/clients/schwab](https://pkg.go.dev/cloudeng.io/webapi/clients/schwab?tab=doc)

```go
import cloudeng.io/webapi/clients/schwab
```

Package schwab provides a client for the Charles Schwab Developer API for
Individuals, covering OAuth 2.0 authentication, the Trader API (accounts,
orders, transactions, user preferences), and the Market Data API (quotes,
option chains, price history, market hours, movers, instruments).

## Constants
### DefaultAuthorizeURL, DefaultTokenURL
```go
const (
	// DefaultAuthorizeURL is the Schwab OAuth 2.0 authorization endpoint.
	DefaultAuthorizeURL = "https://api.schwabapi.com/v1/oauth/authorize"
	// DefaultTokenURL is the Schwab OAuth 2.0 token endpoint.
	DefaultTokenURL = "https://api.schwabapi.com/v1/oauth/token" //nolint:gosec // public OAuth endpoint URL, not a credential

)
```

### DefaultBaseURL
```go
// DefaultBaseURL is the base URL for the Schwab Developer API.
const DefaultBaseURL = "https://api.schwabapi.com"
```

### DefaultDuplicateOrderWindow
```go
const DefaultDuplicateOrderWindow = 2 * time.Minute
```
DefaultDuplicateOrderWindow is the period during which an OrderGuard created
by New rejects a resubmission of an identical order.

### OptionChainContentType
```go
const OptionChainContentType = "schwab.com/option-chain"
```
OptionChainContentType is the content.Object Type assigned to crawled
OptionChain payloads.



## Variables
### ErrDuplicateOrder, ErrOrderOutcomeUnknown
```go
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

```

### ErrNoToken
```go
ErrNoToken = errors.New("schwab: no oauth token available")

```
ErrNoToken is returned when no OAuth token or refresh token is available.



## Functions
### Func NewOptionChainCrawler
```go
func NewOptionChainCrawler(opts OptionChainCrawlerOptions, opOpts ...operations.Option) (*operations.Crawler[ExpirationChain, OptionChain], error)
```
NewOptionChainCrawler creates an operations.Crawler that scans all option
expiration dates for opts.Symbol and concurrently fetches the full option
chain for each expiration.



## Types
### Type Account
```go
type Account struct {
	SecuritiesAccount SecuritiesAccount  `json:"securitiesAccount"`
	AggregatedBalance *AggregatedBalance `json:"aggregatedBalance,omitempty"`
}
```
Account represents a linked Schwab securities account and its balances.


### Type AccountField
```go
type AccountField string
```
AccountField selects optional fields to include when fetching accounts.

### Constants
### AccountFieldPositions
```go
// AccountFieldPositions includes open positions in account responses.
const AccountFieldPositions AccountField = "positions"
```




### Type AccountNumber
```go
type AccountNumber struct {
	AccountNumber string `json:"accountNumber"`
	HashValue     string `json:"hashValue"`
}
```
AccountNumber maps a plain account number to its encrypted hash value
required by per-account Trader API endpoints.


### Type AccountPreference
```go
type AccountPreference struct {
	AccountNumber           string `json:"accountNumber"`
	PrimaryAccount          bool   `json:"primaryAccount"`
	Type                    string `json:"type"`
	NickName                string `json:"nickName"`
	AccountColor            string `json:"accountColor"`
	DisplayAcctID           string `json:"displayAcctId"`
	AutoPositionEffect      bool   `json:"autoPositionEffect"`
	AccountQuotePermissions string `json:"accountQuotePermissions,omitempty"`
}
```
AccountPreference describes per-account display and trading preferences.


### Type AggregatedBalance
```go
type AggregatedBalance struct {
	CurrentLiquidationValue float64 `json:"currentLiquidationValue"`
	LiquidationValue        float64 `json:"liquidationValue"`
}
```
AggregatedBalance holds aggregated account balance figures.


### Type AuthOption
```go
type AuthOption func(a *Authenticator)
```
AuthOption configures an Authenticator.

### Functions

```go
func WithAuthHTTPClient(client *http.Client) AuthOption
```
WithAuthHTTPClient sets the HTTP client used for token requests. The default
is an http.Client with a 30 second timeout.


```go
func WithAuthorizeURL(u string) AuthOption
```
WithAuthorizeURL overrides the OAuth 2.0 authorization endpoint URL.


```go
func WithTokenSkew(skew time.Duration) AuthOption
```
WithTokenSkew sets the time buffer before ExpiresAt at which an access token
is proactively refreshed. Defaults to 60 seconds.


```go
func WithTokenStore(store TokenStore) AuthOption
```
WithTokenStore sets the TokenStore used to load and persist tokens.


```go
func WithTokenURL(u string) AuthOption
```
WithTokenURL overrides the OAuth 2.0 token endpoint URL.




### Type Authenticator
```go
type Authenticator struct {
	// contains filtered or unexported fields
}
```
Authenticator implements OAuth 2.0 Authorization Code and
Refresh Token flows for the Schwab Developer API and satisfies
cloudeng.io/net/http/httpauth.Authorizer.

### Functions

```go
func NewAuthenticator(clientID, clientSecret, redirectURI string, opts ...AuthOption) *Authenticator
```
NewAuthenticator creates an Authenticator for the given Schwab app
credentials and registered redirect URI.



### Methods

```go
func (a *Authenticator) AuthURL(state string) string
```
AuthURL returns the URL to direct the user to in order to authorize the app.
If state is non-empty, it is included as the OAuth state query parameter.


```go
func (a *Authenticator) ExchangeCode(ctx context.Context, code string) (Token, error)
```
ExchangeCode exchanges an authorization code received at the redirect
URI for an access and refresh token pair, saving it to the configured
TokenStore.


```go
func (a *Authenticator) Invalidate()
```
Invalidate discards the current access token, but not the refresh token,
so that the next call to Token obtains a new access token. It is called by
Client when a request is rejected with 401 Unauthorized, eg. because the
access token was revoked before its expiry time.


```go
func (a *Authenticator) Refresh(ctx context.Context, refreshToken string) (Token, error)
```
Refresh exchanges refreshToken for a new access token (and potentially a
rotated refresh token), saving it to the configured TokenStore.


```go
func (a *Authenticator) Token(ctx context.Context) (Token, error)
```
Token returns a valid access token, loading from TokenStore and refreshing
if the access token is expired or within the configured skew window.


```go
func (a *Authenticator) WithAuthorization(ctx context.Context, req *http.Request) error
```
WithAuthorization implements httpauth.Authorizer by setting the Bearer token
on req, refreshing the token first if necessary.




### Type Balances
```go
type Balances struct {
	AccruedInterest                  float64 `json:"accruedInterest,omitempty"`
	AvailableFunds                   float64 `json:"availableFunds,omitempty"`
	AvailableFundsNonMarginableTrade float64 `json:"availableFundsNonMarginableTrade,omitempty"`
	BondValue                        float64 `json:"bondValue,omitempty"`
	BuyingPower                      float64 `json:"buyingPower,omitempty"`
	BuyingPowerNonMarginableTrade    float64 `json:"buyingPowerNonMarginableTrade,omitempty"`
	CashBalance                      float64 `json:"cashBalance,omitempty"`
	CashAvailableForTrading          float64 `json:"cashAvailableForTrading,omitempty"`
	CashAvailableForWithdrawal       float64 `json:"cashAvailableForWithdrawal,omitempty"`
	CashReceipts                     float64 `json:"cashReceipts,omitempty"`
	DayTradingBuyingPower            float64 `json:"dayTradingBuyingPower,omitempty"`
	Equity                           float64 `json:"equity,omitempty"`
	EquityPercentage                 float64 `json:"equityPercentage,omitempty"`
	LiquidationValue                 float64 `json:"liquidationValue,omitempty"`
	LongMarketValue                  float64 `json:"longMarketValue,omitempty"`
	LongOptionMarketValue            float64 `json:"longOptionMarketValue,omitempty"`
	MarginBalance                    float64 `json:"marginBalance,omitempty"`
	MoneyMarketFund                  float64 `json:"moneyMarketFund,omitempty"`
	MutualFundValue                  float64 `json:"mutualFundValue,omitempty"`
	PendingDeposits                  float64 `json:"pendingDeposits,omitempty"`
	ShortMarketValue                 float64 `json:"shortMarketValue,omitempty"`
	ShortOptionMarketValue           float64 `json:"shortOptionMarketValue,omitempty"`
	TotalCash                        float64 `json:"totalCash,omitempty"`
	UnsettledCash                    float64 `json:"unsettledCash,omitempty"`
}
```
Balances holds cash, equity, and margin balance fields.


### Type Candle
```go
type Candle struct {
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Close    float64 `json:"close"`
	Volume   int64   `json:"volume"`
	Datetime int64   `json:"datetime"`
}
```
Candle represents a single OHLCV bar.


### Type Client
```go
type Client struct {
	// contains filtered or unexported fields
}
```
Client is a client for the Charles Schwab Developer API for Individuals.

### Functions

```go
func New(opts ...Option) *Client
```
New creates a new Schwab API Client.



### Methods

```go
func (c *Client) Account(ctx context.Context, accountHash string, fields ...AccountField) (Account, error)
```
Account returns details (and optionally positions) for the specified
encrypted accountHash.


```go
func (c *Client) AccountNumbers(ctx context.Context) ([]AccountNumber, error)
```
AccountNumbers returns the mapping of plain account numbers to encrypted
account hash values for all linked accounts.


```go
func (c *Client) AccountOrders(ctx context.Context, accountHash string, opts OrdersQuery) ([]Order, error)
```
AccountOrders returns orders for accountHash matching opts.
opts.FromEnteredTime and opts.ToEnteredTime are required by the API.


```go
func (c *Client) Accounts(ctx context.Context, fields ...AccountField) ([]Account, error)
```
Accounts returns details (and optionally positions) for all linked accounts.


```go
func (c *Client) CancelOrder(ctx context.Context, accountHash string, orderID int64) error
```
CancelOrder cancels an open order on accountHash.


```go
func (c *Client) InstrumentByCUSIP(ctx context.Context, cusipID string) (InstrumentsResponse, error)
```
InstrumentByCUSIP returns instrument metadata for cusipID.


```go
func (c *Client) Instruments(ctx context.Context, symbol, projection string) (InstrumentsResponse, error)
```
Instruments searches for instruments matching symbol and projection (e.g.
"symbol-search", "symbol-regex", "desc-search", "desc-regex", "search",
"fundamental").


```go
func (c *Client) Market(ctx context.Context, marketID, date string) (map[string]map[string]MarketHours, error)
```
Market returns market hours for a single marketID (e.g. "equity", "option").
date is optional in YYYY-MM-DD format.


```go
func (c *Client) Markets(ctx context.Context, markets []string, date string) (map[string]map[string]MarketHours, error)
```
Markets returns market hours for one or more markets (e.g. "equity",
"option"). date is optional in YYYY-MM-DD format.


```go
func (c *Client) Movers(ctx context.Context, symbolID string, opts MoversQuery) (MoversResponse, error)
```
Movers returns top market movers for an index symbolID (e.g. "$DJI", "$SPX",
"$COMPX").


```go
func (c *Client) NewOptionChainCrawler(opts OptionChainCrawlerOptions) (*operations.Crawler[ExpirationChain, OptionChain], error)
```
NewOptionChainCrawler creates an operations.Crawler that downloads all
available option chains (across all expirations and strikes) for the symbol
configured in opts, reusing the Client's base URL, HTTP client, auth,
and operations options.


```go
func (c *Client) OptionChain(ctx context.Context, opts OptionChainQuery) (OptionChain, error)
```
OptionChain returns the option chain matching opts.


```go
func (c *Client) OptionChainScanner(ctx context.Context, query OptionChainQuery, opts ...stream.Option) *stream.Scanner[OptionChain]
```
OptionChainScanner returns a *stream.Scanner[OptionChain] for query, see
OptionChains. ctx is used to look up the expiration dates for an unbounded
query, which happens on the first call to Scan, and must remain valid for as
long as the scanner is used; the option chains themselves are fetched using
the context passed to Scan. Callers must call Close on the returned scanner
when done.


```go
func (c *Client) OptionChains(ctx context.Context, query OptionChainQuery, opts ...stream.Option) iter.Seq2[OptionChain, error]
```
OptionChains returns an iterator over OptionChain results for query.

When query already bounds the expirations requested (via FromDate, ToDate
or ExpMonth), OptionChains performs a single direct OptionChain lookup and
yields that result. Otherwise, it transparently fetches all expiration dates
via OptionExpirationChain and streams the OptionChain for each expiration
using cloudeng.io/algo/container/stream (supporting stream.WithConcurrency,
stream.WithPrefetch, and stream.WithBatchSize).


```go
func (c *Client) OptionExpirationChain(ctx context.Context, symbol string) (ExpirationChain, error)
```
OptionExpirationChain returns option expiration dates for symbol.


```go
func (c *Client) Order(ctx context.Context, accountHash string, orderID int64) (Order, error)
```
Order returns a specific order by orderID for accountHash.


```go
func (c *Client) OrderGuard() *OrderGuard
```
OrderGuard returns the OrderGuard used by the client, or nil if duplicate
order detection is disabled.


```go
func (c *Client) Orders(ctx context.Context, opts OrdersQuery) ([]Order, error)
```
Orders returns orders across all linked accounts matching opts.
opts.FromEnteredTime and opts.ToEnteredTime are required by the API.


```go
func (c *Client) PlaceOrder(ctx context.Context, accountHash string, order Order) (string, error)
```
PlaceOrder submits a new order for accountHash and returns the Location
header returned by the API, which is the URL of the new order and ends with
its order ID.

The request is issued at most once and is never retried automatically.
If the client has an OrderGuard (the default), an identical order
for the same account submitted within the guard's window is rejected
with ErrDuplicateOrder. If the outcome of the request cannot be
determined, eg. because of a network timeout, the error returned wraps
ErrOrderOutcomeUnknown and the order may have been placed.


```go
func (c *Client) PreviewOrder(ctx context.Context, accountHash string, order Order) (PreviewOrderResponse, error)
```
PreviewOrder previews an order for accountHash without placing it.


```go
func (c *Client) PriceHistory(ctx context.Context, opts PriceHistoryQuery) (PriceHistory, error)
```
PriceHistory returns historical OHLCV candles matching opts.


```go
func (c *Client) Quote(ctx context.Context, symbol string, fields ...string) (map[string]QuoteResponse, error)
```
Quote returns a quote for a single symbol.


```go
func (c *Client) Quotes(ctx context.Context, symbols []string, opts QuotesQuery) (map[string]QuoteResponse, error)
```
Quotes returns quotes for one or more symbols.


```go
func (c *Client) ReplaceOrder(ctx context.Context, accountHash string, orderID int64, order Order) (string, error)
```
ReplaceOrder replaces an existing order on accountHash and returns the
Location header returned by the API, which is the URL of the replacement
order. It is protected against duplicate submission in the same way as
PlaceOrder.


```go
func (c *Client) Transaction(ctx context.Context, accountHash string, transactionID int64) (Transaction, error)
```
Transaction returns a single transaction by transactionID for accountHash.


```go
func (c *Client) Transactions(ctx context.Context, accountHash string, opts TransactionsQuery) ([]Transaction, error)
```
Transactions returns transactions for accountHash matching opts.
opts.StartDate, opts.EndDate and opts.Types are required by the API.


```go
func (c *Client) UserPreferences(ctx context.Context) (UserPreference, error)
```
UserPreferences returns the authenticated user's preferences and streamer
info.




### Type ExecutionLeg
```go
type ExecutionLeg struct {
	LegID             int64   `json:"legId,omitempty"`
	Quantity          float64 `json:"quantity,omitempty"`
	MismarkedQuantity float64 `json:"mismarkedQuantity,omitempty"`
	Price             float64 `json:"price,omitempty"`
	Time              string  `json:"time,omitempty"`
	InstrumentID      int64   `json:"instrumentId,omitempty"`
}
```
ExecutionLeg describes a fill leg within an OrderActivity.


### Type Expiration
```go
type Expiration struct {
	ExpirationDate string `json:"expirationDate"`
	DaysToExp      int    `json:"daysToExp"`
	ExpirationType string `json:"expirationType"`
	Standard       bool   `json:"standard"`
	SettlementType string `json:"settlementType"`
	OptionRoots    string `json:"optionRoots,omitempty"`
}
```
Expiration describes a single option expiration entry.


### Type ExpirationChain
```go
type ExpirationChain struct {
	ExpirationList []Expiration `json:"expirationList"`
}
```
ExpirationChain represents option expiration dates for a symbol.


### Type Instrument
```go
type Instrument struct {
	AssetType        string  `json:"assetType"`
	CUSIP            string  `json:"cusip,omitempty"`
	Symbol           string  `json:"symbol"`
	Description      string  `json:"description,omitempty"`
	InstrumentID     int64   `json:"instrumentId,omitempty"`
	NetChange        float64 `json:"netChange,omitempty"`
	Type             string  `json:"type,omitempty"`
	PutCall          string  `json:"putCall,omitempty"`
	UnderlyingSymbol string  `json:"underlyingSymbol,omitempty"`
	OptionMultiplier int     `json:"optionMultiplier,omitempty"`
}
```
Instrument describes a financial instrument referenced in positions, orders,
or transactions.


### Type InstrumentsResponse
```go
type InstrumentsResponse struct {
	Instruments []MarketInstrument `json:"instruments"`
}
```
InstrumentsResponse holds instrument lookup results.


### Type MarketHours
```go
type MarketHours struct {
	Date         string                   `json:"date"`
	MarketType   string                   `json:"marketType"`
	Exchange     string                   `json:"exchange,omitempty"`
	Category     string                   `json:"category,omitempty"`
	Product      string                   `json:"product"`
	ProductName  string                   `json:"productName,omitempty"`
	IsOpen       bool                     `json:"isOpen"`
	SessionHours map[string][]SessionHour `json:"sessionHours,omitempty"`
}
```
MarketHours describes operating hours and session windows for a market
product.


### Type MarketInstrument
```go
type MarketInstrument struct {
	CUSIP       string         `json:"cusip"`
	Symbol      string         `json:"symbol"`
	Description string         `json:"description"`
	Exchange    string         `json:"exchange"`
	AssetType   string         `json:"assetType"`
	Fundamental map[string]any `json:"fundamental,omitempty"`
}
```
MarketInstrument describes a security returned by the Instruments endpoints.


### Type MemoryTokenStore
```go
type MemoryTokenStore struct {
	// contains filtered or unexported fields
}
```
MemoryTokenStore is an in-memory TokenStore safe for concurrent use.

### Functions

```go
func NewMemoryTokenStore(token Token) *MemoryTokenStore
```
NewMemoryTokenStore creates a MemoryTokenStore initialized with token.



### Methods

```go
func (m *MemoryTokenStore) Load(context.Context) (Token, error)
```
Load returns the stored token, or ErrNoToken if none has been saved.


```go
func (m *MemoryTokenStore) Save(_ context.Context, token Token) error
```
Save stores token in memory.




### Type MoversQuery
```go
type MoversQuery struct {
	Sort      string
	Frequency *int
}
```
MoversQuery configures parameters for Movers.


### Type MoversResponse
```go
type MoversResponse struct {
	Screeners []Screener `json:"screeners"`
}
```
MoversResponse holds the list of market movers for an index.


### Type Offer
```go
type Offer struct {
	Level2Permissions    bool   `json:"level2Permissions"`
	MarketDataPermission string `json:"marketDataPermission,omitempty"`
}
```
Offer describes a user-level permission or offer flag.


### Type Option
```go
type Option func(c *Client)
```
Option configures a Client.

### Functions

```go
func WithAuth(auth httpauth.Authorizer) Option
```
WithAuth sets the httpauth.Authorizer implementation (such as
*Authenticator) used to authorize API requests.

If auth also implements Invalidate() (as *Authenticator does), it is called
when a request is rejected with 401 Unauthorized so that the next request
obtains a fresh access token; idempotent requests (GET and DELETE) are then
retried once.


```go
func WithBaseURL(baseURL string) Option
```
WithBaseURL overrides the Schwab API base URL (default DefaultBaseURL).


```go
func WithHTTPClient(client *http.Client) Option
```
WithHTTPClient sets the underlying HTTP client used by the Schwab client.


```go
func WithLogger(logger *slog.Logger) Option
```
WithLogger sets the logger used by underlying operations endpoints.


```go
func WithOperationOptions(opts ...operations.Option) Option
```
WithOperationOptions appends raw cloudeng.io/webapi/operations.Option
values (such as operations.WithRateController) to the underlying endpoint
options. Requests that place or replace orders are always issued with
operations.WithNoRetries, regardless of any rate controller backoff
configured here, so that a request that timed out, but may nonetheless have
been processed by Schwab, is never resent automatically.


```go
func WithOrderGuard(g *OrderGuard) Option
```
WithOrderGuard sets the OrderGuard used by PlaceOrder and ReplaceOrder
to reject duplicate order submissions. By default, a Client uses
NewOrderGuard(DefaultDuplicateOrderWindow). Passing nil disables the guard.




### Type OptionChain
```go
type OptionChain struct {
	Symbol           string                                 `json:"symbol"`
	Status           string                                 `json:"status"`
	Underlying       map[string]any                         `json:"underlying,omitempty"`
	Strategy         string                                 `json:"strategy"`
	Interval         float64                                `json:"interval"`
	IsDelayed        bool                                   `json:"isDelayed"`
	IsIndex          bool                                   `json:"isIndex"`
	DaysToExpiration float64                                `json:"daysToExpiration"`
	InterestRate     float64                                `json:"interestRate"`
	UnderlyingPrice  float64                                `json:"underlyingPrice"`
	Volatility       float64                                `json:"volatility"`
	CallExpDateMap   map[string]map[string][]OptionContract `json:"callExpDateMap,omitempty"`
	PutExpDateMap    map[string]map[string][]OptionContract `json:"putExpDateMap,omitempty"`
}
```
OptionChain represents an option chain response.


### Type OptionChainCrawlerOptions
```go
type OptionChainCrawlerOptions struct {
	OptionChainQuery
	Concurrency int
	BaseURL     string
}
```
OptionChainCrawlerOptions configures an option chain crawler for a single
underlying symbol. The embedded OptionChainQuery specifies the symbol and
the parameters used for each request; its FromDate and ToDate are overridden
for each expiration date crawled.


### Type OptionChainQuery
```go
type OptionChainQuery struct {
	Symbol                 string
	ContractType           string
	StrikeCount            int
	IncludeUnderlyingQuote bool
	Strategy               string
	Interval               float64
	Strike                 float64
	Range                  string
	FromDate               string
	ToDate                 string
	Volatility             float64
	UnderlyingPrice        float64
	InterestRate           float64
	DaysToExpiration       int
	ExpMonth               string
	OptionType             string
	Entitlement            string
}
```
OptionChainQuery configures parameters for OptionChain.


### Type OptionContract
```go
type OptionContract struct {
	PutCall          string  `json:"putCall"`
	Symbol           string  `json:"symbol"`
	Description      string  `json:"description"`
	ExchangeName     string  `json:"exchangeName"`
	Bid              float64 `json:"bid"`
	Ask              float64 `json:"ask"`
	Last             float64 `json:"last"`
	Mark             float64 `json:"mark"`
	BidSize          int64   `json:"bidSize"`
	AskSize          int64   `json:"askSize"`
	HighPrice        float64 `json:"highPrice"`
	LowPrice         float64 `json:"lowPrice"`
	OpenPrice        float64 `json:"openPrice"`
	ClosePrice       float64 `json:"closePrice"`
	TotalVolume      int64   `json:"totalVolume"`
	OpenInterest     int64   `json:"openInterest"`
	Volatility       float64 `json:"volatility"`
	Delta            float64 `json:"delta"`
	Gamma            float64 `json:"gamma"`
	Theta            float64 `json:"theta"`
	Vega             float64 `json:"vega"`
	Rho              float64 `json:"rho"`
	StrikePrice      float64 `json:"strikePrice"`
	ExpirationDate   string  `json:"expirationDate"`
	DaysToExpiration int     `json:"daysToExpiration"`
	ExpirationType   string  `json:"expirationType"`
	Multiplier       float64 `json:"multiplier"`
	InTheMoney       bool    `json:"inTheMoney"`
	IntrinsicValue   float64 `json:"intrinsicValue"`
	ExtrinsicValue   float64 `json:"extrinsicValue"`
}
```
OptionContract describes a single option contract in an OptionChain.


### Type Order
```go
type Order struct {
	Session                  string          `json:"session,omitempty"`
	Duration                 string          `json:"duration,omitempty"`
	OrderType                string          `json:"orderType,omitempty"`
	CancelTime               string          `json:"cancelTime,omitempty"`
	ComplexOrderStrategyType string          `json:"complexOrderStrategyType,omitempty"`
	Quantity                 float64         `json:"quantity,omitempty"`
	FilledQuantity           float64         `json:"filledQuantity,omitempty"`
	RemainingQuantity        float64         `json:"remainingQuantity,omitempty"`
	RequestedDestination     string          `json:"requestedDestination,omitempty"`
	DestinationLinkName      string          `json:"destinationLinkName,omitempty"`
	ReleaseTime              string          `json:"releaseTime,omitempty"`
	StopPrice                float64         `json:"stopPrice,omitempty"`
	StopPriceLinkBasis       string          `json:"stopPriceLinkBasis,omitempty"`
	StopPriceLinkType        string          `json:"stopPriceLinkType,omitempty"`
	StopPriceOffset          float64         `json:"stopPriceOffset,omitempty"`
	StopType                 string          `json:"stopType,omitempty"`
	PriceLinkBasis           string          `json:"priceLinkBasis,omitempty"`
	PriceLinkType            string          `json:"priceLinkType,omitempty"`
	Price                    float64         `json:"price,omitempty"`
	TaxLotMethod             string          `json:"taxLotMethod,omitempty"`
	OrderLegCollection       []OrderLeg      `json:"orderLegCollection,omitempty"`
	ActivationPrice          float64         `json:"activationPrice,omitempty"`
	SpecialInstruction       string          `json:"specialInstruction,omitempty"`
	OrderStrategyType        string          `json:"orderStrategyType,omitempty"`
	OrderID                  int64           `json:"orderId,omitempty"`
	Cancelable               bool            `json:"cancelable,omitempty"`
	Editable                 bool            `json:"editable,omitempty"`
	Status                   string          `json:"status,omitempty"`
	EnteredTime              string          `json:"enteredTime,omitempty"`
	CloseTime                string          `json:"closeTime,omitempty"`
	Tag                      string          `json:"tag,omitempty"`
	AccountNumber            int64           `json:"accountNumber,omitempty"`
	OrderActivityCollection  []OrderActivity `json:"orderActivityCollection,omitempty"`
	ChildOrderStrategies     []Order         `json:"childOrderStrategies,omitempty"`
	StatusDescription        string          `json:"statusDescription,omitempty"`
}
```
Order represents a Schwab order specification or status record.


### Type OrderActivity
```go
type OrderActivity struct {
	ActivityType           string         `json:"activityType,omitempty"`
	ActivityID             int64          `json:"activityId,omitempty"`
	ExecutionType          string         `json:"executionType,omitempty"`
	Quantity               float64        `json:"quantity,omitempty"`
	OrderRemainingQuantity float64        `json:"orderRemainingQuantity,omitempty"`
	ExecutionLegs          []ExecutionLeg `json:"executionLegs,omitempty"`
}
```
OrderActivity describes an execution or activity event on an Order.


### Type OrderGuard
```go
type OrderGuard struct {
	// contains filtered or unexported fields
}
```
OrderGuard provides protection against submitting the same order more
than once, eg. as a result of a caller retrying after a timeout.
It records a fingerprint of each order submitted (the account, the operation
and the JSON encoding of the Order) and rejects an identical submission,
with ErrDuplicateOrder, until the window has elapsed. A fingerprint is
released immediately if the request definitely did not result in an order,
ie. it was never sent or was rejected with a 4xx response, but is retained
if the outcome is unknown or the order was accepted.

Deliberately placing the same order more than once within the window
requires calling Forget first. An OrderGuard is safe for concurrent use and
may be shared by multiple Clients.

### Functions

```go
func NewOrderGuard(window time.Duration) *OrderGuard
```
NewOrderGuard returns an OrderGuard that rejects duplicate orders submitted
within window of each other.



### Methods

```go
func (g *OrderGuard) Forget(accountHash string, order Order) error
```
Forget removes the record of order having been placed for accountHash via
PlaceOrder so that it may be submitted again.


```go
func (g *OrderGuard) ForgetReplace(accountHash string, orderID int64, order Order) error
```
ForgetReplace removes the record of orderID having been replaced by order
for accountHash via ReplaceOrder so that it may be submitted again.




### Type OrderLeg
```go
type OrderLeg struct {
	OrderLegType   string     `json:"orderLegType,omitempty"`
	LegID          int64      `json:"legId,omitempty"`
	Instrument     Instrument `json:"instrument"`
	Instruction    string     `json:"instruction"`
	PositionEffect string     `json:"positionEffect,omitempty"`
	Quantity       float64    `json:"quantity"`
	QuantityType   string     `json:"quantityType,omitempty"`
}
```
OrderLeg describes a single leg of an Order.


### Type OrdersQuery
```go
type OrdersQuery struct {
	MaxResults      int
	FromEnteredTime time.Time
	ToEnteredTime   time.Time
	Status          string
}
```
OrdersQuery filters orders returned by Orders or AccountOrders.


### Type Position
```go
type Position struct {
	ShortQuantity                  float64    `json:"shortQuantity"`
	AveragePrice                   float64    `json:"averagePrice"`
	CurrentDayProfitLoss           float64    `json:"currentDayProfitLoss"`
	CurrentDayProfitLossPercentage float64    `json:"currentDayProfitLossPercentage"`
	LongQuantity                   float64    `json:"longQuantity"`
	SettledLongQuantity            float64    `json:"settledLongQuantity"`
	SettledShortQuantity           float64    `json:"settledShortQuantity"`
	AgedQuantity                   float64    `json:"agedQuantity,omitempty"`
	Instrument                     Instrument `json:"instrument"`
	MarketValue                    float64    `json:"marketValue"`
	MaintenanceRequirement         float64    `json:"maintenanceRequirement,omitempty"`
	AverageLongPrice               float64    `json:"averageLongPrice,omitempty"`
	AverageShortPrice              float64    `json:"averageShortPrice,omitempty"`
	TaxLotAverageLongPrice         float64    `json:"taxLotAverageLongPrice,omitempty"`
	TaxLotAverageShortPrice        float64    `json:"taxLotAverageShortPrice,omitempty"`
	LongOpenProfitLoss             float64    `json:"longOpenProfitLoss,omitempty"`
	ShortOpenProfitLoss            float64    `json:"shortOpenProfitLoss,omitempty"`
	PreviousSessionLongQuantity    float64    `json:"previousSessionLongQuantity,omitempty"`
	PreviousSessionShortQuantity   float64    `json:"previousSessionShortQuantity,omitempty"`
	CurrentDayCost                 float64    `json:"currentDayCost,omitempty"`
}
```
Position represents a single security position held in an account.


### Type PreviewOrderResponse
```go
type PreviewOrderResponse struct {
	OrderID          int64          `json:"orderId,omitempty"`
	OrderStrategy    map[string]any `json:"orderStrategy,omitempty"`
	OrderValidation  map[string]any `json:"orderValidationResult,omitempty"`
	CommissionAndFee map[string]any `json:"commissionAndFee,omitempty"`
}
```
PreviewOrderResponse represents the response from PreviewOrder.


### Type PriceHistory
```go
type PriceHistory struct {
	Candles              []Candle `json:"candles"`
	Symbol               string   `json:"symbol"`
	Empty                bool     `json:"empty"`
	PreviousClose        float64  `json:"previousClose,omitempty"`
	PreviousCloseDate    int64    `json:"previousCloseDate,omitempty"`
	PreviousCloseDateISO string   `json:"previousCloseDateISO8601,omitempty"`
}
```
PriceHistory represents OHLCV candles for a symbol.


### Type PriceHistoryQuery
```go
type PriceHistoryQuery struct {
	Symbol                string
	PeriodType            string
	Period                int
	FrequencyType         string
	Frequency             int
	StartDate             time.Time
	EndDate               time.Time
	NeedExtendedHoursData *bool
	NeedPreviousClose     *bool
}
```
PriceHistoryQuery configures parameters for PriceHistory.


### Type Quote
```go
type Quote struct {
	AskMICID          string  `json:"askMICId,omitempty"`
	AskPrice          float64 `json:"askPrice"`
	AskSize           int64   `json:"askSize"`
	AskTime           int64   `json:"askTime,omitempty"`
	BidMICID          string  `json:"bidMICId,omitempty"`
	BidPrice          float64 `json:"bidPrice"`
	BidSize           int64   `json:"bidSize"`
	BidTime           int64   `json:"bidTime,omitempty"`
	ClosePrice        float64 `json:"closePrice"`
	HighPrice         float64 `json:"highPrice"`
	LastMICID         string  `json:"lastMICId,omitempty"`
	LastPrice         float64 `json:"lastPrice"`
	LastSize          int64   `json:"lastSize"`
	LowPrice          float64 `json:"lowPrice"`
	Mark              float64 `json:"mark"`
	MarkChange        float64 `json:"markChange"`
	MarkPercentChange float64 `json:"markPercentChange"`
	NetChange         float64 `json:"netChange"`
	NetPercentChange  float64 `json:"netPercentChange"`
	OpenPrice         float64 `json:"openPrice"`
	QuoteTime         int64   `json:"quoteTime,omitempty"`
	SecurityStatus    string  `json:"securityStatus,omitempty"`
	TotalVolume       int64   `json:"totalVolume"`
	TradeTime         int64   `json:"tradeTime,omitempty"`
	Week52High        float64 `json:"52WeekHigh,omitempty"`
	Week52Low         float64 `json:"52WeekLow,omitempty"`
}
```
Quote holds common real-time/delayed quote fields.


### Type QuoteResponse
```go
type QuoteResponse struct {
	AssetMainType string         `json:"assetMainType"`
	AssetSubType  string         `json:"assetSubType,omitempty"`
	QuoteType     string         `json:"quoteType,omitempty"`
	Realtime      bool           `json:"realtime"`
	SSID          int64          `json:"ssid,omitempty"`
	Symbol        string         `json:"symbol"`
	Extended      map[string]any `json:"extended,omitempty"`
	Fundamental   map[string]any `json:"fundamental,omitempty"`
	Quote         *Quote         `json:"quote,omitempty"`
	Reference     map[string]any `json:"reference,omitempty"`
	Regular       map[string]any `json:"regular,omitempty"`
}
```
QuoteResponse represents a quote entry keyed by symbol in the Quotes
response.


### Type QuotesQuery
```go
type QuotesQuery struct {
	Fields     []string
	Indicative bool
}
```
QuotesQuery configures optional parameters for Quotes.


### Type Screener
```go
type Screener struct {
	Description   string  `json:"description"`
	Volume        int64   `json:"volume"`
	LastPrice     float64 `json:"lastPrice"`
	NetChange     float64 `json:"netChange"`
	NetPercentChg float64 `json:"netPercentChange"`
	Symbol        string  `json:"symbol"`
	TotalVolume   int64   `json:"totalVolume,omitempty"`
	Trades        int64   `json:"trades,omitempty"`
}
```
Screener describes a single market mover entry.


### Type SecuritiesAccount
```go
type SecuritiesAccount struct {
	Type                    string     `json:"type"`
	AccountNumber           string     `json:"accountNumber"`
	RoundTrips              int        `json:"roundTrips"`
	IsDayTrader             bool       `json:"isDayTrader"`
	IsClosingOnlyRestricted bool       `json:"isClosingOnlyRestricted"`
	PFCBFlag                bool       `json:"pfcbFlag"`
	Positions               []Position `json:"positions,omitempty"`
	InitialBalances         *Balances  `json:"initialBalances,omitempty"`
	CurrentBalances         *Balances  `json:"currentBalances,omitempty"`
	ProjectedBalances       *Balances  `json:"projectedBalances,omitempty"`
}
```
SecuritiesAccount holds account metadata, balances, and optional positions.


### Type SessionHour
```go
type SessionHour struct {
	Start string `json:"start"`
	End   string `json:"end"`
}
```
SessionHour describes a start/end timestamp pair for a market session.


### Type StreamerInfo
```go
type StreamerInfo struct {
	StreamerSocketURL      string `json:"streamerSocketUrl"`
	SchwabClientCustomerID string `json:"schwabClientCustomerId"`
	SchwabClientCorrelID   string `json:"schwabClientCorrelId"`
	SchwabClientChannel    string `json:"schwabClientChannel"`
	SchwabClientFunctionID string `json:"schwabClientFunctionId"`
}
```
StreamerInfo contains WebSocket streaming connection details.


### Type Token
```go
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	Scope        string    `json:"scope"`
	IDToken      string    `json:"id_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
}
```
Token represents an OAuth 2.0 token set returned by the Schwab token
endpoint.

### Methods

```go
func (t Token) Valid(now time.Time, skew time.Duration) bool
```
Valid reports whether the access token is non-empty and not expired
at now, accounting for skew. A token with a zero ExpiresAt is treated
as never expiring; it is only refreshed if it is invalidated, eg.
by Authenticator.Invalidate following a 401 response.




### Type TokenStore
```go
type TokenStore interface {
	Load(ctx context.Context) (Token, error)
	Save(ctx context.Context, token Token) error
}
```
TokenStore persists OAuth tokens across runs (for example, to a file or
keychain).


### Type Transaction
```go
type Transaction struct {
	ActivityID     int64          `json:"activityId"`
	Time           string         `json:"time"`
	User           map[string]any `json:"user,omitempty"`
	Description    string         `json:"description,omitempty"`
	AccountNumber  string         `json:"accountNumber,omitempty"`
	Type           string         `json:"type"`
	Status         string         `json:"status,omitempty"`
	SubAccount     string         `json:"subAccount,omitempty"`
	TradeDate      string         `json:"tradeDate,omitempty"`
	SettlementDate string         `json:"settlementDate,omitempty"`
	PositionID     int64          `json:"positionId,omitempty"`
	OrderID        int64          `json:"orderId,omitempty"`
	NetAmount      float64        `json:"netAmount"`
	ActivityType   string         `json:"activityType,omitempty"`
	TransferItems  []TransferItem `json:"transferItems,omitempty"`
}
```
Transaction represents an account transaction record.


### Type TransactionsQuery
```go
type TransactionsQuery struct {
	StartDate time.Time
	EndDate   time.Time
	Symbol    string
	Types     []string
}
```
TransactionsQuery filters transactions returned by Transactions.


### Type TransferItem
```go
type TransferItem struct {
	Instrument     Instrument `json:"instrument"`
	Amount         float64    `json:"amount,omitempty"`
	Cost           float64    `json:"cost,omitempty"`
	Price          float64    `json:"price,omitempty"`
	FeeType        string     `json:"feeType,omitempty"`
	PositionEffect string     `json:"positionEffect,omitempty"`
}
```
TransferItem describes an item transferred as part of a Transaction.


### Type UserPreference
```go
type UserPreference struct {
	Accounts     []AccountPreference `json:"accounts,omitempty"`
	StreamerInfo []StreamerInfo      `json:"streamerInfo,omitempty"`
	Offers       []Offer             `json:"offers,omitempty"`
}
```
UserPreference holds user account preferences and streamer configuration.




## Examples
### [ExampleAuthenticator](https://pkg.go.dev/cloudeng.io/webapi/clients/schwab?tab=doc#example-Authenticator)




