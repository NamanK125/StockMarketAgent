# StockBroker Agent — System Architecture & Development Plan

**Stack**: Go Orchestration + Python ML Services
**Pattern**: Multi-Agent StateGraph with Shared Context
**Author**: Naman Kothari

---

## 1. System Overview

The StockBroker Agent is a multi-agent system that replicates the full capabilities of a human stock broker. It's built on a **Go orchestration layer** (low-latency routing, state management, session handling) with **Python ML microservices** (analysis, prediction, NLP).

### Core Design Principles
- **Agent-per-domain**: Each broker capability maps to a specialized sub-agent with its own tool set, system prompt, and decision boundaries.
- **StateGraph orchestration**: All agent interactions flow through a Go StateGraph that manages transitions, context propagation, and human-in-the-loop gates.
- **Shared context, isolated execution**: Agents share a unified client context (portfolio, risk profile, goals) but execute independently.
- **Safety-first**: Every trade-impacting action passes through confirmation loops and compliance checks before execution.

---

## 2. Architecture Layers

### Layer 1: Go Orchestrator

The brain of the system. Handles all routing, state, and coordination.

| Component | Responsibility | Implementation |
|-----------|---------------|-----------------|
| **Router / Planner** | Classifies incoming intent, selects agent(s), plans multi-step workflows | LLM-based intent classifier + rule-based fallback |
| **StateGraph Engine** | Manages agent state transitions, parallel/sequential execution, retry logic | Custom Go StateGraph|
| **Context / Memory** | Maintains client profile, conversation history, portfolio snapshot, active orders | Redis (hot) + PostgreSQL (cold) |
| **Safety Guards** | Pre-execution validation, position limits, compliance rules, human confirmation gates | Rule engine + LLM-based compliance checker |

#### StateGraph — Core Flow

```
[User Input]
     │
     ▼
┌─────────┐     ┌──────────────┐
│  Router  │────▶│ Intent Class │
└─────────┘     └──────────────┘
     │                │
     ▼                ▼
┌─────────────────────────┐
│   Agent Selection Node  │  ← May select 1+ agents
└─────────────────────────┘
     │
     ├──▶ [Trade Execution Agent]
     ├──▶ [Research Agent]
     ├──▶ [Portfolio Agent]
     │        ...
     ▼
┌─────────────────────────┐
│   Response Aggregator   │  ← Merges multi-agent outputs
└─────────────────────────┘
     │
     ▼
┌─────────────────────────┐
│   Safety Gate           │  ← Blocks if trade/compliance issue
└─────────────────────────┘
     │
     ▼
[User Response / Action Execution]
```

#### Go StateGraph Node Types

```go
type NodeType string

const (
    NodeRouter       NodeType = "router"
    NodeAgent        NodeType = "agent"        // Sub-agent execution
    NodeTool         NodeType = "tool"         // External API call
    NodeGate         NodeType = "gate"         // Human-in-the-loop / safety check
    NodeAggregator   NodeType = "aggregator"   // Multi-agent response merge
    NodeMemory       NodeType = "memory"       // Context read/write
)

type StateGraphNode struct {
    ID          string
    Type        NodeType
    AgentID     string            // Which sub-agent (if NodeAgent)
    Transitions map[string]string // condition → next node ID
    Config      map[string]any
}
```

### Layer 2: Specialized Agents (9 Agents)

Each agent is an autonomous unit with:
- **System prompt** defining its role, constraints, and output schema
- **Tool set** — the specific APIs/functions it can call
- **Decision boundaries** — what it can/cannot do autonomously

#### Agent Registry

| # | Agent | Tools | Autonomous Actions | Requires Confirmation |
|---|-------|-------|-------------------|----------------------|
| 1 | **Trade Execution** | Brokerage API, Order Book, Market Data | Price quotes, order status checks | All buy/sell/modify/cancel orders |
| 2 | **Investment Advisory** | Market Data, Fundamentals, News, Risk Models | Generate recommendations | None (advisory only) |
| 3 | **Portfolio Management** | Portfolio DB, Market Data, Risk Models | View portfolio, calculate metrics | Rebalance trades |
| 4 | **Market Research** | News API, SEC Filings, Fundamentals, Sentiment | Generate reports, screen stocks | None (read-only) |
| 5 | **Risk Management** | Risk Models, Portfolio DB, Market Data | Calculate risk metrics, stress tests | Risk limit changes |
| 6 | **Account Management** | Client DB, Transaction History | View account info, statements | Deposit/withdrawal requests |
| 7 | **Compliance** | Regulatory DB, Transaction Log, Portfolio DB | Flag violations, audit trail | Override compliance blocks |
| 8 | **Tax Planning** | Transaction History, Tax Rules Engine, Portfolio | Tax-loss harvesting analysis | Execute tax-loss trades |
| 9 | **Financial Planning** | Client Profile, Market Projections, Planning Models | Retirement calc, goal tracking | Plan modifications |

