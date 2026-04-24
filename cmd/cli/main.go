package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"betbrain/internal/api"
	"betbrain/internal/formatter"
)

func handleMarkets(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("markets", flag.ExitOnError)
	minVolume := fs.String("min-volume", "", "Minimum volume filter (USD)")
	conditionID := fs.String("condition-id", "", "Condition ID for specific market")
	marketSlug := fs.String("slug", "", "Market slug")
	eventSlug := fs.String("event-slug", "", "Event slug")
	endDateMin := fs.String("end-date-min", "", "Earliest resolution date (Unix timestamp)")
	endDateMax := fs.String("end-date-max", "", "Latest resolution date (Unix timestamp)")
	status := fs.String("status", "", "Status: 'active' or 'finalized'")
	limit := fs.Int("limit", 20, "Limit results")
	offset := fs.Int("offset", 0, "Offset")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	markets, err := client.GetMarkets(ctx, *minVolume, *conditionID, *marketSlug, *eventSlug, *endDateMin, *endDateMax, *status, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatMarkets(markets))
}

func handleAnalyze(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	slug := fs.String("slug", "", "Market slug or query (required)")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *slug == "" {
		fmt.Fprintln(os.Stderr, "Error: --slug is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	market, err := client.GetMarket(ctx, *slug)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatMarket(market))
}

func handleWallet(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("wallet", flag.ExitOnError)
	address := fs.String("address", "", "Wallet address (required)")
	windowDays := fs.String("window", "3", "Lookback window: 1, 3, 7, or 15 days")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *address == "" {
		fmt.Fprintln(os.Stderr, "Error: --address is required")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	wallet, err := client.GetWallet360(ctx, *address, *windowDays)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatWallet360(wallet))
}

func handleLeaderboardH(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("leaderboardh", flag.ExitOnError)
	minRoi := fs.String("min-roi", "", "Minimum 15-day ROI (e.g., 0.2 for 20%)")
	minWinRate := fs.String("min-win-rate", "", "Minimum 15-day win rate (0-1, e.g., 0.45)")
	maxWinRate := fs.String("max-win-rate", "", "Maximum 15-day win rate (0-1, e.g., 0.95)")
	minTrades := fs.String("min-trades", "", "Minimum trades in 15 days (e.g., 50)")
	maxTrades := fs.String("max-trades", "", "Maximum trades in 15 days (e.g., 100000)")
	minPnl := fs.String("min-pnl", "5000", "Minimum realized PnL in USD over 15 days")
	sortBy := fs.String("sort-by", "h_score", "Sort by: h_score, roi, pnl, win_rate, trades, sharpe")
	limit := fs.Int("limit", 50, "Limit results")
	offset := fs.Int("offset", 0, "Offset")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	entries, err := client.GetHeisenbergLeaderboard(ctx, *minRoi, *minWinRate, *maxWinRate, *minTrades, *maxTrades, *minPnl, *sortBy, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatHeisenbergLeaderboard(entries))
}

func handlePnL(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("pnl", flag.ExitOnError)
	minRoi := fs.String("min-roi", "0", "Minimum 15-day ROI (e.g., 0.2 for 20%)")
	minWinRate := fs.String("min-win-rate", "0.45", "Minimum 15-day win rate (0-1, e.g., 0.45)")
	maxWinRate := fs.String("max-win-rate", "0.95", "Maximum 15-day win rate (0-1, e.g., 0.95)")
	minTrades := fs.String("min-trades", "50", "Minimum trades in 15 days (e.g., 50)")
	maxTrades := fs.String("max-trades", "100000", "Maximum trades in 15 days (e.g., 100000)")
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

func handleSocial(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("social", flag.ExitOnError)
	keywords := fs.String("keywords", "", "Keywords in curly braces, e.g., {Trump,election,MAGA} (required)")
	hoursBack := fs.String("hours-back", "12", "Number of hours to look back")
	limit := fs.Int("limit", 50, "Limit results")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	if *keywords == "" {
		fmt.Fprintln(os.Stderr, "Error: --keywords is required (format: {keyword1,keyword2})")
		os.Exit(1)
	}

	formatter.JSON = *jsonOut

	signals, err := client.GetSocialPulse(ctx, *keywords, *hoursBack, *limit)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	if formatter.JSON {
		data, _ := json.MarshalIndent(signals, "", "  ")
		formatter.Print(string(data))
		return
	}

	fmt.Printf("Social Signals for keywords '%s':\n", *keywords)
	fmt.Println(strings.Repeat("=", 60))
	for _, s := range signals {
		fmt.Printf("[%s] @%s on %s (engagement: %d, sentiment: %.2f)\n",
			s.CreatedAt.Format("15:04"),
			s.Author,
			s.Platform,
			s.Engagement,
			s.SentimentScore,
		)
		fmt.Printf("  %s\n", s.Content)
		fmt.Println(strings.Repeat("-", 60))
	}
}

func handleLeaderboard(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("leaderboard", flag.ExitOnError)
	wallet := fs.String("wallet", "ALL", "Wallet address filter (use ALL for full leaderboard)")
	period := fs.String("period", "7d", "Leaderboard period: 1d, 3d, 7d, 30d")
	minPnl := fs.String("min-pnl", "", "Minimum total PnL filter")
	maxPnl := fs.String("max-pnl", "", "Maximum total PnL filter")
	minWinRate := fs.String("min-win-rate", "", "Minimum win rate (0-1)")
	maxWinRate := fs.String("max-win-rate", "", "Maximum win rate (0-1)")
	minSharpe := fs.String("min-sharpe", "", "Minimum Sharpe ratio")
	maxSharpe := fs.String("max-sharpe", "", "Maximum Sharpe ratio")
	limit := fs.Int("limit", 50, "Limit results")
	offset := fs.Int("offset", 0, "Offset")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	entries, err := client.GetLeaderboard(ctx, *wallet, *period, *minPnl, *maxPnl, *minWinRate, *maxWinRate, *minSharpe, *maxSharpe, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatLeaderboards(entries))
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

	// First get the market to obtain token_id (Side A token ID)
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

	fmt.Println(formatter.FormatCandlesticks(candles))
}

func handleMarket360(ctx context.Context, client *api.Client, formatter *formatter.Formatter) {
	fs := flag.NewFlagSet("market360", flag.ExitOnError)
	conditionID := fs.String("condition-id", "", "Specific market condition ID (optional, defaults to ALL)")
	minVolume24h := fs.String("min-volume-24h", "", "Minimum 24h volume in USD")
	minLiquidityPercentile := fs.String("min-liquidity-percentile", "", "Minimum liquidity percentile (0-100)")
	volumeTrend := fs.String("volume-trend", "", "Volume trend: Spiking, Normal, Declining, Dying Interest, No Trades, ALL")
	minTop1WalletPct := fs.String("min-top1-wallet-pct", "", "Min % held by top wallet (0-100)")
	maxUniqueTraders7d := fs.String("max-unique-traders-7d", "", "Max unique traders in 7 days")
	limit := fs.Int("limit", 50, "Limit results")
	offset := fs.Int("offset", 0, "Offset")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(os.Args[2:])

	formatter.JSON = *jsonOut

	markets, err := client.GetMarket360(ctx, *conditionID, *minVolume24h, *minLiquidityPercentile, *volumeTrend, *minTop1WalletPct, *maxUniqueTraders7d, *limit, *offset)
	if err != nil {
		formatter.PrintError(err)
		os.Exit(1)
	}

	formatter.Print(formatter.FormatMarket360(markets))
}

func printUsage() {
	fmt.Println("BetBrain - Prediction Markets Intelligence")
	fmt.Println("Usage: betbrain [--mcp] [command] [options]")
	fmt.Println("\nModes:")
	fmt.Println("  --mcp          Run as MCP server (default when stdin is a pipe, or use --mcp explicitly)")
	fmt.Println("\nCommands (CLI mode):")
	fmt.Println("  markets        List markets with filters (--min-volume, --slug, --status, --end-date-min/max)")
	fmt.Println("  analyze        Analyze specific market by slug")
	fmt.Println("  wallet         Wallet 360 analysis (--address, --window)")
	fmt.Println("  social         Social signals (--keywords \"{Trump,election}\", --hours-back)")
	fmt.Println("  orderbookp     Polymarket orderbook snapshots (--token-id, --start-time, --end-time)")
	fmt.Println("  leaderboard    Official Polymarket leaderboard (--period: 1d, 3d, 7d, 30d)")
	fmt.Println("  leaderboardh   Heisenberg Leaderboard (--min-pnl, --sort-by, --min-win-rate)")
	fmt.Println("  pnl            Polymarket PnL leaderboard (--min-pnl, --sort-by, --min-win-rate)")
	fmt.Println("  trades         Trade history (--market-slug, --proxy-wallet, --condition-id, --side, --start-time, --end-time)")
	fmt.Println("  candles        OHLCV data (--slug, --interval, --start-time, --end-time)")
	fmt.Println("  market360      Market quality & structure (--condition-id, --min-volume-24h, --volume-trend)")
	fmt.Println("\nRun 'betbrain <command> -h' for command-specific help")
}

func loadAPIKeyFromEnv() string {
	apiKeyFromEnv, ok  := os.LookupEnv("PREDICTION_MARKET_API_KEY")
	if !ok {
		fmt.Fprintf(os.Stderr, "\u26a0 ADVERTENCIA: La variable de entorno PREDICTION_MARKET_API_KEY no está definida\n")
		fmt.Fprintf(os.Stderr, "   Para usar el CLI, configura la API key:\n")
		fmt.Fprintf(os.Stderr, "   export PREDICTION_MARKET_API_KEY='tu_api_key_aqui'\n")
	}
	return apiKeyFromEnv
}

// =============================================================================
// MAIN FUNCTION - Entry Point for CLI
// =============================================================================
func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	client := api.NewClient(api.WithAPIKey(loadAPIKeyFromEnv()),)

	if len(os.Args) < 2 {
		printUsage()
		return
	}
	outputFormatter := formatter.NewFormatter(true) 
	command := os.Args[1]

	switch command {
	case "markets":
		handleMarkets(ctx, client, outputFormatter)
	case "analyze":
		handleAnalyze(ctx, client, outputFormatter)
	case "wallet":
		handleWallet(ctx, client, outputFormatter)
	case "leaderboardh":
		handleLeaderboardH(ctx, client, outputFormatter)
	case "pnl":
		handlePnL(ctx, client, outputFormatter)
	case "social":
		handleSocial(ctx, client, outputFormatter)
	case "orderbookp":
		handleOrderbookP(ctx, client, outputFormatter)
	case "leaderboard":
		handleLeaderboard(ctx, client, outputFormatter)
	case "trades":
		handleTrades(ctx, client, outputFormatter)
	case "candles":
		handleCandles(ctx, client, outputFormatter)
	case "market360":
		handleMarket360(ctx, client, outputFormatter)
	case "--mcp", "-mcp":
		runMCPServer(client, outputFormatter)
	default:
		fmt.Fprintf(os.Stderr, "Error: Unknown command '%s'\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func runMCPServer(client *api.Client, formatter *formatter.Formatter) {
	fmt.Fprintln(os.Stderr, "MCP server mode not implemented yet")
	os.Exit(1)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
