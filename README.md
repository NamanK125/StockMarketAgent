# StockBroker AI Agent

An autonomous trading system that takes trading theses, validates them through a deterministic pipeline, executes bracket orders, monitors positions with trailing stops, and exits mechanically—all with perfect loss discipline and zero human intervention.

**Status**: Step 5 In Progress (Manual Trade Flow) — Phase 2 (Core Agents) 75% complete

**Principle**: Every step produces a testable, working system. Nothing is added until the previous step runs with zero bugs on real paper trades.

## What This System Does

1. **Accepts trading theses** via REST API or TradingView webhooks
2. **Validates theses** through a deterministic 12-check pipeline (symbol validity, entry zone, position sizing, friction, sector caps, correlation)
3. **Sizes positions** mechanically (1% risk per trade, max 20% per position)
4. **Executes bracket orders** via broker API (Alpaca or Kite) with entry + stop-loss + take-profit in one atomic call
5. **Monitors positions** with a background goroutine that tracks trailing stops and max profit
6. **Exits mechanically** when price hits stop-loss, trailing stop level, or take-profit—no LLM decision required
7. **Protects the portfolio** with a circuit breaker that downsizes or halts trading during drawdowns
8. **Survives crashes** via persistent SQLite ledger and automatic reconciliation on restart
9. **Reasons about trades** via Claude (Brain) integration to enrich signals with fundamentals and sentiment
10. **Learns from history** via XGBoost alpha model that predicts thesis win probability

## Architecture

- **Ledger** (`internal/ledger/`): SQLite-backed OrderIntent lifecycle tracker (persistent across crashes)
- **Eyes** (`internal/eyes/`): Background goroutine that monitors all open positions, fires exits autonomously
- **Hands** (`internal/hands/`): Validation pipeline with 12 deterministic gates before trade execution
- **Broker Client** (`internal/broker/`): Alpaca or Kite API wrapper with bracket order support and WebSocket price feed
- **Position Sizer** (`internal/sizer/`): Deterministic formula: `qty = floor((equity × 0.01) / (entry - stop_loss))`
- **Brain** (`internal/brain/`): Claude integration for thesis enrichment (step 9+)
- **Circuit Breaker** (`internal/circuit/`): Portfolio protection that escalates to CAUTIOUS/DEFENSIVE/LOCKDOWN based on drawdown
- **Alpha Model** (`ml/alpha_model.py`): XGBoost classifier for thesis win probability (step 13+)

## Quick Start (Current: Step 5)

### Prerequisites
- Go 1.25+
- Alpaca or Zerodha Kite API keys with sandbox access
  - `ALPACA_API_KEY` and `ALPACA_SECRET_KEY` (recommended for US)
  - `KITE_API_KEY` (for India)
- `ANTHROPIC_API_KEY` for Claude (Brain integration, step 9+)
- SQLite (built into Go, no external dependency)

### Installation & Build

```bash
cd /Users/mihup/Desktop/StockMarketTool

# Install dependencies
go mod download

# Build the project
make build

# Or run directly with hot reload
make run
```

### Start the Server

```bash
# Configure broker and server settings
# Edit configs/config.yaml

# Run the server
./build/stockbroker-agent

# Server will start on http://127.0.0.1:8080
```

### Submit a Trading Thesis

```bash
# Example: Post a thesis for AAPL pullback
curl -X POST http://localhost:8080/thesis \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "AAPL",
    "direction": "LONG",
    "entry_zone_lower": 185.00,
    "entry_zone_upper": 187.00,
    "stop_loss": 181.00,
    "take_profit": 196.00,
    "trailing_stop_pct": 0.03,
    "thesis_type": "PULLBACK",
    "conviction": 70,
    "expiry_hours": 24
  }'

# Response: {"status": "CREATED", "intent_id": "uuid", "position_value": 142500, "message": "Order placed"}
```

### Core API Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/health` | GET | System health check |
| `/thesis` | POST | Submit a trading thesis |
| `/ledger` | GET | View all intents (CREATED, SUBMITTED, FILLED, MONITORING, etc.) |
| `/positions` | GET | View open positions |
| `/circuit` | GET | View circuit breaker status (NORMAL, CAUTIOUS, DEFENSIVE, LOCKDOWN) |

### Monitor a Position

