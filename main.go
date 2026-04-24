package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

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

func runMCP() {
	// Redirect all logs to stderr so they don't corrupt JSON-RPC on stdout
	log.SetOutput(os.Stderr)

	ctx := context.Background()

	// Graceful shutdown handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigChan
		log.Printf("Received signal %s, shutting down...", sig)
		os.Exit(0)
	}()

	// Initialize API client
	apiKey := os.Getenv("PREDICTION_MARKET_API_KEY")
	if apiKey == "" {
		apiKey = loadAPIKeyFromEnv()
	}
	if apiKey == "" {
		log.Println("Warning: PREDICTION_MARKET_API_KEY not set, API calls may fail")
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
		case "ping":
			result = map[string]interface{}{}

		case "initialize":
			result = map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{
						"listChanged": false,
					},
				},
				"serverInfo": map[string]interface{}{
					"name":    "betbrain",
					"version": "0.1.0",
				},
			}

		case "notifications/initialized":
			// Client has finished initialization, no response needed
			continue

		case "tools/list":
			tools := []Tool{
				{
					Name:        "markets",
					Description: "List and analyze prediction markets with optional filters (unified getmarkets/analyze)",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"closed":       map[string]interface{}{"type": "string", "description": "Market status - \"False\" for open, \"True\" for closed"},
							"min_volume":   map[string]interface{}{"type": "string", "description": "Minimum trading volume filter"},
							"market_slug":  map[string]interface{}{"type": "string", "description": "Market identifier or keyword search"},
							"event_slug":   map[string]interface{}{"type": "string", "description": "Event identifier"},
							"condition_id": map[string]interface{}{"type": "string", "description": "Ethereum condition ID"},
							"end_date_min": map[string]interface{}{"type": "string", "description": "Filter markets ending after this Unix timestamp"},
							"end_date_max": map[string]interface{}{"type": "string", "description": "Filter markets ending before this Unix timestamp"},
							"limit":        map[string]interface{}{"type": "number", "description": "Limit results (default 100)"},
							"offset":       map[string]interface{}{"type": "number", "description": "Offset for pagination"},
							"json":         map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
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
					Name:        "pnl",
					Description: "Polymarket PnL leaderboard - wallets ranked by realized PnL (15 days)",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"min_pnl":      map[string]interface{}{"type": "string", "description": "Minimum realized PnL in USD (default: 5000)"},
							"min_roi":      map[string]interface{}{"type": "string", "description": "Minimum 15-day ROI (e.g., 0.2 for 20%)"},
							"min_win_rate": map[string]interface{}{"type": "string", "description": "Minimum 15-day win rate (0-1)"},
							"max_win_rate": map[string]interface{}{"type": "string", "description": "Maximum 15-day win rate (0-1)"},
							"min_trades":   map[string]interface{}{"type": "string", "description": "Minimum trades in 15 days"},
							"max_trades":   map[string]interface{}{"type": "string", "description": "Maximum trades in 15 days"},
							"sort_by":      map[string]interface{}{"type": "string", "description": "Sort metric: h_score, roi, pnl, win_rate, trades, sharpe (default: pnl)"},
							"limit":        map[string]interface{}{"type": "number", "description": "Limit results (default: 50)"},
							"offset":       map[string]interface{}{"type": "number", "description": "Offset for pagination"},
							"json":         map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
					},
				},
				{
					Name:        "orderbookp",
					Description: "Polymarket orderbook snapshots - historical order book data for a market",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"token_id":   map[string]interface{}{"type": "string", "description": "Token ID of the market outcome (required)"},
							"start_time": map[string]interface{}{"type": "string", "description": "Start time (Unix timestamp in milliseconds)"},
							"end_time":   map[string]interface{}{"type": "string", "description": "End time (Unix timestamp in milliseconds)"},
							"json":       map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{"token_id"},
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
					Description: "Get Polymarket trade history with filters",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"market_slug":  map[string]interface{}{"type": "string", "description": "Filter trades by specific market (e.g., 'bitcoin-up-or-down-january-9-10am-et')"},
							"proxy_wallet": map[string]interface{}{"type": "string", "description": "Filter by wallet address (e.g., '0xbbaa9ffc1bcd8772262384a1bd84ad48c99badff')"},
							"condition_id": map[string]interface{}{"type": "string", "description": "Ethereum condition ID for the market"},
							"side":         map[string]interface{}{"type": "string", "description": "Trade direction: 'BUY' or 'SELL'"},
							"start_time":   map[string]interface{}{"type": "string", "description": "Trades after this Unix timestamp (inclusive)"},
							"end_time":     map[string]interface{}{"type": "string", "description": "Trades before this Unix timestamp (inclusive)"},
							"limit":        map[string]interface{}{"type": "number", "description": "Limit results (default 10)"},
							"offset":       map[string]interface{}{"type": "number", "description": "Offset for pagination"},
							"json":         map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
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
				/*
				{
					Name:        "prediction",
					Description: "Get prediction data for markets/traders",
					InputSchema: ToolSchema{
						Type: "object",
						Properties: map[string]interface{}{
							"market_slug":    map[string]interface{}{"type": "string", "description": "Market slug"},
							"trader_address": map[string]interface{}{"type": "string", "description": "Trader wallet address"},
							"network":        map[string]interface{}{"type": "string", "description": "Network (ethereum, polygon, arbitrum...)"},
							"wallet":         map[string]interface{}{"type": "string", "description": "Wallet address"},
							"position":       map[string]interface{}{"type": "string", "description": "Position: long or short"},
							"outcome":        map[string]interface{}{"type": "string", "description": "Outcome (YES/NO)"},
							"limit":          map[string]interface{}{"type": "number", "description": "Limit results"},
							"json":           map[string]interface{}{"type": "boolean", "description": "Return JSON output"},
						},
						Required: []string{},
					},
				},
				*/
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
			os.Args = []string{"betbrain", callReq.Name}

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

		// Don't send responses for notifications (no ID field)
		if req.ID == nil {
			continue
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

func runCLI() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	ctx := context.Background()

	apiKey := os.Getenv("PREDICTION_MARKET_API_KEY")
	if apiKey == "" {
		apiKey = loadAPIKeyFromEnv()
	}

	client := api.NewClient(api.WithAPIKey(apiKey))
	formatter := formatter.NewFormatter(false)

	switch command {
	case "markets":
		handleMarkets(ctx, client, formatter)
	case "wallet":
		handleWallet(ctx, client, formatter)
	case "hscore":
		handleHScore(ctx, client, formatter)
	case "social":
		handleSocial(ctx, client, formatter)
	case "pnl":
		handlePnL(ctx, client, formatter)
	case "orderbookp":
		handleOrderbookP(ctx, client, formatter)
	case "leaderboard":
		handleLeaderboard(ctx, client, formatter)
	case "trades":
		handleTrades(ctx, client, formatter)
	case "candles":
		handleCandles(ctx, client, formatter)
	case "insights":
		handleInsights(ctx, client, formatter)
	/*
	case "prediction":
		handlePrediction(ctx, client, formatter)
	*/
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("BetBrain - Prediction Markets Intelligence")
	fmt.Println("Usage: betbrain [--mcp] [command] [options]")
	fmt.Println("\nModes:")
	fmt.Println("  --mcp          Run as MCP server (default when stdin is a pipe, or use --mcp explicitly)")
	fmt.Println("\nCommands (CLI mode):")
	fmt.Println("  markets        List and analyze markets with filters (unified getmarkets/analyze)")
	fmt.Println("  wallet         Wallet 360 analysis")
	fmt.Println("  hscore         Skilled trader leaderboard")
	fmt.Println("  social         Social signals")
	fmt.Println("  pnl            Polymarket PnL leaderboard (--min-pnl, --sort-by)")
	fmt.Println("  orderbookp     Polymarket orderbook snapshots (--token-id, --start-time, --end-time)")
	fmt.Println("  leaderboard    Official leaderboard")
	fmt.Println("  trades         Trade history")
	fmt.Println("  candles        OHLCV data")
	fmt.Println("  insights       Market quality metrics")
	// fmt.Println("  prediction     Get prediction data for markets/traders") // temporarily disabled
	fmt.Println("\nRun 'betbrain <command> -h' for command-specific help")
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

func main() {
	// Parse global flags first
	mcpMode := flag.Bool("mcp", false, "Run as MCP server")
	flag.Parse()

	if *mcpMode {
		runMCP()
		return
	}

	// Auto-detect MCP mode if stdin is not a terminal (piped input)
	if !isTerminal(os.Stdin) {
		runMCP()
		return
	}

	runCLI()
}

// isTerminal checks if the given file is a terminal (tty)
func isTerminal(f *os.File) bool {
	// Simple check: if it's stdin and we're not being piped
	// In Go, we can use the terminal detection from golang.org/x/crypto/ssh/terminal
	// but for simplicity, we'll check if stdin has data available
	// A more robust implementation would use terminal.GetState
	return f == os.Stdin && isInteractive()
}

// isInteractive checks if stdin is interactive (not piped)
func isInteractive() bool {
	// On Unix, check if stdin is a character device
	// This is a simplified check
	stat, _ := os.Stdin.Stat()
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// ============ CLI HANDLERS ============

func handleMarkets(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("markets", flag.ExitOnError)
	closed := fs.String("closed", "", "Market status - \"False\" for open, \"True\" for closed")
	minVolume := fs.String("min-volume", "", "Minimum trading volume filter")
	marketSlug := fs.String("market-slug", "", "Market identifier or keyword search")
	eventSlug := fs.String("event-slug", "", "Event identifier")
	conditionID := fs.String("condition-id", "", "Ethereum condition ID")
	endDateMin := fs.String("end-date-min", "", "Filter markets ending after this Unix timestamp")
	endDateMax := fs.String("end-date-max", "", "Filter markets ending before this Unix timestamp")
	limit := fs.Int("limit", 100, "Limit results")
	offset := fs.Int("offset", 0, "Offset for pagination")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	markets, err := client.GetMarkets(ctx, *minVolume, *conditionID, *marketSlug, *eventSlug, *endDateMin, *endDateMax, *closed, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatMarkets(markets))
}

func handleWallet(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("wallet", flag.ExitOnError)
	address := fs.String("address", "", "Wallet address (required)")
	window := fs.String("window", "7", "Calculation window in days (1, 3, 7, 15)")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *address == "" {
		fmt.Fprintln(os.Stderr, "Error: --address is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	// GetWallet360: proxyWallet, windowDays
	wallet, err := client.GetWallet360(ctx, *address, *window)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatWallet360(wallet))
}

func handleHScore(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("hscore", flag.ExitOnError)
	minRoi := fs.String("min-roi", "0", "Minimum 15-day ROI (e.g., 0.2 for 20%)")
	minWinRate := fs.String("min-win-rate", "0.45", "Minimum 15-day win rate (0-1)")
	maxWinRate := fs.String("max-win-rate", "0.95", "Maximum 15-day win rate (0-1)")
	minTrades := fs.String("min-trades", "50", "Minimum trades in 15 days")
	maxTrades := fs.String("max-trades", "100000", "Maximum trades in 15 days")
	minPnl := fs.String("min-pnl", "5000", "Minimum realized PnL in USD over 15 days")
	sortBy := fs.String("sort-by", "h_score", "Sort by: h_score, roi, pnl, win_rate, trades, sharpe")
	limit := fs.Int("limit", 20, "Limit results")
	offset := fs.Int("offset", 0, "Offset")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	// GetHeisenbergLeaderboard: minRoi, minWinRate, maxWinRate, minTrades, maxTrades, minPnl, sortBy, limit, offset
	entries, err := client.GetHeisenbergLeaderboard(ctx, *minRoi, *minWinRate, *maxWinRate, *minTrades, *maxTrades, *minPnl, *sortBy, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatHeisenbergLeaderboard(entries))
}

func handleSocial(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("social", flag.ExitOnError)
	keywords := fs.String("keywords", "", "Comma-separated keywords")
	hours := fs.Int("hours", 24, "Lookback hours")
	limit := fs.Int("limit", 100, "Limit results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *keywords == "" {
		fmt.Fprintln(os.Stderr, "Error: --keywords is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	// GetSocialPulse: keywords, hoursBack, limit
	signals, err := client.GetSocialPulse(ctx, *keywords, fmt.Sprintf("%d", *hours), *limit)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatSocialSignals(signals, fmt.Sprintf("%d", *hours)))
}

func handlePnL(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("pnl", flag.ExitOnError)
	minRoi := fs.String("min-roi", "0", "Minimum 15-day ROI (e.g., 0.2 for 20%)")
	minWinRate := fs.String("min-win-rate", "0.45", "Minimum 15-day win rate (0-1)")
	maxWinRate := fs.String("max-win-rate", "0.95", "Maximum 15-day win rate (0-1)")
	minTrades := fs.String("min-trades", "50", "Minimum trades in 15 days")
	maxTrades := fs.String("max-trades", "100000", "Maximum trades in 15 days")
	minPnl := fs.String("min-pnl", "5000", "Minimum realized PnL in USD over 15 days")
	sortBy := fs.String("sort-by", "pnl", "Sort by: h_score, roi, pnl, win_rate, trades, sharpe")
	limit := fs.Int("limit", 50, "Limit results")
	offset := fs.Int("offset", 0, "Offset")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	entries, err := client.GetPnLLeaderboard(ctx, *minRoi, *minWinRate, *maxWinRate, *minTrades, *maxTrades, *minPnl, *sortBy, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatPnLLeaderboard(entries))
}

func handleOrderbookP(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("orderbookp", flag.ExitOnError)
	tokenID := fs.String("token-id", "", "Token ID of the market outcome (required)")
	startTime := fs.String("start-time", "", "Start time (Unix timestamp in milliseconds)")
	endTime := fs.String("end-time", "", "End time (Unix timestamp in milliseconds)")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *tokenID == "" {
		fmt.Fprintln(os.Stderr, "Error: --token-id is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	entries, err := client.GetOrderbookP(ctx, *tokenID, *startTime, *endTime)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatOrderbookP(entries))
}

func handleLeaderboard(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("leaderboard", flag.ExitOnError)
	period := fs.String("period", "7d", "Period (granularity: 1d,1w,1m,3m,6m,1y,all)")
	limit := fs.Int("limit", 20, "Limit results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	// GetLeaderboard: walletAddress, period, minPnl, maxPnl, minWinRate, maxWinRate, minSharpe, maxSharpe, limit, offset
	entries, err := client.GetLeaderboard(ctx, "", *period, "", "", "", "", "", "", *limit, 0)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	if formatter.JSON {
		data, _ := json.MarshalIndent(entries, "", "  ")
		formatter.Print(string(data))
		return
	}

	fmt.Printf("Leaderboard (%s):\n", *period)
	fmt.Println(strings.Repeat("=", 60))
	for i, e := range entries {
		pnl := e.TotalPnL
		winRate := e.WinRate
		fmt.Printf("#%d %s - PnL: %s, Win Rate: %s, Trades: %d\n",
			i+1,
			truncate(e.Address, 12),
			pnl,
			winRate,
			e.TotalTrades,
		)
	}
}

func handleTrades(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("trades", flag.ExitOnError)
	marketSlug := fs.String("market-slug", "", "Filter trades by specific market")
	proxyWallet := fs.String("proxy-wallet", "", "Filter by wallet address")
	conditionID := fs.String("condition-id", "", "Ethereum condition ID for the market")
	side := fs.String("side", "", "Trade direction: 'BUY' or 'SELL'")
	startTime := fs.String("start-time", "", "Trades after this Unix timestamp (inclusive)")
	endTime := fs.String("end-time", "", "Trades before this Unix timestamp (inclusive)")
	limit := fs.Int("limit", 10, "Limit results")
	offset := fs.Int("offset", 0, "Offset for pagination")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	// Use GetMarketTrades which supports all filters
	// GetMarketTrades: marketSlug, walletProxy, conditionID, side, startTime, endTime, limit, offset
	trades, err := client.GetMarketTrades(ctx, *marketSlug, *proxyWallet, *conditionID, *side, *startTime, *endTime, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatTrades(trades))
}

func handleCandles(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("candles", flag.ExitOnError)
	slug := fs.String("slug", "", "Market slug (required)")
	interval := fs.String("interval", "1h", "Interval: 1m, 5m, 15m, 30m, 1h, 4h, 1d")
	startTime := fs.String("start-time", "", "Start time (Unix timestamp)")
	endTime := fs.String("end-time", "", "End time (Unix timestamp)")
	limit := fs.Int("limit", 100, "Limit results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *slug == "" {
		fmt.Fprintln(os.Stderr, "Error: --slug is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	// First get the market to obtain token_id
	market, err := client.GetMarket(ctx, *slug)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}
	// Use Side A token ID (typically the "Yes" outcome)
	tokenID := market.SideATokenID
	if tokenID == "" {
		formatter.PrintError(fmt.Errorf("market side_a_token_id is empty"))
		os.Exit(1)
	}

	// Handle start_time and end_time defaults
	finalStartTime := *startTime
	finalEndTime := *endTime

	// If market is closed and no time range specified, suggest the market's active period
	if market.Closed && *startTime == "" && *endTime == "" {
		fmt.Fprintf(os.Stderr, "⚠️  Market is closed (ended: %s)\n", market.EndDate.Format("2006-01-02"))
		fmt.Fprintf(os.Stderr, "💡 Use historical timestamps for candle data:\n")
		fmt.Fprintf(os.Stderr, "   --start-time %d --end-time %d\n", 
			market.StartDate.Unix(), 
			market.EndDate.Unix())
		fmt.Fprintf(os.Stderr, "   Or specify a custom range within the market period.\n\n")
		// Use market period as default for closed markets
		finalStartTime = fmt.Sprintf("%d", market.StartDate.Unix())
		finalEndTime = fmt.Sprintf("%d", market.EndDate.Unix())
	}

	// GetCandlesticks: tokenID, interval, startTime, endTime, limit
	candles, err := client.GetCandlesticks(ctx, tokenID, *interval, finalStartTime, finalEndTime, *limit)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	if formatter.JSON {
		data, _ := json.MarshalIndent(candles, "", "  ")
		formatter.Print(string(data))
		return
	}

	fmt.Printf("Candlesticks for %s (%s):\n", *slug, *interval)
	fmt.Println("DATE\tOPEN\tHIGH\tLOW\tCLOSE\tVOLUME\tTRADES")
	fmt.Println("----\t----\t-----\t---\t-----\t------\t------")
	for _, c := range candles {
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
			c.CandleTime,
			c.Open, c.High, c.Low, c.Close, c.Volume, c.TradeCount,
		)
	}
}

func handleInsights(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("insights", flag.ExitOnError)
	slug := fs.String("slug", "", "Market slug (required)")
	minVolume := fs.String("min-volume", "", "Minimum 24h volume")
	conditionID := fs.String("condition-id", "", "Condition ID filter")
	limit := fs.Int("limit", 20, "Limit results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *slug == "" {
		fmt.Fprintln(os.Stderr, "Error: --slug is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	// GetMarket360: conditionID, minVolume24h, minLiquidityPercentile, volumeTrend, minTop1WalletPct, maxUniqueTraders7d, limit, offset
	markets, err := client.GetMarket360(ctx, *conditionID, *minVolume, "", "", "", "", *limit, 0)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	// Filter for specific market
	var filteredMarkets []models.Market360
	for _, m := range markets {
		if m.ConditionID == *slug || m.Slug == *slug {
			filteredMarkets = append(filteredMarkets, m)
		}
	}

	if len(filteredMarkets) == 0 {
		fmt.Fprintln(os.Stderr, "No market insights found for this market")
		os.Exit(1)
	}

	formatter.Print(formatter.FormatMarket360(filteredMarkets))
}

/*
func handlePrediction(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("prediction", flag.ExitOnError)
	marketSlug := fs.String("market-slug", "", "Market slug filter")
	traderAddress := fs.String("trader-address", "", "Trader wallet address")
	network := fs.String("network", "", "Network (ethereum, polygon, arbitrum, etc.)")
	wallet := fs.String("wallet", "", "Wallet address")
	position := fs.String("position", "", "Position: long or short")
	outcome := fs.String("outcome", "", "Outcome (YES/NO)")
	limit := fs.Int("limit", 20, "Limit results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	predictions, err := client.GetPrediction(ctx, *marketSlug, *traderAddress, *network, *wallet, *position, *outcome, *limit)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	if formatter.JSON {
		data, _ := json.MarshalIndent(predictions, "", "  ")
		formatter.Print(string(data))
		return
	}

	if len(predictions) == 0 {
		fmt.Println("No predictions found matching the criteria.")
		return
	}

	fmt.Printf("Predictions (showing %d of %d):\n", len(predictions), predictions[0].Total)
	fmt.Println(strings.Repeat("=", 80))
	for _, p := range predictions {
		fmt.Printf("Market: %s\n", p.MarketSlug)
		fmt.Printf("Trader: %s\n", p.TraderAddress)
		fmt.Printf("Network: %s\n", p.Network)
		fmt.Printf("Position: %s, Outcome: %s\n", p.Position, p.Outcome)
		fmt.Printf("Confidence: %.2f%%\n", p.Confidence*100)
		fmt.Printf("Predicted Price: $%.4f\n", p.PredictedPrice)
		fmt.Printf("Actual Price: $%.4f\n", p.ActualPrice)
		fmt.Printf("PnL: $%.2f\n", p.PnL)
		fmt.Println(strings.Repeat("-", 80))
	}
}
*/

// ============ MCP EXECUTE COMMAND ============

func executeCommand(ctx context.Context, client *api.Client, command string) (string, error) {
	formatter := formatter.NewFormatter(false)

	// Simulate os.Args for the command
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"betbrain", command}

	// Override flag parsing to use our provided args
	// This is a simplified version - in reality we'd refactor to use a function
	// For now, let's just call the appropriate handler directly based on command

	switch command {
	case "markets":
		fs := flag.NewFlagSet("markets", flag.ContinueOnError)
		closed := fs.String("closed", "", "")
		minVolume := fs.String("min-volume", "", "")
		marketSlug := fs.String("market-slug", "", "")
		eventSlug := fs.String("event-slug", "", "")
		conditionID := fs.String("condition-id", "", "")
		endDateMin := fs.String("end-date-min", "", "")
		endDateMax := fs.String("end-date-max", "", "")
		limit := fs.Int("limit", 100, "")
		offset := fs.Int("offset", 0, "")
		fs.Parse(os.Args[2:])

		markets, err := client.GetMarkets(ctx, *minVolume, *conditionID, *marketSlug, *eventSlug, *endDateMin, *endDateMax, *closed, *limit, *offset)
		if err != nil {
			return "", err
		}
		return formatter.FormatMarkets(markets), nil

	case "wallet":
		fs := flag.NewFlagSet("wallet", flag.ContinueOnError)
		address := fs.String("address", "", "")
		window := fs.String("window", "7", "")
		fs.Parse(os.Args[2:])
		if *address == "" {
			return "", fmt.Errorf("address is required")
		}
		wallet, err := client.GetWallet360(ctx, *address, *window)
		if err != nil {
			return "", err
		}
		return formatter.FormatWallet360(wallet), nil

	case "hscore":
		fs := flag.NewFlagSet("hscore", flag.ContinueOnError)
		minRoi := fs.String("min-roi", "0", "")
		minWinRate := fs.String("min-win-rate", "0.45", "")
		maxWinRate := fs.String("max-win-rate", "0.95", "")
		minTrades := fs.String("min-trades", "50", "")
		maxTrades := fs.String("max-trades", "100000", "")
		minPnl := fs.String("min-pnl", "5000", "")
		sortBy := fs.String("sort-by", "h_score", "")
		limit := fs.Int("limit", 20, "")
		offset := fs.Int("offset", 0, "")
		fs.Parse(os.Args[2:])

		entries, err := client.GetHeisenbergLeaderboard(ctx, *minRoi, *minWinRate, *maxWinRate, *minTrades, *maxTrades, *minPnl, *sortBy, *limit, *offset)
		if err != nil {
			return "", err
		}
		return formatter.FormatHeisenbergLeaderboard(entries), nil

	case "social":
		fs := flag.NewFlagSet("social", flag.ContinueOnError)
		keywords := fs.String("keywords", "", "Comma-separated keywords (will be wrapped in {})")
		hoursBack := fs.String("hours", "24", "Lookback hours as string")
		jsonOut := fs.Bool("json", false, "")
		limit := fs.Int("limit", 10, "Maximum number of signals to return")
		fs.Parse(os.Args[2:])
		if *keywords == "" {
			return "", fmt.Errorf("keywords is required")
		}
		// Apply JSON formatting
		formatter.JSON = *jsonOut

		signals, err := client.GetSocialPulse(ctx, *keywords, *hoursBack, *limit)
		if err != nil {
			return "", err
		}
		return formatter.FormatSocialSignals(signals, *hoursBack), nil

	case "pnl":
		fs := flag.NewFlagSet("pnl", flag.ContinueOnError)
		minRoi := fs.String("min-roi", "0", "")
		minWinRate := fs.String("min-win-rate", "0.45", "")
		maxWinRate := fs.String("max-win-rate", "0.95", "")
		minTrades := fs.String("min-trades", "50", "")
		maxTrades := fs.String("max-trades", "100000", "")
		minPnl := fs.String("min-pnl", "5000", "")
		sortBy := fs.String("sort-by", "pnl", "")
		limit := fs.Int("limit", 50, "")
		offset := fs.Int("offset", 0, "")
		fs.Parse(os.Args[2:])

		entries, err := client.GetPnLLeaderboard(ctx, *minRoi, *minWinRate, *maxWinRate, *minTrades, *maxTrades, *minPnl, *sortBy, *limit, *offset)
		if err != nil {
			return "", err
		}
		return formatter.FormatPnLLeaderboard(entries), nil

	case "orderbookp":
		fs := flag.NewFlagSet("orderbookp", flag.ContinueOnError)
		tokenID := fs.String("token-id", "", "")
		startTime := fs.String("start-time", "", "")
		endTime := fs.String("end-time", "", "")
		fs.Parse(os.Args[2:])

		if *tokenID == "" {
			return "", fmt.Errorf("--token-id is required")
		}

		entries, err := client.GetOrderbookP(ctx, *tokenID, *startTime, *endTime)
		if err != nil {
			return "", err
		}
		return formatter.FormatOrderbookP(entries), nil

	case "leaderboard":
		fs := flag.NewFlagSet("leaderboard", flag.ContinueOnError)
		period := fs.String("period", "7d", "")
		limit := fs.Int("limit", 20, "")
		fs.Parse(os.Args[2:])

		entries, err := client.GetLeaderboard(ctx, "", *period, "", "", "", "", "", "", *limit, 0)
		if err != nil {
			return "", err
		}
		var out strings.Builder
		fmt.Fprintf(&out, "Leaderboard (%s):\n", *period)
		fmt.Fprintln(&out, strings.Repeat("=", 60))
		for i, e := range entries {
			pnl := e.TotalPnL
			winRate := e.WinRate
			fmt.Fprintf(&out, "#%d %s - PnL: %s, Win Rate: %s, Trades: %d\n",
				i+1,
				truncate(e.Address, 12),
				pnl,
				winRate,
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
		fs.Parse(os.Args[2:])
		if *slug == "" {
			return "", fmt.Errorf("slug is required")
		}
		// First get the market to obtain token_id
		market, err := client.GetMarket(ctx, *slug)
		if err != nil {
			return "", err
		}
		if len(market.Outcomes) == 0 {
			return "", fmt.Errorf("market has no outcomes")
		}
		// Use YES outcome token (usually first)
		tokenID := market.Outcomes[0].ID
		if tokenID == "" {
			return "", fmt.Errorf("market outcome token_id is empty")
		}
		candles, err := client.GetCandlesticks(ctx, tokenID, *interval, *startTime, *endTime, *limit)
		if err != nil {
			return "", err
		}
		var out strings.Builder
		fmt.Fprintf(&out, "Candlesticks for %s (%s):\nDATE\tOPEN\tHIGH\tLOW\tCLOSE\tVOLUME\tTRADES\n", *slug, *interval)
		for _, c := range candles {
			fmt.Fprintf(&out, "%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
				c.CandleTime,
				c.Open, c.High, c.Low, c.Close, c.Volume, c.TradeCount,
			)
		}
		return out.String(), nil

	case "insights":
		fs := flag.NewFlagSet("insights", flag.ContinueOnError)
		slug := fs.String("slug", "", "")
		minVolume := fs.String("min-volume", "", "")
		conditionID := fs.String("condition-id", "", "")
		limit := fs.Int("limit", 20, "")
		fs.Parse(os.Args[2:])
		if *slug == "" {
			return "", fmt.Errorf("slug is required")
		}
		// Get market 360 with filters
		markets, err := client.GetMarket360(ctx, *conditionID, *minVolume, "", "", "", "", *limit, 0)
		if err != nil {
			return "", err
		}
		// Filter for specific market
		var filteredMarkets []models.Market360
		for _, m := range markets {
			if m.ConditionID == *slug || m.Slug == *slug {
				filteredMarkets = append(filteredMarkets, m)
			}
		}
		if len(filteredMarkets) == 0 {
			return "", fmt.Errorf("no market insights found for this market")
		}
		return formatter.FormatMarket360(filteredMarkets), nil

	/*
	case "prediction":
		fs := flag.NewFlagSet("prediction", flag.ContinueOnError)
		marketSlug := fs.String("market-slug", "", "")
		traderAddress := fs.String("trader-address", "", "")
		network := fs.String("network", "", "")
		wallet := fs.String("wallet", "", "")
		position := fs.String("position", "", "")
		outcome := fs.String("outcome", "", "")
		limit := fs.Int("limit", 20, "")
		fs.Parse(os.Args[2:])

		predictions, err := client.GetPrediction(ctx, *marketSlug, *traderAddress, *network, *wallet, *position, *outcome, *limit)
		if err != nil {
			return "", err
		}
		if len(predictions) == 0 {
			return "No predictions found matching the criteria.", nil
		}
		var out strings.Builder
		fmt.Fprintf(&out, "Predictions (showing %d of %d):\n", len(predictions), predictions[0].Total)
		fmt.Fprintln(&out, strings.Repeat("=", 80))
		for _, p := range predictions {
			fmt.Fprintf(&out, "Market: %s\nTrader: %s\nNetwork: %s\nPosition: %s, Outcome: %s\nConfidence: %.2f%%\nPredicted Price: $%.4f\nActual Price: $%.4f\nPnL: $%.2f\n%s\n",
				p.MarketSlug, p.TraderAddress, p.Network, p.Position, p.Outcome,
				p.Confidence*100, p.PredictedPrice, p.ActualPrice, p.PnL,
				strings.Repeat("-", 80))
		}
		return out.String(), nil
	*/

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