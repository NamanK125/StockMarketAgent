# BUILD A PROFITABLE TRADING SYSTEM

## A Unified Blueprint: From First Principles to Institutional Scale

**Author**: Naman Kothari
**Version**: 1.0 (Integrated)
**Date**: March 2026
**Status**: Phase 1 (Foundation) — Step 5 In Progress
**Principle**: Every step produces a testable, working system. Nothing is added until the previous step runs with zero bugs on real paper trades.

---

## Executive Summary

This document is a practical blueprint for building a profitable trading system from zero to institutional scale. It integrates four perspectives:

1. **Research Rigor** (quant_blueprint): How to discover alpha systematically and avoid overfitting
2. **Execution Discipline** (vision.md): How to trade mechanically with perfect loss control
3. **Institutional Architecture** (plan.md): How to scale without sacrificing safety or compliance
4. **Quick Execution** (README.md): How to ship working code today, not perfect code tomorrow

The core insight: **trading systems fail not because of bad ideas, but because of bad execution, poor risk management, and inability to iterate fast enough as alpha decays.** This blueprint prioritizes the machine over the ideas.

**The honest path to profitability:**
- Year 0–6 months: Build one working strategy with institutional-grade risk management
- Month 6–18: Run paper trading, collect 100+ trades, achieve net profitability
- Month 18–24: Add 2–3 uncorrelated strategies in parallel
- Year 2+: Build institutional infrastructure to scale without cannibalizing returns

---

## Part 1: Foundation — Where Do You Start?

### 1.1 Choose Your Initial Alpha Source

Before writing any code, be brutally honest about your edge. The quant_blueprint identifies 8 alpha families. Most new entrants cannot execute HFT, market making, or US large-cap statistical arbitrage. They can execute one of these:

| Alpha Type | Barrier to Entry | Sharpe Potential | Time to First Trade | Capital Needed |
|-----------|------------------|------------------|-------------------|-----------------|
| **Volatility Strategies** | Moderate | 0.8–1.8 | 4–8 weeks | $5M–$20M |
| **Statistical Arb (non-US)** | Moderate | 1.0–1.5 | 6–12 weeks | $10M–$30M |
| **ML-Enhanced Swing** | Moderate | 0.8–1.2 | 8–16 weeks | $10M–$30M |
| **Crypto Systematic** | Low | 0.8–2.0 | 2–4 weeks | $500K–$5M |
| **Options Relative Value** | High | 1.0–2.0 | 12–20 weeks | $5M–$20M |

**Decision framework:**
- Do you have 2–3 years before capital requirements become material? → vol strategies or ML swing
- Do you have access to alternative data? → ML signal combination in less-covered markets
- Do you have deep execution expertise? → crypto systematic (24/7, immature infrastructure = inefficiency)

For the first trading system, select **ONE** alpha source. Diversification comes in Phase 3. Running everything at once is the #1 cause of failure.

### 1.2 Timeline and Capital Requirements

**Phase 0–1 (Months 0–6): Research & First Strategy**
- Capital: $50K–$150K infrastructure + $100K–$500K trading capital (paper)
- Team: 1–2 people
- Goal: One strategy with walk-forward Sharpe > 1.5 net, validated on 30+ days paper trading
- Deliverable: Live trading system with zero system bugs

**Phase 2 (Months 6–18): Multi-Strategy Scaling**
- Capital: $500K–$5M AUM + $300K–$1M annual infrastructure
- Team: 3–5 people
- Goal: 3–5 uncorrelated strategies, combined portfolio Sharpe > 1.5, institutional risk management
- Deliverable: Audited track record, institutional operations

**Phase 3 (Year 2–3): Institutional Firm**
- Capital: $5M–$100M AUM + $500K–$3M annual infrastructure
- Team: 6–15 people
- Goal: 5–10 strategies, institutional comp/compliance, scalable research pipeline
- Deliverable: Fund structure, external capital readiness

**Realistic Path to $1M Monthly PnL:**
- $100M AUM × 1.5 Sharpe ≈ $150K monthly (before fees)
- Requires: 2–4 years of audited track record + institutional infrastructure
- Most realistic for new entrant: $10M–$50M AUM → $15K–$75K monthly → reinvest → $100M

---

## Part 2: Research Infrastructure (Quant Blueprint Layers 1–5)

### 2.1 Why Backtesting Rigor Matters

The #1 reason strategies fail live: overfitting in backtest. A strategy that works in-sample but fails out-of-sample is not a strategy; it is noise.

The quant_blueprint specifies three non-negotiable gates:

1. **Statistical Significance** (Section 3.2): Any strategy deployed must have Sharpe > 1.5 after Bonferroni correction for number of variants tested. If you tested 100 variants, the top one must have Sharpe > 3.0 to be significant at 5%.

2. **Walk-Forward Validation** (Section 5.3): Never evaluate on a single train/test split. Roll the window forward, retrain monthly/quarterly, evaluate only on subsequent out-of-sample. The distribution of OOS Sharpe across all walks is the true expectation.