```bash
# Watch the Eyes monitor your position in real-time
# The Eyes automatically:
# - Updates trailing stop as price rises
# - Fires exit order when stop-loss is hit
# - Fires exit order when take-profit is hit
# - Fires exit order when trailing stop is triggered

tail -f /var/log/stockbroker-agent.log
```

## Project Structure

```
stockbroker-agent/
├── cmd/server/main.go               # Entry point, starts Eyes + API server
├── internal/
│   ├── ledger/                      # SQLite OrderIntent ledger
│   │   ├── types.go                 # OrderIntent struct, status enums
│   │   ├── sqlite.go                # CRUD operations (CreateIntent, UpdateStatus, GetOpenPositions)
│   │   └── migration.go             # Schema management
│   ├── eyes/                        # Position monitoring goroutine
│   │   ├── monitor.go               # Core loop (tick every 5s, check stops/TP/trailing)
│   │   ├── reconciler.go            # Crash recovery (match ledger to broker positions)
│   │   └── types.go
│   ├── hands/                       # Thesis validation pipeline (12 gates)
│   │   ├── validator.go             # Orchestrates all 12 checks
│   │   ├── symbol_master.go         # Symbol validity, sector, market cap
│   │   ├── friction_gate.go         # Brokerage + taxes + slippage
│   │   ├── sector_cap.go            # Sector exposure limits
│   │   ├── correlation_guard.go     # Pairwise correlation detection
│   │   └── types.go
│   ├── sizer/                       # Position sizing
│   │   └── position_size.go         # Deterministic: qty = (equity×0.01)/(entry-stop)
│   ├── broker/                      # Alpaca/Kite API client
│   │   ├── alpaca.go                # Alpaca implementation
│   │   ├── kite.go                  # Zerodha Kite implementation
│   │   ├── types.go                 # Order, Position structs
│   │   └── websocket.go             # Price feed listener
│   ├── circuit/                     # Portfolio circuit breaker
│   │   ├── breaker.go               # Risk mode escalation (NORMAL→CAUTIOUS→DEFENSIVE→LOCKDOWN)
│   │   └── types.go
│   ├── brain/                       # Claude integration (step 9+)
│   │   ├── claude.go                # ReAct executor with tool-use
│   │   ├── tools.go                 # FMP API tool wrappers
│   │   └── types.go
│   ├── config/                      # YAML configuration
│   │   └── config.go
│   └── log/                         # Structured logging
│       └── logger.go
├── api/rest/                        # HTTP REST API
│   ├── server.go                    # Server setup
│   ├── handlers.go                  # /health, /thesis, /ledger, /positions, /circuit endpoints
│   └── types.go
├── ml/
│   ├── alpha_model.py               # XGBoost thesis win probability (step 13+)
│   ├── regime_classifier.py         # Regime detection (step 14+)
│   └── requirements.txt
├── configs/
│   ├── config.yaml                  # Main configuration
│   └── symbol_master.csv            # NSE/BSE/Alpaca symbol list (downloaded at startup)
├── db/
│   ├── migrations/                  # SQLite schema
│   └── stockbroker.db               # SQLite database (auto-created on first run)
├── Makefile
├── go.mod / go.sum
└── README.md
```

## Configuration

Edit `configs/config.yaml` to:
- Set LLM provider (claude, openai, or gemini)
- Set API keys (or use environment variables)
- Configure market data providers (Alpaca, Kite, mock)
- Enable/disable agents and tools
- Customize agent system prompts

Example:
```yaml
llm:
  provider: "claude"
  api_key_env: "ANTHROPIC_API_KEY"
  model: "claude-3-5-sonnet-20241022"

server:
  host: "127.0.0.1"
  port: 8080
```

## Step-by-Step Progress

### ✅ Step 0: Project Setup
- [x] Go project scaffold with directory structure
- [x] Health check endpoint (`GET /health`)
- [x] Config loader (YAML with env var support)
- [x] Structured logging with request IDs
- **Status**: COMPLETE ✅

### ✅ Step 1: The Ledger
- [x] SQLite schema for OrderIntent lifecycle
- [x] CRUD operations: CreateIntent, UpdateStatus, UpdateFill, GetOpenPositions
- [x] Position states: CREATED → SUBMITTED → FILLED → MONITORING → EXIT_TRIGGERED → CLOSED
- [x] Crash recovery: database survives restarts
- **Status**: COMPLETE ✅

