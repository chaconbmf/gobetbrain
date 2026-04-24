package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"betbrain/internal/models"
)

const (
	defaultBaseURL = "https://narrative.agent.heisenberg.so"
	defaultTimeout = 30 * time.Second
)

// ========== API REQUEST/RESPONSE STRUCTURES ==========

type APIRequest struct {
	AgentID    int               `json:"agent_id"`
	Params     map[string]string `json:"params"`
	Pagination *Pagination       `json:"pagination,omitempty"`
	Formatter  *FormatterConfig  `json:"formatter_config,omitempty"`
}

type APIResponse struct {
	Data json.RawMessage `json:"data"`
}

type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset,omitempty"`
}

type FormatterConfig struct {
	FormatType string `json:"format_type"` // "raw" or "formatted"
}

// ========== CLIENT ==========

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type ClientOption func(*Client)

func WithAPIKey(apiKey string) ClientOption {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

func NewClient(options ...ClientOption) *Client {
	apiKeyFromEnv, ok := os.LookupEnv("PREDICTION_MARKET_API_KEY")
	if !ok {
		fmt.Fprintf(os.Stderr, "\u26a0 ADVERTENCIA: La variable de entorno PREDICTION_MARKET_API_KEY no está definida\n")
		fmt.Fprintf(os.Stderr, "   Para usar el CLI, configura la API key:\n")
		fmt.Fprintf(os.Stderr, "   export PREDICTION_MARKET_API_KEY='tu_api_key_aqui'\n")
	} 
	
	client := &Client{
		baseURL: defaultBaseURL,
		apiKey:  apiKeyFromEnv,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}

	for _, opt := range options {
		opt(client)
	}

	return client
}

// doRequest sends a POST request with JSON body to the Polymarket API
func (c *Client) doRequest(
    ctx context.Context,
    agentID int,
    params map[string]string,
    pagination *Pagination,
    result interface{},
) error {

    reqBody := APIRequest{
        AgentID:    agentID,
        Params:     params,
        Pagination: pagination,
        Formatter: &FormatterConfig{
            FormatType: "raw",
        },
    }

    jsonBody, err := json.Marshal(reqBody)
    if err != nil {
        return fmt.Errorf("marshal request: %w", err)
    }

    req, err := http.NewRequestWithContext(
        ctx,
        "POST",
        c.baseURL+"/api/v2/semantic/retrieve/parameterized",
        strings.NewReader(string(jsonBody)),
    )
    if err != nil {
        return fmt.Errorf("create request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    if c.apiKey != "" {
        req.Header.Set("Authorization", "Bearer "+c.apiKey)
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("execute request: %w", err)
    }
    defer resp.Body.Close()

    bodyBytes, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("read response: %w", err)
    }

    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
        return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
    }

    var apiResp APIResponse
    if err := json.Unmarshal(bodyBytes, &apiResp); err != nil {
        return fmt.Errorf("decode response envelope: %w", err)
    }

    if result != nil {
        if err := json.Unmarshal(apiResp.Data, result); err != nil {
            return fmt.Errorf("decode result data: %w", err)
        }
        // DEBUG: print the result after unmarshal
        //fmt.Printf("[DEBUG] result after unmarshal: %+v\n", result)
    }
	//fmt.Printf("[DEBUG] raw response body:\n%s\n", string(bodyBytes));
    return nil
}


// ========== POLYMARKET METHODS ==========

