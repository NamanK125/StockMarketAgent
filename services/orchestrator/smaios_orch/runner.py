#!/usr/bin/env python3
"""CLI runner — the entry point to trigger a reasoning session."""

import os
import sys
import uuid
import time
import argparse
from dotenv import load_dotenv
from rich.console import Console
from rich.panel import Panel
from rich.rule import Rule
from rich.text import Text
from rich.table import Table
from rich import print as rprint

load_dotenv()

console = Console()

AGENT_COLORS = {
    "fetch_market_data": "cyan",
    "research":          "blue",
    "sentiment":         "yellow",
    "risk":              "red",
    "strategy":          "magenta",
    "critic":            "orange3",
    "decision":          "green",
}

AGENT_LABELS = {
    "fetch_market_data": "Market Data Feed",
    "research":          "Research Agent",
    "sentiment":         "Sentiment Agent",
    "risk":              "Risk Agent",
    "strategy":          "Strategy Agent",
    "critic":            "Critic Agent",
    "decision":          "PM / Decision Agent",
}


def print_agent_output(node_name: str, state: dict):
    color = AGENT_COLORS.get(node_name, "white")
    label = AGENT_LABELS.get(node_name, node_name)

    content_map = {
        "fetch_market_data": state.get("market_data", ""),
        "research":          state.get("research", ""),
        "sentiment":         state.get("sentiment", ""),
        "risk":              state.get("risk", ""),
        "strategy":          state.get("strategy", ""),
        "critic":            state.get("critique", ""),
        "decision":          state.get("decision", ""),
    }
    content = content_map.get(node_name, "")

    if node_name == "fetch_market_data":
        # just show a summary line, not all the raw data
        tickers = state.get("tickers", [])
        content = f"Fetched live market data for: {', '.join(tickers)}"

    extra = ""
    if node_name == "critic":
        score = state.get("critic_score", 0)
        iteration = state.get("iteration", 1)
        bar = "█" * int(score) + "░" * (10 - int(score))
        extra = f"\n[bold]Score: {score:.1f}/10  [{bar}]  Iteration: {iteration}[/bold]"

    console.print(
        Panel(
            content + extra,
            title=f"[bold {color}] {label} [/bold {color}]",
            border_style=color,
            padding=(0, 1),
        )
    )
    console.print()


def run_session(tickers: list[str], query: str):
    from .graph import get_graph

    session_id = str(uuid.uuid4())[:8]

    console.print(Rule(f"[bold cyan]Stock Market AI OS — Session {session_id}[/bold cyan]"))
    console.print(f"[dim]Query:[/dim] [white]{query}[/white]")
    console.print(f"[dim]Tickers:[/dim] [white]{', '.join(tickers)}[/white]")
    console.print()

    initial_state: dict = {
        "session_id": session_id,
        "query": query,
        "tickers": tickers,
        "market_data": None,
        "research": None,
        "sentiment": None,
        "risk": None,
        "strategy": None,
        "critique": None,
        "critic_score": 0.0,
        "decision": None,
        "iteration": 0,
        "messages": [],
    }

    graph = get_graph()
    t0 = time.time()

    prev_state = dict(initial_state)
    for step in graph.stream(initial_state, stream_mode="updates"):
        for node_name, updates in step.items():
            # merge updates into prev_state so we can display full context
            prev_state.update(updates)
            print_agent_output(node_name, prev_state)

    elapsed = time.time() - t0

    console.print(Rule("[bold green]Session Complete[/bold green]"))
    console.print(f"[dim]Wall time: {elapsed:.1f}s[/dim]")

    # Print token summary from messages
    token_lines = [m["content"] for m in prev_state.get("messages", []) if "tokens" in m.get("content", "")]
    if token_lines:
        table = Table(title="Token Usage", show_header=True, header_style="bold magenta")
        table.add_column("Agent", style="cyan")
        table.add_column("Tokens", style="white")
        for line in token_lines:
            parts = line.strip("[]").split("] ", 1)
            if len(parts) == 2:
                table.add_row(parts[0], parts[1])
        console.print(table)


def main():
    parser = argparse.ArgumentParser(description="Stock Market AI OS — CLI Runner")
    parser.add_argument("--tickers", "-t", required=True, help="Comma-separated tickers, e.g. NVDA,AAPL")
    parser.add_argument("--query",   "-q", required=True, help="Analysis query")
    args = parser.parse_args()

    tickers = [t.strip().upper() for t in args.tickers.split(",")]

    base_url = os.environ.get("VLLM_BASE_URL", "http://localhost:8000/v1")
    console.print(f"[dim]LLM endpoint: {base_url}[/dim]")
    console.print(f"[dim]Model: {os.environ.get('LLM_MODEL', 'cyankiwi/Qwen3.6-35B-A3B-AWQ-4bit')}[/dim]")
    console.print()

    run_session(tickers, args.query)


if __name__ == "__main__":
    main()