3. **Transaction Cost Modeling** (Section 5.2): Model commissions, spreads, market impact, and slippage explicitly. Do not assume the market will fill your orders at midpoint. A 2.0 backtested Sharpe with 50 bps of unmodeled costs is actually 0.8 live.

**Setup (Month 1–2):**
```
infrastructure/
├── data/
│   ├── market_data/          # Tick data, OHLCV (Polygon/Databento)
│   └── features/              # Derived: technical, volume, volatility
├── backtesting/
│   ├── event_driven_simulator.py  # Process market events chronologically
│   ├── cost_model.py              # Commissions, impact, slippage
│   └── validation.py              # Walk-forward, statistical gates
├── research/
│   ├── experiment_tracker.py      # Log every backtest + hyperparams
│   ├── feature_engineering.py     # Signal definitions
│   └── model_selection.py         # XGBoost, LightGBM, simple rules
└── monitoring/
    └── signal_decay_tracker.py    # Rolling IC, half-life estimation
```

### 2.2 Research Pipeline: Hypothesis to Deployment

**Every strategy must flow through this 12-stage pipeline (Quant Blueprint Section 2):**

| Stage | Input | Key Metric | Failure Mode | Solution |
|-------|-------|-----------|--------------|----------|
| 1. Idea | Market observation | Ideas/week | Unstructured brainstorm | Document all ideas in tracker |
| 2. Hypothesis | Idea + mechanism | Specificity | Vague hypothesis | Pre-register: "If X, then Y, by mechanism Z" |
| 3. Data Acq | Required datasets | Coverage % | Using biased data | Audit vendor for survivorship bias |
| 4. Features | Raw data + domain | Feature importance | 100 features, no theory | Max 20 features, all theoretically motivated |
| 5. Modeling | Features + target | Out-of-fold IC | Overfitting | Purged CV, cross-validation |
| 6. Backtest | Signals + history | Walk-forward Sharpe | Look-ahead bias | Event-driven sim, costs included |
| 7. Validation | Backtest results | Deflated Sharpe | No multiple-test correction | Bonferroni, False Discovery Rate |
| 8. Paper Trade | Live signals | Signal-to-BT correlation | Backtest gap | Run 30+ days, >0.7 correlation to backtest |
| 9. Deploy | Validated strategy | Go-live checklist | Manual deploy error | CI/CD pipeline, automated promotion |
| 10. Execute | Trade signals | Implementation shortfall | Naive order execution | Smart routing, execution algo |
| 11. Monitor | Live PnL + signal | Time to detect degradation | Blind to decay | Daily IC monitoring + alert |
| 12. Feedback | Monitoring + obs | Cycle time obs→test | No systematic learning | Post-mortem every retirement, knowledge base |

**Critical junctures (where 80% of strategies die):**
- **Backtesting → Validation**: Your best backtest Sharpe of 2.5 becomes 0.9 after Bonferroni correction? It is noise. Archive it and move on.
- **Validation → Paper Trading**: Signal-to-backtest correlation < 0.6? Code bug, data bug, or backtest look-ahead bias. Debug before going live.
- **Paper Trading → Production**: Two months running, average daily PnL = $0? You are overfitted. Do not deploy.

### 2.3 Avoiding Overfitting at Scale

**Technique 1: Combinatorial Purged Cross-Validation**
```python
# Standard CV leaks: train period 2018–2019, test period 2020
# Smart agent sees future prices in 2020, learns to "anticipate" them
#
# Purged CV: removes overlapping data
# Test period 2020 → training windows cannot include 2019 Q4 + 2020 Q1 (embargo period)
# No leakage = true out-of-sample

def purged_cv(data, embargo_days=5):
    for test_start, test_end in rolling_windows(data):
        train = data[(data.date < test_start - embargo_days) | (data.date > test_end + embargo_days)]
        test = data[(test_start <= data.date) & (data.date <= test_end)]
        yield train, test
```

**Technique 2: Deflated Sharpe Ratio (Quant Blueprint 3.2)**
```
Observed Sharpe = 1.8
Trials = 100 variants tested
Skewness = -0.3 (returns slightly negative-skew)
Kurtosis = 4.2 (fatter tails than normal)

Deflated Sharpe = 1.8 * sqrt(1 - (skewness * sqrt(252) / (1.8 * sqrt(252))^2))
                           * (1 + ((kurtosis - 3) / 24) * sqrt(252) / 1.8)
                           * (1 - ln(100) / ln(252))
               ≈ 0.7

Interpretation: True Sharpe probably 0.7, not 1.8. Not deployable.
```

**Technique 3: Synthetic Data Test**
```python
# Generate returns from white noise, apply your strategy
# If you find "alpha" in pure noise, you are overfitting

synthetic_returns = np.random.normal(0, 0.01, size=1000)
backtest(synthetic_returns)  # Should have Sharpe ≈ 0, not 1.0
```

### 2.4 Feature Store Design (Quant Blueprint 4.4)

**Problem**: You compute RSI for backtesting. Live, you compute RSI differently (missing update, different parameterization). Silent failure: backtest correlates with live 0.3 instead of 0.9.

