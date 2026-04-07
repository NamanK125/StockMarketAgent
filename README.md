# Trading Operating System Kernel

A multi-agent trading orchestration system built in Go. This is not a single trading bot — it's a central CPU that manages multiple autonomous trading agents running in parallel.

## Architecture

Three inviolable separations:

- **Brain** (LLM) → Advisory only, never in the money path
- **Hands** (deterministic Go) → 12-gate validation pipeline, order placement
- **Eyes** (single goroutine) → Monitors all positions, fires exits mechanically

## Quick Start

### Prerequisites

- Go 1.25+
- SQLite3 (via go-sqlite3 or modernc.org/sqlite)

### Build

```bash
make build
```

This creates `./build/stockbroker-agent`.

### Run

```bash
make run
```

Or with custom flags:

```bash
./build/stockbroker-agent -config configs/kernel.yaml -log-level INFO -port 8080
```

### Flags

- `-config string` — Path to kernel.yaml (default: "configs/kernel.yaml")
- `-log-level string` — DEBUG|INFO|WARN|ERROR (default: "INFO")
- `-port int` — HTTP server port (default: 8080)

## Development

### Run Tests

```bash
make test          # All unit tests
make test-race     # With race detector
```

### Clean

```bash
make clean
```

Removes build artifacts and database files.

## Project Structure

```
stockbroker-agent/
├── cmd/kernel/
│   ├── main.go           # Entry point
│   └── flags.go          # CLI flags
├── internal/
│   ├── kernel/           # Core kernel (config, orchestration)
│   ├── eventbus/         # Pub/sub messaging
│   ├── ledger/           # Order history (SQLite)
│   ├── api/              # HTTP server
│   ├── broker/           # Broker adapters
│   ├── agents/           # Trading agents
│   ├── hands/            # Order validation pipeline
│   ├── eyes/             # Position monitoring
│   └── ...
├── configs/
│   └── kernel.yaml       # Configuration
├── test/
│   └── integration/      # Integration tests
├── go.mod / go.sum       # Dependencies
└── Makefile
```

## Phase 1 Status

**Goal:** Process starts, serves GET /health, shuts down gracefully.

**Checkpoint:**
- `go run ./cmd/kernel` starts cleanly
- `curl http://localhost:8080/health` returns 200
- Ctrl-C triggers graceful shutdown

## Next Steps

See `PHASE_1_PROGRESSION.txt` for the 11-step implementation plan.

## License

MIT (or as specified in your project)
