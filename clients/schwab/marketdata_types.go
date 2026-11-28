// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import "time"

// QuotesQuery configures optional parameters for Quotes.
type QuotesQuery struct {
	Fields     []string
	Indicative bool
}

// QuoteResponse represents a quote entry keyed by symbol in the Quotes response.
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

// Quote holds common real-time/delayed quote fields.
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

// OptionChainQuery configures parameters for OptionChain.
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

// OptionChain represents an option chain response.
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

// OptionContract describes a single option contract in an OptionChain.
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

// ExpirationChain represents option expiration dates for a symbol.
type ExpirationChain struct {
	ExpirationList []Expiration `json:"expirationList"`
}

// Expiration describes a single option expiration entry.
type Expiration struct {
	ExpirationDate string `json:"expirationDate"`
	DaysToExp      int    `json:"daysToExp"`
	ExpirationType string `json:"expirationType"`
	Standard       bool   `json:"standard"`
	SettlementType string `json:"settlementType"`
	OptionRoots    string `json:"optionRoots,omitempty"`
}

// PriceHistoryQuery configures parameters for PriceHistory.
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

// PriceHistory represents OHLCV candles for a symbol.
type PriceHistory struct {
	Candles              []Candle `json:"candles"`
	Symbol               string   `json:"symbol"`
	Empty                bool     `json:"empty"`
	PreviousClose        float64  `json:"previousClose,omitempty"`
	PreviousCloseDate    int64    `json:"previousCloseDate,omitempty"`
	PreviousCloseDateISO string   `json:"previousCloseDateISO8601,omitempty"`
}

// Candle represents a single OHLCV bar.
type Candle struct {
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Close    float64 `json:"close"`
	Volume   int64   `json:"volume"`
	Datetime int64   `json:"datetime"`
}

// MarketHours describes operating hours and session windows for a market product.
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

// SessionHour describes a start/end timestamp pair for a market session.
type SessionHour struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// MoversQuery configures parameters for Movers.
type MoversQuery struct {
	Sort      string
	Frequency *int
}

// MoversResponse holds the list of market movers for an index.
type MoversResponse struct {
	Screeners []Screener `json:"screeners"`
}

// Screener describes a single market mover entry.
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

// InstrumentsResponse holds instrument lookup results.
type InstrumentsResponse struct {
	Instruments []MarketInstrument `json:"instruments"`
}

// MarketInstrument describes a security returned by the Instruments endpoints.
type MarketInstrument struct {
	CUSIP       string         `json:"cusip"`
	Symbol      string         `json:"symbol"`
	Description string         `json:"description"`
	Exchange    string         `json:"exchange"`
	AssetType   string         `json:"assetType"`
	Fundamental map[string]any `json:"fundamental,omitempty"`
}