**Solution**: Version every feature definition. Compute offline (historical) and online (live) from the same code.

```
feature_store/
├── offline/
│   ├── rsi_14.parquet          # Historical RSI values, time-indexed
│   ├── momentum_5.parquet
│   └── ...
├── online/
│   ├── redis cache: symbol → {feature_name → value}
│   └── update every 1 second from incoming tick data
├── definitions/
│   └── features.yaml:
│       rsi_14:
│         code: "talib.RSI(close, 14)"
│         version: "v1.0"
│         lag: 0 days  # Ensure no look-ahead
└── validation/
    └── daily: compare offline compute to online cache for past day
```

---

## Part 3: Vision.md Integration — Mechanical Trading Discipline

### 3.1 The Core System (Vision Steps 0–5)

The research pipeline produces signals. The trading system must execute those signals with mechanical discipline: fixed risk per trade, deterministic position sizing, autonomous exit management, zero discretion.

**Vision.md's core insight:** The Eyes (autonomous monitoring) is non-negotiable. Once a position fills, humans cannot make exit decisions. A market gap into your stop-loss fires automatically. This prevents cognitive biases and ensures perfect discipline.

**System Components:**

1. **The Ledger (SQLite)**: Every position tracked from CREATED → SUBMITTED → FILLED → MONITORING → EXIT_TRIGGERED → CLOSED. This survives crashes. Restart the server, reconcile with the broker, resume monitoring within seconds. No position is lost.

2. **The Sizer**: Deterministic formula: `qty = floor((equity × 0.01) / (entry_price - stop_loss_price))`. This ensures every trade risks exactly 1% of account equity. Hard cap: `qty × entry_price ≤ 20% × equity`. Non-negotiable.

3. **The Eyes**: Background goroutine running every 5 seconds. For each MONITORING position: fetch current price, update trailing stop, check stop-loss/take-profit/trailing-stop triggers, fire exit orders autonomously. **No human override.** No "maybe I'll wait." Market decision is final.

4. **The Hands**: Validation pipeline with 12 gates before execution:
   - Symbol valid?
   - Entry zone contains current price?
   - Position size calculated?
   - Friction (costs) < threshold?
   - Sector exposure < cap?
   - Correlation < limit?
   - Buying power available?
   - Circuit breaker allows trade?
   - Conviction >= threshold?
   - And 3 more (edge estimation, backtesting match, regime alignment)

   **All-or-nothing**: Fail any gate, thesis rejected. No partial trades.

5. **Circuit Breaker**: Tracks daily drawdown from peak equity. Escalates automatically:
   - \< 3%: NORMAL (full position sizing)
   - 3–5%: CAUTIOUS (position sizing -25%)
   - 5–8%: DEFENSIVE (position sizing -50%)
   - \> 8%: LOCKDOWN (no new trades)

   **Hysteresis**: Recovery thresholds are 1% below escalation thresholds (prevent thrashing).

**Implementation (Months 2–4):**
```
internal/
├── ledger/
│   ├── types.go              # OrderIntent struct, status enums
│   └── sqlite.go             # CRUD: CreateIntent, UpdateStatus, GetOpenPositions
├── eyes/
│   ├── monitor.go            # Main loop: every 5s, check stops/TP/trailing
│   └── reconciler.go         # Crash recovery
├── hands/
│   ├── validator.go          # Execute 12-gate pipeline
│   ├── friction_gate.go      # Cost checks
│   ├── sector_cap.go         # Exposure limits
│   └── correlation_guard.go  # Pairwise correlation
├── sizer/
│   └── position_size.go      # qty = (equity × 0.01) / (entry - stop)
├── broker/
│   ├── alpaca.go             # Alpaca API client
│   ├── types.go              # Order, Position structs
│   └── websocket.go          # Price feed listener
└── circuit/
    └── breaker.go            # Risk mode escalation
```

### 3.2 Thesis Format and Submission

Users (you, or eventually, TradingView webhooks) submit theses via REST API:

```json
POST /thesis
{
  "symbol": "AAPL",
  "direction": "LONG",
  "entry_zone_lower": 185.00,
  "entry_zone_upper": 187.00,
  "stop_loss": 181.00,
  "take_profit": 196.00,
  "trailing_stop_pct": 0.03,
  "thesis_type": "PULLBACK",
  "conviction": 70,
  "expiry_hours": 24,
  "rationale": "RSI oversold, 200-DMA bounce, 3x volume"
}
```

The Hands pipeline validates, the Sizer computes position size, the Broker places a bracket order (entry limit + stop-loss + take-profit in one atomic call), the Ledger tracks it, the Eyes monitors it.

### 3.3 The Critical Checkpoint: Checkpoint 1

**Do NOT proceed to Step 6 (TradingView integration) until Checkpoint 1 passes:**

- [x] System places orders via broker API (Alpaca paper trading)
- [x] Eyes monitors positions and fires exits autonomously
- [x] 20+ paper trades executed with zero system bugs
- [x] All exits (stop-loss, trailing stop, take-profit) fire correctly
- [x] Crash recovery works: kill server with open positions, restart, verify reconciliation re-attaches monitoring

