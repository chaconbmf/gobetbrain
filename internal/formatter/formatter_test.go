package formatter

import (
	"strings"
	"testing"
	"time"

	"betbrain/internal/models"
)

func TestFormatMarkets(t *testing.T) {
	formatter := NewFormatter(false)

	// Create markets with proper structure using Outcomes
	markets := []models.PolymarketMarket{
		{
			Slug:     "test-market-1",
			Question: "Will Bitcoin reach $100k?",
			Category: "crypto",
			Outcomes: []models.Outcome{
				{Name: "Yes", Price: 0.65},
				{Name: "No", Price: 0.35},
			},
			Liquidity: 150000.50,
			Volume24h: 75000.25,
		},
		{
			Slug:     "test-market-2",
			Question: "Will Fed raise rates?",
			Category: "economics",
			Outcomes: []models.Outcome{
				{Name: "Yes", Price: 0.42},
				{Name: "No", Price: 0.58},
			},
			Liquidity: 50000.00,
			Volume24h: 25000.00,
		},
	}

	result := formatter.FormatMarkets(markets)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	// Should contain headers
	if !contains(result, "SLUG") || !contains(result, "QUESTION") || !contains(result, "YES%") {
		t.Error("Output missing expected headers")
	}

	// Should contain market data
	if !contains(result, "test-market-1") || !contains(result, "Bitcoin") {
		t.Error("Output missing first market data")
	}

	t.Log("Formatted markets output:\n", result)
}

func TestFormatMarket(t *testing.T) {
	formatter := NewFormatter(false)

	market := models.PolymarketMarket{
		Slug:     "test-market",
		Question: "Test question?",
		Category: "test",
		Outcomes: []models.Outcome{
			{Name: "Yes", Price: 0.73},
			{Name: "No", Price: 0.27},
		},
		Liquidity: 100000.00,
		Volume24h: 50000.00,
		EndDate:   time.Now().Add(24 * time.Hour),
		Status:    "active",
	}

	result := formatter.FormatMarket(&market)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	if !contains(result, "test-market") || !contains(result, "Test question?") {
		t.Error("Output missing expected market data")
	}

	t.Log("Formatted market output:\n", result)
}

func TestFormatWallet360(t *testing.T) {
	formatter := NewFormatter(false)

	wallet := models.Wallet360{
		Wallet:               "0x1234567890abcdef",
		TotalVolume:          150000.00,
		TotalTrades:          150,
		NetPnL:               15000.00,
		CurrentBalance:       50000.00,
		OpenPositionsCount:   5,
		OpenPositionsValue:   10000.00,
		FirstTradeDate:       time.Now().Add(-30 * 24 * time.Hour),
		LastTradeDate:        time.Now(),
		PlatformsUsed:        []string{"polymarket", "kalshi"},
		MarketsTraded:        25,
	}

	result := formatter.FormatWallet360(&wallet)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	if !contains(result, "0x1234567890abcdef") {
		t.Error("Output missing expected wallet data")
	}

	t.Log("Formatted wallet output:\n", result)
}

func TestFormatHScoreLeaderboard(t *testing.T) {
	formatter := NewFormatter(false)

	entries := []models.HScoreLeaderboardEntry{
		{
			Rank:           1,
			Wallet:         "0xwallet1",
			HScore:         80.5,
			HScoreChange:   5.2,
			ActivityScore:  85.0,
			ReputationScore: 78.3,
			EngagementCount: 150,
			LastUpdated:    time.Now(),
		},
		{
			Rank:           2,
			Wallet:         "0xwallet2",
			HScore:         75.3,
			HScoreChange:   3.1,
			ActivityScore:  72.0,
			ReputationScore: 68.5,
			EngagementCount: 120,
			LastUpdated:    time.Now(),
		},
	}

	result := formatter.FormatHScoreLeaderboard(entries)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	if !contains(result, "0xwallet1") || !contains(result, "H-Score") {
		t.Error("Output missing expected leaderboard data")
	}

	t.Log("Formatted HScore output:\n", result)
}

func TestFormatTrades(t *testing.T) {
	formatter := NewFormatter(false)

	trades := []models.PolymarketTrade{
		{
			ID:              "trade-1001",
			ConditionID:     "0xcondition123",
			ProxyWallet:     "0xtrader1abc",
			Side:            "BUY",
			Price:           0.65,
			Size:            100.00,
			Outcome:         "Yes",
			Slug:            "test-market",
			Timestamp:       time.Now(),
			TransactionHash: "0xtxhash123",
		},
		{
			ID:              "trade-1002",
			ConditionID:     "0xcondition456",
			ProxyWallet:     "0xtrader2def",
			Side:            "SELL",
			Price:           0.35,
			Size:            50.00,
			Outcome:         "No",
			Slug:            "test-market",
			Timestamp:       time.Now().Add(-1 * time.Hour),
			TransactionHash: "0xtxhash456",
		},
	}

	result := formatter.FormatTrades(trades)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	if !contains(result, "test-market") || !contains(result, "BUY") {
		t.Error("Output missing expected trade data")
	}

	t.Log("Formatted trades output:\n", result)
}

func TestFormatInsights(t *testing.T) {
	formatter := NewFormatter(false)

	insights := []models.MarketInsights{
		{
			MarketID:           "test-market",
			Question:           "Test question?",
			CurrentPrice:       0.55,
			Volume24h:          50000.00,
			Liquidity:          100000.00,
			SentimentScore:     0.65,
			VolatilityIndex:    0.45,
			Momentum:           0.32,
			TrendDirection:     "bullish",
			SignalStrength:     0.78,
			PredictedOdds:      0.62,
			ConfidenceInterval: 0.05,
			LastUpdated:        time.Now(),
		},
	}

	result := formatter.FormatInsights(insights)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	if !contains(result, "test-market") {
		t.Error("Output missing expected insights data")
	}

	t.Log("Formatted insights output:\n", result)
}

func TestFormatArbitrage(t *testing.T) {
	formatter := NewFormatter(false)

	opps := []models.ArbitrageOpportunity{
		{
			MarketQuestion: "test-market",
			PolymarketYes:  0.52,
			KalshiYes:      0.48,
			Difference:     0.04,
		},
	}

	result := formatter.FormatArbitrage(opps)

	if result == "" {
		t.Fatal("Expected non-empty output")
	}

	if !contains(result, "test-market") || !contains(result, "52.0%") {
		t.Error("Output missing expected arbitrage data")
	}

	t.Log("Formatted arbitrage output:\n", result)
}

func TestJSONFormatting(t *testing.T) {
	formatter := NewFormatter(true) // JSON mode

	markets := []models.PolymarketMarket{
		{
			Slug:     "test",
			Question: "Test?",
			Outcomes: []models.Outcome{
				{Name: "Yes", Price: 0.5},
				{Name: "No", Price: 0.5},
			},
			Liquidity: 100.00,
			Volume24h: 50.00,
		},
	}

	result := formatter.FormatMarkets(markets)

	if result == "" {
		t.Fatal("Expected non-empty JSON output")
	}

	// Should be valid JSON (check for braces)
	if result[0] != '[' && result[len(result)-1] != ']' {
		t.Error("Expected JSON array format")
	}

	t.Log("JSON formatted output:\n", result)
}

// Helper function - using standard library
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
