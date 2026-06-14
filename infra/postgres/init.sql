CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Sessions: one per user query / triggered analysis
CREATE TABLE IF NOT EXISTS sessions (
    session_id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    query           TEXT NOT NULL,
    tickers         TEXT[],
    started_at      TIMESTAMPTZ DEFAULT NOW(),
    ended_at        TIMESTAMPTZ,
    status          TEXT DEFAULT 'running',
    final_decision  TEXT,
    confidence      REAL,
    token_usage     JSONB,
    cost_usd        NUMERIC(10,4)
);

-- Per-agent run records
CREATE TABLE IF NOT EXISTS agent_runs (
    run_id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id      UUID REFERENCES sessions ON DELETE CASCADE,
    agent_name      TEXT NOT NULL,
    started_at      TIMESTAMPTZ DEFAULT NOW(),
    ended_at        TIMESTAMPTZ,
    input_summary   TEXT,
    output          TEXT,
    tokens_in       INT,
    tokens_out      INT,
    model           TEXT
);

-- Episodic memory: past sessions as searchable context
CREATE TABLE IF NOT EXISTS episodes (
    episode_id      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id      UUID REFERENCES sessions,
    summary         TEXT,
    embedding       vector(1536),
    tickers         TEXT[],
    decision        TEXT,
    outcome         JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_episodes_embedding ON episodes USING hnsw (embedding vector_cosine_ops);
CREATE INDEX IF NOT EXISTS idx_episodes_tickers   ON episodes USING gin (tickers);

-- Decisions log
CREATE TABLE IF NOT EXISTS decisions (
    decision_id     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id      UUID REFERENCES sessions,
    ticker          TEXT,
    action          TEXT,
    confidence      REAL,
    rationale       TEXT,
    emitted_at      TIMESTAMPTZ DEFAULT NOW()
);
