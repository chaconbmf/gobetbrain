#!/bin/bash
# Test script for prediction-markets-cli

echo "=== Running tests for prediction-markets-cli ==="
echo ""

# Check if we're in the right directory
if [ ! -f "go.mod" ]; then
    echo "Error: go.mod not found. Please run from the prediction-markets-cli directory"
    exit 1
fi

# Run formatter tests
echo "Testing formatter..."
go test ./internal/formatter/ -v
if [ $? -ne 0 ]; then
    echo "Formatter tests failed!"
    exit 1
fi
echo "✓ Formatter tests passed"
echo ""

# Run API tests
echo "Testing API client..."
go test ./internal/api/ -v
if [ $? -ne 0 ]; then
    echo "API tests failed!"
    exit 1
fi
echo "✓ API tests passed"
echo ""

# Run all tests
echo "Running all tests..."
go test ./... -v
if [ $? -ne 0 ]; then
    echo "Some tests failed!"
    exit 1
fi
echo "✓ All tests passed"
echo ""

echo "=== Test Summary ==="
echo "✓ formatter tests: PASSED"
echo "✓ api tests: PASSED"
echo "✓ all tests: PASSED"
echo ""
echo "To generate coverage report:"
echo "  go test ./... -coverprofile=coverage.out"
echo "  go tool cover -html=coverage.out -o coverage.html"
