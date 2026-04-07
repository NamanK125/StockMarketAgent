.PHONY: build run test lint clean help

BUILD_DIR=./build
BINARY_NAME=stockbroker-agent
MAIN_PATH=./cmd/server

## build: Compile the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

## run: Build and run the server
run: build
	@echo "Running $(BINARY_NAME)..."
	@$(BUILD_DIR)/$(BINARY_NAME)

## test: Run all tests
test:
	@echo "Running tests..."
	@go test -v -cover ./...

## test-short: Run tests without verbose output
test-short:
	@go test ./...

## bench: Run benchmarks
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

## lint: Run linter
lint:
	@echo "Linting code..."
	@golangci-lint run ./... || true
	@go fmt ./...
	@go vet ./...

## mod-tidy: Clean up go.mod
mod-tidy:
	@echo "Tidying modules..."
	@go mod tidy

## mod-download: Download modules
mod-download:
	@echo "Downloading modules..."
	@go mod download

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
