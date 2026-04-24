package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"betbrain/internal/api"
	"betbrain/internal/formatter"
	"betbrain/internal/models"
)

// MCP Server implementation using stdio

type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Tool struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	InputSchema ToolSchema `json:"inputSchema"`
}

type ToolSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Required   []string               `json:"required"`
}

type ToolCallRequest struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

func main() {
	ctx := context.Background()

	// Initialize API client
	apiKey := os.Getenv("PREDICTION_MARKET_API_KEY")
	if apiKey == "" {
		apiKey = loadAPIKeyFromEnv()
	}
	client := api.NewClient(api.WithAPIKey(apiKey))

	// MCP server loop
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for {
		var req MCPRequest
		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF {
				return
			}
			log.Printf("Decode error: %v", err)
			continue
		}

		var result interface{}
		var mcpErr *MCPError

		switch req.Method {
		case "initialize":
			result = map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{
						"listChanged": false,
					},
				},
				"serverInfo": map[string]interface{}{
					"name":    "prediction-markets",
					"version": "0.1.0",
				},
			}

		case "tools/list":
			tools := []Tool{
				{
					Name:        "markets",
					Description: "List or analyze prediction markets. Use 'slug' to analyze a specific market, or omit it to list markets with optional filters",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"slug":          map[string]interface{}{"type": "string", "description": "Market slug to analyze a specific market"},
							"min_volume":    map[string]interface{}{"type": "number", "description": "Minimum volume filter"},
							"min_liquidity": map[string]interface{}{"type": "number", "description": "Minimum liquidity filter"},
							"category":      map[string]interface{}{"type": "string", "description": "Category filter"},
							"status":        map[string]interface{}{"type": "string", "description": "Market status: 'active' or 'finalized'"},
							"limit":         map[string]interface{}{"type": "number", "description": "Limit results (default 20)"},
							"json":          map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
					},
				},
				{
					Name:        "wallet",
					Description: "Comprehensive wallet analysis (360° metrics)",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"address": map[string]interface{}{"type": "string", "description": "Wallet address (required)"},
							"period":  map[string]interface{}{"type": "string", "description": "PnL period (e.g., 7d, 30d)"},
							"json":    map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{"address"},
					},
				},
				{
					Name:        "hscore",
					Description: "Skilled trader leaderboard (filters out bots)",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"min_roi":       map[string]interface{}{"type": "number", "description": "Minimum ROI"},
							"min_trades":    map[string]interface{}{"type": "number", "description": "Minimum trades"},
							"exclude_bots":  map[string]interface{}{"type": "boolean", "description": "Exclude bots (default true)"},
							"limit":         map[string]interface{}{"type": "number", "description": "Limit results"},
							"json":          map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
					},
				},
				{
					Name:        "social",
					Description: "Social signals from Twitter/X",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"keywords": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Keywords to track"},
							"hours":    map[string]interface{}{"type": "number", "description": "Lookback hours"},
							"json":     map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{"keywords"},
					},
				},
				{
					Name:        "arbitrage",
					Description: "Detect arbitrage opportunities between Polymarket and Kalshi",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"threshold": map[string]interface{}{"type": "number", "description": "Minimum price difference (default 0.02)"},
							"json":      map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
					},
				},
				{
					Name:        "leaderboard",
					Description: "Official leaderboard",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"period": map[string]interface{}{"type": "string", "description": "Period (7d, 30d, etc.)"},
							"metric": map[string]interface{}{"type": "string", "description": "Metric (pnl, volume)"},
							"limit":  map[string]interface{}{"type": "number", "description": "Limit results"},
							"json":   map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
					},
				},
				{
					Name:        "trades",
					Description: "Get trade history",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"mode":   map[string]interface{}{"type": "string", "description": "Mode: 'wallet' or 'market'"},
							"address": map[string]interface{}{"type": "string", "description": "Wallet address (for wallet mode)"},
							"slug":   map[string]interface{}{"type": "string", "description": "Market slug (for market mode)"},
							"limit":  map[string]interface{}{"type": "number", "description": "Limit results"},
							"json":   map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{"mode"},
					},
				},
				{
					Name:        "candles",
					Description: "Get OHLCV candlestick data for prediction markets",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"slug":       map[string]interface{}{"type": "string", "description": "Market slug (required)"},
							"interval":   map[string]interface{}{"type": "string", "description": "Time interval: 1m, 5m, 15m, 30m, 1h, 4h, 1d"},
							"start_time": map[string]interface{}{"type": "string", "description": "Start of date range (Unix timestamp)"},
							"end_time":   map[string]interface{}{"type": "string", "description": "End of date range (Unix timestamp)"},
							"limit":      map[string]interface{}{"type": "number", "description": "Limit results"},
							"json":       map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{"slug"},
					},
				},
				{
					Name:        "insights",
					Description: "Get market quality metrics",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"slug": map[string]interface{}{"type": "string", "description": "Market slug (required)"},
							"json": map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{"slug"},
					},
				},
			}

			result = map[string]interface{}{
				"tools": tools,
			}

		case "tools/call":
			var callReq ToolCallRequest
			if err := json.Unmarshal(req.Params, &callReq); err != nil {
				mcpErr = &MCPError{Code: -32602, Message: "Invalid params"}
				break
			}

			// Convert arguments to string flags
			args := callReq.Arguments
			os.Args = []string{"prediction", callReq.Name}

			// Build args from map
			for k, v := range args {
				os.Args = append(os.Args, "--"+k)
				switch val := v.(type) {
				case string:
					os.Args = append(os.Args, val)
				case float64:
					os.Args = append(os.Args, fmt.Sprintf("%v", val))
				case bool:
					os.Args = append(os.Args, fmt.Sprintf("%v", val))
				case []interface{}:
					// For arrays like keywords, join with comma
					strs := make([]string, len(val))
					for i, item := range val {
						if s, ok := item.(string); ok {
							strs[i] = s
						}
					}
					os.Args = append(os.Args, strings.Join(strs, ","))
				}
			}

			// Execute the command manually
			output, err := executeCommand(ctx, client, callReq.Name)
			if err != nil {
				mcpErr = &MCPError{Code: -32603, Message: err.Error()}
				break
			}

			result = map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": output,
					},
				},
			}

		default:
			mcpErr = &MCPError{Code: -32601, Message: "Method not found"}
		}

		response := MCPResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
			Error:   mcpErr,
		}

		if err := encoder.Encode(response); err != nil {
			log.Printf("Encode error: %v", err)
		}
	}
}

