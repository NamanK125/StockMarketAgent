"""Tool functions callable by agents + their text descriptions for prompts."""

import json
import yfinance as yf
import pandas as pd
from . import memory as mem


# ── Tool implementations ──────────────────────────────────────────────────────

def get_quote(ticker: str) -> dict:
    t = yf.Ticker(ticker)
    info = t.info
    return {
        "ticker":      ticker,
        "price":       info.get("currentPrice") or info.get("regularMarketPrice"),
        "change_pct":  round(info.get("regularMarketChangePercent", 0), 2),
        "volume":      info.get("regularMarketVolume"),
        "market_cap":  info.get("marketCap"),
        "sector":      info.get("sector"),
        "industry":    info.get("industry"),
        "short_name":  info.get("shortName"),
        "52w_high":    info.get("fiftyTwoWeekHigh"),
        "52w_low":     info.get("fiftyTwoWeekLow"),
    }


def get_fundamentals(ticker: str) -> dict:
    t = yf.Ticker(ticker)
    info = t.info
    return {
        "pe_ratio":        info.get("trailingPE"),
        "forward_pe":      info.get("forwardPE"),
        "peg_ratio":       info.get("pegRatio"),
        "revenue_growth":  info.get("revenueGrowth"),
        "earnings_growth": info.get("earningsGrowth"),
        "profit_margin":   info.get("profitMargins"),
        "roe":             info.get("returnOnEquity"),
        "roa":             info.get("returnOnAssets"),
        "debt_to_equity":  info.get("debtToEquity"),
        "current_ratio":   info.get("currentRatio"),
        "beta":            info.get("beta"),
        "dividend_yield":  info.get("dividendYield"),
        "short_float":     info.get("shortPercentOfFloat"),
    }


def get_price_history(ticker: str, period: str = "3mo") -> dict:
    t = yf.Ticker(ticker)
    hist = t.history(period=period)
    if hist.empty:
        return {"error": "No data"}
    recent = hist.tail(10)[["Open", "High", "Low", "Close", "Volume"]].round(2)
    recent.index = recent.index.strftime("%Y-%m-%d")
    return {
        "last_10_days": recent.to_dict("index"),
        "period_high":  round(float(hist["High"].max()), 2),
        "period_low":   round(float(hist["Low"].min()), 2),
        "avg_volume":   int(hist["Volume"].mean()),
    }


def compute_technicals(ticker: str) -> dict:
    t = yf.Ticker(ticker)
    hist = t.history(period="6mo")
    if hist.empty or len(hist) < 26:
        return {"error": "Insufficient data for technicals"}

    close = hist["Close"]

    # RSI (14)
    delta = close.diff()
    gain = delta.clip(lower=0).rolling(14).mean()
    loss = (-delta.clip(upper=0)).rolling(14).mean()
    rs = gain / loss
    rsi = round(float((100 - 100 / (1 + rs)).iloc[-1]), 1)

    # MACD
    ema12 = close.ewm(span=12).mean()
    ema26 = close.ewm(span=26).mean()
    macd_line = ema12 - ema26
    signal_line = macd_line.ewm(span=9).mean()
    macd_val   = round(float(macd_line.iloc[-1]), 2)
    signal_val = round(float(signal_line.iloc[-1]), 2)

    # Moving averages
    sma20  = round(float(close.rolling(20).mean().iloc[-1]), 2)
    sma50  = round(float(close.rolling(50).mean().iloc[-1]), 2)
    ema12v = round(float(ema12.iloc[-1]), 2)

    # Bollinger bands (20, 2)
    bb_mid = close.rolling(20).mean()
    bb_std = close.rolling(20).std()
    bb_upper = round(float((bb_mid + 2 * bb_std).iloc[-1]), 2)
    bb_lower = round(float((bb_mid - 2 * bb_std).iloc[-1]), 2)

    current = round(float(close.iloc[-1]), 2)

    return {
        "rsi_14":     rsi,
        "rsi_signal": "oversold" if rsi < 30 else "overbought" if rsi > 70 else "neutral",
        "macd":       macd_val,
        "macd_signal": signal_val,
        "macd_crossover": "bullish" if macd_val > signal_val else "bearish",
        "sma_20":     sma20,
        "sma_50":     sma50,
        "ema_12":     ema12v,
        "price_vs_sma20": f"{round((current/sma20 - 1)*100, 1)}%",
        "price_vs_sma50": f"{round((current/sma50 - 1)*100, 1)}%",
        "bb_upper":   bb_upper,
        "bb_lower":   bb_lower,
        "bb_position": "near_upper" if current > bb_upper * 0.98 else "near_lower" if current < bb_lower * 1.02 else "mid_band",
    }