**Expected timeline**: 1–2 months if infrastructure is solid, 2–4 months if debugging broker API issues.

---

## Part 4: Institutional Execution (Plan.md Integration)

### 4.1 Safety Gates and Confirmation Loops

Vision.md gives you mechanical discipline. Plan.md adds institutional safety: every trade-impacting action classified by risk level, with appropriate gating.

| Risk Level | Example Actions | Gate | Who Decides |
|-----------|----------------|------|------------|
| **Low** | View portfolio, get quote, compute metrics | None | System auto-executes |
| **Medium** | Generate analysis, screen stocks, calculate optimal allocation | None | System auto-executes |
| **High** | Place trade, modify order, rebalance portfolio | Human confirmation | User confirms ("Yes / Modify / Cancel") |
| **Critical** | Large position (>10% portfolio), margin/short, options | Compliance + human | Compliance engine + user |

**Implementation (Month 5–6):**
```
internal/
├── orchestrator/
│   ├── stategraph.go         # Execution flow: Router → Safety Pre-Check → Agent → Gate → Response
│   ├── router.go             # Classify intent, select agent(s)
│   └── aggregator.go         # Merge multi-agent responses
├── compliance/
│   ├── engine.go             # Suitability, concentration, wash-sale, PDT checks
│   ├── rules.go              # Regulatory rule definitions
│   └── audit.go              # Immutable audit trail
└── api/
    └── handlers.go           # REST endpoints with confirmation loops
```

### 4.2 Real-Time Risk Monitoring

Every position, every strategy, every day:

**Real-time checks (every 100ms):**
- Gross/net exposure by sector, factor, geography
- VaR and CVaR at 95% and 99% confidence
- Current drawdown vs circuit breaker thresholds
- Factor exposure drift from target
- Liquidity risk: days-to-liquidate at various urgency

**Daily stress tests (start of day):**
- 2008 GFC scenario (largest equity drawdown on record)
- COVID 2020 scenario (VIX spike + correlation breakdown)
- 2022 rate shock scenario (duration risk)
- Synthetic 20% gap down scenario
- Correlation breakdown (strategies that were uncorrelated become 0.9 correlated)

Fail any test → reduce gross exposure 25–50% or liquidate entirely if severe.

### 4.3 Audit Trail and Compliance (Plan.md Section 5)

Every agent decision, every tool call, every trade is logged immutably:

```go
type AuditEntry struct {
    Timestamp   time.Time
    SessionID   string
    AgentID     string              // which agent made the decision
    Action      string              // "place_order", "modify_thesis", etc.
    Input       json.RawMessage     // what was the input?
    Output      json.RawMessage     // what was the output?
    Decision    string              // "approved", "blocked", "pending_confirmation"
    Reason      string              // why this decision?
    RiskLevel   string              // "low", "medium", "high", "critical"
    ComplianceCheck bool            // passed all compliance gates?
}
```

This is required for:
- **Regulatory reporting** (SEC Form ADV, Reg SHO surveillance, form 13F)
- **Compliance reviews** (detect wash trading, spoofing, layering)
- **Post-mortem analysis** (understand why a trade happened and what went wrong)

---

## Part 5: Multi-Strategy Scaling (Phase 2–3)

### 5.1 Strategy Lifecycle and Capacity

**Every strategy has a finite lifespan.** As you deploy it, as others discover similar signals, as markets adapt, the alpha decays. Your job is not to find the perfect strategy; it is to replace decaying strategies faster than they decay.

**Strategy capacity (Quant Blueprint 1.1–1.8):**

| Strategy Type | Capacity (AUM) | Half-Life (Months) | Sharpe at Capacity |
|---------------|---------------|--------------------|------------------|
| Vol strategies | $500M–$5B | 24–36 | 0.8–1.2 |
| Stat arb (US large-cap) | $100M–$500M | 12–18 | 1.0–1.5 |
| Stat arb (non-US, mid/small) | $500M–$2B | 18–24 | 1.0–1.5 |
| ML-enhanced swing | $1B–$5B | 12–24 | 0.5–1.2 |
| Crypto systematic | $100M–$1B | 6–12 | 0.8–2.0 |

**Key insight**: As you add capital to a strategy, its Sharpe declines due to impact. A strategy that generates 1.5 Sharpe on $10M might generate only 1.0 Sharpe on $100M. This is not a failure; it is the math of markets.

**Solution**: Build a portfolio of uncorrelated strategies. Instead of scaling Strategy A from $10M to $100M (and watching Sharpe collapse), build Strategies B, C, D, E and run them in parallel.

### 5.2 Research Velocity: The Compounding Moat

The firm that survives is not the one with the best initial strategy. It is the one that discovers new strategies faster than old ones decay.

**Research velocity metrics:**
- Ideas per week: Target 5–10 formally tracked hypotheses per researcher
- Experiments per month: Target 50–100 backtests in parallel
- Validation cycle time: Target 4 weeks from hypothesis to deployment decision (1 week hypothesis, 1 week backtest + validation, 2 weeks paper trading)
- Signal decay monitoring: Daily rolling IC on all live strategies; auto-alert if IC falls below threshold

