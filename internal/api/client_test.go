package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"betbrain/internal/api"
	"betbrain/internal/models"
)

func mustMarshal(t *testing.T, v interface{}) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	return b
}

func TestClient_GetMarkets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 574 {
			t.Errorf("Expected agent_id 574, got %d", req.AgentID)
		}
		if minVol, ok := req.Params["min_volume"]; !ok || minVol != "1000.00" {
			t.Errorf("Expected min_volume=1000.00 in params, got %v", req.Params)
		}
		if limit, ok := req.Params["limit"]; !ok || limit != "10" {
			t.Errorf("Expected limit=10 in params, got %v", req.Params)
		}

		markets := []models.PolymarketMarket{
			{
				MarketID:  "market-1",
				Question:  "Test question?",
				Slug:      "test-market",
				Category:  "test",
				Status:    "active",
				EndDate:   time.Now().Add(24 * time.Hour),
				LastPrice: 0.55,
				Volume24h: 50000.00,
				Liquidity: 100000.00,
				Outcomes: []models.Outcome{
					{ID: "yes", Name: "Yes", Price: 0.6},
					{ID: "no", Name: "No", Price: 0.4},
				},
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.PolymarketMarket]{Data: markets, Total: int64(len(markets))}),
			Total: int64(len(markets)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	markets, err := client.GetMarkets(ctx, "1000.00", "", "", "", "", 10)

	if err != nil {
		t.Fatalf("GetMarkets failed: %v", err)
	}

	if len(markets) != 1 {
		t.Fatalf("Expected 1 market, got %d", len(markets))
	}

	if markets[0].Slug != "test-market" {
		t.Errorf("Expected slug 'test-market', got '%s'", markets[0].Slug)
	}
}

func TestClient_GetMarket(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 574 {
			t.Errorf("Expected agent_id 574, got %d", req.AgentID)
		}
		// GetMarket uses "query" parameter (not market_slug)
		if query, ok := req.Params["query"]; !ok || query != "test-slug" {
			t.Errorf("Expected query=test-slug in params, got %v", req.Params)
		}

		market := models.PolymarketMarket{
			MarketID:  "market-1",
			Question:  "Test question?",
			Slug:      "test-slug",
			Category:  "test",
			Status:    "active",
			EndDate:   time.Now().Add(24 * time.Hour),
			LastPrice: 0.55,
			Volume24h: 100000.00,
			Liquidity: 200000.00,
			Outcomes: []models.Outcome{
				{ID: "yes", Name: "Yes", Price: 0.55},
				{ID: "no", Name: "No", Price: 0.45},
			},
		}
		resp := api.APIResponse{Data: mustMarshal(t, market)}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	market, err := client.GetMarket(ctx, "test-slug")

	if err != nil {
		t.Fatalf("GetMarket failed: %v", err)
	}

	if market.Slug != "test-slug" {
		t.Errorf("Expected slug 'test-slug', got '%s'", market.Slug)
	}
}

func TestClient_GetWallet360(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 581 {
			t.Errorf("Expected agent_id 581, got %d", req.AgentID)
		}
		// GetWallet360 uses "wallet" parameter (not proxy_wallet)
		if addr, ok := req.Params["wallet"]; !ok || addr != "0x1234567890abcdef1234567890abcdef12345678" {
			t.Errorf("Expected wallet in params, got %v", req.Params)
		}

		wallet := models.Wallet360{
			Wallet:               "0x1234567890abcdef1234567890abcdef12345678",
			TotalVolume:         500000.00,
			TotalTrades:         100,
			NetPnL:              25000.00,
			CurrentBalance:      75000.00,
			OpenPositionsCount:  5,
			OpenPositionsValue:  10000.00,
			FirstTradeDate:      time.Now().Add(-45 * 24 * time.Hour),
			LastTradeDate:       time.Now(),
			PlatformsUsed:       []string{"polymarket", "kalshi"},
			MarketsTraded:       10,
		}
		resp := api.APIResponse{Data: mustMarshal(t, wallet)}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	wallet, err := client.GetWallet360(ctx, "0x1234567890abcdef1234567890abcdef12345678", "", "", false, false)

	if err != nil {
		t.Fatalf("GetWallet360 failed: %v", err)
	}

	if wallet.Wallet != "0x1234567890abcdef1234567890abcdef12345678" {
		t.Errorf("Expected wallet '0x1234567890abcdef1234567890abcdef12345678', got '%s'", wallet.Wallet)
	}
}

