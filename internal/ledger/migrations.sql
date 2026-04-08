-- Migration 001: Initial schema for order ledger and audit log
-- Created: 2026-04-09

-- order_intents table: complete trade lifecycle tracking
CREATE TABLE IF NOT EXISTS order_intents (
    intent_id           TEXT PRIMARY KEY,
    agent_id            TEXT NOT NULL,
    thesis_id           TEXT NOT NULL,
    symbol              TEXT NOT NULL,
    direction           TEXT NOT NULL CHECK(direction IN ('BUY', 'SELL')),
    status              TEXT NOT NULL DEFAULT 'CREATED' CHECK(status IN (
        'CREATED', 'SUBMITTED', 'FILLED', 'MONITORING', 'EXIT_TRIGGERED', 'CLOSED', 'REJECTED', 'CANCELLED'
    )),
    planned_qty         REAL NOT NULL CHECK(planned_qty > 0),
    filled_qty          REAL NOT NULL DEFAULT 0 CHECK(filled_qty >= 0),
    avg_entry_price     REAL NOT NULL DEFAULT 0 CHECK(avg_entry_price >= 0),
    stop_loss_price     REAL NOT NULL CHECK(stop_loss_price >= 0),
    trailing_stop_pct   REAL NOT NULL DEFAULT 0 CHECK(trailing_stop_pct >= 0 AND trailing_stop_pct <= 1),
    trailing_stop_level REAL NOT NULL DEFAULT 0 CHECK(trailing_stop_level >= 0),
    highest_since_entry REAL NOT NULL DEFAULT 0 CHECK(highest_since_entry >= 0),
    scan_skill_ids      TEXT,                          -- CSV of skill IDs (e.g., "skill1,skill2")
    entry_skill_ids     TEXT,                          -- CSV of skill IDs
    exit_skill_ids      TEXT,                          -- CSV of skill IDs
    broker_order_id     TEXT,
    exit_reason         TEXT,
    avg_exit_price      REAL NOT NULL DEFAULT 0 CHECK(avg_exit_price >= 0),
    realized_pnl_usd    REAL NOT NULL DEFAULT 0,
    risk_ratio_actual   REAL NOT NULL DEFAULT 0,
    created_at          DATETIME NOT NULL,
    submitted_at        DATETIME,
    filled_at           DATETIME,
    closed_at           DATETIME,
    updated_at          DATETIME NOT NULL
);

-- Indices for common queries
CREATE INDEX IF NOT EXISTS idx_order_intents_status ON order_intents(status);
CREATE INDEX IF NOT EXISTS idx_order_intents_agent_id ON order_intents(agent_id);
CREATE INDEX IF NOT EXISTS idx_order_intents_symbol ON order_intents(symbol);
CREATE INDEX IF NOT EXISTS idx_order_intents_created_at ON order_intents(created_at);

-- audit_log table: immutable record of all decisions and actions
CREATE TABLE IF NOT EXISTS audit_log (
    entry_id        TEXT PRIMARY KEY,
    timestamp       DATETIME NOT NULL,
    agent_id        TEXT NOT NULL,
    action          TEXT NOT NULL,                    -- e.g., "ORDER_SUBMITTED", "EXIT_TRIGGERED", "GOVERNANCE_BLOCKED"
    intent_id       TEXT,                             -- foreign key to order_intents
    decision        TEXT NOT NULL,                    -- "ACCEPTED" or "REJECTED"
    reason          TEXT,                             -- Why (validation failure, governance rule, etc.)
    risk_level      TEXT,                             -- Risk assessment (LOW, MEDIUM, HIGH)
    FOREIGN KEY(intent_id) REFERENCES order_intents(intent_id)
);

-- Indices for audit queries
CREATE INDEX IF NOT EXISTS idx_audit_log_timestamp ON audit_log(timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_log_agent_id ON audit_log(agent_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_intent_id ON audit_log(intent_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_action ON audit_log(action);

-- Enable WAL mode for better concurrency
PRAGMA journal_mode=WAL;
PRAGMA foreign_keys=ON;