**To achieve this (Phase 2–3, Months 6–24):**

1. **Feature Store** (Quant Blueprint 4.4): Build once, use everywhere. Pre-compute 50–100 technical + fundamental features daily. New strategy can grab features and start modeling immediately, not spend weeks on data engineering.

2. **Templated Backtester**: New strategy takes 2–4 hours to backtest, not 2 weeks. Template: load features from store, apply model, compute walk-forward Sharpe, auto-generate backtest report.

3. **Automated Validation Gates**: Statistical tests (Bonferroni, FDR, Deflated Sharpe) run automatically. Only strategies clearing gates are flagged for human review.

4. **Continuous Deployment**: Validated strategies auto-promote: backtest → 30-day paper trade → production (with human sign-off). No manual hand-off between stages.

**Knowledge Library (Quant Blueprint Section 15):** Database of all 500+ experiments conducted, success/failure root causes, feature performance, anti-patterns. New researcher learning from scratch? Query the library: "What features predict 5-day returns in mid-cap equities?" Get synthesized answer with citations, historical performance, and what was tried before.

### 5.3 Portfolio Construction and Position Sizing at Scale

Once you have 3–5 strategies, you must combine them into a unified portfolio without blowing up risk management.

**Method 1: Risk Parity**
Allocate capital so each strategy contributes equally to portfolio volatility.

```
Strategy A: 1.5 Sharpe, 8% volatility → allocate 25% capital
Strategy B: 1.0 Sharpe, 12% volatility → allocate 17% capital
Strategy C: 1.2 Sharpe, 6% volatility → allocate 33% capital
Strategy D: 0.9 Sharpe, 10% volatility → allocate 20% capital

Result: Each contributes ~2.5% volatility → portfolio 10% vol, combined Sharpe ≈ 1.3
```

**Method 2: Marginal Sharpe Equalization**
Allocate the next dollar where it generates the highest marginal risk-adjusted return.

```
Additional $10M: Strategy A's marginal Sharpe = 1.2 | Strategy B's = 1.5 | Strategy C's = 0.9

Allocate to B (highest marginal return). Repeat until all $10M deployed.
```

**Method 3: Fractional Kelly**
If your edge estimate is accurate, Kelly Criterion tells you the optimal bet size. But edge estimates are noisy. Use half-Kelly to be conservative.

```
Backtest Sharpe = 1.8, standard error = 0.3 → true Sharpe ≈ 1.8 ± 0.6

Half-Kelly position size = 50% of Kelly optimal. More robust.
```

---

## Part 6: Complete Architecture (Synthesized)

### 6.1 Data Flow

```
Market Data (Polygon/Databento ticks)
    ↓
Real-Time Pipeline (tick → normalized quote)
    ↓
Feature Store (compute RSI, momentum, volatility)
    ↓
Signal Generation (LLM enrichment + ML models)
    ↓
Thesis Creation (either manual API or TradingView webhook)
    ↓
Hands Validation (12-gate pipeline)
    ↓
Position Sizer (qty = (equity × 1%) / risk)
    ↓
Broker API (place bracket order)
    ↓
Ledger (record SUBMITTED state)
    ↓
Execution (order fills)
    ↓
Ledger (record FILLED state)
    ↓
Eyes Monitoring (every 5s: check stops, trailing, TP)
    ↓
Exit Triggered (Eyes fires sell order)
    ↓
Ledger (record CLOSED state, calculate PnL)
    ↓
Performance Dashboard (plot results, track metrics)
    ↓
Knowledge Base (post-mortem: why did this work/fail? update signal library)
```

### 6.2 System Components (Complete)

| Layer | Components | Key Files |
|-------|-----------|-----------|
| **Research** | Hypothesis gen, feature eng, model training, backtesting, validation | `internal/research/` |
| **Execution** | Order placement, execution algo, smart routing, transaction cost | `internal/execution/` |
| **Risk** | Position sizer, factor model, real-time monitoring, stress testing, circuit breaker | `internal/risk/`, `internal/circuit/` |
| **Data** | Market feeds, feature store, alternative data, time-series DB | `internal/data/` |
| **Operations** | Order mgmt system (OMS), execution mgmt (EMS), compliance, audit trail | `internal/ops/` |
| **Portfolio** | Optimizer, allocator, rebalancer, performance attribution | `internal/portfolio/` |
| **API** | REST handlers, WebSocket server, authentication, rate limiting | `api/rest/` |
| **Monitoring** | Dashboard, alerts, performance tracking, signal decay detection | `internal/monitoring/` |

### 6.3 Key Interfaces

