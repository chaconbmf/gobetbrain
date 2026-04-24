package models

import (
	"time"
)

// ========== POLYMARKET MARKETS RESPONSE (Agent 574) ==========

// PolymarketMarketsResponse is the response structure for the markets endpoint
type PolymarketMarketsResponse struct {
	Results []PolymarketMarket `json:"results"`
}

// PolymarketMarket represents a single prediction market
type PolymarketMarket struct {
	ConditionID    string     `json:"condition_id"`
	Question       string     `json:"question"`
	Slug           string     `json:"slug"`
	EventSlug      string     `json:"event_slug"`
	Closed         bool       `json:"closed"`
	VolumeTotal    float64    `json:"volume_total"`
	StartDate      time.Time  `json:"start_date"`
	EndDate        time.Time  `json:"end_date"`
	CloseDate      *time.Time `json:"close_date,omitempty"`
	SideATokenID   string     `json:"side_a_token_id"`
	SideBTokenID   string     `json:"side_b_token_id"`
	SideAOutcome   string     `json:"side_a_outcome"`
	SideBOutcome   string     `json:"side_b_outcome"`
	WinningOutcome string     `json:"winning_outcome,omitempty"`
	// Computed outcomes for backward compatibility
	Outcomes []Outcome `json:"outcomes,omitempty"`
}

// Outcome represents a market outcome with price
type Outcome struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// ========== SOCIAL PULSE (Agent 585) ==========

type SocialSignal struct {
	PostID         string    `json:"post_id"`
	Platform       string    `json:"platform"`
	Content        string    `json:"content"`
	SentimentScore float64   `json:"sentiment_score"`
	Engagement     int64     `json:"engagement"`
	CreatedAt      time.Time `json:"created_at"`
	Author         string    `json:"author"`
}

// ========== POLYMARKET TRADES (Agent 556) ==========

type PolymarketTrade struct {
	ID              string    `json:"id"`                       // Unique trade identifier
	ConditionID     string    `json:"condition_id"`             // Ethereum condition ID for the market
	Price           float64   `json:"price"`                    // Price per share (0-1 range)
	Side            string    `json:"side"`                     // Trade direction: "BUY" or "SELL"
	Size            float64   `json:"size"`                     // Number of shares traded
	Timestamp       time.Time `json:"timestamp"`                // Timestamp of trade execution (ISO 8601)
	TransactionHash string    `json:"transaction_hash"`         // Ethereum transaction hash
	Slug            string    `json:"slug"`                     // Market identifier
	Outcome         string    `json:"outcome"`                  // Trade outcome (e.g., "Yes", "No")
	ProxyWallet     string    `json:"proxy_wallet"`             // Trader's wallet address
}

// ========== KALSHI MARKETS (Agent 565) ==========

type KalshiMarket struct {
	Ticker        string    `json:"ticker"`
	EventTicker   string    `json:"event_ticker"`
	Title         string    `json:"title"`
	Status        string    `json:"status"` // "active" or "finalized"
	LastPrice     int       `json:"last_price"`     // 0-100 cents
	Volume        int       `json:"volume"`         // total volume in shares
	Volume24h     int       `json:"volume_24h"`     // 24-hour volume
	OpenTime      time.Time `json:"open_time"`
	CloseTime     time.Time `json:"close_time"`
	CreatedTime   time.Time `json:"created_time"`
	ExpirationTime time.Time `json:"expiration_time"`
	Result        string    `json:"result"` // final outcome if finalized
}

// ========== KALSHI TRADES (Agent 573) ==========

type KalshiTrade struct {
	TradeID     string    `json:"trade_id"`
	Ticker      string    `json:"ticker"`
	TakerSide   string    `json:"taker_side"`   // "yes" or "no"
	YesPrice    int       `json:"yes_price"`    // 0-100 cents
	NoPrice     int       `json:"no_price"`     // 0-100 cents
	Count       int       `json:"count"`        // number of shares
	CreatedTime time.Time `json:"created_time"`
	TotalCost   float64   `json:"total_cost"`
}

// ========== CANDLESTICKS (Agent 568) ==========

