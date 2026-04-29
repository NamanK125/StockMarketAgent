# Trading OS Kernel

A multi-agent algorithmic trading platform written in Go, designed around a strict separation between LLM-driven research, deterministic execution, and autonomous risk monitoring. Built to demonstrate production-grade systems engineering: event-driven concurrency, persistent state machines, gRPC services, and hardcoded safety invariants that the LLM cannot override.

---

## Why This Project

Most "AI trading bots" route money decisions through an LLM. That is unsafe and unauditable. This system inverts the pattern:

- The **LLM is advisory-only**. It produces a structured Trade Thesis. It never places, modifies, or cancels an order.
- **Deterministic Go code** validates every thesis through a 12-gate pipeline before capital is committed.
- A dedicated **monitoring goroutine** enforces stop-losses on a 5-second tick — no consultation, no delay, no override.

The result is a system where the upside of LLM reasoning is captured for research, while every action that touches money is mechanical, testable, and bounded.

---

## Architecture

Three engines, three responsibilities, zero crossover:

| Engine    | Role                                  | Implementation              | Latency        |
|-----------|---------------------------------------|-----------------------------|----------------|
| **Brain** | Trade research → Trade Thesis         | Claude LLM + market data    | 30–60 s        |
| **Hands** | Validate, size, place orders          | Pure Go, 12-gate pipeline   | sub-second     |
| **Eyes**  | Monitor positions, fire exits         | Single Go goroutine         | 5 s polling    |

All inter-engine communication flows through an in-process **EventBus** (typed pub/sub with bounded channels and dead-letter accounting). Persistent state lives in an **OrderIntent Ledger** (SQLite + WAL) that survives crashes and lets Eyes resume monitoring after a restart.

```
                ┌─────────────┐
                │    Brain    │  (Claude LLM, advisory)
                └──────┬──────┘
                       │ Trade Thesis (queued, user-approved)
                       ▼
   ┌──────────────────────────────────────────┐
   │  Hands — 12-gate deterministic pipeline  │
   │  friction · sizing · risk · correlation  │
   └──────┬───────────────────────────────────┘
          │ OrderIntent → SQLite Ledger
          ▼
   ┌──────────────────────────────────────────┐
   │  Eyes — stop-loss enforcement goroutine  │
   │  trailing stops · circuit breaker        │
   └──────────────────────────────────────────┘
```

---

## Engineering Highlights

- **Concurrent EventBus** — typed pub/sub with per-subscriber bounded channels, non-blocking publishes, dead-letter counters, and graceful drain-on-shutdown. Single dispatch goroutine fans events out to N subscribers without lock contention on the hot path.
- **Persistent state machine** — every order intent is journaled to SQLite with WAL mode before any external broker call, enabling exactly-once semantics across crashes.
- **Hardcoded safety invariants** — 1% per-trade risk cap, 8% daily-drawdown circuit breaker, friction gate (`haircut_edge > 2× total_friction`), and limit-order-only entries. These are Go constants, not config.
- **Alpha decay** — every thesis carries an exponential decay timer (`conviction_now = conviction_orig × e^(-λt)`); stale theses auto-expire before reaching execution.
- **Dual API surface** — gRPC server (protobuf-defined kernel and health services) for programmatic access, plus an HTTP server for webhooks and health probes.
- **Structured logging** — context-propagated `slog`-based logger with JSON output, request-scoped fields, and per-engine tagging.
- **Graceful lifecycle** — kernel boot is a strict sequence (DB → migrations → EventBus → ledger → engines → API); shutdown reverses it with bounded timeouts at every step.

---

## Tech Stack

- **Language:** Go 1.25
- **Storage:** SQLite (WAL mode) via `mattn/go-sqlite3`
- **RPC:** gRPC + Protocol Buffers
- **Config:** YAML (`gopkg.in/yaml.v3`)
- **Concurrency:** goroutines, channels, `context.Context` cancellation throughout
- **Testing:** Go `testing` + `-race`, table-driven unit tests, integration suite under build tag

---

## Safety Invariants (Hardcoded)

| Invariant            | Rule                                                |
|----------------------|-----------------------------------------------------|
| Stop-loss            | Position exits at stop. LLM is not consulted.       |
| Per-trade risk cap   | Max loss per trade = 1% of equity                   |
| Position size cap    | Max 20% of equity per position                      |
| Entry order type     | Limit orders only — every entry has a price ceiling |
| Daily drawdown       | > 8% loss → system enters LOCKDOWN                  |
| Friction gate        | Haircut edge must exceed 2× total friction          |

---

## Quick Start

### Prerequisites
- Go 1.25+
- SQLite3

### Build & Run

```bash
make build        # → ./build/stockbroker-agent
make run          # default config + INFO logs
make run-debug    # DEBUG logs
```

### Custom flags

```bash
./build/stockbroker-agent \
  -config configs/kernel.yaml \
  -log-level INFO \
  -port 8080
```

### Verify

```bash
curl http://localhost:8080/health    # → 200 OK
```

---

## Testing

```bash
make test              # unit tests
make test-race         # race detector
make test-integration  # tagged integration suite
```

---

## Project Layout

```
.
├── cmd/kernel/             # Entry point + CLI flags
├── internal/
│   ├── kernel/             # Boot sequence, lifecycle, config
│   ├── eventbus/           # Typed pub/sub with bounded channels
│   ├── ledger/             # SQLite-backed OrderIntent journal
│   ├── skills/             # Pluggable trading-skill registry
│   ├── api/                # gRPC + HTTP servers
│   └── log/                # Context-aware structured logging
├── proto/                  # gRPC service definitions (kernel, health)
├── configs/kernel.yaml     # Runtime configuration
└── docs/                   # Phase-by-phase design docs
```

---

## Roadmap

| Phase | Scope                                                            |
|-------|------------------------------------------------------------------|
| 1     | Kernel boot, EventBus, ledger, health endpoint                   |
| 2     | Hands pipeline, paper-broker adapter, OrderIntent state machine  |
| 3     | Eyes monitoring goroutine, trailing stops, circuit breaker       |
| 4     | Brain integration (Claude) + thesis queue with user approval     |
| 5     | Live broker adapters (Alpaca, Zerodha Kite)                      |
| 6+    | ML alpha model (XGBoost), regime classifier (HMM) — A/B gated    |

---

## Author

**Naman Kothari** — designed and built end-to-end after ten review rounds of architectural critique. The design philosophy, formulas, and safety invariants are documented in [`vision.md`](vision.md).