```go
// Research produces signal artifacts
type ModelArtifact struct {
    StrategyID  string
    Version     string
    ModelData   []byte              // Serialized XGBoost/ONNX
    FeatureList []string
    CreatedAt   time.Time
}

// Execution loads artifacts and generates signals
type SignalRequest struct {
    StrategyID  string
    MarketData  map[string]float64  // symbol → price
    Features    map[string]float64  // feature_name → value
}

type Signal struct {
    StrategyID  string
    Direction   string              // LONG, SHORT, NEUTRAL
    Confidence  float64             // 0.0–1.0
    TargetSize  float64             // position size suggestion
}

// Thesis encapsulates a single trade idea
type Thesis struct {
    Symbol              string
    Direction           string
    EntryZoneLower      float64
    EntryZoneUpper      float64
    StopLoss            float64
    TakeProfit          float64
    TrailingStopPct     float64
    Conviction          int         // 0–100
    ExpiryHours         int
    Source              string      // "manual_api", "trading_view", "model_signal"
}

// Ledger tracks position lifecycle
type OrderIntent struct {
    IntentID            string
    Thesis              Thesis
    Status              string      // CREATED, SUBMITTED, FILLED, MONITORING, EXIT_TRIGGERED, CLOSED
    Quantity            float64
    EntryPrice          float64
    CurrentPrice        float64
    HighestSinceEntry   float64
    TrailingStopLevel   float64
    RealizedPnL         float64
    ExecutedAt          time.Time
    LastUpdated         time.Time
}
```

---

## Part 7: Build Roadmap (Step-by-Step Timeline)

### Phase 0: Research & Infrastructure (Months 0–2)

**Goal**: Reproducible backtesting infrastructure ready for hypothesis testing.

**Week 1–2: Setup**
- AWS/GCP account, Git repos, Docker setup
- Market data subscription (Polygon $200/mo, or Databento)
- Experiment tracking (MLflow)
- Feature store skeleton (Parquet offline, Redis online)

**Week 3–6: Backtesting Engine**
- Event-driven simulator (process ticks chronologically, avoid look-ahead bias)
- Transaction cost model (commissions, spreads, market impact, slippage)
- Walk-forward validator (rolling train/test windows)
- Statistical gates (Bonferroni, FDR, Deflated Sharpe)

**Week 7–8: Baseline Hypothesis**
- Select initial alpha source (volatility, stat arb, ML swing, or crypto)
- Pre-register 3–5 hypotheses in tracker
- Code 5–10 feature variants
- Run backtests in parallel

**Deliverable**: Backtest infrastructure running. 10+ backtests completed. Best one shows walk-forward Sharpe > 1.5.

---

### Phase 1: First Strategy & Execution (Months 2–5)

**Goal**: One strategy live on paper trading, passing Checkpoint 1.

**Month 2–3: Modeling & Validation**
- Train model on 80% of data, validate on 20%
- Purged cross-validation (no leakage)
- Walk-forward analysis (distribution of OOS Sharpe across all rolling windows)
- Check for overfitting: IS vs OOS Sharpe, parameter sensitivity, synthetic data test

**Month 3–4: Infrastructure Build**
- Broker client (Alpaca API for US equities, Binance for crypto, Zerodha Kite for India)
- SQLite ledger with position lifecycle tracking
- Eyes background goroutine (every 5s monitoring)
- Hands validation pipeline (12 gates)
- Position sizer (1% risk per trade)
- REST API server with /health, /thesis, /ledger endpoints

**Month 4–5: Paper Trading**
- Go live with $100K–$500K paper capital
- Record all orders, fills, and exits
- Compare live signals to backtest (correlation > 0.7 = healthy)
- Monitor execution quality (slippage, fill rates)
- Eyes fires all stops/TP/trailing stops autonomously
- Zero manual overrides

**Deliverable**: Checkpoint 1 PASSED
- 20+ paper trades with zero system bugs
- All exits fire correctly
- Crash recovery tested and working
- Track record shows walk-forward Sharpe ≈ 1.2–1.5 (some degradation from backtest OK)

---

### Phase 2: Institutional Foundation (Months 6–18)

**Goal**: 3–5 uncorrelated strategies, institutional risk management, audited track record.

**Month 6–12: Multi-Strategy Build**
- Hire systems engineer (C++/Rust) for production execution
- Hire data/ML engineer for feature engineering
- Build 2–3 additional strategies in parallel (different time horizons, asset classes, or mechanisms)
- Implement feature store (reusable features across all strategies)
- Implement automated deployment pipeline (backtest → paper → production)
- Build real-time risk dashboard (exposures, VaR, stress tests)

**Month 12–18: Institutional Operations**
- Compliance engine (suitability, concentration, wash-sale, PDT checks)
- Audit trail (immutable logging of all decisions)
- Fund operations setup (if raising external capital):
  - Administrator (Apex, Optyum, or equivalent)
  - Prime broker (Goldman, Morgan Stanley, or Altus for smaller firms)
  - Auditor (Big 4 or specialized)
- Legal structure (LLC, fund, or parallel prop + fund)
- Begin fundraising (seed platforms: Schonfeld, Millennium, Optiver)

**Deliverable**:
- 3–5 live strategies, combined portfolio Sharpe > 1.2
- 100+ paper trades across all strategies
- Net cumulative profitability
- Audited 12-month track record
- Institutional infrastructure (compliance, audit, risk dashboard)
- $5M–$20M in committed seed capital (optional, but helps with hiring)