type Candlestick struct {
	CandleTime   string  `json:"candle_time"`   // ISO 8601 timestamp
	Open         string  `json:"open"`          // Decimal string
	High         string  `json:"high"`          // Decimal string
	Low          string  `json:"low"`           // Decimal string
	Close        string  `json:"close"`         // Decimal string
	Mean         string  `json:"mean"`          // Decimal string (average price)
	Volume       string  `json:"volume"`        // Decimal string
	TradeCount   int     `json:"trade_count"`   // Number of trades
	Outcome      string  `json:"outcome"`       // Market outcome (Yes/No)
	ConditionID  string  `json:"condition_id"`  // Ethereum condition ID
	TokenID      string  `json:"token_id"`      // Blockchain token ID
	AskOpen      *string `json:"ask_open"`      // Decimal string or null
	AskHigh      *string `json:"ask_high"`      // Decimal string or null
	AskLow       *string `json:"ask_low"`       // Decimal string or null
	AskClose     *string `json:"ask_close"`     // Decimal string or null
	BidOpen      *string `json:"bid_open"`      // Decimal string or null
	BidHigh      *string `json:"bid_high"`      // Decimal string or null
	BidLow       *string `json:"bid_low"`       // Decimal string or null
	BidClose     *string `json:"bid_close"`     // Decimal string or null
}

// ========== PNL (Agent 569) ==========

type TokenPnL struct {
	TokenID       string  `json:"token_id"`
	RealizedPnL   float64 `json:"realized_pnl"`
	UnrealizedPnL float64 `json:"unrealized_pnl"`
	TotalPnL      float64 `json:"total_pnl"`
	PositionSize  float64 `json:"position_size"`
	EntryPrice    float64 `json:"entry_price"`
	ExitPrice     float64 `json:"exit_price"`
}

// ========== LEADERBOARD (Agent 579) ==========

type LeaderboardEntry struct {
	Rank          int     `json:"rank"`
	Address       string  `json:"address"`
	TotalPnL      string  `json:"total_pnl"`
	ROI           string  `json:"roi"`
	WinRate       string  `json:"win_rate"`
	SharpeRatio   *string `json:"sharpe_ratio"`
	TotalVolume   string  `json:"total_volume"`
	MarketsTraded int     `json:"markets_traded"`
	TotalTrades   int     `json:"total_trades"`
}

// ========== HEISENBERG LEADERBOARD (Agent 584) ==========

type HeisenbergLeaderboardEntry struct {
	LeaderboardRank   int     `json:"leaderboard_rank"`
	Wallet            string  `json:"wallet"`
	Tier              string  `json:"tier"`
	HScore            string  `json:"h_score"`
	ROIPct15d         string  `json:"roi_pct_15d"`
	WinRatePct15d     string  `json:"win_rate_pct_15d"`
	SharpeRatio15d    *string `json:"sharpe_ratio_15d"`
	TotalTrades15d    int     `json:"total_trades_15d"`
	MarketsTraded15d  int     `json:"markets_traded_15d"`
	TotalPnL15d       string  `json:"total_pnl_15d"`
	TotalVolume15d    string  `json:"total_volume_15d"`
	Trajectory        string  `json:"trajectory"`
}

// ========== PNL LEADERBOARD (Agent 584) ==========

type PnLLeaderboardEntry struct {
	LeaderboardRank   int     `json:"leaderboard_rank"`
	Wallet            string  `json:"wallet"`
	Tier              string  `json:"tier"`
	HScore            string  `json:"h_score"`
	ROIPct15d         string  `json:"roi_pct_15d"`
	WinRatePct15d     string  `json:"win_rate_pct_15d"`
	SharpeRatio15d    *string `json:"sharpe_ratio_15d"`
	TotalTrades15d    int     `json:"total_trades_15d"`
	MarketsTraded15d  int     `json:"markets_traded_15d"`
	TotalPnL15d       string  `json:"total_pnl_15d"`
	TotalVolume15d    string  `json:"total_volume_15d"`
	Trajectory        string  `json:"trajectory"`
}

// ========== ORDERBOOK P (Agent 572) ==========

// OrderbookLevel represents a single price level in the order book
type OrderbookLevel struct {
	Size  string `json:"size"`  // Size/quantity at this price level
	Price string `json:"price"` // Price level (0-1 range)
}

// OrderbookSnapshot represents a single order book snapshot at a point in time
type OrderbookSnapshot struct {
	Timestamp string `json:"timestamp"` // ISO 8601 timestamp
	TokenID   string `json:"token_id"`  // Blockchain token ID
	Asks      string `json:"asks"`      // JSON string of asks array
	Bids      string `json:"bids"`      // JSON string of bids array
}

// ========== WALLET 360 (Agent 581) ==========