def get_news(ticker: str, limit: int | str = 6) -> list[dict]:
    limit = int(limit)
    t = yf.Ticker(ticker)
    news = t.news or []
    return [
        {
            "title":   n.get("content", {}).get("title", ""),
            "summary": n.get("content", {}).get("summary", "")[:200],
            "source":  n.get("content", {}).get("provider", {}).get("displayName", ""),
            "date":    n.get("content", {}).get("pubDate", ""),
        }
        for n in news[:limit]
    ]


def get_analyst_targets(ticker: str) -> dict:
    t = yf.Ticker(ticker)
    info = t.info
    return {
        "target_mean":      info.get("targetMeanPrice"),
        "target_high":      info.get("targetHighPrice"),
        "target_low":       info.get("targetLowPrice"),
        "recommendation":   info.get("recommendationKey"),
        "num_analysts":     info.get("numberOfAnalystOpinions"),
        "earnings_date":    str(info.get("mostRecentQuarter", "")),
    }


def search_memory(query: str) -> list[str]:
    return mem.search(query, limit=3) or ["No relevant past analysis found."]


def store_memory(key: str, value: str) -> str:
    mem.store(key, value)
    return f"Stored under key '{key}'"


# ── Tool registry ─────────────────────────────────────────────────────────────

TOOL_REGISTRY = {
    "get_quote":          get_quote,
    "get_fundamentals":   get_fundamentals,
    "get_price_history":  get_price_history,
    "compute_technicals": compute_technicals,
    "get_news":           get_news,
    "get_analyst_targets": get_analyst_targets,
    "search_memory":      search_memory,
    "store_memory":       store_memory,
}

TOOL_DESCRIPTIONS = {
    "get_quote": "get_quote(ticker: str) → Get current price, volume, market cap, sector, 52-week range.",
    "get_fundamentals": "get_fundamentals(ticker: str) → Get PE, forward PE, revenue/earnings growth, profit margins, ROE, debt-to-equity, beta.",
    "get_price_history": "get_price_history(ticker: str, period: str='3mo') → OHLCV last 10 days + period high/low. period: 1mo, 3mo, 6mo, 1y.",
    "compute_technicals": "compute_technicals(ticker: str) → RSI-14, MACD, SMA20/50, EMA12, Bollinger Bands for the ticker.",
    "get_news": "get_news(ticker: str, limit: int=6) → Recent news headlines and summaries.",
    "get_analyst_targets": "get_analyst_targets(ticker: str) → Analyst price targets (mean/high/low) and recommendation.",
    "search_memory": "search_memory(query: str) → Search past analysis and decisions stored in memory.",
    "store_memory": "store_memory(key: str, value: str) → Persist an insight or decision to memory for future sessions.",
}


def execute_tool(name: str, args: dict) -> str:
    fn = TOOL_REGISTRY.get(name)
    if not fn:
        return f"Unknown tool: {name}"
    try:
        result = fn(**args)
        return json.dumps(result, default=str)
    except Exception as e:
        return f"Tool error: {e}"


def tools_prompt(allowed: list[str]) -> str:
    lines = ["You have access to the following tools:\n"]
    for name in allowed:
        if name in TOOL_DESCRIPTIONS:
            lines.append(f"  {TOOL_DESCRIPTIONS[name]}")
    lines.append("""
To call a tool, output exactly:
<tool_call>
<function=FUNCTION_NAME>
<parameter=PARAM_NAME>VALUE</parameter>
</function>
</tool_call>

You may call multiple tools sequentially. Once you have enough data, write your final analysis — do NOT include any <tool_call> tags in the final output.""")
    return "\n".join(lines)
