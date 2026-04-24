.PHONY: all cli mcp clean test

# Default: build unified CLI executable named 'betbrain' (CLI + MCP unified)
all: cli

cli:
	go build -o betbrain .

mcp:
	@echo "MCP mode: run ./betbrain --mcp"
	@echo "Or pipe input: echo '{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\"}' | ./betbrain"

test:
	go test ./... -v

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -f betbrain betbrain-mcp coverage.out coverage.html
