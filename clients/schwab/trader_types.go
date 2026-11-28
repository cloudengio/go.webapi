// Copyright 2026 cloudeng llc. All rights reserved.
// Use of this source code is governed by the Apache-2.0
// license that can be found in the LICENSE file.

package schwab

import "time"

// AccountField selects optional fields to include when fetching accounts.
type AccountField string

const (
	// AccountFieldPositions includes open positions in account responses.
	AccountFieldPositions AccountField = "positions"
)

// AccountNumber maps a plain account number to its encrypted hash value
// required by per-account Trader API endpoints.
type AccountNumber struct {
	AccountNumber string `json:"accountNumber"`
	HashValue     string `json:"hashValue"`
}

// Account represents a linked Schwab securities account and its balances.
type Account struct {
	SecuritiesAccount SecuritiesAccount  `json:"securitiesAccount"`
	AggregatedBalance *AggregatedBalance `json:"aggregatedBalance,omitempty"`
}

// SecuritiesAccount holds account metadata, balances, and optional positions.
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

// AggregatedBalance holds aggregated account balance figures.
type AggregatedBalance struct {
	CurrentLiquidationValue float64 `json:"currentLiquidationValue"`
	LiquidationValue        float64 `json:"liquidationValue"`
}

// Balances holds cash, equity, and margin balance fields.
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

// Position represents a single security position held in an account.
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

// Instrument describes a financial instrument referenced in positions, orders,
// or transactions.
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

// OrdersQuery filters orders returned by Orders or AccountOrders.
type OrdersQuery struct {
	MaxResults      int
	FromEnteredTime time.Time
	ToEnteredTime   time.Time
	Status          string
}

// Order represents a Schwab order specification or status record.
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

// OrderLeg describes a single leg of an Order.
type OrderLeg struct {
	OrderLegType   string     `json:"orderLegType,omitempty"`
	LegID          int64      `json:"legId,omitempty"`
	Instrument     Instrument `json:"instrument"`
	Instruction    string     `json:"instruction"`
	PositionEffect string     `json:"positionEffect,omitempty"`
	Quantity       float64    `json:"quantity"`
	QuantityType   string     `json:"quantityType,omitempty"`
}

// OrderActivity describes an execution or activity event on an Order.
type OrderActivity struct {
	ActivityType           string         `json:"activityType,omitempty"`
	ActivityID             int64          `json:"activityId,omitempty"`
	ExecutionType          string         `json:"executionType,omitempty"`
	Quantity               float64        `json:"quantity,omitempty"`
	OrderRemainingQuantity float64        `json:"orderRemainingQuantity,omitempty"`
	ExecutionLegs          []ExecutionLeg `json:"executionLegs,omitempty"`
}

// ExecutionLeg describes a fill leg within an OrderActivity.
type ExecutionLeg struct {
	LegID             int64   `json:"legId,omitempty"`
	Quantity          float64 `json:"quantity,omitempty"`
	MismarkedQuantity float64 `json:"mismarkedQuantity,omitempty"`
	Price             float64 `json:"price,omitempty"`
	Time              string  `json:"time,omitempty"`
	InstrumentID      int64   `json:"instrumentId,omitempty"`
}

// PreviewOrderResponse represents the response from PreviewOrder.
type PreviewOrderResponse struct {
	OrderID          int64          `json:"orderId,omitempty"`
	OrderStrategy    map[string]any `json:"orderStrategy,omitempty"`
	OrderValidation  map[string]any `json:"orderValidationResult,omitempty"`
	CommissionAndFee map[string]any `json:"commissionAndFee,omitempty"`
}

// TransactionsQuery filters transactions returned by Transactions.
type TransactionsQuery struct {
	StartDate time.Time
	EndDate   time.Time
	Symbol    string
	Types     []string
}

// Transaction represents an account transaction record.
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

// TransferItem describes an item transferred as part of a Transaction.
type TransferItem struct {
	Instrument     Instrument `json:"instrument"`
	Amount         float64    `json:"amount,omitempty"`
	Cost           float64    `json:"cost,omitempty"`
	Price          float64    `json:"price,omitempty"`
	FeeType        string     `json:"feeType,omitempty"`
	PositionEffect string     `json:"positionEffect,omitempty"`
}

// UserPreference holds user account preferences and streamer configuration.
type UserPreference struct {
	Accounts     []AccountPreference `json:"accounts,omitempty"`
	StreamerInfo []StreamerInfo      `json:"streamerInfo,omitempty"`
	Offers       []Offer             `json:"offers,omitempty"`
}

// AccountPreference describes per-account display and trading preferences.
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

// StreamerInfo contains WebSocket streaming connection details.
type StreamerInfo struct {
	StreamerSocketURL      string `json:"streamerSocketUrl"`
	SchwabClientCustomerID string `json:"schwabClientCustomerId"`
	SchwabClientCorrelID   string `json:"schwabClientCorrelId"`
	SchwabClientChannel    string `json:"schwabClientChannel"`
	SchwabClientFunctionID string `json:"schwabClientFunctionId"`
}

// Offer describes a user-level permission or offer flag.
type Offer struct {
	Level2Permissions    bool   `json:"level2Permissions"`
	MarketDataPermission string `json:"marketDataPermission,omitempty"`
}
