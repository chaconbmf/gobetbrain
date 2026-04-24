#!/bin/bash
# Script to fix the API test files to match the actual model types

cd /data/data/com.termux/files/home/.picoclaw/workspace/betbrain

# Fix TestClient_GetMarkets - replace models.Market with models.PolymarketMarket
sed -i 's/models\.Market{/models.PolymarketMarket{/g' internal/api/client_test.go
sed -i 's/\[models\.Market\]/[models.PolymymarketMarket]/g' internal/api/client_test.go

# Fix Volume field to Volume24h
sed -i 's/Volume:   50000\.00/Volume24h: 50000.00/g' internal/api/client_test.go
sed -i 's/Volume:   100000\.00/Volume24h: 100000.00/g' internal/api/client_test.go

# Fix Active field to Status
sed -i 's/Active:   true/Status:    "active"/g' internal/api/client_test.go

# Fix Wallet360 fields - remove non-existent fields
sed -i '/TotalPnL:/d' internal/api/client_test.go
sed -i '/ROI:/d' internal/api/client_test.go
sed -i '/HScore:/d' internal/api/client_test.go
sed -i '/WinRate:/d' internal/api/client_test.go
sed -i '/DaysActive:/d' internal/api/client_test.go
sed -i '/NumMarkets:/d' internal/api/client_test.go
sed -i '/NumTrades:/d' internal/api/client_test.go

# Fix Trade type
sed -i 's/models\.Trade{/models.PolymarketTrade{/g' internal/api/client_test.go
sed -i 's/\[models\.Trade\]/[models.PolymarketTrade]/g' internal/api/client_test.go

# Fix Trade fields
sed -i 's/ID:          "tx123"/TradeID:    "tx123"/g' internal/api/client_test.go
sed -i 's/MarketSlug:  "test-market"/MarketID:   "test-market"/g' internal/api/client_test.go
sed -i 's/Side:        "BUY"/Outcome:    "yes"/g' internal/api/client_test.go
sed -i 's/Side:        "BUY"/Outcome:    "yes"/g' internal/api/client_test.go
sed -i 's/USDValue:    100\.00/TotalCost: 100.00/g' internal/api/client_test.go
sed -i 's/Timestamp:   time\.Now()/CreatedAt:  time.Now()/g' internal/api/client_test.go

# Fix HScoreLeaderboardEntry fields
sed -i 's/ROI:        0\.05/HScoreChange: 0.05/g' internal/api/client_test.go
sed -i 's/Volume:     120000\.00/ActivityScore: 85.0/g' internal/api/client_test.go
sed -i 's/NumTrades:  250/EngagementCount: 250/g' internal/api/client_test.go
sed -i 's/WinRate:    0\.72/ReputationScore: 72.0/g' internal/api/client_test.go
sed -i '/IsBot:/d' internal/api/client_test.go

# Fix LeaderboardEntry - change PnL to TotalPnL
sed -i 's/PnL:     50000\.00/TotalPnL:     50000.00/g' internal/api/client_test.go

echo "Fixes applied. Check the file for correctness."