// GetMarkets retrieves a list of markets with optional filters
// Agent ID: 574
// Parameters: min_volume, condition_id, market_slug, event_slug, end_date_min, end_date_max, closed
func (c *Client) GetMarkets(ctx context.Context, minVolume string, conditionID string, marketSlug string, eventSlug string, endDateMin string, endDateMax string, closed string, limit int, offset int) ([]models.PolymarketMarket, error) {
	params := map[string]string{}
	if minVolume != "" {
		params["min_volume"] = minVolume
	}
	if conditionID != "" {
		params["condition_id"] = conditionID
	}
	if marketSlug != "" {
		params["market_slug"] = marketSlug
	}
	if eventSlug != "" {
		params["event_slug"] = eventSlug
	}
	if endDateMin != "" {
		params["end_date_min"] = endDateMin // Unix timestamp (seconds)
	}
	if endDateMax != "" {
		params["end_date_max"] = endDateMax // Unix timestamp (seconds)
	}
	if closed != "" {
		params["closed"] = closed // "False" for open, "True" for closed
	}

	var resp models.PolymarketMarketsResponse
	if err := c.doRequest(ctx, 574, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// GetMarket retrieves a specific market by slug
// Agent ID: 574
func (c *Client) GetMarket(ctx context.Context, slug string) (*models.PolymarketMarket, error) {
	params := map[string]string{
		"market_slug": slug,
	}
	var resp models.PolymarketMarketsResponse
	if err := c.doRequest(ctx, 574, params, nil, &resp); err != nil {
		return nil, err
	}

	if len(resp.Results) == 0 {
		return nil, fmt.Errorf("market not found: %s", slug)
	}

	return &resp.Results[0], nil
}

// GetMarketTrades retrieves trades for a specific market
// Agent ID: 556
// Parameters: market_slug, proxy_wallet, condition_id, side, start_time, end_time (Unix timestamps)
func (c *Client) GetMarketTrades(ctx context.Context, marketSlug string, walletProxy string, conditionID string, side string, startTime, endTime string, limit int, offset int) ([]models.PolymarketTrade, error) {
	params := map[string]string{
		"proxy_wallet": "ALL",
		"condition_id": "ALL",
		"market_slug":  "ALL",
		"side":         "ALL",
		"start_time":   "ALL",
		"end_time":     "ALL",
	}
	if marketSlug != "" {
		params["market_slug"] = marketSlug
	}
	if walletProxy != "" {
		params["proxy_wallet"] = walletProxy
	}
	if conditionID != "" {
		params["condition_id"] = conditionID
	}
	if side != "" {
		params["side"] = side // "BUY" or "SELL"
	}
	if startTime != "" {
		params["start_time"] = startTime // Unix timestamp (seconds)
	}
	if endTime != "" {
		params["end_time"] = endTime // Unix timestamp (seconds)
	}

	var resp models.PaginatedResponse[models.PolymarketTrade]
	if err := c.doRequest(ctx, 556, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetTrades retrieves trades for a specific wallet address
// Agent ID: 556
// Parameters: wallet_proxy, condition_id, market_slug, side, start_time, end_time (Unix timestamps)
func (c *Client) GetTrades(ctx context.Context, walletProxy string, conditionID string, marketSlug string, side string, startTime, endTime string, limit int, offset int) ([]models.PolymarketTrade, error) {
	if !isValidEthereumAddress(walletProxy) {
		return nil, fmt.Errorf("invalid ethereum address: %s", walletProxy)
	}

	params := map[string]string{
		"proxy_wallet": walletProxy,
		"condition_id": "ALL",
	}
	if marketSlug != "" {
		params["market_slug"] = marketSlug
	}
	if side != "" {
		params["side"] = side // "BUY" or "SELL"
	}
	if startTime != "" {
		params["start_time"] = startTime // Unix timestamp (seconds)
	}
	if endTime != "" {
		params["end_time"] = endTime // Unix timestamp (seconds)
	}

	var resp models.PaginatedResponse[models.PolymarketTrade]
	if err := c.doRequest(ctx, 556, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetCandlesticks retrieves candlestick data for a market
// Agent ID: 568
// Parameters: token_id (required), interval ("1m","5m","15m","30m","1h","4h","1d"), start_time, end_time (Unix timestamps in seconds)
// NOTE: start_time and end_time are REQUIRED by the API
func (c *Client) GetCandlesticks(ctx context.Context, tokenID, interval, startTime, endTime string, limit int) ([]models.Candlestick, error) {
	params := map[string]string{
		"token_id": tokenID,
	}
	if interval != "" {
		params["interval"] = interval // "1m", "5m", "15m", "30m", "1h", "4h", "1d"
	}
	// API requires start_time and end_time - use defaults if not provided
	if startTime != "" {
		params["start_time"] = startTime // Unix timestamp (seconds)
	} else {
		// Default: last 7 days
		now := time.Now().Unix()
		defaultStart := now - (7 * 24 * 60 * 60) // 7 days ago
		params["start_time"] = fmt.Sprintf("%d", defaultStart)
	}
	if endTime != "" {
		params["end_time"] = endTime // Unix timestamp (seconds)
	} else {
		// Default: now
		now := time.Now().Unix()
		params["end_time"] = fmt.Sprintf("%d", now)
	}

	var resp models.PaginatedResponse[models.Candlestick]
	if err := c.doRequest(ctx, 568, params, &Pagination{Limit: limit}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetPnL retrieves P&L for a specific wallet
// Agent ID: 569
// Parameters: wallet (required), granularity ("1d","1w","1m"), start_time, end_time (YYYY-MM-DD format, NOT Unix timestamps)
func (c *Client) GetPnL(ctx context.Context, wallet, granularity, startTime, endTime string, conditionID string) (*models.TokenPnL, error) {
	params := map[string]string{
		"wallet": wallet,
	}
	if granularity != "" {
		params["granularity"] = granularity // "1d", "1w", "1m"
	}
	if startTime != "" {
		params["start_time"] = startTime // YYYY-MM-DD format (e.g., "2026-02-10")
	}
	if endTime != "" {
		params["end_time"] = endTime // YYYY-MM-DD format (e.g., "2026-02-28")
	}
	if conditionID != "" {
		params["condition_id"] = conditionID // Optional: scope PnL to single market
	}

	var pnl models.TokenPnL
	if err := c.doRequest(ctx, 569, params, nil, &pnl); err != nil {
		return nil, err
	}
	return &pnl, nil
}

// GetLeaderboard retrieves the official Polymarket leaderboard
// Agent ID: 579
// Parameters: wallet_address, leaderboard_period (1d,3d,7d,30d), min/max pnl/win_rate/sharpe, limit, offset
func (c *Client) GetLeaderboard(ctx context.Context, walletAddress string, period string, minPnl string, maxPnl string, minWinRate string, maxWinRate string, minSharpe string, maxSharpe string, limit int, offset int) ([]models.LeaderboardEntry, error) {
	params := map[string]string{}
	if walletAddress != "" {
		params["wallet_address"] = walletAddress
	}
	if period != "" {
		params["leaderboard_period"] = period
	}
	if minPnl != "" {
		params["min_total_pnl"] = minPnl
	}
	if maxPnl != "" {
		params["max_total_pnl"] = maxPnl
	}
	if minWinRate != "" {
		params["min_win_rate"] = minWinRate
	}
	if maxWinRate != "" {
		params["max_win_rate"] = maxWinRate
	}
	if minSharpe != "" {
		params["min_sharpe_ratio"] = minSharpe
	}
	if maxSharpe != "" {
		params["max_sharpe_ratio"] = maxSharpe
	}

	var resp models.PaginatedResponse[models.LeaderboardEntry]
	if err := c.doRequest(ctx, 579, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetHeisenbergLeaderboard retrieves the Heisenberg Leaderboard (proprietary trader ranking)
// Agent ID: 584
// Parameters: min_roi_15d, min_win_rate_15d, max_win_rate_15d, min_total_trades_15d, max_total_trades_15d, min_pnl_15d, sort_by, limit, offset
func (c *Client) GetHeisenbergLeaderboard(ctx context.Context, minRoi, minWinRate, maxWinRate, minTrades, maxTrades, minPnl, sortBy string, limit int, offset int) ([]models.HeisenbergLeaderboardEntry, error) {
	params := map[string]string{}
	if minRoi != "" {
		params["min_roi_15d"] = minRoi
	}
	if minWinRate != "" {
		params["min_win_rate_15d"] = minWinRate
	}
	if maxWinRate != "" {
		params["max_win_rate_15d"] = maxWinRate
	}
	if minTrades != "" {
		params["min_total_trades_15d"] = minTrades
	}
	if maxTrades != "" {
		params["max_total_trades_15d"] = maxTrades
	}
	if minPnl != "" {
		params["min_pnl_15d"] = minPnl
	}
	if sortBy != "" {
		params["sort_by"] = sortBy // "h_score", "roi", "pnl", "win_rate", "trades", "sharpe"
	}

	var resp models.PaginatedResponse[models.HeisenbergLeaderboardEntry]
	if err := c.doRequest(ctx, 584, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetPnLLeaderboard retrieves the Polymarket PnL Leaderboard (wallets ranked by realized PnL)
// Agent ID: 584
// Parameters: min_roi_15d, min_win_rate_15d, max_win_rate_15d, min_total_trades_15d, max_total_trades_15d, min_pnl_15d, sort_by, limit, offset
// Optimized for PnL analysis with default sort_by="pnl"
func (c *Client) GetPnLLeaderboard(ctx context.Context, minRoi, minWinRate, maxWinRate, minTrades, maxTrades, minPnl, sortBy string, limit int, offset int) ([]models.PnLLeaderboardEntry, error) {
	params := map[string]string{}
	if minRoi != "" {
		params["min_roi_15d"] = minRoi
	}
	if minWinRate != "" {
		params["min_win_rate_15d"] = minWinRate
	}
	if maxWinRate != "" {
		params["max_win_rate_15d"] = maxWinRate
	}
	if minTrades != "" {
		params["min_total_trades_15d"] = minTrades
	}
	if maxTrades != "" {
		params["max_total_trades_15d"] = maxTrades
	}
	if minPnl != "" {
		params["min_pnl_15d"] = minPnl
	}
	if sortBy != "" {
		params["sort_by"] = sortBy // "h_score", "roi", "pnl", "win_rate", "trades", "sharpe"
	}

	var resp models.PaginatedResponse[models.PnLLeaderboardEntry]
	if err := c.doRequest(ctx, 584, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetOrderbookP retrieves past order book snapshots for a specific token_id during a chosen time range
// Agent ID: 572
// Parameters: token_id (required), start_time, end_time (Unix timestamps in milliseconds)
func (c *Client) GetOrderbookP(ctx context.Context, tokenID, startTime, endTime string) ([]models.OrderbookSnapshot, error) {
	params := map[string]string{
		"token_id": tokenID,
	}
	if startTime != "" {
		params["start_time"] = startTime // Unix timestamp in milliseconds
	}
	if endTime != "" {
		params["end_time"] = endTime // Unix timestamp in milliseconds
	}

	var resp models.PaginatedResponse[models.OrderbookSnapshot]
	if err := c.doRequest(ctx, 572, params, &Pagination{Limit: 200}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetWallet360 retrieves 360-degree wallet analytics
// Agent ID: 581
// Parameters: proxy_wallet (required), window_days ("1","3","7","15" only)
func (c *Client) GetWallet360(ctx context.Context, proxyWallet, windowDays string) (*models.Wallet360, error) {
	if !isValidEthereumAddress(proxyWallet) {
		return nil, fmt.Errorf("invalid ethereum address: %s", proxyWallet)
	}

	params := map[string]string{
		"proxy_wallet": proxyWallet,
	}
	if windowDays != "" {
		params["window_days"] = windowDays // "1", "3", "7", "15" only
	}

	// Wallet 360 returns data.results array
	// apiResp.Data contains {"results": [...]}
	var resp models.Wallet360Result
	if err := c.doRequest(ctx, 581, params, nil, &resp); err != nil {
		return nil, err
	}

	if len(resp.Results) == 0 {
		return nil, fmt.Errorf("no wallet data found for: %s", proxyWallet)
	}

	// Return the most recent result (first in array)
	return &resp.Results[0], nil
}

// GetMarket360 retrieves market quality and structure metrics
// Agent ID: 575
// Parameters: condition_id (optional, use ALL for all markets), min_volume_24h, min_liquidity_percentile, volume_trend, min_top1_wallet_pct, max_unique_traders_7d, limit, offset
func (c *Client) GetMarket360(ctx context.Context, conditionID, minVolume24h, minLiquidityPercentile, volumeTrend, minTop1WalletPct, maxUniqueTraders7d string, limit int, offset int) ([]models.Market360, error) {
	params := map[string]string{
		"condition_id":            "ALL", // Default to ALL
		"min_volume_24h":          "0",
		"min_liquidity_percentile": "0",
		"volume_trend":            "ALL",
		"min_top1_wallet_pct":     "0",
		"max_unique_traders_7d":   "0",
	}
	if conditionID != "" {
		params["condition_id"] = conditionID
	}
	if minVolume24h != "" {
		params["min_volume_24h"] = minVolume24h
	}
	if minLiquidityPercentile != "" {
		params["min_liquidity_percentile"] = minLiquidityPercentile
	}
	if volumeTrend != "" {
		params["volume_trend"] = volumeTrend
	}
	if minTop1WalletPct != "" {
		params["min_top1_wallet_pct"] = minTop1WalletPct
	}
	if maxUniqueTraders7d != "" {
		params["max_unique_traders_7d"] = maxUniqueTraders7d
	}

	var resp models.PaginatedResponse[models.Market360]
	if err := c.doRequest(ctx, 575, params, &Pagination{Limit: limit, Offset: offset}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetKalshiMarkets retrieves Kalshi markets
// Agent ID: 565
func (c *Client) GetKalshiMarkets(ctx context.Context, ticker, eventTicker, title, status string, closeTimeMin, closeTimeMax string, limit int) ([]models.KalshiMarket, error) {
	params := map[string]string{}
	if ticker != "" {
		params["ticker"] = ticker
	}
	if eventTicker != "" {
		params["event_ticker"] = eventTicker
	}
	if title != "" {
		params["title"] = title
	}
	if status != "" {
		params["status"] = status // "open", "closed", or "finalized"
	}
	if closeTimeMin != "" {
		params["close_time_min"] = closeTimeMin // Unix timestamp
	}
	if closeTimeMax != "" {
		params["close_time_max"] = closeTimeMax // Unix timestamp
	}
	if limit > 0 {
		params["limit"] = fmt.Sprintf("%d", limit)
	}

	var resp models.PaginatedResponse[models.KalshiMarket]
	if err := c.doRequest(ctx, 565, params, &Pagination{Limit: limit}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetSocialPulse retrieves social media posts matching keywords
// Agent ID: 585
// Parameters: keywords (required, format: "{Trump,election,MAGA}"), hours_back (required, string number)
func (c *Client) GetSocialPulse(ctx context.Context, keywords string, hoursBack string, limit int) ([]models.SocialSignal, error) {
	params := map[string]string{}
	if keywords != "" {
		params["keywords"] = keywords // Must be in curly braces: "{keyword1,keyword2}"
	}
	if hoursBack != "" {
		params["hours_back"] = hoursBack // String number of hours
	}

	var resp models.PaginatedResponse[models.SocialSignal]
	if err := c.doRequest(ctx, 585, params, &Pagination{Limit: limit}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// DetectArbitrage finds arbitrage opportunities between Polymarket and Kalshi
// This is a composite method that calls GetMarkets and GetKalshiMarkets
func (c *Client) DetectArbitrage(ctx context.Context, threshold float64) ([]models.ArbitrageOpportunity, error) {
	// Get Polymarket markets (agent 574)
	polymarkets, err := c.GetMarkets(ctx, "", "", "", "", "", "", "", 100, 0)
	if err != nil {
		return nil, err
	}

	// Get Kalshi markets (agent 565)
	kalshiMarkets, err := c.GetKalshiMarkets(ctx, "", "", "", "open", "", "", 100)
	if err != nil {
		return nil, err
	}

	kalshiPrices := make(map[string]float64)
	for _, km := range kalshiMarkets {
		key := normalizeMarketName(km.Title)
		// Kalshi prices are 0-100, convert to 0-1
		kalshiPrices[key] = float64(km.LastPrice) / 100.0
	}

	var opportunities []models.ArbitrageOpportunity
	for _, pm := range polymarkets {
		if len(pm.Outcomes) < 2 {
			continue
		}
		normalized := normalizeMarketName(pm.Question)
		if kalshiPrice, ok := kalshiPrices[normalized]; ok {
			yesPrice := pm.Outcomes[0].Price
			if yesPrice > 0 {
				diff := abs(yesPrice - kalshiPrice)
				if diff > threshold {
					opportunities = append(opportunities, models.ArbitrageOpportunity{
						MarketQuestion: pm.Question,
						PolymarketYes:  yesPrice,
						KalshiYes:      kalshiPrice,
						Difference:     diff,
					})
				}
			}
		}
	}

	return opportunities, nil
}

// GetPrediction retrieves predictions for a specific market/trader
// Agent ID: 586
// NOTE: Temporarily disabled - PredictionAgent model not yet defined
/*
func (c *Client) GetPrediction(ctx context.Context, marketSlug, traderAddress, network, wallet, position, outcome string, limit int) ([]models.PredictionAgent, error) {
	params := map[string]string{}
	if marketSlug != "" {
		params["market_slug"] = marketSlug
	}
	if traderAddress != "" {
		params["trader_address"] = traderAddress
	}
	if network != "" {
		params["network"] = network // "ethereum", "polygon", "arbitrum", etc.
	}
	if wallet != "" {
		params["wallet"] = wallet
	}
	if position != "" {
		params["position"] = position // "long" or "short"
	}
	if outcome != "" {
		params["outcome"] = outcome
	}
	if limit > 0 {
		params["limit"] = fmt.Sprintf("%d", limit)
	}

	var resp models.PaginatedResponse[models.PredictionAgent]
	if err := c.doRequest(ctx, 586, params, &Pagination{Limit: limit}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
*/

// ========== HELPERS ==========

func isValidEthereumAddress(addr string) bool {
	if len(addr) < 2 {
		return false
	}
	if addr[0] == '0' && (addr[1] == 'x' || addr[1] == 'X') {
		addr = addr[2:]
	}
	if len(addr) != 40 {
		return false
	}
	for _, c := range addr {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func normalizeMarketName(name string) string {
	n := strings.ToLower(name)
	n = strings.ReplaceAll(n, "will", "")
	n = strings.ReplaceAll(n, "won't", "")
	n = strings.ReplaceAll(n, " ", "")
	n = strings.ReplaceAll(n, "-", "")
	n = strings.ReplaceAll(n, "_", "")
	n = strings.ReplaceAll(n, ".", "")
	n = strings.ReplaceAll(n, ",", "")
	n = strings.TrimSpace(n)
	return n
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