func loadAPIKeyFromEnv() string {
	if data, err := os.ReadFile(".env"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "PREDICTION_MARKET_API_KEY=") {
				return strings.TrimPrefix(line, "PREDICTION_MARKET_API_KEY=")
			}
		}
	}
	return ""
}

func executeCommand(ctx context.Context, client *api.Client, command string) (string, error) {
	formatter := formatter.NewFormatter(false)

	// Simulate os.Args for the command
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"prediction", command}

	switch command {
	case "markets":
		fs := flag.NewFlagSet("markets", flag.ContinueOnError)
		slug := fs.String("slug", "", "Market slug to analyze a specific market")
		minVol := fs.String("min-volume", "", "Minimum volume filter")
		status := fs.String("status", "", "Market status: 'active' or 'finalized'")
		limit := fs.Int("limit", 20, "Limit results")
		jsonOut := fs.Bool("json", false, "Return JSON output")
		fs.Parse(os.Args[2:])

		// If slug is provided, analyze single market (unified markets + analyze)
		if *slug != "" {
			market, err := client.GetMarket(ctx, *slug)
			if err != nil {
				return "", err
			}
			// Get market insights
			insights, _ := client.GetMarketInsights(ctx, "", "", "", "", "", 10)

			if *jsonOut {
				// Return JSON format
				type MarketAnalysis struct {
					Market   *models.PolymarketMarket   `json:"market"`
					Insights []models.MarketInsights    `json:"insights,omitempty"`
				}
				analysis := MarketAnalysis{Market: market}
				if len(insights) > 0 {
					analysis.Insights = insights
				}
				data, _ := json.MarshalIndent(analysis, "", "  ")
				return string(data), nil
			}

			// Return formatted text
			out := formatter.FormatMarket(market)
			if len(insights) > 0 {
				out += "\n--- Market Insights ---\n" + formatter.FormatInsights(insights)
			}
			return out, nil
		}

		// List markets with filters
		markets, err := client.GetMarkets(ctx, *minVol, "", "", "", *status, *limit)
		if err != nil {
			return "", err
		}
		if *jsonOut {
			data, _ := json.MarshalIndent(markets, "", "  ")
			return string(data), nil
		}
		return formatter.FormatMarkets(markets), nil

	case "wallet":
		fs := flag.NewFlagSet("wallet", flag.ContinueOnError)
		address := fs.String("address", "", "")
		period := fs.String("period", "7d", "")
		fs.Parse(os.Args[2:])
		if *address == "" {
			return "", fmt.Errorf("address is required")
		}
		wallet, err := client.GetWallet360(ctx, *address, "", "", false, false)
		if err != nil {
			return "", err
		}
		pnl, _ := client.GetPnL(ctx, *address, *period, "", "", 0)

		out := formatter.FormatWallet360(wallet)
		if pnl != nil {
			out += fmt.Sprintf("\n--- PnL (%s) ---\nTotal PnL: $%.2f\nRealized PnL: $%.2f\nUnrealized PnL: $%.2f",
				*period, pnl.TotalPnL, pnl.RealizedPnL, pnl.UnrealizedPnL)
		}
		return out, nil

	case "hscore":
		fs := flag.NewFlagSet("hscore", flag.ContinueOnError)
		limit := fs.Int("limit", 20, "")
		fs.Parse(os.Args[2:])

		entries, err := client.GetHScoreLeaderboard(ctx, "", "", "", *limit)
		if err != nil {
			return "", err
		}
		return formatter.FormatHScoreLeaderboard(entries), nil

	case "social":
		fs := flag.NewFlagSet("social", flag.ContinueOnError)
		keywords := fs.String("keywords", "", "Comma-separated keywords (no spaces)")
		hoursBack := fs.String("hours", "24", "Hours back (as string)")
		jsonOut := fs.Bool("json", false, "")
		fs.Parse(os.Args[2:])
		if *keywords == "" {
			return "", fmt.Errorf("keywords is required")
		}
		// Ensure keywords are wrapped in curly braces if not already
		kw := *keywords
		if !strings.HasPrefix(kw, "{") && !strings.HasSuffix(kw, "}") {
			kw = "{" + kw + "}"
		}
		// Parse platforms - for now just use twitter,reddit,telegram as default
		platforms := []string{"twitter", "reddit", "telegram"}
		signals, err := client.GetSocialPulse(ctx, kw, platforms, "", "", 0.0, 100)
		if err != nil {
			return "", err
		}
		if *jsonOut {
			data, _ := json.MarshalIndent(signals, "", "  ")
			return string(data), nil
		}
		var out strings.Builder
	fmt.Fprintf(&out, "Social Signals (last %s hours):\n", *hoursBack)
	fmt.Fprintln(&out, strings.Repeat("=", 60))
	for _, s := range signals {
		fmt.Fprintf(&out, "[%s] @%s\n  %s\n",
			s.CreatedAt.Format("15:04"),
			s.Author,
			s.Content,
		)
		fmt.Fprintln(&out, strings.Repeat("-", 60))
	}
	return out.String(), nil

	case "arbitrage":
		fs := flag.NewFlagSet("arbitrage", flag.ContinueOnError)
		threshold := fs.Float64("threshold", 0.02, "")
		fs.Parse(os.Args[2:])

		fmt.Println("Scanning for arbitrage opportunities...")
		opps, err := client.DetectArbitrage(ctx, *threshold)
		if err != nil {
			return "", err
		}
		if len(opps) == 0 {
			return "No arbitrage opportunities found above threshold.", nil
		}
		return formatter.FormatArbitrage(opps), nil

	case "leaderboard":
		fs := flag.NewFlagSet("leaderboard", flag.ContinueOnError)
		period := fs.String("period", "7d", "")
		wallet := fs.String("wallet", "", "Specific wallet address or 'ALL' for full leaderboard")
		limit := fs.Int("limit", 20, "")
		jsonOut := fs.Bool("json", false, "")
		fs.Parse(os.Args[2:])

		entries, err := client.GetLeaderboard(ctx, *period, *wallet, "", "", *limit)
		if err != nil {
			return "", err
		}
		if *jsonOut {
			data, _ := json.MarshalIndent(entries, "", "  ")
			return string(data), nil
		}
		var out strings.Builder
		fmt.Fprintf(&out, "Leaderboard (%s):\n", *period)
		fmt.Fprintln(&out, strings.Repeat("=", 60))
	for i, e := range entries {
		fmt.Fprintf(&out, "#%d %s - Total PnL: $%.2f, Win Rate: %.1f%%, Trades: %d\n",
			i+1,
			truncate(e.Wallet, 12),
			e.TotalPnL,
			e.WinRate*100,
			e.TotalTrades,
		)
	}
	return out.String(), nil

	case "trades":
		fs := flag.NewFlagSet("trades", flag.ContinueOnError)
		marketSlug := fs.String("market-slug", "", "")
		proxyWallet := fs.String("proxy-wallet", "", "")
		conditionID := fs.String("condition-id", "", "")
		side := fs.String("side", "", "")
		startTime := fs.String("start-time", "", "")
		endTime := fs.String("end-time", "", "")
		limit := fs.Int("limit", 10, "")
		offset := fs.Int("offset", 0, "")
		fs.Parse(os.Args[2:])

		trades, err := client.GetMarketTrades(ctx, *marketSlug, *proxyWallet, *conditionID, *side, *startTime, *endTime, *limit, *offset)
		if err != nil {
			return "", err
		}
		return formatter.FormatTrades(trades), nil

	case "candles":
		fs := flag.NewFlagSet("candles", flag.ContinueOnError)
		slug := fs.String("slug", "", "")
		interval := fs.String("interval", "1h", "")
		startTime := fs.String("start-time", "", "")
		endTime := fs.String("end-time", "", "")
		limit := fs.Int("limit", 100, "")
		jsonOut := fs.Bool("json", false, "")
		fs.Parse(os.Args[2:])
		if *slug == "" {
			return "", fmt.Errorf("slug is required")
		}
		// First get the market to obtain token IDs
		market, err := client.GetMarket(ctx, *slug)
		if err != nil {
			return "", err
		}
		// Use Side A token ID (typically the "Yes" outcome)
		tokenID := market.SideATokenID
		if tokenID == "" {
			return "", fmt.Errorf("market side_a_token_id is empty")
		}

		// Handle start_time and end_time defaults
		finalStartTime := *startTime
		finalEndTime := *endTime

		// If market is closed and no time range specified, use market's active period
		if market.Closed && *startTime == "" && *endTime == "" {
			finalStartTime = fmt.Sprintf("%d", market.StartDate.Unix())
			finalEndTime = fmt.Sprintf("%d", market.EndDate.Unix())
		}

		candles, err := client.GetCandlesticks(ctx, tokenID, *interval, finalStartTime, finalEndTime, *limit)
		if err != nil {
			return "", err
		}
		if *jsonOut {
			data, _ := json.MarshalIndent(candles, "", "  ")
			return string(data), nil
		}
		var out strings.Builder
		fmt.Fprintf(&out, "Candlesticks for %s (interval: %s):\nDATE\tOPEN\tHIGH\tLOW\tCLOSE\tVOLUME\tTRADES\n", *slug, *interval)
		for _, c := range candles {
			fmt.Fprintf(&out, "%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
				c.CandleTime,
				c.Open, c.High, c.Low, c.Close, c.Volume, c.TradeCount,
			)
		}
		return out.String(), nil

	case "insights":
		fs := flag.NewFlagSet("insights", flag.ContinueOnError)
		minVolume := fs.String("min-volume", "", "Minimum 24h volume")
		minLiquidity := fs.String("min-liquidity", "", "Minimum liquidity percentile (0-100)")
		limit := fs.Int("limit", 20, "")
		fs.Parse(os.Args[2:])

		// Map volumeTrend to status parameter (though status is for market status not trend)
		// For now, we'll leave status empty and category empty
		insights, err := client.GetMarketInsights(ctx, *minVolume, "", "", "", *minLiquidity, *limit)
		if err != nil {
			return "", err
		}
		if len(insights) == 0 {
			return "No market insights found matching criteria.", nil
		}
		return formatter.FormatInsights(insights), nil

	case "kalshi_markets":
		fs := flag.NewFlagSet("kalshi_markets", flag.ContinueOnError)
		ticker := fs.String("ticker", "", "Ticker filter")
		categorySlug := fs.String("category-slug", "", "Category/event ticker filter")
		title := fs.String("title", "", "Title filter")
		status := fs.String("status", "", "Status filter (open, closed, finalized)")
		closeTimeMin := fs.String("close-time-min", "", "Minimum close time (Unix timestamp)")
		closeTimeMax := fs.String("close-time-max", "", "Maximum close time (Unix timestamp)")
		limit := fs.Int("limit", 20, "Limit results")
		fs.Parse(os.Args[2:])

		markets, err := client.GetKalshiMarkets(ctx, *ticker, *categorySlug, *title, *status, *closeTimeMin, *closeTimeMax, *limit)
		if err != nil {
			return "", err
		}
		return formatter.FormatKalshiMarkets(markets), nil

	default:
		return "", fmt.Errorf("unknown command: %s", command)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
