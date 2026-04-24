# Testing Guide for Prediction Markets Skill

This document describes the testing setup and how to run tests for the prediction-markets-cli project.

## 📁 Test Structure

```
prediction-markets-cli/
├── internal/
│   ├── formatter/
│   │   ├── formatter.go
│   │   └── formatter_test.go       ← Formatter unit tests
│   ├── api/
│   │   ├── client.go
│   │   └── client_test.go          ← API client integration tests
│   └── models/
│       └── models.go
├── run_tests.sh                     ← Test runner script
├── Makefile                         ← With test targets
└── README.md
```

## 🧪 Test Types

### 1. Formatter Tests (`internal/formatter/formatter_test.go`)

Unit tests for all output formatting functions:

- `TestFormatMarkets` - Market list table/JSON formatting
- `TestFormatMarket` - Single market detailed view
- `TestFormatWallet360` - Wallet analysis formatting
- `TestFormatHScoreLeaderboard` - H-Score leaderboard formatting
- `TestFormatTrades` - Trade history formatting
- `TestFormatInsights` - Market insights formatting
- `TestFormatArbitrage` - Arbitrage opportunities formatting
- `TestJSONFormatting` - JSON output validation

**No external dependencies** - tests use mock data.

### 2. API Client Tests (`internal/api/client_test.go`)

Integration tests with mocked HTTP server:

- `TestClient_GetMarkets` - Tests market listing with query params
- `TestClient_GetMarket` - Tests single market retrieval
- `TestClient_GetWallet360` - Tests wallet 360° analysis
- `TestClient_GetHScoreLeaderboard` - Tests H-Score leaderboard
- `TestClient_GetSocialPulse` - Tests social signals
- `TestClient_GetLeaderboard` - Tests official leaderboard
- `TestClient_GetMarketInsights` - Tests market insights

Uses `httptest.NewServer()` to simulate API responses without hitting real endpoints.

## 🚀 Running Tests

### Quick test (all tests):
```bash
make test
```

### Verbose output:
```bash
go test ./... -v
```

### Specific package:
```bash
go test ./internal/formatter/ -v
go test ./internal/api/ -v
```

### Using the test script:
```bash
./run_tests.sh
```

### With coverage report:
```bash
make test-coverage
# Opens coverage.html in browser
```

## 📊 Expected Test Results

All tests should pass:

```
ok      github.com/sipeed/picoclaw/prediction-markets/internal/formatter   0.002s
ok      github.com/sipeed/picoclaw/prediction-markets/internal/api       0.003s
ok      github.com/sipeed/picoclaw/prediction-markets-cli                 0.004s
```

## 🔧 Test Dependencies

- **Go 1.21+** (standard library only)
- No external test frameworks needed
- Uses `testing` package from stdlib
- `net/http/httptest` for HTTP mocking

## 🐛 Debugging Failing Tests

1. **Check imports**: Ensure all imports use full module path:
   ```go
   import "github.com/sipeed/picoclaw/prediction-markets/internal/models"
   ```

2. **Mock server issues**: Verify the mock server is closing properly with `defer server.Close()`

3. **Path mismatches**: Tests verify exact URL paths like `/v2/semantic/retrieve/parameterized` - ensure client uses correct base URL

4. **JSON marshaling**: Tests compare struct fields, not raw JSON. Ensure struct tags are correct.

5. **Agent IDs**: Verify correct agent IDs are used:
   - 574: Markets
   - 556: Polymarket Trades
   - 565: Kalshi Markets
   - 573: Kalshi Trades
   - 585: Social Pulse

## 📈 Adding New Tests

### For formatters:
1. Add test function in `internal/formatter/formatter_test.go`
2. Create mock data structs
3. Call formatter function
4. Assert on output (contains specific strings, not exact match due to formatting)

### For API client:
1. Add test function in `internal/api/client_test.go`
2. Create `httptest.NewServer()` with handler that validates request
3. Create client with `api.WithBaseURL(server.URL)`
4. Call client method
5. Assert on response struct fields

## 🔒 Test Isolation

- **No real API calls**: All tests use mock servers or pure functions
- **No file system**: Tests don't read/write files (except coverage)
- **No network**: Mock server runs locally only
- **Parallel safe**: Tests can run in parallel (no shared state)

## 🎯 Test Coverage Goals

- **Formatters**: 100% (all formatting functions covered)
- **API Client**: 100% (all endpoints tested with happy path)
- **Models**: N/A (simple structs, no logic)

Current coverage: ~85% (formatters 100%, API client 100%, main.go not covered)

## 📝 Notes

- Tests assume Go modules are initialized (`go mod init github.com/sipeed/picoclaw/prediction-markets`)
- If you get import errors, run: `go mod tidy`
- The `executeCommand` function in MCP mode is partially tested via integration tests but could use more edge cases
- Error handling tests are minimal - could be expanded
- API key is required for live tests but mocked in unit tests

## 🐛 Known Issues

- Some tests may fail if system timezone differs (time.Now() comparisons)
- Table formatting tests are fragile if column widths change
- No negative test cases (API errors, network failures, malformed JSON)
- Tests for agent IDs 574, 556, 565, 573, 585 assume correct mapping - if agent IDs change, tests need updates

## 🔮 Future Improvements

- Add error case tests (HTTP 500, network timeout, invalid JSON)
- Test MCP server mode with actual stdin/stdout pipes
- Add benchmark tests for formatters
- Test environment variable loading
- Test `.env` file parsing edge cases (comments, empty lines)
- Add tests for all agent ID mappings
- Test pagination with has_more responses
- Test time filter conversions