#### Agent Communication Protocol (Go)

```go
type AgentRequest struct {
    AgentID     string                 `json:"agent_id"`
    SessionID   string                 `json:"session_id"`
    UserQuery   string                 `json:"user_query"`
    Context     *ClientContext         `json:"context"`
    Tools       []ToolDefinition       `json:"tools"`
    Constraints AgentConstraints       `json:"constraints"`
}

type AgentResponse struct {
    AgentID     string                 `json:"agent_id"`
    Output      string                 `json:"output"`       // Natural language response
    Actions     []ProposedAction       `json:"actions"`      // Actions needing execution
    Confidence  float64                `json:"confidence"`
    NeedsHuman  bool                   `json:"needs_human"`  // Human-in-the-loop flag
    Metadata    map[string]any         `json:"metadata"`
}

type ProposedAction struct {
    Type        string                 `json:"type"`         // "trade", "update", "notify"
    Params      map[string]any         `json:"params"`
    Risk        RiskLevel              `json:"risk"`         // low, medium, high, critical
    Reversible  bool                   `json:"reversible"`
}
```

### Layer 3: Python ML Services

gRPC microservices consumed by Go agents. Each service is independently deployable.

#### Service Catalog

| Service | Model/Approach | Input | Output |
|---------|---------------|-------|--------|
| **Sentiment Engine** | FinBERT / custom fine-tuned | News text, social media, earnings calls | Sentiment score [-1, 1], topic tags |
| **Fundamental Analyzer** | Rule-based + LLM reasoning | Financial statements, ratios | Valuation grade, peer comparison |
| **Risk Models** | Monte Carlo, VaR, CVaR | Portfolio positions, market data | Risk metrics, stress test results |
| **Price Predictor** | Time-series (Prophet/LSTM) + LLM analysis | Historical prices, technicals, fundamentals | Price targets, probability bands |

#### gRPC Interface (Proto)

```protobuf
service SentimentService {
    rpc AnalyzeSentiment(SentimentRequest) returns (SentimentResponse);
    rpc BatchAnalyze(BatchSentimentRequest) returns (stream SentimentResponse);
}

service RiskService {
    rpc CalculateVaR(VaRRequest) returns (VaRResponse);
    rpc StressTest(StressTestRequest) returns (StressTestResponse);
    rpc PortfolioRisk(PortfolioRiskRequest) returns (PortfolioRiskResponse);
}

service FundamentalService {
    rpc AnalyzeStock(StockAnalysisRequest) returns (StockAnalysisResponse);
    rpc ScreenStocks(ScreenerRequest) returns (ScreenerResponse);
    rpc CompareStocks(CompareRequest) returns (CompareResponse);
}

service PricePredictorService {
    rpc PredictPrice(PriceRequest) returns (PriceResponse);
    rpc TechnicalAnalysis(TechnicalRequest) returns (TechnicalResponse);
}
```

### Layer 4: External Tools & Data

#### Market Data
- **Real-time**: WebSocket feeds from exchange APIs (NSE/BSE for India, or Alpaca/Polygon for US)
- **Historical**: Daily/intraday OHLCV stored in TimescaleDB
- **Fundamentals**: Financial Modeling Prep API, SEC EDGAR, Screener.in

#### Brokerage APIs
- **Paper trading**: Alpaca Paper Trading API (US) / custom simulator (India)
- **Real trading**: Zerodha Kite Connect / Alpaca Trading API
- **Order types**: Market, Limit, Stop-Loss, Bracket, Cover

#### News & Research
- **News feeds**: NewsAPI, Finviz, Google News RSS
- **SEC filings**: EDGAR API for 10-K, 10-Q, 8-K
- **Social sentiment**: Reddit (r/stocks, r/IndianStreetBets), Twitter/X financial feeds

#### Data Stores

| Store | Technology | Purpose |
|-------|-----------|---------|
| Client Profiles | PostgreSQL | KYC, risk profile, goals, preferences |
| Portfolio State | PostgreSQL + Redis cache | Current holdings, unrealized P&L |
| Transaction Log | PostgreSQL (append-only) | Complete trade history, audit trail |
| Market Data | TimescaleDB | Time-series price data |
| Agent Memory | Redis + PostgreSQL | Conversation history, agent state |
| Document Store | S3 + vector DB (Qdrant) | Research reports, filings, RAG index |

