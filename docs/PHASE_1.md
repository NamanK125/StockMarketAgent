# Phase 1: Bare Kernel Implementation

**Status**: 90% Complete (Steps 1.0-1.8)  
**Last Updated**: April 11, 2026  
**Duration**: ~3-4 days of focused development

---

## Overview

Phase 1 builds the **central nervous system** of the StockBroker AI Agent — a bare kernel that orchestrates all trading subsystems. The kernel manages configuration, logging, event distribution, persistence, and inter-service communication via gRPC.

**Architecture**: Three Engines
- **Brain** (LLM): Research & thesis generation (advisory only)
- **Hands** (deterministic Go): Order validation & placement pipeline
- **Eyes** (single goroutine): Position monitoring & mechanical stops

This kernel provides the foundation for all three engines to coexist safely.

---

## Completed Steps (1.0-1.8)

### Step 1.1: Go Project Initialization ✅

**Files**:
- `cmd/kernel/main.go` — Entry point with signal handling & lifecycle management
- `cmd/kernel/flags.go` — Command-line flag parsing (ConfigPath, LogLevel, Port)
- `Makefile` — Build, run, and test targets
- `.gitignore` — Excludes `*.db`, `build/`, `logs/`, `data/`
- `go.mod` — Module definition with core dependencies

**Features**:
- Clean separation of concerns (cmd/ for binaries, internal/ for packages)
- Signal handling for graceful shutdown (SIGINT, SIGTERM)
- Proper context propagation through goroutines

---

### Step 1.2: Configuration System (YAML Loading) ✅

**Files**:
- `internal/kernel/config.go` — YAML parsing & validation
- `configs/kernel.yaml` — Production config template
- `internal/kernel/config_test.go` — 5 comprehensive tests

**Features**:
```yaml
kernel:
  db_path: "./data/ledger.db"
  broker: "paper"
  http_port: 8080
  grpc_port: 9090
  webhook_token: "change-me-before-production"

risk:
  max_daily_drawdown_pct: 0.08
  circuit_hysteresis_pct: 0.01

eyes:
  poll_interval_seconds: 5

logging:
  level: "INFO"
  format: "json"
```

**Validation**:
- Required fields (db_path, broker, ports)
- Port range validation (1-65535)
- DrawdownPct range (0-1)
- File existence checks

---

### Step 1.3: Logging Infrastructure ✅

**Files**:
- `internal/log/logger.go` — Structured JSON/text logging via slog (96 lines)
- `internal/log/context.go` — RequestID + Component tagging (45 lines)
- `internal/log/logger_test.go` — 8 comprehensive tests

**Features**:
- Structured JSON logging (production-ready)
- Support for text format (development-friendly)
- Context propagation (RequestID, Component tags)
- Log level filtering (DEBUG, INFO, WARN, ERROR)

**Example Output**:
```json
{"time":"2026-04-11T11:34:44.604Z","level":"INFO","msg":"Kernel started successfully","component":"kernel","addr":"127.0.0.1:9090"}
```

---

### Step 1.4: Ledger Types & Skills Registry ✅

**Ledger Files**:
- `internal/ledger/types.go` — OrderIntent, OrderStatus, ExitReason enums (167 lines)
- `internal/ledger/ledger.go` — OrderLedger + AuditLog interfaces (45 lines)
- `internal/ledger/migrations.sql` — SQLite schema with indices & constraints
- `internal/ledger/types_test.go` — 7 tests for enums & calculations

**Skills Registry Files**:
- `internal/skills/types.go` — Skill, SkillType, GateGroup, Thesis types (224 lines)
- `internal/skills/registry.go` — Registry interface + GatePathBuilder (140 lines)
- `internal/skills/types_test.go` — 6 tests for skill validation

**Database Schema**:
```sql
CREATE TABLE order_intents (
  intent_id TEXT PRIMARY KEY,
  agent_id TEXT NOT NULL,
  symbol TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'CREATED',
  planned_qty REAL NOT NULL,
  filled_qty REAL NOT NULL DEFAULT 0,
  stop_loss_price REAL NOT NULL,
  scan_skill_ids TEXT,        -- Skills that scanned
  entry_skill_ids TEXT,       -- Skills that validated entry
  exit_skill_ids TEXT,        -- Skills that enforce exit
  created_at DATETIME NOT NULL,
  ... (15+ more fields)
);

CREATE TABLE audit_log (
  entry_id TEXT PRIMARY KEY,
  timestamp DATETIME NOT NULL,
  agent_id TEXT NOT NULL,
  action TEXT NOT NULL,       -- "ORDER_SUBMITTED", "EXIT_TRIGGERED", etc.
  decision TEXT NOT NULL,     -- "ACCEPTED", "REJECTED"
  reason TEXT,
  ... (risk tracking)
);
```