### ✅ Step 2: Position Sizer
- [x] Deterministic formula: `qty = floor((equity × 0.01) / (entry - stop))`
- [x] Hard constraints: qty × entry ≤ 20% of equity, qty ≥ 1
- [x] Tested against edge cases (insufficient capital, invalid stop-loss)
- **Status**: COMPLETE ✅

### ✅ Step 3: Broker API Client
- [x] Alpaca API integration (paper trading)
- [x] Bracket order support (entry + stop-loss + take-profit atomic)
- [x] Order status polling
- [x] WebSocket price feed (live quote cache)
- [x] Idempotency via client_order_id
- **Status**: COMPLETE ✅

### ✅ Step 4: The Eyes
- [x] Background goroutine monitoring all MONITORING positions
- [x] Trailing stop calculation and update
- [x] Stop-loss and take-profit exit triggering
- [x] Automatic reconciliation on restart (match ledger to broker)
- [x] 5-second monitoring tick
- **Status**: COMPLETE ✅

### 🔄 Step 5: Manual Trade Flow (End-to-End)
- [x] `POST /thesis` endpoint accepting JSON theses
- [x] Basic validation (symbol, expiry, entry zone)
- [x] Position sizing via Step 2
- [x] Order placement via broker client
- [x] Ledger update to SUBMITTED
- [x] Eyes picks up on next tick when position fills
- [ ] CLI/dashboard for submitting theses
- [ ] Testing: 20+ paper trades with zero bugs
- **Status**: IN PROGRESS (Core logic done, collecting trade data)

### 🔄 Step 6: TradingView Webhook Integration (Future)
- [ ] `POST /webhook/{secret_token}` endpoint
- [ ] HMAC token validation
- [ ] TradingView JSON → Thesis struct parsing
- [ ] Pine Script alert conditions (RSI, 200-DMA bounce, breakout)
- [ ] Webhook staging queue (200ms delay between orders)
- **Status**: PLANNED (start after Step 5 checkpoint)

### 🔄 Step 7: Safety Gates (Future)
- [ ] 7a: Symbol Master (NSE/BSE/Alpaca symbol list)
- [ ] 7b: Friction Gate (brokerage + STT + GST + slippage)
- [ ] 7c: Sector Cap (max 40% sector exposure)
- **Status**: PLANNED (start after Step 5 checkpoint)

### ⏳ Step 8-14: Advanced Features (Phases 2+)
- [ ] Step 8: Portfolio Circuit Breaker (drawdown escalation)
- [ ] Step 9: Brain (Claude integration for thesis enrichment)
- [ ] Step 10: Conviction Scoring and Alpha Decay
- [ ] Step 11: Friction Gate and Edge Estimation
- [ ] Step 12: Correlation Guard
- [ ] Step 13: Alpha Model (XGBoost)
- [ ] Step 14: Regime Classifier
- **Status**: BLOCKED (waiting for Step 5 checkpoint)

## Development & Testing

### Run Tests
```bash
# Unit tests for all packages
make test

# Integration tests (requires Alpaca paper trading account)
make test-integration

# Load test (simulate 10 concurrent theses)
make load-test
```

### Build & Run with Hot Reload
```bash
# Watch for changes and rebuild
make watch

# Or manual build + run
make build
./build/stockbroker-agent
```

### Verify Core Components

```bash
# 1. Test ledger persistence
curl -X POST http://localhost:8080/thesis \
  -H "Content-Type: application/json" \
  -d '{"symbol":"AAPL","direction":"LONG",...}'

# Kill server, restart
pkill stockbroker-agent
./build/stockbroker-agent

# 2. Verify position reappears in ledger
curl http://localhost:8080/ledger | jq '.intents[] | select(.status=="MONITORING")'

# 3. Watch Eyes monitor the position
tail -f logs/eyes.log

# 4. Trigger an exit (set price to stop-loss)
# Eyes will fire exit order within 5 seconds
curl http://localhost:8080/ledger | jq '.intents[] | select(.status=="EXIT_TRIGGERED")'
```

### Debug Logging
```bash
# Enable debug logging for specific component
STOCK_LOG_LEVEL=debug STOCK_LOG_COMPONENT=eyes ./build/stockbroker-agent

# Available components: ledger, eyes, hands, broker, circuit, sizer, api
```