---

### Phase 3: Scaling (Year 2–5)

**Goal**: $50M–$500M AUM, 5–10 strategies, institutional firm.

**Months 18–30: Portfolio Scaling**
- Add 2–4 more strategies (total 5–10 across different families)
- Build factor risk model (understand portfolio risk concentration)
- Implement risk parity or marginal Sharpe optimization across all strategies
- Research pipeline: 3–5 researchers, 100+ experiments/month, 4-week hypothesis-to-deployment cycle
- Knowledge library: 500+ tracked experiments, vector search over all learnings

**Months 30–60: Institutional Scaling**
- Team: 6–15 people (quants, engineers, risk, ops)
- Infrastructure: on-prem execution (co-location if latency-sensitive), cloud research
- Fund structure: LP/GP, external capital, institutional investors
- Compliance: full FINRA/SEC, Reg SHO, 13F, PF reporting
- Target: $100M–$500M AUM, portfolio net Sharpe > 1.3–1.8

---

## Part 8: Honest Assessment & Failure Modes

### 8.1 Why Firms Fail

| Failure Mode | Root Cause | Prevention |
|-------------|-----------|-----------|
| Overfitting | Backtesting on in-sample; no multiple-test correction; using live data | Purged CV, walk-forward, Bonferroni/FDR, synthetic data test |
| Backtest-to-live gap | Unmodeled costs, execution slippage, data bugs, code bugs | Conservative cost model, live signal monitoring, 30-day paper trading |
| Risk blowup | No position limits, no diversification, no stress testing | Hard position caps, portfolio-level risk monitoring, daily stress tests |
| Capacity exhaustion | Scaling strategy beyond optimal AUM; impact cannibalizes returns | Capacity curves, marginal Sharpe optimization, multi-strategy portfolio |
| Alpha decay | No systematic replacement of decaying signals | Research velocity, rolling IC monitoring, 4-week deployment cycle |
| Execution failure | Naive order placement, no smart routing, slippage | Smart order routing, execution algo, execution alpha tracking |
| Team / org | Key-person dependency, knowledge silos, slow iteration | Documentation, knowledge library, independent risk limits |
| Data quality | Survivorship bias, look-ahead bias, stale/missing data | Data audit, feature store versioning, monitoring |

### 8.2 When You're Most Likely to Fail

1. **After first win** (month 3–4): One backtest shows 2.0 Sharpe. You skip validation gates and deploy immediately. It was overfitting. The strategy dies live. This is the #1 cause of blowups.

2. **Scaling capital** (year 1–2): You deploy $10M to a strategy that worked on $1M. Impact is nonlinear; Sharpe collapses. You panic and add more strategies without validating them. Compounded failure.

3. **Regime change** (unexpected, e.g., 2020 COVID, 2022 rate spike): Strategies trained in bull market fail in crash. Circuit breaker triggers LOCKDOWN. You panic and disable it, trying to salvage returns. Capital blows up.

4. **Signal crowding** (year 2–3): The volatility mean-reversion signal you found is now used by 200 hedge funds. Alpha has decayed to zero. You don't accept it; you keep deploying to it. Slow death.

### 8.3 The Real Constraint: Time

A solo quant can realistically manage:
- 1 strategy at full attention (develop, backtest, paper trade, monitor live, iterate)
- 2 strategies with difficulty (each gets 50% attention)
- 3+ strategies → requires a team

A 3-person team can realistically manage:
- 3–5 strategies (one per person + shared infrastructure)
- Each person: 33% research, 33% infrastructure, 33% monitoring/iteration

A 5-person team:
- 5–10 strategies (2 quants, 2 engineers, 1 PM/ops)
- Specialization: 1 quant owns 2–3 strategies, engineers own all execution/data/infrastructure

**The bottleneck is not ideas. It is building and validating them faster than they decay.**

---

## Part 9: Your First Decision

You are reading this because you want to build a trading system. The next decision is not "Should I start?" It is "Which alpha source is my best bet?"

### 9.1 Decision Matrix

**You have 2 years before fundraising becomes necessary. Choose wisely.**

| If You Have... | Best Alpha Source | Why | Realistic Target (2 years) |
|---------------|------------------|-----|--------------------------|
| Deep market microstructure knowledge | Volatility strategies | Structural inefficiency lasts; vol risk premium persistent | $20M AUM, 1.2 Sharpe |
| NLP/ML expertise | ML-enhanced stat arb in emerging markets | Less competition; ML signal combination underexplored | $50M AUM, 1.0 Sharpe |
| Access to proprietary data | Data-driven swing in your specialty | Data moat compounds; 3–5 year runway | $30M AUM, 1.1 Sharpe |
| 24/7 ops experience | Crypto systematic (arb/market making) | Immature infrastructure = inefficiency; 24/7 = first-mover | $5M AUM, 1.5 Sharpe |
| Strong execution track record | Options relative value | Barrier to entry is operational; most fail due to execution | $15M AUM, 1.2 Sharpe |
| No existing expertise | Start with crypto arb | Lowest capital required; clearest inefficiencies; fastest feedback loop | $2M AUM, 1.2 Sharpe |

