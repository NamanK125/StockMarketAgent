# StockBroker AI Agent — Vision

**Author**: Naman Kothari
**Version**: v3.0 (Post 10 critique rounds)
**Date**: March 2026

---

## Mission

Maximize the probability of profit per trade through superior analysis.
Maximize the magnitude of profits relative to losses through disciplined risk management.

The system does not eliminate losses. It makes losses small, bounded, and deliberate.
It makes profits systematic, compounding, and data-driven.

**Target performance**: 55-60% win rate, 2:1 reward-to-risk, 1% risk per trade.
Expected value per trade: ~0.5-0.7% of account equity.

---

## Architecture: Three Engines

The system separates research from execution from monitoring. No LLM in the money path.

### Engine 1 — The Brain (Research)
- **Technology**: LLM (Claude) + TradingView signals + FMP data
- **Job**: Find trades worth taking. Output a Trade Thesis.
- **Latency**: 30-60 seconds (acceptable — no money moves while it thinks)
- **Can be bypassed**: TradingView fast path skips the Brain entirely for high-confidence signals

### Engine 2 — The Hands (Execution)
- **Technology**: Deterministic Go code. Zero LLM.
- **Job**: Validate thesis, size position, place order. 10-step pipeline.
- **Latency**: Sub-second
- **Core rule**: If any check fails, reject. No retries, no reasoning.

### Engine 3 — The Eyes (Guardian)
- **Technology**: Go goroutine. Zero LLM.
- **Job**: Monitor every open position. Enforce stops. Protect capital.
- **Latency**: 5-second polling (WebSocket in v2)
- **Core rule**: The stop-loss wins. Always. The LLM cannot override or delay an exit.

### How They Connect
- **Thesis Queue**: Brain writes, Hands reads. User approval gates between.
- **OrderIntent Ledger (SQLite)**: Hands writes, Eyes reads. Persistent. Survives crashes.
- **Price Cache**: Single goroutine fetches prices. All engines read.
- **Global System State**: Eyes writes risk mode. Brain and Hands read before acting.

---

## The Trade Thesis (Data Contract)

The structured handoff between Brain and Hands. Every field exists because a downstream component needs it for deterministic math.

**Key fields**: symbol (exchange-qualified), direction, entry_zone (lower/upper), stop_loss_price, take_profit targets (3 levels), trailing_stop_percentage, thesis_type (pullback/breakout), conviction_score (0-100, deterministic composite), edge_estimate (3-target probability-weighted), thesis_expiry, regime_at_generation.

**Alpha decay**: `current_conviction = original_conviction × e^(-λ × t)`. Lambda varies by thesis type. When decayed conviction drops below 55, thesis auto-expires.

---

## Key Formulas

```
Position size:    qty = floor((equity × 0.01) / (entry - stop_loss))
Expected edge:    EV = (bull × p_bull) + (base × p_base) + (bear × p_bear) - price
Haircut edge:     haircut = expected_edge × 0.70
Friction gate:    PASS if haircut_edge > 2 × total_friction
Trailing stop:    trail_level = highest_since_entry × (1 - trail_pct)
Alpha decay:      conviction_now = conviction_orig × e^(-λ × hours)
```

---

## Safety Invariants (Hardcoded in Go, Never Configurable)

| Invariant | Rule |
|-----------|------|
| Stop-loss enforcement | Position exits at stop. LLM not consulted. |
| 1% risk limit | Max loss per trade = 1% of equity |
| No market orders (entry) | Every entry is a limit order with price ceiling |
| Position size cap | Max 20% of equity per position |
| Circuit breaker | > 8% daily drawdown = LOCKDOWN |
| Friction gate | Haircut edge must exceed 2× friction cost |
| Min trade value | Total friction < 0.5% of position value |

---

## Platform Map (Build vs Rent)

| Need | Platform | Why Rent |
|------|----------|----------|
| Screening, signals, indicators | TradingView (Pine Script webhooks) | 500M users battle-tested, community scripts, free |
| Fundamentals, sentiment, 13F | FMP (REST API) | Pre-computed, $19/month, replaces FinBERT pipeline |
| Execution (US) | Alpaca | Client_order_id, fractional shares, WebSocket |
| Execution (India) | Zerodha Kite | GTT orders, bracket orders, exchange-native stops |
| Backtesting (v1) | TradingView Deep Backtest | Intrabar resolution, free, already there |

| Need | Custom (Go) | Why Build |
|------|-------------|-----------|
| Orchestration | Three-engine Go server | No platform provides Brain/Hands/Eyes pattern |
| Position sizing | 1% risk rule | Our unique risk discipline |
| Validation pipeline | 10-step Hands pipeline | Our unique safety logic |
| Position monitoring | Eyes goroutine | Our trailing stop + circuit breaker logic |
| Trade lifecycle | OrderIntent Ledger (SQLite) | Thesis-linked intent tracking |

---

## What Generates Alpha

1. **Discipline**: Mechanical stop-losses. No emotional overrides.
2. **Coverage**: TradingView scans thousands of stocks. Brain only analyzes the best.
3. **Exit speed**: Trailing stop adjusts every 5 seconds. Humans check 3x per day.
4. **Consistency**: Same rules on trade 1 and trade 500.
5. **Correlation awareness**: Portfolio-level risk checks before every trade.

---

## ML Layer (Phase 3+, After Paper Trading Proves Core System)

| Model | Job | When |
|-------|-----|------|
| Alpha Model (XGBoost) | Predict thesis win probability | After 200+ paper trades |
| Regime Classifier (HMM) | Classify market state, adjust behavior | After core system is profitable |
| Sentiment (FinBERT) | Deep NLP for Indian market gaps | Only if FMP proves insufficient |
| Execution Quality (Linear Reg) | Predict real slippage | After 100+ live fills |

**Rule**: No ML model deploys without a non-ML fallback. Every model must prove it outperforms the rule-based alternative in A/B testing before becoming primary.

---

## Principles

1. **Build only what generates YOUR unique alpha. Rent everything else.**
2. **Five components at 99.9% beat twenty-five at 95%.**
3. **A running system beats a perfect plan. Ship, test, iterate.**
4. **The LLM writes research. The math does everything else.**
5. **Every component must be testable in isolation with clear inputs and outputs.**
6. **No ML without data. No data without trades. No trades without infrastructure.**
7. **Missing a winner is acceptable. Uncontrolled losses are not.**