---

## 3. Key Workflows

### 3.1 Trade Execution Flow

```
User: "Buy 100 shares of RELIANCE at market price"
    │
    ▼
[Router] → intent: TRADE_EXECUTE
    │
    ▼
[Trade Execution Agent]
├── Tool: get_current_price("RELIANCE") → ₹2,850
├── Tool: check_buying_power() → ₹5,00,000 available
├── Tool: check_position_limits() → within limits
    │
    ▼
[Risk Management Agent] (parallel consultation)
├── Check: portfolio concentration after trade → 15% (OK)
├── Check: sector exposure → 22% IT (OK)
    │
    ▼
[Compliance Agent] (parallel consultation)
├── Check: no wash sale violation → OK
├── Check: suitability per risk profile → OK
    │
    ▼
[Safety Gate] → REQUIRES CONFIRMATION
    │
    Response: "I'll place a market order for 100 shares of
              RELIANCE at ~₹2,850 (total ~₹2,85,000).
              This will use 57% of your buying power.
              Confirm? [Yes / Modify / Cancel]"
    │
    User: "Yes"
    │
    ▼
[Trade Execution Agent]
├── Tool: place_order({symbol: "RELIANCE", qty: 100, type: "MARKET"})
├── Tool: log_transaction()
    │
    ▼
[Response]: "Order placed! Market order for 100 RELIANCE shares.
            Order ID: #ORD-28501. I'll notify you when it's filled."
```

### 3.2 Investment Advisory Flow

```
User: "What should I invest in for long-term growth? I have ₹5 lakhs."
    │
    ▼
[Router] → intent: INVESTMENT_ADVICE
    │
    ▼
[Financial Planning Agent] (load client context)
├── Risk profile: Moderate-Aggressive
├── Time horizon: 10+ years
├── Existing holdings: 60% large-cap, 30% mid-cap, 10% bonds
    │
    ▼
[Market Research Agent] (parallel)
├── Tool: screen_stocks(criteria: {market_cap: "large+mid", PE: "<25", growth: ">15%"})
├── Tool: get_sector_outlook()
├── Tool: analyze_news_sentiment(sectors: ["IT", "Banking", "Pharma"])
    │
    ▼
[Investment Advisory Agent] (synthesize)
├── ML: fundamental_analysis(top_picks)
├── ML: risk_model(proposed_allocation)
    │
    ▼
[Response]: Structured recommendation with:
- Suggested allocation (equity mix, sectors, specific stocks)
- Risk assessment
- Expected returns range
- Reasoning for each pick
```

### 3.3 Portfolio Rebalance Flow

```
User: "My portfolio seems too heavy on IT stocks. Can you rebalance?"
    │
    ▼
[Router] → intent: PORTFOLIO_REBALANCE
    │
    ▼
[Portfolio Management Agent]
├── Tool: get_portfolio() → Current allocation breakdown
├── ML: calculate_optimal_allocation(risk_profile, goals)
├── Generate rebalance trades
    │
    ▼
[Tax Planning Agent] (parallel)
├── Check tax implications of proposed trades
├── Suggest tax-loss harvesting opportunities
    │
    ▼
[Risk Management Agent] (validate)
├── Verify new allocation meets risk constraints
    │
    ▼
[Safety Gate] → REQUIRES CONFIRMATION (shows trade-by-trade breakdown)
    │
    ▼
[Trade Execution Agent] (execute approved trades sequentially)
```

---

## 4. Shared Client Context

The unified context object that flows through every agent interaction:

```go
type ClientContext struct {
    // Identity
    ClientID        string          `json:"client_id"`
    Name            string          `json:"name"`

    // Financial Profile
    RiskProfile     RiskLevel       `json:"risk_profile"`
    // conservative, moderate, aggressive
    InvestmentGoals []Goal          `json:"investment_goals"`
    TimeHorizon     string          `json:"time_horizon"`
    // short, medium, long
    AnnualIncome    float64         `json:"annual_income"`
    NetWorth        float64         `json:"net_worth"`

    // Portfolio Snapshot (cached, refreshed per session)
    Portfolio       *PortfolioState `json:"portfolio"`
    BuyingPower     float64         `json:"buying_power"`

    // Preferences
    Sectors         []string        `json:"preferred_sectors"`
    ExcludedStocks  []string        `json:"excluded_stocks"` // ESG, personal exclusions
    TaxStrategy     string          `json:"tax_strategy"`

    // Session State
    ConversationID  string          `json:"conversation_id"`
    ActiveOrders    []Order         `json:"active_orders"`
    PendingActions  []ProposedAction `json:"pending_actions"`
}

type PortfolioState struct {
    Holdings        []Holding       `json:"holdings"`
    TotalValue      float64         `json:"total_value"`
    DayPnL          float64         `json:"day_pnl"`
    TotalPnL        float64         `json:"total_pnl"`
    SectorBreakdown map[string]float64 `json:"sector_breakdown"`
    AssetAllocation map[string]float64 `json:"asset_allocation"`
    LastUpdated     time.Time       `json:"last_updated"`
}
```