func TestClient_GetHScoreLeaderboard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 584 {
			t.Errorf("Expected agent_id 584, got %d", req.AgentID)
		}
		// Check parameters - GetHScoreLeaderboard only sends wallet, start_time, end_time, limit
		if wallet, ok := req.Params["wallet"]; ok && wallet != "" {
			t.Errorf("Expected no wallet param, got %s", wallet)
		}
		if limit, ok := req.Params["limit"]; !ok || limit != "10" {
			t.Errorf("Expected limit=10 in params, got %v", req.Params)
		}

		entries := []models.HScoreLeaderboardEntry{
			{
				Rank:            1,
				Wallet:          "0xwallet1",
				HScore:          80.5,
				HScoreChange:    5.2,
				ActivityScore:   85.0,
				ReputationScore: 78.3,
				EngagementCount: 150,
				LastUpdated:     time.Now(),
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.HScoreLeaderboardEntry]{Data: entries, Total: int64(len(entries))}),
			Total: int64(len(entries)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	entries, err := client.GetHScoreLeaderboard(ctx, "", "", "", 10)

	if err != nil {
		t.Fatalf("GetHScoreLeaderboard failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}

	if entries[0].Wallet != "0xwallet1" {
		t.Errorf("Expected wallet '0xwallet1', got '%s'", entries[0].Wallet)
	}
}

func TestClient_GetSocialPulse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		// GetSocialPulse uses agent 585
		if req.AgentID != 585 {
			t.Errorf("Expected agent_id 585, got %d", req.AgentID)
		}
		// GetSocialPulse sends query, platforms (as JSON array), limit
		if query, ok := req.Params["query"]; !ok || query != "bitcoin" {
			t.Errorf("Expected query=bitcoin in params, got %v", req.Params)
		}
		if platforms, ok := req.Params["platforms"]; !ok || platforms != `["twitter","reddit"]` {
			t.Errorf("Expected platforms=[\"twitter\",\"reddit\"] in params, got %v", req.Params)
		}
		if limit, ok := req.Params["limit"]; !ok || limit != "10" {
			t.Errorf("Expected limit=10 in params, got %v", req.Params)
		}

		signals := []models.SocialSignal{
			{
				PostID:         "post123",
				Platform:       "twitter",
				Content:        "Bitcoin is going to moon!",
				SentimentScore: 0.8,
				Engagement:     100,
				CreatedAt:      time.Now(),
				Author:         "@user1",
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.SocialSignal]{Data: signals, Total: int64(len(signals))}),
			Total: int64(len(signals)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	signals, err := client.GetSocialPulse(ctx, "bitcoin", []string{"twitter", "reddit"}, "", "", 0.0, 10)

	if err != nil {
		t.Fatalf("GetSocialPulse failed: %v", err)
	}

	if len(signals) != 1 {
		t.Fatalf("Expected 1 signal, got %d", len(signals))
	}
}

func TestClient_GetLeaderboard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 579 {
			t.Errorf("Expected agent_id 579, got %d", req.AgentID)
		}
		// GetLeaderboard sends granularity, wallet (optional), start_time, end_time, limit
		if granularity, ok := req.Params["granularity"]; !ok || granularity != "7d" {
			t.Errorf("Expected granularity=7d in params, got %v", req.Params)
		}
		if wallet, ok := req.Params["wallet"]; ok && wallet != "" {
			t.Errorf("Expected no wallet param, got %s", wallet)
		}
		if limit, ok := req.Params["limit"]; !ok || limit != "10" {
			t.Errorf("Expected limit=10 in params, got %v", req.Params)
		}

		entries := []models.LeaderboardEntry{
			{
				Rank:           1,
				Wallet:         "0xtop1",
				TotalPnL:       50000.00,
				WinRate:        0.75,
				TotalTrades:    100,
				BestTrade:      1000.00,
				WorstTrade:     -500.00,
				AvgHoldingTime: 3600,
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.LeaderboardEntry]{Data: entries, Total: int64(len(entries))}),
			Total: int64(len(entries)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	entries, err := client.GetLeaderboard(ctx, "7d", "", "", "", 10)

	if err != nil {
		t.Fatalf("GetLeaderboard failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(entries))
	}
}

func TestClient_GetMarketInsights(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 575 {
			t.Errorf("Expected agent_id 575, got %d", req.AgentID)
		}
		// GetMarketInsights sends various filter parameters
		if limit, ok := req.Params["limit"]; !ok || limit != "10" {
			t.Errorf("Expected limit=10 in params, got %v", req.Params)
		}

		insights := []models.MarketInsights{
			{
				MarketID:           "market-1",
				Question:           "Test question?",
				CurrentPrice:       0.55,
				Volume24h:          50000.00,
				Liquidity:          100000.00,
				SentimentScore:     0.6,
				VolatilityIndex:    0.3,
				Momentum:           0.2,
				TrendDirection:     "bullish",
				SignalStrength:     0.8,
				PredictedOdds:      0.65,
				ConfidenceInterval: 0.05,
				LastUpdated:        time.Now(),
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.MarketInsights]{Data: insights, Total: int64(len(insights))}),
			Total: int64(len(insights)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	insights, err := client.GetMarketInsights(ctx, "", "", "", "", "", 10)

	if err != nil {
		t.Fatalf("GetMarketInsights failed: %v", err)
	}

	if len(insights) != 1 {
		t.Fatalf("Expected 1 insight, got %d", len(insights))
	}
}

func TestClient_GetCandlesticks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 568 {
			t.Errorf("Expected agent_id 568, got %d", req.AgentID)
		}
		if tokenID, ok := req.Params["token_id"]; !ok || tokenID != "YES" {
			t.Errorf("Expected token_id=YES in params, got %v", req.Params)
		}
		if interval, ok := req.Params["interval"]; !ok || interval != "1h" {
			t.Errorf("Expected interval=1h in params, got %v", req.Params)
		}
		// Verify start_time and end_time are set (required by API)
		if _, ok := req.Params["start_time"]; !ok {
			t.Errorf("Expected start_time in params, got %v", req.Params)
		}
		if _, ok := req.Params["end_time"]; !ok {
			t.Errorf("Expected end_time in params, got %v", req.Params)
		}

		candles := []models.Candlestick{
			{
				CandleTime: "2026-02-01T04:00:00Z",
				Open:       "0.5500",
				High:       "0.6000",
				Low:        "0.5300",
				Close:      "0.5800",
				Mean:       "0.5650",
				Volume:     "10000.00",
				TradeCount: 100,
				Outcome:    "Yes",
				ConditionID: "0x1234567890abcdef",
				TokenID:    "YES",
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.Candlestick]{Data: candles, Total: int64(len(candles))}),
			Total: int64(len(candles)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	candles, err := client.GetCandlesticks(ctx, "YES", "1h", "", "", 10)

	if err != nil {
		t.Fatalf("GetCandlesticks failed: %v", err)
	}

	if len(candles) != 1 {
		t.Fatalf("Expected 1 candlestick, got %d", len(candles))
	}
}

func TestClient_GetPnL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 569 {
			t.Errorf("Expected agent_id 569, got %d", req.AgentID)
		}
		if wallet, ok := req.Params["wallet"]; !ok || wallet != "0x1234567890abcdef1234567890abcdef12345678" {
			t.Errorf("Expected wallet=0x1234567890abcdef1234567890abcdef12345678 in params, got %v", req.Params)
		}
		if granularity, ok := req.Params["granularity"]; !ok || granularity != "1d" {
			t.Errorf("Expected granularity=1d in params, got %v", req.Params)
		}

		pnl := models.TokenPnL{
			TokenID:       "YES",
			RealizedPnL:   5000.00,
			UnrealizedPnL: 1000.00,
			TotalPnL:      6000.00,
			PositionSize:  5000.00,
			EntryPrice:    0.50,
			ExitPrice:     0.60,
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, pnl),
			Total: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	pnl, err := client.GetPnL(ctx, "0x1234567890abcdef1234567890abcdef12345678", "1d", "", "", 0)

	if err != nil {
		t.Fatalf("GetPnL failed: %v", err)
	}

	if pnl == nil {
		t.Fatalf("Expected non-nil PnL, got nil")
	}
	if pnl.TokenID != "YES" {
		t.Errorf("Expected token_id 'YES', got '%s'", pnl.TokenID)
	}
}

func TestClient_GetKalshiMarkets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 565 {
			t.Errorf("Expected agent_id 565, got %d", req.AgentID)
		}
		if status, ok := req.Params["status"]; !ok || status != "open" {
			t.Errorf("Expected status=open in params, got %v", req.Params)
		}
		if limit, ok := req.Params["limit"]; !ok || limit != "10" {
			t.Errorf("Expected limit=10 in params, got %v", req.Params)
		}

		markets := []models.KalshiMarket{
			{
				Ticker:          "TEST-25MAR23",
				EventTicker:     "TEST-25MAR23",
				Title:           "Test question?",
				Status:          "active",
				LastPrice:       55,
				Volume:          100000,
				Volume24h:       50000,
				OpenTime:        time.Now(),
				CloseTime:       time.Now().Add(24 * time.Hour),
				CreatedTime:     time.Now(),
				ExpirationTime:  time.Now().Add(48 * time.Hour),
				Result:          "",
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.KalshiMarket]{Data: markets, Total: int64(len(markets))}),
			Total: int64(len(markets)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	markets, err := client.GetKalshiMarkets(ctx, "", "", "", "open", "", "", 10)

	if err != nil {
		t.Fatalf("GetKalshiMarkets failed: %v", err)
	}

	if len(markets) != 1 {
		t.Fatalf("Expected 1 market, got %d", len(markets))
	}
}

func TestClient_GetMarketTrades(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 556 {
			t.Errorf("Expected agent_id 556, got %d", req.AgentID)
		}
		// GetMarketTrades uses market_slug and other parameters
		if marketSlug, ok := req.Params["market_slug"]; !ok || marketSlug != "test-market" {
			t.Errorf("Expected market_slug=test-market in params, got %v", req.Params)
		}
		if proxyWallet, ok := req.Params["proxy_wallet"]; !ok || proxyWallet != "ALL" {
			t.Errorf("Expected proxy_wallet=ALL in params, got %v", req.Params)
		}
		if conditionID, ok := req.Params["condition_id"]; !ok || conditionID != "ALL" {
			t.Errorf("Expected condition_id=ALL in params, got %v", req.Params)
		}

		trades := []models.PolymarketTrade{
			{
				ID:              "tx123",
				Slug:            "test-market",
				ConditionID:     "0xcondition123",
				ProxyWallet:     "0x1234567890abcdef1234567890abcdef12345678",
				Outcome:         "Yes",
				Price:           0.55,
				Size:            1.0,
				Side:            "BUY",
				Timestamp:       time.Now(),
				TransactionHash: "0xtxhash123",
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.PolymarketTrade]{Data: trades, Total: int64(len(trades))}),
			Total: int64(len(trades)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	trades, err := client.GetMarketTrades(ctx, "test-market", "", "", "", "", "", 10, 0)

	if err != nil {
		t.Fatalf("GetMarketTrades failed: %v", err)
	}

	if len(trades) != 1 {
		t.Fatalf("Expected 1 trade, got %d", len(trades))
	}
}

func TestClient_GetTrades(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/semantic/retrieve/parameterized" {
			t.Errorf("Expected path /api/v2/semantic/retrieve/parameterized, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		var req api.APIRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.AgentID != 556 {
			t.Errorf("Expected agent_id 556, got %d", req.AgentID)
		}
		// GetTrades uses proxy_wallet parameter
		if proxyWallet, ok := req.Params["proxy_wallet"]; !ok || proxyWallet != "0x1234567890abcdef1234567890abcdef12345678" {
			t.Errorf("Expected proxy_wallet in params, got %v", req.Params)
		}
		if conditionID, ok := req.Params["condition_id"]; !ok || conditionID != "ALL" {
			t.Errorf("Expected condition_id=ALL in params, got %v", req.Params)
		}

		trades := []models.PolymarketTrade{
			{
				ID:              "tx123",
				Slug:            "test-market",
				ConditionID:     "0xcondition123",
				ProxyWallet:     "0x1234567890abcdef1234567890abcdef12345678",
				Outcome:         "Yes",
				Price:           0.55,
				Size:            1.0,
				Side:            "BUY",
				Timestamp:       time.Now(),
				TransactionHash: "0xtxhash123",
			},
		}
		resp := api.APIResponse{
			Data:  mustMarshal(t, models.PaginatedResponse[models.PolymarketTrade]{Data: trades, Total: int64(len(trades))}),
			Total: int64(len(trades)),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := api.NewClient(
		api.WithBaseURL(server.URL),
		api.WithAPIKey("test-key"),
	)

	ctx := context.Background()
	trades, err := client.GetTrades(ctx, "0x1234567890abcdef1234567890abcdef12345678", "", "", "", "", "", 10, 0)

	if err != nil {
		t.Fatalf("GetTrades failed: %v", err)
	}

	if len(trades) != 1 {
		t.Fatalf("Expected 1 trade, got %d", len(trades))
	}
}