// Wallet360Response is the response structure for the wallet 360 endpoint
type Wallet360Response struct {
	Date                     string   `json:"date"`
	ProxyWallet              string   `json:"proxy_wallet"`
	CalculationWindowDays    int      `json:"calculation_window_days"`
	DateRangeStart           string   `json:"date_range_start"`
	DateRangeEnd             string   `json:"date_range_end"`
	TotalTrades              int      `json:"total_trades"`
	WinningTrades            int      `json:"winning_trades"`
	LosingTrades             int      `json:"losing_trades"`
	WinRate                  float64  `json:"win_rate"`
	TotalPnL                 float64  `json:"total_pnl"`
	TotalInvested            float64  `json:"total_invested"`
	ROI                      float64  `json:"roi"`
	MarketsTraded            int      `json:"markets_traded"`
	LastActive               string   `json:"last_active"`
	AvgPositionSize          float64  `json:"avg_position_size"`
	BestTrade                float64  `json:"best_trade"`
	WorstTrade               float64  `json:"worst_trade"`
	SharpeRatio              float64  `json:"sharpe_ratio"`
	SortinoRatio             float64  `json:"sortino_ratio"`
	CalmarRatio              float64  `json:"calmar_ratio"`
	MaxDrawdown              float64  `json:"max_drawdown"`
	ProfitFactor             float64  `json:"profit_factor"`
	UlcerIndex               float64  `json:"ulcer_index"`
	GainToPainRatio          float64  `json:"gain_to_pain_ratio"`
	DrawdownFrequency        float64  `json:"drawdown_frequency"`
	RecoveryTimeAvg          float64  `json:"recovery_time_avg"`
	PerformanceTrend         string   `json:"performance_trend"`
	EdgeDecay                *float64 `json:"edge_decay"`
	PerformanceByCategory    string   `json:"performance_by_category"`
	CategoryDiversityScore   float64  `json:"category_diversity_score"`
	DaysActive               int      `json:"days_active"`
	AnnualizedReturn         float64  `json:"annualized_return"`
	WinRateLast30d           float64  `json:"win_rate_last_30d"`
	WinRateZScore            float64  `json:"win_rate_z_score"`
	SuspiciousWinRateFlag    bool     `json:"suspicious_win_rate_flag"`
	DominantMarketID         string   `json:"dominant_market_id"`
	DominantMarketPnL        float64  `json:"dominant_market_pnl"`
	MarketConcentrationRatio float64  `json:"market_concentration_ratio"`
	NumMarketsTraded         int      `json:"num_markets_traded"`
	SingleMarketDependenceFlag bool   `json:"single_market_dependence_flag"`
	SuspiciousTimingTrades   int      `json:"suspicious_timing_trades"`
	TotalTimedTrades         int      `json:"total_timed_trades"`
	TimingHitRate            float64  `json:"timing_hit_rate"`
	TimingZScore             float64  `json:"timing_z_score"`
	TimingAnomalyFlag        bool     `json:"timing_anomaly_flag"`
	StddevPositionSize       float64  `json:"stddev_position_size"`
	CoefficientOfVariation   float64  `json:"coefficient_of_variation"`
	PositionSizeVolatilityFlag bool   `json:"position_size_volatility_flag"`
	SimilarWalletsCount      int      `json:"similar_wallets_count"`
	TradeTimingCorrelationMax float64 `json:"trade_timing_correlation_max"`
	SybilRiskScore           float64  `json:"sybil_risk_score"`
	SybilRiskFlag            bool     `json:"sybil_risk_flag"`
	PerfectEntryCount        int      `json:"perfect_entry_count"`
	PerfectExitCount         int      `json:"perfect_exit_count"`
	TotalClosedPositions     int      `json:"total_closed_positions"`
	PerfectTimingScore       float64  `json:"perfect_timing_score"`
	PerfectTimingFlag        bool     `json:"perfect_timing_flag"`
	CombinedRiskScore        float64  `json:"combined_risk_score"`
	RiskLevel                string   `json:"risk_level"`
	FlaggedMetrics           string   `json:"flagged_metrics"`
	StatisticalConfidence    float64  `json:"statistical_confidence"`
	CurveSmoothness          float64  `json:"curve_smoothness"`
	EquityCurvePattern       string   `json:"equity_curve_pattern"`
	TradeSizeStdev           float64  `json:"trade_size_stdev"`
	MaxPositionPct           float64  `json:"max_position_pct"`
	PositionSizeConsistency  float64  `json:"position_size_consistency"`
}

// Wallet360Result wraps the results array from the API
type Wallet360Result struct {
	Results []Wallet360Response `json:"results"`
}

// Wallet360Data wraps the data field from the API
type Wallet360Data struct {
	Data Wallet360Result `json:"data"`
}

// Wallet360 is an alias for backward compatibility (returns first result)
type Wallet360 = Wallet360Response

// ========== MARKET 360 (Agent 575) ==========