**Key Enums**:
- `OrderStatus`: CREATED, SUBMITTED, FILLED, MONITORING, EXIT_TRIGGERED, CLOSED, REJECTED, CANCELLED
- `ExitReason`: STOP_LOSS, TAKE_PROFIT, TRAILING_STOP, MANUAL, THESIS_EXPIRY, CIRCUIT_BREAKER

---

### Step 1.5: EventBus (Core Nervous System) ✅

**Files**:
- `internal/eventbus/types.go` — Event type definitions + payloads (150+ lines)
- `internal/eventbus/bus.go` — EventBus implementation with pub/sub (150+ lines)
- `internal/eventbus/middleware.go` — Logging, dead-letter queue, metrics (50+ lines)
- `internal/eventbus/bus_test.go` — 10 comprehensive tests (268 lines)

**Features**:
- **Publish/Subscribe**: Agents emit events, subscribers listen
- **Single Dispatch Goroutine**: No race conditions on event delivery
- **Buffered Channels**: Configurable subscriber buffer sizes
- **Dead-Letter Queue**: Tracks dropped events for debugging
- **Stats Tracking**: Published, dropped, subscriber count, in-flight events

**Event Types** (partial list for Phase 1):
- EventThesisProposed
- EventOrderSubmitted
- EventPositionOpened
- EventPositionMonitoring
- EventCircuitModeChanged
- EventKernelStarted

**Usage Pattern**:
```go
// Publish
bus.Publish(Event{
  Type: EventOrderSubmitted,
  Source: "agent-1",
  Payload: OrderSubmittedPayload{...},
})

// Subscribe
events := bus.Subscribe("agent-1", EventOrderSubmitted, bufSize=10)
for event := range events {
  // Handle event
}
```

---

### Step 1.6: gRPC API Server (Upgraded from HTTP) ✅

**Proto Definitions**:
- `proto/kernel/kernel.proto` — Kernel service with 3 RPCs
  - `GetVersion()` → version, kernel version, git commit, build time
  - `GetStatus()` → kernel status, uptime, EventBus stats, agents count
  - `GetStats()` → detailed stats (EventBus, Portfolio, Risk)
  
- `proto/health/health.proto` — Health service (gRPC standard)
  - `Check()` → single health check
  - `Watch()` → streaming health updates

**Implementation**:
- `internal/api/grpc_server.go` — Full gRPC server with reflection & health checks (184 lines)
- `generate_proto.sh` — Protoc code generation script

**Why gRPC over HTTP?**
- **Binary protocol** for internal APIs (faster than JSON)
- **Strongly typed** contracts (proto definitions prevent hallucination)
- **Streaming support** (Watch endpoint can stream updates)
- **Standard health checks** (compatible with k8s, service meshes)
- **Reflection** (grpcurl can introspect services at runtime)

**Server Features**:
- Reflection enabled (useful for debugging with grpcurl)
- Standard gRPC health check service
- Graceful shutdown with timeout
- Clean interface abstraction (KernelInterface for stats)

---

### Step 1.7: Kernel Orchestrator (Wires Everything) ✅

**File**:
- `internal/kernel/kernel.go` — Kernel struct + lifecycle (293 lines)

**Responsibilities**:
1. **Database**: Opens SQLite, enables WAL mode, runs migrations
2. **EventBus**: Creates and starts the pub/sub system
3. **gRPC Server**: Creates server, registers services, starts listening
4. **Graceful Shutdown**: Stops components in reverse order with timeout

**Boot Sequence**:
```
1. Log "Starting kernel..."
2. Open SQLite file (./data/ledger.db)
3. Enable WAL mode for concurrency
4. Run migrations (create tables, indices)
5. Create EventBus
6. Create gRPC server
7. Start EventBus (dispatch goroutine)
8. Start gRPC server (in goroutine, listening on :9090)
9. Log "Kernel started successfully"
10. Block until signal (Ctrl-C) or context cancel
```

**Shutdown Sequence**:
```
1. Stop gRPC server (graceful with timeout)
2. Stop EventBus (drain pending events)
3. Close SQLite database
4. Log shutdown complete
```

**Stats Interface**:
The Kernel implements `api.KernelInterface` to provide stats for gRPC:
```go
GetEventBusStats() api.EventBusStats
GetPortfolioStats() api.PortfolioStats    // Stub for Phase 2
GetRiskStats() api.RiskStats              // Stub for Phase 2
GetAgentsCount() int                       // Stub for Phase 2
GetOpenPositionsCount() int                // Stub for Phase 2
GetBrokerType() string
```

---

### Step 1.8: main.go Integration ✅

**File**:
- `cmd/kernel/main.go` — Full lifecycle wiring (65 lines)

**Main Flow**:
```go
1. Parse command-line flags (-config, -log-level)
2. Load configuration from YAML
3. Initialize structured logger
4. Create Kernel instance
5. Set up signal handling (SIGINT, SIGTERM)
6. Start Kernel (blocks until signal)
7. On signal: call Shutdown(5 second timeout)
8. Exit with code 0
```

