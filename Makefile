.PHONY: up down logs ps install demo demo-quick go-build go-test clean help

COMPOSE  := docker compose -f docker-compose.dev.yml
ORCH_DIR := services/orchestrator

# V1 Go targets (kernel)
BINARY_NAME := stockbroker-agent
BUILD_DIR   := ./build
MAIN_PATH   := ./cmd/kernel

# ── Infrastructure ────────────────────────────────────────────────────────────

up:
	@echo "Starting infrastructure..."
	$(COMPOSE) up -d
	@echo ""
	@echo "  Kafka:    localhost:9094"
	@echo "  Redis:    localhost:6379"
	@echo "  Postgres: localhost:5432  (smaios/smaios)"
	@echo "  Neo4j:    http://localhost:7474  (neo4j/smaios123)"
	@echo "  NATS:     localhost:4222"
	@echo "  MinIO:    http://localhost:9001  (smaios/smaios123)"

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

# ── Python environment ────────────────────────────────────────────────────────

install:
	pip install anthropic langgraph langchain-core yfinance pydantic redis \
	            psycopg2-binary rich python-dotenv pandas requests

# ── Demo sessions ─────────────────────────────────────────────────────────────
# Usage: make demo TICKER=NVDA QUERY="Analyze NVDA ahead of earnings"

TICKER ?= NVDA
QUERY  ?= Analyze $(TICKER) and give me a trade recommendation

serve:
	@test -f .env || cp .env.example .env
	cd $(ORCH_DIR) && /home/naman/.venv/bin/python server.py

demo:
	@test -f .env || cp .env.example .env
	cd $(ORCH_DIR) && /home/naman/.venv/bin/python -m smaios_orch.runner --tickers "$(TICKER)" --query "$(QUERY)"

demo-quick:
	@test -f .env || cp .env.example .env
	cd $(ORCH_DIR) && /home/naman/.venv/bin/python -m smaios_orch.runner --tickers "AAPL" --query "Should I hold AAPL going into next month?"

# ── V1 Go targets ─────────────────────────────────────────────────────────────

go-build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

go-test:
	go test ./...

clean:
	rm -rf $(BUILD_DIR)

help:
	@echo "Stock Market AI OS"
	@echo ""
	@echo "Infrastructure:"
	@echo "  make up              Start Docker services"
	@echo "  make down            Stop Docker services"
	@echo "  make logs            Tail logs"
	@echo ""
	@echo "Python / Agents:"
	@echo "  make install         Install Python deps"
	@echo "  make demo            Run agent session  (TICKER=, QUERY=)"
	@echo "  make demo-quick      Quick AAPL demo"
	@echo ""
	@echo "Examples:"
	@echo "  make demo TICKER=NVDA QUERY='Analyze NVDA ahead of earnings'"
	@echo "  make demo TICKER=TSLA,RIVN QUERY='Compare EV plays for a swing trade'"