type Market360 struct {
	SnapshotTime          string  `json:"snapshot_time"`
	ConditionID           string  `json:"condition_id"`
	Slug                  string  `json:"slug"`
	Question              string  `json:"question"`
	EndDate               *string `json:"end_date"`
	MarketActive          bool    `json:"market_active"`
	MarketClosed          bool    `json:"market_closed"`
	CurrentVolume24h      string  `json:"current_volume_24h"`
	CurrentVolume7d       string  `json:"current_volume_7d"`
	LiquidityPercentile   string  `json:"liquidity_percentile"`
	LiquidityTier         string  `json:"liquidity_tier"`
	VolumeTrend           string  `json:"volume_trend"`
	Top1WalletPct         string  `json:"top1_wallet_pct"`
	Top3WalletPct         string  `json:"top3_wallet_pct"`
	WhaleControlFlag      bool    `json:"whale_control_flag"`
	UniqueTraders7d       int     `json:"unique_traders_7d"`
	TradesPerHourAvg      string  `json:"trades_per_hour_avg"`
	PeakHourTrades        int     `json:"peak_hour_trades"`
	TradeConcentrationFlag bool   `json:"trade_concentration_flag"`
	CreatedAt             string  `json:"created_at"`
	UpdatedAt             string  `json:"updated_at"`
}

// ========== MARKET INSIGHTS (Agent 575) ==========
// Deprecated: Use Market360 instead

type MarketInsights struct {
	MarketID           string    `json:"market_id"`
	Question           string    `json:"question"`
	CurrentPrice       float64   `json:"current_price"`
	Volume24h          float64   `json:"volume_24h"`
	Liquidity          float64   `json:"liquidity"`
	SentimentScore     float64   `json:"sentiment_score"`     // -1 to 1
	VolatilityIndex    float64   `json:"volatility_index"`
	Momentum           float64   `json:"momentum"`
	TrendDirection     string    `json:"trend_direction"`     // "bullish", "bearish", "neutral"
	SignalStrength     float64   `json:"signal_strength"`     // 0-1
	PredictedOdds      float64   `json:"predicted_odds"`      // AI-predicted probability
	ConfidenceInterval float64   `json:"confidence_interval"`
	LastUpdated        time.Time `json:"last_updated"`
}

// ========== ARBITRAGE OPPORTUNITY ==========

type ArbitrageOpportunity struct {
	MarketQuestion string  `json:"market_question"`
	PolymarketYes  float64 `json:"polymarket_yes"`
	KalshiYes      float64 `json:"kalshi_yes"`
	Difference     float64 `json:"difference"`
}

// ========== PAGINATED RESPONSE ==========

type PaginatedResponse[T any] struct {
	Data  []T      `json:"results"`
	Total int64    `json:"total,omitempty"`
}

// ========== TRANSACTION MODELS (Agent 570+) ===========

// TransactionBase is the base structure for all transaction types
type TransactionBase struct {
	TransactionID string    `json:"transaction_id"`
	Type          string    `json:"type"`         // "buy", "sell", "cancel"
	Status        string    `json:"status"`       // "pending", "confirmed", "failed"
	Timestamp     time.Time `json:"timestamp"`
	BlockNumber   int64     `json:"block_number,omitempty"`
	TxHash        string    `json:"tx_hash,omitempty"`
	GasUsed       float64   `json:"gas_used,omitempty"`
	GasPrice      float64   `json:"gas_price,omitempty"`
}

// PolymarketTransaction represents a single transaction on Polymarket
type PolymarketTransaction struct {
	TransactionBase
	MarketSlug    string  `json:"market_slug"`
	ConditionID   string  `json:"condition_id,omitempty"`
	EventSlug     string  `json:"event_slug,omitempty"`
	Trader        string  `json:"trader"`              // wallet address
	Outcome       string  `json:"outcome"`             // "yes", "no"
	Side          string  `json:"side"`                // "buy", "sell"
	Price         float64 `json:"price"`               // token price (0-1)
	Shares        int64   `json:"shares"`              // number of shares
	TotalCost     float64 `json:"total_cost"`          // USD amount
	Fee           float64 `json:"fee,omitempty"`       // platform fee
	Maker         string  `json:"maker,omitempty"`     // counterparty wallet
	LiquiditySide string  `json:"liquidity_side,omitempty"`
}