---

## 5. Safety & Compliance Architecture

### Safety Gates (Non-Negotiable)

Every action is classified by risk level, and gates are enforced accordingly:

| Risk Level | Example Actions | Gate |
|-----------|----------------|------|
| **Low** | View portfolio, get quote, read news | No gate (auto-execute) |
| **Medium** | Generate report, screen stocks, calculate metrics | No gate (auto-execute) |
| **High** | Place trade, modify order, rebalance | Human confirmation required |
| **Critical** | Large position (>10% portfolio), options, margin trades | Human confirmation + compliance check |

### Compliance Engine

```go
type ComplianceCheck struct {
    SuitabilityCheck    bool    // Does trade match risk profile?
    ConcentrationCheck  bool    // Would position exceed limits?
    WashSaleCheck       bool    // 30-day wash sale rule
    PatternDayTrader    bool    // PDT rule check
    MarginRequirement   bool    // Sufficient margin?
    RegulatoryHold      bool    // Any regulatory restrictions?
}

func (c *ComplianceEngine) ValidateTrade(ctx *ClientContext, trade *ProposedAction) (*ComplianceCheck, error) {
    // Run all checks in parallel
    // Any failure blocks the trade with explanation
}
```

### Audit Trail

Every agent action, tool call, and decision is logged immutably:

```go
type AuditEntry struct {
    Timestamp   time.Time      `json:"timestamp"`
    SessionID   string         `json:"session_id"`
    AgentID     string         `json:"agent_id"`
    Action      string         `json:"action"`
    Input       json.RawMessage `json:"input"`
    Output      json.RawMessage `json:"output"`
    Decision    string         `json:"decision"`
    // "approved", "blocked", "pending"
    Reason      string         `json:"reason"`
    RiskLevel   RiskLevel      `json:"risk_level"`
}
```

---

## 6. Project Structure

```
stockbroker-agent/
├── cmd/
│   └── server/
│       └── main.go                    # Entry point
├── internal/
│   ├── orchestrator/
│   │   ├── router.go                  # Intent classification & agent selection
│   │   ├── stategraph.go              # StateGraph engine
│   │   ├── aggregator.go              # Multi-agent response merging
│   │   └── safety.go                  # Safety gates & confirmation loops
│   ├── agents/
│   │   ├── registry.go                # Agent registration & lifecycle
│   │   ├── trade_execution.go
│   │   ├── investment_advisory.go
│   │   ├── portfolio_mgmt.go
│   │   ├── market_research.go
│   │   ├── risk_mgmt.go
│   │   ├── account_mgmt.go
│   │   ├── compliance.go
│   │   ├── tax_planning.go
│   │   └── financial_planning.go
│   ├── context/
│   │   ├── client.go                  # ClientContext management
│   │   ├── memory.go                  # Conversation memory
│   │   └── session.go                 # Session lifecycle
│   ├── tools/
│   │   ├── market_data.go             # Market data API client
│   │   ├── brokerage.go               # Brokerage API client
│   │   ├── news.go                    # News API client
│   │   ├── filings.go                 # SEC/EDGAR client
│   │   └── tool_registry.go           # Tool registration & introspection
│   ├── compliance/
│   │   ├── engine.go                  # Compliance rule engine
│   │   ├── rules.go                   # Regulatory rules
│   │   └── audit.go                   # Audit trail logging
│   └── store/
│       ├── postgres.go                # PostgreSQL client
│       ├── redis.go                   # Redis client
│       └── timescale.go               # TimescaleDB client
├── ml/                                # Python ML services
│   ├── sentiment/
│   │   ├── service.py                 # gRPC server
│   │   ├── model.py                   # FinBERT inference
│   │   └── Dockerfile
│   ├── fundamentals/
│   │   ├── service.py
│   │   ├── analyzer.py
│   │   └── Dockerfile
│   ├── risk/
│   │   ├── service.py
│   │   ├── var_model.py               # VaR/CVaR computation
│   │   ├── monte_carlo.py
│   │   └── Dockerfile
│   ├── predictor/
│   │   ├── service.py
│   │   ├── model.py                   # Time-series model
│   │   └── Dockerfile
│   └── proto/                         # Shared protobuf definitions
│       ├── sentiment.proto
│       ├── fundamentals.proto
│       ├── risk.proto
│       └── predictor.proto
├── api/
│   ├── proto/                         # External API protos
│   │   └── broker.proto
│   └── rest/
│       └── handlers.go                # REST API handlers
├── deploy/
│   ├── docker-compose.yml
│   ├── k8s/
│   └── terraform/
├── configs/
│   ├── agents.yaml                    # Agent configs & prompts
│   ├── tools.yaml                     # Tool definitions
│   └── compliance_rules.yaml          # Regulatory rules
├── go.mod
├── go.sum
└── README.md
```