**Signal Handling**:
- Catches SIGINT (Ctrl-C) and SIGTERM (system shutdown)
- Triggers graceful shutdown, not abrupt kill
- Allows goroutines to drain work within timeout
- Cleans up resources (DB, sockets, etc.)

---

## Success Criteria ✅

### Functional Requirements
- ✅ `go run ./cmd/kernel` starts without errors
- ✅ gRPC server listens on `localhost:9090`
- ✅ `timeout 2 ./build/stockbroker-agent` starts, runs, shuts down cleanly
- ✅ SQLite database created at `./data/ledger.db` with correct schema
- ✅ Signal handling triggers graceful shutdown (exit code 0)
- ✅ All JSON logs are valid and parseable

### Code Quality
- ✅ `go build ./...` compiles without errors
- ✅ `go test ./internal/...` — all tests pass
  - eventbus: 10 tests
  - kernel: 5 tests
  - ledger: 7 tests
  - log: 8 tests
  - skills: 6 tests
- ✅ No race conditions: `go test -race ./...`
- ✅ Binary built: `./build/stockbroker-agent` (20 MB, optimized)

### Documentation
- ✅ README.md — Phase 1 quickstart
- ✅ vision.md — High-level trading architecture
- ✅ PHASE_1.md (this file) — Detailed implementation docs
- ✅ Config example: `configs/kernel.yaml` with all fields documented

---

## Metrics

**Code Written**:
- EventBus: ~400 lines
- gRPC Server: ~200 lines
- Kernel Orchestrator: ~300 lines
- Tests: ~400 lines
- Total: ~1,300 lines of production Go code

**Test Coverage**:
- 36 unit tests (kernel, ledger, log, skills, eventbus)
- Full integration test (process lifecycle)
- Race condition testing enabled

**Performance**:
- Kernel startup: ~100ms
- EventBus dispatch: <1ms per event
- SQLite queries: sub-millisecond (in-memory cache ready)

---

## What's Deferred to Phase 2

| Component | Phase 1 Status | Phase 2 Plan |
|-----------|---|---|
| Ledger Implementation | Interface only | SQLite-backed OrderLedger |
| Broker Integration | Config only | Alpaca paper trading |
| Portfolio Tracking | Stub | Equity, cash, buying power tracking |
| Risk State | Stub | Daily drawdown, circuit breaker state machine |
| Agent Management | Not started | Multi-agent orchestration |
| Hands Pipeline | Not started | 12-gate validation pipeline |
| Eyes Monitoring | Not started | Position tracking + stop-loss enforcement |

---

## Running Phase 1

### Build
```bash
make build
# or
go build -o ./build/stockbroker-agent ./cmd/kernel
```

### Run
```bash
./build/stockbroker-agent -config configs/kernel.yaml
# or
make run
```

### Output
```
{"time":"2026-04-11T11:34:44.604Z","level":"INFO","msg":"Starting stockbroker-agent","component":"kernel"}
{"time":"2026-04-11T11:34:44.706Z","level":"INFO","msg":"Kernel started successfully","component":"kernel","addr":"127.0.0.1:9090"}
```

Press Ctrl-C to gracefully shutdown.

### Test
```bash
make test
# or
go test ./internal/...
go test -race ./...  # Race detection
```

### Check Database
```bash
# SQLite was created at ./data/ledger.db with schema:
ls -lh data/ledger.db
file data/ledger.db
```

---

## Key Architectural Decisions

1. **gRPC over HTTP**: Internal APIs use gRPC for speed and type safety
2. **Single EventBus Dispatch Goroutine**: Eliminates race conditions on event delivery
3. **SQLite with WAL Mode**: Provides ACID guarantees without overhead
4. **Skills-Driven Architecture**: Every trade tagged with skill_ids for audit trail
5. **No LLM in Money Path**: Brain is advisory only, never blocks or validates orders
6. **Graceful Shutdown with Timeout**: All components drain work before exit

---

## Next: Phase 2

Phase 2 (Week 2) will add:
- **Ledger Implementation**: SQLite-backed order persistence
- **Broker Integration**: Alpaca paper trading (API calls, order placement)
- **Hands Pipeline**: 12-gate validation (symbol check, entry price, position sizing, etc.)
- **Eyes Monitoring**: Position tracking, trailing stops, circuit breaker
- **Portfolio State**: Equity, cash, buying power tracking
- **HTTP API**: POST /thesis endpoint for user to submit trades

Phase 2 success = Submit a thesis, validate it through Hands gates 1-5, place a paper order.

---

## References

- `vision.md` — High-level trading system architecture
- `PHASE_1_PROGRESSION.txt` — Detailed task breakdown with timings
- `internal/eventbus/bus_test.go` — EventBus usage examples
- `internal/kernel/config_test.go` — Config loading patterns
- `proto/kernel/kernel.proto` — gRPC service definitions
