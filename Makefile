.PHONY: build run test test-integration clean help

BINARY_NAME=stockbroker-agent
BUILD_DIR=./build
DATA_DIR=./data
MAIN_PATH=./cmd/kernel

help:
	@echo "Available targets:"
	@echo "  make build              - Compile binary to ./build/$(BINARY_NAME)"
	@echo "  make run                - Run kernel with default config"
	@echo "  make run-debug          - Run kernel with DEBUG log level"
	@echo "  make test               - Run all unit tests"
	@echo "  make test-race          - Run tests with race detector"
	@echo "  make test-integration   - Run integration tests"
	@echo "  make clean              - Remove build artifacts and data files"
	@echo "  make help               - Show this help message"

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)"

run: build
	./$(BUILD_DIR)/$(BINARY_NAME) -config configs/kernel.yaml

run-debug: build
	./$(BUILD_DIR)/$(BINARY_NAME) -config configs/kernel.yaml -log-level DEBUG

test:
	go test ./...

test-race:
	go test -race ./...

test-integration:
	go test -v -tags=integration ./test/...

clean:
	rm -rf $(BUILD_DIR)
	rm -f $(DATA_DIR)/*.db
	rm -f $(DATA_DIR)/*.db-wal
	rm -f $(DATA_DIR)/*.db-shm
	@echo "Cleaned build artifacts"