### 9.2 Commit to the Machine

Write this down: **"My edge is not my initial strategy. My edge is my research machine."**

The strategy you pick today will likely be obsolete in 18 months. That is OK. What matters is that you build a system that discovers, validates, deploys, and replaces strategies 10x faster than competitors.

That machine is:
- Automated backtesting with statistical rigor
- Continuous signal decay monitoring
- 4-week hypothesis-to-deployment cycle
- Knowledge library of all learnings
- Team that values intellectual honesty over ego

If you build the machine, strategies follow. If you chase perfect strategies, you will spend 18 months on one idea and fail.

---

## Part 10: Next 30 Days

**Do this now. Not next week. Now.**

1. **Choose your alpha source** (1 hour): Use the decision matrix above. Write down why it is your best bet.

2. **Set up infrastructure** (4 hours):
   - Git repo + README
   - AWS/GCP account
   - Market data subscription (pick one: Polygon, Databento, Yahoo Finance)
   - Experiment tracker (MLflow or Weights & Biases)

3. **Design backtester** (8 hours):
   - Pseudo-code for event-driven simulator
   - Transaction cost model (sketch out commissions, spread, impact)
   - Walk-forward validation design (e.g., 2-year train, 6-month test, monthly roll)

4. **Pre-register 3 hypotheses** (4 hours):
   - Hypothesis 1: specific, falsifiable, expected effect size
   - Hypothesis 2: variation on hypothesis 1
   - Hypothesis 3: control / null

5. **Run 10 backtests** (8 hours):
   - Code signal extraction
   - Run backtests in parallel
   - Compute walk-forward Sharpe
   - Apply Bonferroni correction

6. **Best result**: Walk-forward Sharpe > 1.5? Continue to Phase 1 infrastructure. Sharpe < 1.0? Archive and try next hypothesis.

---

## Appendix A: Key Metrics Reference

| Metric | Target | Interpretation |
|--------|--------|-----------------|
| **Walk-Forward Sharpe** | > 1.5 | Risk-adjusted return after costs, robust across time periods |
| **Max Drawdown** | < 15% | Worst peak-to-trough |
| **Calmar Ratio** | > 1.0 | Return per unit max drawdown |
| **Information Coefficient (IC)** | > 0.03 | Signal predictive accuracy |
| **Win Rate** | 45–65% | Consistency; >70% = suspicious |
| **Profit Factor** | > 1.5 | Gross profit / gross loss |
| **In-Sample vs Out-of-Sample Sharpe Ratio** | < 1.5x | Overfitting indicator; >2.0x = high overfitting risk |
| **Deflated Sharpe Ratio** | > 0.5 | Sharpe adjusted for trials, skewness, kurtosis |
| **Signal-to-Backtest Correlation** | > 0.7 | Paper trading signals match backtest signals; <0.6 = code bug |

---

## Appendix B: Regulatory Checklist (US)

- [ ] Operating entity structure (LLC, fund, C-corp)
- [ ] Broker-dealer registration (if trading for others)
- [ ] SEC Form ADV filing (if AUM > $150M or advising others)
- [ ] Compliance officer assigned
- [ ] Pre-trade risk limits in compliance system
- [ ] Trade surveillance system (detect wash trades, spoofing, layering)
- [ ] Order blotter with 5-year archival
- [ ] 13F reporting (if stocks > $100M)
- [ ] Form PF (if alternatives > $150M or certain criteria)
- [ ] Auditor engaged (annual audit if external capital)
- [ ] Cybersecurity insurance
- [ ] Errors & omissions (E&O) insurance

---

## Appendix C: Recommended Tech Stack

**Research (Python)**:
- Data: Pandas, Polars, DuckDB
- ML: scikit-learn, XGBoost, LightGBM, PyTorch
- Backtest: Custom event-driven (or Backtrader for quick prototyping)
- Experiment: MLflow or Weights & Biases
- Features: Pandas + custom code → Parquet

**Production (C++/Go/Rust):**
- Execution: C++11+ (lock-free queues, low-latency patterns)
- Exchange connectivity: FIX protocol (QuickFIX or custom), REST APIs
- Real-time data: Kafka or Redis
- Order management: In-memory with periodic checkpoints to disk
- Model inference: ONNX Runtime (sub-ms latency)

**Infrastructure:**
- Research: AWS/GCP (EC2, GPU instances)
- Execution: Co-location (Equinix) if latency-sensitive, or cloud with optimized networking
- Data: PostgreSQL (transaction log), TimescaleDB (OHLCV), S3 (feature snapshots)
- Monitoring: Prometheus + Grafana

---

**Version**: 1.0
**Last Updated**: 2026-03-30
**Status**: Foundation Phase In Progress (Steps 0–5 Complete, Step 5 Collecting Data)
**Next Review**: After Checkpoint 1 (20+ paper trades)
