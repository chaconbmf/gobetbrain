package formatter

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"betbrain/internal/models"
)

type Formatter struct {
	JSON bool
}

func NewFormatter(json bool) *Formatter {
	return &Formatter{JSON: json}
}

func (f *Formatter) Print(s string) {
	fmt.Println(s)
}

func (f *Formatter) PrintError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}

func (f *Formatter) FormatMarkets(markets []models.PolymarketMarket) string {
	if f.JSON {
		data, _ := json.MarshalIndent(markets, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	buf.WriteString("SLUG\tQUESTION\tCLOSED\tVOLUME\tEND DATE\n")
	buf.WriteString("---\t-------\t------\t------\t--------\n")
	for _, m := range markets {
		closedStr := "open"
		if m.Closed {
			closedStr = "closed"
		}
		fmt.Fprintf(&buf, "%s\t%s\t%s\t$%.2f\t%s\n",
			m.Slug,
			truncate(m.Question, 50),
			closedStr,
			m.VolumeTotal,
			m.EndDate.Format("2006-01-02"),
		)
	}
	return buf.String()
}

func (f *Formatter) FormatMarket(m *models.PolymarketMarket) string {
	if f.JSON {
		data, _ := json.MarshalIndent(m, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "Market: %s\n", m.Slug)
	fmt.Fprintf(&buf, "Question: %s\n", m.Question)
	fmt.Fprintf(&buf, "Condition ID: %s\n", m.ConditionID)
	fmt.Fprintf(&buf, "Event Slug: %s\n", m.EventSlug)
	fmt.Fprintf(&buf, "Status: %s\n", map[bool]string{true: "closed", false: "open"}[m.Closed])
	fmt.Fprintf(&buf, "Volume: $%.2f\n", m.VolumeTotal)
	fmt.Fprintf(&buf, "Start Date: %s\n", m.StartDate.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&buf, "End Date: %s\n", m.EndDate.Format("2006-01-02 15:04:05"))
	if m.CloseDate != nil {
		fmt.Fprintf(&buf, "Close Date: %s\n", m.CloseDate.Format("2006-01-02 15:04:05"))
	}
	fmt.Fprintf(&buf, "Side A: %s (%s)\n", m.SideAOutcome, m.SideATokenID)
	fmt.Fprintf(&buf, "Side B: %s (%s)\n", m.SideBOutcome, m.SideBTokenID)
	if m.WinningOutcome != "" {
		fmt.Fprintf(&buf, "Winning Outcome: %s\n", m.WinningOutcome)
	}
	return buf.String()
}

func (f *Formatter) FormatTrades(trades []models.PolymarketTrade) string {
	if f.JSON {
		data, _ := json.MarshalIndent(trades, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	buf.WriteString("TIME\tWALLET\tSIDE\tPRICE\tSIZE\tOUTCOME\tMARKET\n")
	buf.WriteString("----\t------\t----\t-----\t----\t-------\t------\n")
	for _, t := range trades {
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%.4f\t%.2f\t%s\t%s\n",
			t.Timestamp.Format("2006-01-02 15:04:05"),
			truncate(t.ProxyWallet, 10),
			t.Side,
			t.Price,
			t.Size,
			t.Outcome,
			truncate(t.Slug, 30),
		)
	}
	return buf.String()
}

func (f *Formatter) FormatWallet360(w *models.Wallet360) string {
	if f.JSON {
		data, _ := json.MarshalIndent(w, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "Wallet 360° Analysis: %s\n", w.ProxyWallet)
	fmt.Fprintf(&buf, strings.Repeat("=", 60) + "\n\n")
	
	// Basic Stats
	fmt.Fprintf(&buf, "📊 BASIC STATISTICS\n")
	fmt.Fprintf(&buf, "  Calculation Window: %d days\n", w.CalculationWindowDays)
	fmt.Fprintf(&buf, "  Date Range: %s to %s\n", w.DateRangeStart, w.DateRangeEnd)
	fmt.Fprintf(&buf, "  Days Active: %d\n", w.DaysActive)
	fmt.Fprintf(&buf, "  Last Active: %s\n", w.LastActive)
	fmt.Fprintf(&buf, "\n")
	
	// Trading Performance
	fmt.Fprintf(&buf, "💹 TRADING PERFORMANCE\n")
	fmt.Fprintf(&buf, "  Total Trades: %d (Winning: %d, Losing: %d)\n", w.TotalTrades, w.WinningTrades, w.LosingTrades)
	fmt.Fprintf(&buf, "  Win Rate: %.2f%%\n", w.WinRate*100)
	fmt.Fprintf(&buf, "  Win Rate (Last 30d): %.2f%%\n", w.WinRateLast30d*100)
	fmt.Fprintf(&buf, "  Total PnL: $%.2f\n", w.TotalPnL)
	fmt.Fprintf(&buf, "  Total Invested: $%.2f\n", w.TotalInvested)
	fmt.Fprintf(&buf, "  ROI: %.2f%%\n", w.ROI*100)
	fmt.Fprintf(&buf, "  Annualized Return: %.2f%%\n", w.AnnualizedReturn*100)
	fmt.Fprintf(&buf, "  Avg Position Size: $%.2f\n", w.AvgPositionSize)
	fmt.Fprintf(&buf, "  Best Trade: $%.2f\n", w.BestTrade)
	fmt.Fprintf(&buf, "  Worst Trade: $%.2f\n", w.WorstTrade)
	fmt.Fprintf(&buf, "\n")
	
	// Risk Metrics
	fmt.Fprintf(&buf, "⚠️ RISK METRICS\n")
	fmt.Fprintf(&buf, "  Sharpe Ratio: %.2f\n", w.SharpeRatio)
	fmt.Fprintf(&buf, "  Sortino Ratio: %.2f\n", w.SortinoRatio)
	fmt.Fprintf(&buf, "  Calmar Ratio: %.2f\n", w.CalmarRatio)
	fmt.Fprintf(&buf, "  Max Drawdown: %.2f%%\n", w.MaxDrawdown*100)
	fmt.Fprintf(&buf, "  Profit Factor: %.2f\n", w.ProfitFactor)
	fmt.Fprintf(&buf, "  Ulcer Index: %.2f\n", w.UlcerIndex)
	fmt.Fprintf(&buf, "  Gain/Pain Ratio: %.2f\n", w.GainToPainRatio)
	fmt.Fprintf(&buf, "  Drawdown Frequency: %.2f\n", w.DrawdownFrequency)
	fmt.Fprintf(&buf, "  Avg Recovery Time: %.1f days\n", w.RecoveryTimeAvg)
	fmt.Fprintf(&buf, "\n")
	
	// Market Analysis
	fmt.Fprintf(&buf, "📈 MARKET ANALYSIS\n")
	fmt.Fprintf(&buf, "  Markets Traded: %d\n", w.NumMarketsTraded)
	fmt.Fprintf(&buf, "  Dominant Market: %s (PnL: $%.2f)\n", w.DominantMarketID, w.DominantMarketPnL)
	fmt.Fprintf(&buf, "  Market Concentration: %.2f%%\n", w.MarketConcentrationRatio*100)
	fmt.Fprintf(&buf, "  Category Diversity Score: %.2f\n", w.CategoryDiversityScore)
	fmt.Fprintf(&buf, "  Single Market Dependence: %v\n", w.SingleMarketDependenceFlag)
	fmt.Fprintf(&buf, "\n")
	
	// Performance Trend
	fmt.Fprintf(&buf, "📉 PERFORMANCE TREND\n")
	fmt.Fprintf(&buf, "  Trend: %s\n", w.PerformanceTrend)
	if w.EdgeDecay != nil {
		fmt.Fprintf(&buf, "  Edge Decay: %.4f\n", *w.EdgeDecay)
	} else {
		fmt.Fprintf(&buf, "  Edge Decay: N/A\n")
	}
	fmt.Fprintf(&buf, "  Win Rate Z-Score: %.2f\n", w.WinRateZScore)
	fmt.Fprintf(&buf, "  Suspicious Win Rate: %v\n", w.SuspiciousWinRateFlag)
	fmt.Fprintf(&buf, "\n")
	
	// Timing Analysis
	fmt.Fprintf(&buf, "⏱️ TIMING ANALYSIS\n")
	fmt.Fprintf(&buf, "  Suspicious Timing Trades: %d / %d\n", w.SuspiciousTimingTrades, w.TotalTimedTrades)
	fmt.Fprintf(&buf, "  Timing Hit Rate: %.2f%%\n", w.TimingHitRate*100)
	fmt.Fprintf(&buf, "  Timing Z-Score: %.2f\n", w.TimingZScore)
	fmt.Fprintf(&buf, "  Timing Anomaly: %v\n", w.TimingAnomalyFlag)
	fmt.Fprintf(&buf, "  Perfect Entries: %d\n", w.PerfectEntryCount)
	fmt.Fprintf(&buf, "  Perfect Exits: %d\n", w.PerfectExitCount)
	fmt.Fprintf(&buf, "  Perfect Timing Score: %.2f\n", w.PerfectTimingScore)
	fmt.Fprintf(&buf, "  Perfect Timing Flag: %v\n", w.PerfectTimingFlag)
	fmt.Fprintf(&buf, "\n")
	
	// Position Sizing
	fmt.Fprintf(&buf, "💰 POSITION SIZING\n")
	fmt.Fprintf(&buf, "  Position Size StdDev: %.2f\n", w.StddevPositionSize)
	fmt.Fprintf(&buf, "  Coefficient of Variation: %.2f\n", w.CoefficientOfVariation)
	fmt.Fprintf(&buf, "  Position Size Volatility: %v\n", w.PositionSizeVolatilityFlag)
	fmt.Fprintf(&buf, "  Max Position %%: %.2f%%\n", w.MaxPositionPct*100)
	fmt.Fprintf(&buf, "  Position Size Consistency: %.2f\n", w.PositionSizeConsistency)
	fmt.Fprintf(&buf, "\n")
	
	// Sybil/Risk Detection
	fmt.Fprintf(&buf, "🚨 RISK DETECTION\n")
	fmt.Fprintf(&buf, "  Similar Wallets: %d\n", w.SimilarWalletsCount)
	fmt.Fprintf(&buf, "  Trade Timing Correlation: %.2f\n", w.TradeTimingCorrelationMax)
	fmt.Fprintf(&buf, "  Sybil Risk Score: %.2f\n", w.SybilRiskScore)
	fmt.Fprintf(&buf, "  Sybil Risk Flag: %v\n", w.SybilRiskFlag)
	fmt.Fprintf(&buf, "  Combined Risk Score: %.2f\n", w.CombinedRiskScore)
	fmt.Fprintf(&buf, "  Risk Level: %s\n", w.RiskLevel)
	if w.FlaggedMetrics != "" && w.FlaggedMetrics != "{}" {
		fmt.Fprintf(&buf, "  Flagged Metrics: %s\n", w.FlaggedMetrics)
	}
	fmt.Fprintf(&buf, "\n")
	
	// Equity Curve
	fmt.Fprintf(&buf, "📊 EQUITY CURVE\n")
	fmt.Fprintf(&buf, "  Curve Smoothness: %.2f\n", w.CurveSmoothness)
	fmt.Fprintf(&buf, "  Pattern: %s\n", w.EquityCurvePattern)
	fmt.Fprintf(&buf, "  Trade Size StdDev: %.2f\n", w.TradeSizeStdev)
	fmt.Fprintf(&buf, "  Statistical Confidence: %.2f%%\n", w.StatisticalConfidence*100)
	
	return buf.String()
}

func (f *Formatter) FormatLeaderboards(entries []models.LeaderboardEntry) string {
	if f.JSON {
		data, _ := json.MarshalIndent(entries, "", "  ")
		return string(data)
	}

	if len(entries) == 0 {
		return "No leaderboard entries found."
	}

	var buf strings.Builder
	buf.WriteString("RANK\tADDRESS\t\t\tTOTAL PnL\tROI\tWIN RATE\tSHARPE\tVOLUME\t\tMARKETS\tTRADES\n")
	buf.WriteString("----\t-------\t\t\t---------\t---\t--------\t------\t------\t\t-------\t------\n")
	for _, e := range entries {
		sharpe := "-"
		if e.SharpeRatio != nil {
			sharpe = *e.SharpeRatio
		}
		addr := e.Address
		if len(addr) > 18 {
			addr = addr[:10] + "..." + addr[len(addr)-6:]
		}
		fmt.Fprintf(&buf, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\n",
			e.Rank,
			addr,
			e.TotalPnL,
			e.ROI,
			e.WinRate,
			sharpe,
			e.TotalVolume,
			e.MarketsTraded,
			e.TotalTrades,
		)
	}
	return buf.String()
}

func (f *Formatter) FormatHeisenbergLeaderboard(entries []models.HeisenbergLeaderboardEntry) string {
	if f.JSON {
		data, _ := json.MarshalIndent(entries, "", "  ")
		return string(data)
	}

	if len(entries) == 0 {
		return "No Heisenberg Leaderboard entries found."
	}

	var buf strings.Builder
	buf.WriteString("RANK\tWALLET\t\tTIER\t\tH-SCORE\tROI 15D\tWIN RATE\tSHARPE\tTRADES\tMARKETS\tPnL 15D\t\tVOLUME 15D\tTRAJECTORY\n")
	buf.WriteString("----\t------\t\t----\t\t-------\t-------\t--------\t------\t------\t-------\t-------\t\t----------\t----------\n")
	for _, e := range entries {
		sharpe := "-"
		if e.SharpeRatio15d != nil {
			sharpe = *e.SharpeRatio15d
		}
		wallet := e.Wallet
		if len(wallet) > 14 {
			wallet = wallet[:8] + "..." + wallet[len(wallet)-4:]
		}
		fmt.Fprintf(&buf, "%d\t%s\t%s\t%s\t%s\t%s\t\t%s\t%d\t%d\t%s\t\t%s\t%s\n",
			e.LeaderboardRank,
			wallet,
			e.Tier,
			e.HScore,
			e.ROIPct15d,
			e.WinRatePct15d,
			sharpe,
			e.TotalTrades15d,
			e.MarketsTraded15d,
			e.TotalPnL15d,
			e.TotalVolume15d,
			e.Trajectory,
		)
	}
	return buf.String()
}

func (f *Formatter) FormatPnLLeaderboard(entries []models.PnLLeaderboardEntry) string {
	if f.JSON {
		data, _ := json.MarshalIndent(entries, "", "  ")
		return string(data)
	}

	if len(entries) == 0 {
		return "No PnL Leaderboard entries found."
	}

	var buf strings.Builder
	buf.WriteString("RANK\tWALLET\t\tTIER\t\tPnL 15D\t\tROI 15D\tWIN RATE\tSHARPE\tTRADES\tMARKETS\tVOLUME 15D\tTRAJECTORY\n")
	buf.WriteString("----\t------\t\t----\t\t-------\t\t-------\t--------\t------\t------\t-------\t----------\t----------\n")
	for _, e := range entries {
		sharpe := "-"
		if e.SharpeRatio15d != nil {
			sharpe = *e.SharpeRatio15d
		}
		wallet := e.Wallet
		if len(wallet) > 14 {
			wallet = wallet[:8] + "..." + wallet[len(wallet)-4:]
		}
		fmt.Fprintf(&buf, "%d\t%s\t%s\t%s\t\t%s\t%s\t\t%s\t%d\t%d\t%s\t%s\n",
			e.LeaderboardRank,
			wallet,
			e.Tier,
			e.TotalPnL15d,
			e.ROIPct15d,
			e.WinRatePct15d,
			sharpe,
			e.TotalTrades15d,
			e.MarketsTraded15d,
			e.TotalVolume15d,
			e.Trajectory,
		)
	}
	return buf.String()
}

func (f *Formatter) FormatOrderbookP(entries []models.OrderbookSnapshot) string {
	if f.JSON {
		data, _ := json.MarshalIndent(entries, "", "  ")
		return string(data)
	}

	if len(entries) == 0 {
		return "No orderbook data found."
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "Orderbook Snapshots (%d entries):\n", len(entries))
	buf.WriteString(strings.Repeat("=", 80) + "\n")

	for i, e := range entries {
		fmt.Fprintf(&buf, "\nSnapshot %d: %s\n", i+1, e.Timestamp)
		fmt.Fprintf(&buf, "Token ID: %s\n", truncate(e.TokenID, 20))
		buf.WriteString(strings.Repeat("-", 60) + "\n")

		// Parse and display asks
		var asks []models.OrderbookLevel
		if e.Asks != "" {
			json.Unmarshal([]byte(e.Asks), &asks)
		}
		fmt.Fprintf(&buf, "ASKS (%d levels):\n", len(asks))
		fmt.Fprintf(&buf, "  %-10s | %s\n", "PRICE", "SIZE")
		fmt.Fprintf(&buf, "  %s | %s\n", strings.Repeat("-", 10), strings.Repeat("-", 10))
		for _, a := range asks {
			fmt.Fprintf(&buf, "  %-10s | %s\n", a.Price, a.Size)
		}

		// Parse and display bids
		var bids []models.OrderbookLevel
		if e.Bids != "" {
			json.Unmarshal([]byte(e.Bids), &bids)
		}
		fmt.Fprintf(&buf, "\nBIDS (%d levels):\n", len(bids))
		fmt.Fprintf(&buf, "  %-10s | %s\n", "PRICE", "SIZE")
		fmt.Fprintf(&buf, "  %s | %s\n", strings.Repeat("-", 10), strings.Repeat("-", 10))
		for _, b := range bids {
			fmt.Fprintf(&buf, "  %-10s | %s\n", b.Price, b.Size)
		}

		buf.WriteString(strings.Repeat("-", 60) + "\n")
	}

	return buf.String()
}

func (f *Formatter) FormatInsights(insights []models.MarketInsights) string {
	if f.JSON {
		data, _ := json.MarshalIndent(insights, "", "  ")
		return string(data)
	}

	if len(insights) == 0 {
		return "No market insights found."
	}

	var buf strings.Builder
	buf.WriteString("MARKET INSIGHTS\n")
	buf.WriteString(strings.Repeat("=", 60) + "\n")
	for _, insight := range insights {
		fmt.Fprintf(&buf, "Market: %s\n", insight.MarketID)
		fmt.Fprintf(&buf, "Question: %s\n", insight.Question)
		fmt.Fprintf(&buf, "Current Price: %.1f%%\n", insight.CurrentPrice*100)
		fmt.Fprintf(&buf, "24h Volume: $%.2f\n", insight.Volume24h)
		fmt.Fprintf(&buf, "Liquidity: $%.2f\n", insight.Liquidity)
		fmt.Fprintf(&buf, "Sentiment Score: %.2f\n", insight.SentimentScore)
		fmt.Fprintf(&buf, "Volatility Index: %.2f\n", insight.VolatilityIndex)
		fmt.Fprintf(&buf, "Momentum: %.2f\n", insight.Momentum)
		fmt.Fprintf(&buf, "Trend: %s\n", insight.TrendDirection)
		fmt.Fprintf(&buf, "Signal Strength: %.2f\n", insight.SignalStrength)
		fmt.Fprintf(&buf, "AI Prediction: %.1f%%\n", insight.PredictedOdds*100)
		fmt.Fprintf(&buf, "Confidence: ±%.1f%%\n", insight.ConfidenceInterval*100)
		fmt.Fprintf(&buf, "Last Updated: %s\n", insight.LastUpdated.Format("2006-01-02 15:04:05"))
		buf.WriteString(strings.Repeat("-", 60) + "\n")
	}
	return buf.String()
}

func (f *Formatter) FormatCandlesticks(candles []models.Candlestick) string {
	if f.JSON {
		data, _ := json.MarshalIndent(candles, "", "  ")
		return string(data)
	}

	if len(candles) == 0 {
		return "No candlestick data found for the given parameters."
	}

	var buf strings.Builder
	buf.WriteString("TIME\tOPEN\tHIGH\tLOW\tCLOSE\tMEAN\tVOLUME\tTRADES\n")
	buf.WriteString("----\t----\t----\t---\t-----\t----\t------\t------\n")
	for _, c := range candles {
		mean := c.Mean
		if mean == "" {
			mean = "-"
		}
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
			c.CandleTime,
			c.Open, c.High, c.Low, c.Close, mean, c.Volume, c.TradeCount,
		)
	}
	return buf.String()
}

func (f *Formatter) FormatMarket360(markets []models.Market360) string {
	if f.JSON {
		data, _ := json.MarshalIndent(markets, "", "  ")
		return string(data)
	}

	if len(markets) == 0 {
		return "No market 360 data found."
	}

	var buf strings.Builder
	buf.WriteString("QUESTION\t\t\tVOLUME 24H\tVOLUME 7D\tLIQ %\tTIER\tTREND\t\tWHALE %\tTRADERS 7D\tACTIVE\n")
	buf.WriteString("-------\t\t\t------------\t-----------\t-----\t----\t-----\t\t-------\t-----------\t------\n")
	for _, m := range markets {
		q := truncate(m.Question, 40)
		whale := m.Top1WalletPct
		if m.WhaleControlFlag {
			whale = whale + " ⚠️"
		}
		active := "YES"
		if m.MarketClosed {
			active = "NO"
		}
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%s\t%s\t\t%s\t%d\t\t%s\n",
			q,
			m.CurrentVolume24h,
			m.CurrentVolume7d,
			m.LiquidityPercentile,
			m.LiquidityTier,
			m.VolumeTrend,
			whale,
			m.UniqueTraders7d,
			active,
		)
	}
	return buf.String()
}

func (f *Formatter) FormatArbitrage(opps []models.ArbitrageOpportunity) string {
	if f.JSON {
		data, _ := json.MarshalIndent(opps, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	buf.WriteString("MARKET\tPOLYMARKET%\tKALSHI%\tDIFF\n")
	buf.WriteString("------\t------------\t-------\t----\n")
	for _, o := range opps {
		fmt.Fprintf(&buf, "%s\t%.1f%%\t%.1f%%\t%.1f%%\n",
			truncate(o.MarketQuestion, 40),
			o.PolymarketYes*100,
			o.KalshiYes*100,
			o.Difference*100,
		)
	}
	return buf.String()
}

func (f *Formatter) FormatKalshiMarkets(markets []models.KalshiMarket) string {
	if f.JSON {
		data, _ := json.MarshalIndent(markets, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	buf.WriteString("TICKER\tTITLE\tSTATUS\tPRICE\tVOLUME\t24H VOL\tCLOSE TIME\n")
	buf.WriteString("------\t-----\t------\t-----\t------\t-------\t-----------\n")
	for _, m := range markets {
		statusStr := strings.ToUpper(m.Status)
		pricePct := float64(m.LastPrice) / 100.0
		buf.WriteString(fmt.Sprintf("%s\t%s\t%s\t%.2f%%\t%d\t%d\t%s\n",
			m.Ticker,
			truncate(m.Title, 50),
			statusStr,
			pricePct*100,
			m.Volume,
			m.Volume24h,
			m.CloseTime.Format("2006-01-02"),
		))
	}
	return buf.String()
}

func (f *Formatter) FormatSocialSignals(signals []models.SocialSignal, hoursBack string) string {
	if f.JSON {
		data, _ := json.MarshalIndent(signals, "", "  ")
		return string(data)
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "Social Signals (last %s hours):\n", hoursBack)
	fmt.Fprintln(&buf, strings.Repeat("=", 60))
	for _, s := range signals {
		fmt.Fprintf(&buf, "[%s] @%s (engagement: %d)\n  %s\n",
			s.CreatedAt.Format("15:04"),
			s.Author,
			s.Engagement,
			s.Content,
		)
		fmt.Fprintln(&buf, strings.Repeat("-", 60))
	}
	return buf.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