---

## 7. Build Phases

### Phase 1: Foundation (Weeks 1-2)
- [ ] Go project scaffold with StateGraph engine
- [ ] Router with basic intent classification (5 intents)
- [ ] Client context management (in-memory first)
- [ ] Tool registry with introspection (reuse your AVA pattern)
- [ ] Market data integration (Alpaca/Polygon for US, or Yahoo Finance)

### Phase 2: Core Agents (Weeks 3-4)
- [ ] Trade Execution agent (paper trading only)
- [ ] Portfolio Management agent (read-only + metrics)
- [ ] Market Research agent (stock screening + news)
- [ ] Safety gates for trade confirmation

### Phase 3: ML Services (Weeks 5-6)
- [ ] Sentiment Engine (FinBERT, gRPC service)
- [ ] Fundamental Analyzer (rule-based + LLM)
- [ ] Risk Models (VaR, portfolio risk)
- [ ] gRPC integration with Go agents

### Phase 4: Advanced Agents (Weeks 7-8)
- [ ] Investment Advisory agent
- [ ] Risk Management agent
- [ ] Compliance engine with regulatory rules
- [ ] Tax Planning agent
- [ ] Financial Planning agent

### Phase 5: Production Hardening (Weeks 9-10)
- [ ] Account management & transaction history
- [ ] Full audit trail
- [ ] Multi-agent parallel execution
- [ ] Response aggregation & conflict resolution
- [ ] Error handling, retry logic, circuit breakers

### Phase 6: Interface & Polish (Weeks 11-12)
- [ ] REST/WebSocket API
- [ ] Voice integration (LiveKit, reuse AVA infra)
- [ ] Evaluation framework (reuse your Go evaluator)
- [ ] Load testing & optimization

---

## 8. Key Technical Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Orchestration language | Go | Sub-10ms routing latency|
| ML services language | Python | Ecosystem (FinBERT, sklearn, pandas), gRPC bridge |
| State management | Go StateGraph | Full control over transitions, parallel agents, human gates |
| Inter-service comms | gRPC | Typed contracts, streaming, Go+Python native support |
| LLM provider | Anthropic Claude (via API) | Best reasoning for financial analysis, tool use |
| Market data | Alpaca (US) / Kite Connect (India) | REST + WebSocket, paper trading support |
| Vector DB | Qdrant | For RAG over research reports, filings |
| Time-series DB | TimescaleDB | PostgreSQL-compatible, optimized for OHLCV |
| Cache | Redis | Hot portfolio state, session data, rate limiting |
| Primary DB | PostgreSQL | ACID for transactions, client data |

---

## 9. Risk & Mitigations

| Risk | Mitigation |
|------|-----------|
| LLM hallucination on financial data | Always ground in tool-fetched data; never trust LLM memory for prices/numbers |
| Trade execution errors | Paper trading first; mandatory confirmation gates; position size limits |
| Stale market data | WebSocket real-time feed with heartbeat monitoring; fallback to REST polling |
| Compliance violations | Rule engine runs pre-trade; audit every action; quarterly rule review |
| Multi-agent conflicts | Aggregator resolves conflicts with priority rules (compliance > risk > advisory) |
| Context window overflow | Summarize conversation history; keep portfolio snapshot compact |
| API rate limits | Redis-based rate limiter; request queuing; provider failover |

---

## Next Steps

1. Start Phase 1 (Foundation) — Go project scaffold & StateGraph engine
2. Define exact market data source for MVP (Alpaca Paper Trading recommended)
3. Create agent config templates (agents.yaml)
4. Build tool registry with introspection