## 🚦 Checkpoints: When to Proceed

### ✅ CHECKPOINT 1: Manual Trading Works
**Status**: IN PROGRESS

**Criteria**:
- System places orders via Alpaca/Kite
- Eyes monitors positions and fires exits
- 20+ paper trades executed with zero system bugs
- All exits (stop-loss, trailing stop, take-profit) fire correctly

**Blockers**: None. Ready to collect trade data.

### ✅ CHECKPOINT 2: Autonomous Trading Ready
**Status**: BLOCKED (waiting for Checkpoint 1)

**Criteria**:
- TradingView webhooks create theses automatically
- All 12 validation gates implemented and tested
- 50+ paper trades with >55% win rate
- Safety gates calibrated (no false positives/negatives)
- Circuit breaker tested in simulated drawdown

**Do NOT proceed to Step 9 (Brain) until this is met.**

### ✅ CHECKPOINT 3: Full System Profitable
**Status**: BLOCKED (waiting for Checkpoint 2)

**Criteria**:
- 100+ paper trades with cumulative profit
- ML alpha model trained and validated
- Regime classifier deployed and tested
- System adapts to market conditions (bull/bear/sideways)

**Do NOT proceed to live trading until this is met.**

## Configuration

### Broker Setup
Edit `configs/config.yaml`:

```yaml
broker:
  provider: "alpaca"  # or "kite"
  api_key: "${ALPACA_API_KEY}"
  secret_key: "${ALPACA_SECRET_KEY}"
  sandbox: true       # Paper trading enabled

server:
  host: "127.0.0.1"
  port: 8080
```

### Key Parameters

| Parameter | Default | Purpose |
|-----------|---------|---------|
| `risk_per_trade` | 1% | Max loss if stopped out |
| `position_max_pct` | 20% | Max position size as % of equity |
| `sector_cap_pct` | 40% | Max sector concentration |
| `friction_threshold` | 0.5% | Max round-trip cost |
| `correlation_threshold` | 0.75 | Pairwise correlation limit |
| `conviction_threshold` | 55 | Min conviction to trade |
| `trailing_stop_pct` | 3% | Default trailing stop |

## Important Rules

### The One Rule
**Do not start Step N+1 until Step N runs with zero bugs on real (paper) trades.**

This is non-negotiable. A 5-component system where each is 99.9% reliable fails 0.5% of the time. A 25-component system where each is 95% reliable fails 72% of the time.

### Trade Discipline
1. Every trade risks exactly 1% of account equity (no exceptions)
2. Position size is deterministic, never negotiable
3. Exits are mechanical (Eyes manages all)
4. No manual overrides during MONITORING state
5. Circuit breaker triggers automatically (no warning period)

### Testing Protocol
- Always test on paper trading first (at minimum 2 weeks, 20+ trades)
- Verify every component in isolation before integration
- Simulate crash recovery: kill server with open positions, restart, verify reconciliation
- Test all edge cases: symbol not found, insufficient buying power, connection timeout, etc.

## Key Design Patterns

### Ledger-Driven Position Lifecycle
Every position flows through explicit states in SQLite:
```
CREATED (validated) → SUBMITTED (order sent) → FILLED (broker confirmed)
→ MONITORING (Eyes watching) → EXIT_TRIGGERED (exit order sent) → CLOSED
```

No position is monitored unless it's explicitly in MONITORING state. No position can transition backward. This ensures no zombie positions.

### Deterministic Position Sizing
Formula: `qty = floor((equity × risk_pct) / (entry_price - stop_loss_price))`

**Non-negotiable constraints**:
- qty × entry_price ≤ max_position_pct × equity (hard cap)
- qty ≥ 1 (minimum trade unit)
- Excess capacity never increases position size (disciplined approach)

### Autonomous Eyes Loop
Runs independently every 5 seconds:
```
For each MONITORING position:
  1. Fetch current price from WebSocket cache
  2. Update highest_since_entry and trailing_stop_level
  3. Check stop_loss, take_profit, trailing_stop triggers
  4. If triggered: place exit order, mark EXIT_TRIGGERED
  5. If exit order fills: mark CLOSED, calculate P&L
```

No LLM involved. No manual override possible once FILLED.

