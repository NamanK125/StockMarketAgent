"""In-process short-term memory + simple episodic store.

Future: swap _store for Redis, _episodes for pgvector.
"""

import json
import time
from typing import Any

# short-term: agent-scoped key-value (survives within a process, cleared per session)
_store: dict[str, str] = {}

# episodic: past decisions that can be retrieved by keyword
_episodes: list[dict] = []


def store(key: str, value: Any) -> None:
    _store[key] = json.dumps(value) if not isinstance(value, str) else value


def retrieve(key: str) -> str | None:
    return _store.get(key)


def search(query: str, limit: int = 3) -> list[str]:
    """Keyword search over episodic memory."""
    q = query.lower().split()
    hits = []
    for ep in reversed(_episodes):
        text = ep.get("summary", "") + " " + " ".join(ep.get("tickers", []))
        if any(word in text.lower() for word in q):
            hits.append(f"[{ep['ts']}] {ep['tickers']} → {ep['decision']}: {ep['summary'][:200]}")
        if len(hits) >= limit:
            break
    return hits


def save_decision(tickers: list[str], decision: str, summary: str) -> None:
    _episodes.append({
        "ts":       time.strftime("%Y-%m-%d"),
        "tickers":  tickers,
        "decision": decision,
        "summary":  summary,
    })


def clear_session() -> None:
    _store.clear()