// KalshiTransaction represents a single transaction on Kalshi
type KalshiTransaction struct {
	TransactionBase
	Ticker    string    `json:"ticker"`
	EventID   string    `json:"event_id,omitempty"`
	User      string    `json:"user"`                  // user ID or wallet
	Side      string    `json:"side"`                  // "yes", "no"
	YesPrice  float64   `json:"yes_price"`             // yes token price (0-100 cents)
	NoPrice   float64   `json:"no_price"`              // no token price (0-100 cents)
	Shares    int       `json:"shares"`                // number of shares
	TotalCost float64   `json:"total_cost"`            // USD amount
	FeeType   string    `json:"fee_type,omitempty"`    // "spread", "platform"
}

// ========== POSITION MODELS ===========

// PolymarketPosition represents an open position on Polymarket
type PolymarketPosition struct {
	MarketSlug     string    `json:"market_slug"`
	ConditionID    string    `json:"condition_id,omitempty"`
	EventSlug      string    `json:"event_slug,omitempty"`
	Question       string    `json:"question,omitempty"`
	Wallet         string    `json:"wallet"`              // holder wallet
	Outcome        string    `json:"outcome"`             // "yes", "no"
	SharesOwned    int64     `json:"shares_owned"`        // current shares held
	AvgEntryPrice  float64   `json:"avg_entry_price"`     // average entry price (0-1)
	CurrentPrice   float64   `json:"current_price"`       // current market price (0-1)
	UnrealizedPnL  float64   `json:"unrealized_pnl"`      // unrealized P&L in USD
	TotalInvested  float64   `json:"total_invested"`      // total cost basis in USD
	CurrentValue   float64   `json:"current_value"`       // current position value in USD
	FirstTradeDate time.Time `json:"first_trade_date"`
	LastTradeDate  time.Time `json:"last_trade_date"`
	NumTrades      int64     `json:"num_trades"`          // number of trades to build this position
}

// KalshiPosition represents an open position on Kalshi
type KalshiPosition struct {
	Ticker       string    `json:"ticker"`
	EventID      string    `json:"event_id,omitempty"`
	Title        string    `json:"title,omitempty"`
	UserID       string    `json:"user_id"`             // Kalshi user ID
	YesShares    int       `json:"yes_shares"`          // yes shares held (0 if none)
	NoShares     int       `json:"no_shares"`           // no shares held (0 if none)
	AvgYesPrice  float64   `json:"avg_yes_price"`        // average entry price for yes (cents: 0-100)
	AvgNoPrice   float64   `json:"avg_no_price"`         // average entry price for no (cents: 0-100)
	CurrentYesPrice float64 `json:"current_yes_price"`	// current yes price (cents: 0-100)
	CurrentNoPrice  float64 `json:"current_no_price"`	// current no price (cents: 100-current_yes)
	UnrealizedPnL float64   `json:"unrealized_pnl"`      // unrealized P&L in USD
	TotalInvested float64   `json:"total_invested"`      // total cost basis in USD
	CurrentValue  float64   `json:"current_value"`       // current position value in USD
}

// ========== AGGREGATE MODELS ===========

// PlatformStats aggregates statistics for a platform
type PlatformStats struct {
	PlatformName    string    `json:"platform_name"`
	TotalMarkets    int64     `json:"total_markets"`
	ActiveMarkets    int64     `json:"active_markets"`
	FinalizedMarkets  int64     `json:"finalized_markets"`
	TotalVolume24h    float64   `json:"total_volume_24h"`      // USD
	TotalVolume7d     float64   `json:"total_volume_7d"`       // USD
	UniqueTraders24h  int64     `json:"unique_traders_24h"`
	UniqueTraders7d   int64     `json:"unique_traders_7d"`
	TotalTrades24h    int64     `json:"total_trades_24h"`
	TotalTrades7d     int64     `json:"total_trades_7d"`
	AvgTradeSize      float64   `json:"avg_trade_size"`        // USD
	MarketCategories  []string  `json:"market_categories,omitempty"`
}

// WalletSummary provides a high-level summary for a wallet
type WalletSummary struct {
	Wallet             string    `json:"wallet"`
	Balance           float64   `json:"balance"`               // current balance in USD
	TotalTrades        int64     `json:"total_trades"`
	ActivePositionsCount  int64     `json:"active_positions_count"`
	WinRate            float64   `json:"win_rate"`            // percentage: 0-100
	NetPnL             float64   `json:"net_pnl"`             // realized + unrealized P&L in USD
	RealizedPnL        float64   `json:"realized_pnl"`        // realized P&L in USD
	UnrealizedPnL      float64   `json:"unrealized_pnl"`      // unrealized P&L in USD
	TotalVolume         float64   `json:"total_volume"`
	FirstTradeDate     time.Time `json:"first_trade_date"`
	LastTradeDate      time.Time `json:"last_trade_date"`
}