### Deterministic Validation Pipeline
12 gates executed sequentially, all-or-nothing:
```
1. Symbol valid?
2. Expiry not exceeded?
3. Current price in entry zone?
4. Position size calculated?
5. Position size fits capital?
6. Friction < threshold?
7. Sector exposure < cap?
8. Pairwise correlation < limit?
9. Buying power available?
10. Circuit breaker allows?
11. Conviction >= threshold?
12. Edge > 2× friction? (step 11+)
```

If any gate fails, thesis rejected. No partial trades.

### Portfolio Circuit Breaker
Escalation thresholds (daily drawdown from peak):
- NORMAL: < 3%
- CAUTIOUS: 3-5% (position size -25%)
- DEFENSIVE: 5-8% (position size -50%)
- LOCKDOWN: > 8% (no new trades)

Hysteresis prevents thrashing: recovery thresholds are 1% below escalation thresholds.

## Philosophy: The Thesis-to-Exit Loop

This system is built on a simple principle: **every trade must exit mechanically**.

The human (you) brings two things to the table:
1. **Theses**: Your analysis, conviction, and risk tolerance encoded as a structured trade idea
2. **System tuning**: Thresholds for risk, conviction, and drawdowns based on empirical data

The system brings two things:
1. **Discipline**: Every trade risks 1%, positions are sized deterministically, exits fire automatically
2. **Learning**: Data from paper trading feeds into calibration, then into the alpha model

The LLM (Claude, step 9+) is purely advisory: it enriches your theses with fundamentals and sentiment, but it **never** makes the final execution decision. The Eyes makes that decision mechanically based on price.

This is intentional. In live trading, you want **zero surprise exits**. You know exactly why your position is being closed: because price hit your stop or your trailing stop level or your take-profit. You see the exact limit order placed at the exact price. There's no hidden "Claude decided to panic sell" in your trade log.

## Future Steps (After Checkpoint 3)

| Step | Feature | When |
|------|---------|------|
| 15 | HMM regime classifier | After simple regime proves signal value |
| 16 | FinBERT sentiment for Indian news | If FMP coverage gaps exist |
| 17 | Factor exposure guard (beta, quality, size) | After correlation guard catches real issues |
| 18 | Adaptive trailing stops (ATR-based) | After 100+ trades show fixed % suboptimal |
| 19 | Trade journal dashboard | After meaningful trade history |
| 20 | **LIVE TRADING** (small capital) | Only after 200+ paper trades, net profitable, all gates calibrated |

## Documentation

- **`vision.md`**: The complete step-by-step development plan (14+ steps)
- **`plan.md`**: System architecture and design decisions
- **`progress.md`**: Phase tracking and detailed task checklists
- **`CONTRIBUTING.md`** (future): Code style, testing, PR process

## Support & Debugging

**Q: System won't start**
```bash
# Check Go version
go version
# Should be 1.25 or later

# Check dependencies
go mod tidy

# Verify config exists
ls -la configs/config.yaml

# Check logs
tail -f logs/startup.log
```

**Q: Orders aren't executing**
```bash
# Verify Alpaca/Kite connection
curl -H "Authorization: Bearer $ALPACA_API_KEY" \
  "https://paper-api.alpaca.markets/v2/account"

# Check order placement logs
grep "PlaceBracketOrder" logs/*.log

# Verify buying power > position value
curl http://localhost:8080/positions | jq '.buying_power'
```

**Q: Eyes isn't exiting positions**
```bash
# Check Eyes is running (should see monitoring logs every 5s)
grep "Eyes tick" logs/eyes.log | tail -10

# Verify position is in MONITORING state
curl http://localhost:8080/ledger | jq '.intents[] | select(.status=="MONITORING")'

# Check price feed is updating
curl http://localhost:8080/positions | jq '.price_cache["AAPL"]'
```

**Q: Circuit breaker keeps triggering**
```bash
# Check current drawdown
curl http://localhost:8080/circuit | jq '.daily_drawdown_pct'

# Review your conviction calibration—are you trading too aggressive?
# Lower conviction threshold or increase risk_per_trade buffer if needed
```

## License & Author

**Internal Project** — Mihup Technologies

**Author**: Naman Kothari

**Last Updated**: 2026-03-30 (Checkpoint 1 in progress)

**Next Review**: When Checkpoint 1 is complete (20+ paper trades, zero bugs)
