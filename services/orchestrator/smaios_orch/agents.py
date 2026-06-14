"""
Agents with ReAct loops — each agent autonomously decides which tools to call,
executes them, observes results, and reasons until it produces a final output.

Flow per agent:
  LLM → tool_call? → execute → feed result back → repeat → final answer
"""

import os
import re
import json
from openai import OpenAI
from .state import SessionState
from .tools import tools_prompt, execute_tool
from . import memory as mem

VLLM_BASE_URL = os.environ.get("VLLM_BASE_URL", "http://localhost:8000/v1")
MODEL         = os.environ.get("LLM_MODEL", "cyankiwi/Qwen3.6-35B-A3B-AWQ-4bit")
MAX_TOOL_STEPS = 6

_client: OpenAI | None = None

# Module-level event emitter — set by server before graph runs
_event_cb = None

def set_event_callback(cb):
    global _event_cb
    _event_cb = cb

def _emit(event: dict):
    if _event_cb:
        _event_cb(event)


def _llm() -> OpenAI:
    global _client
    if _client is None:
        _client = OpenAI(
            base_url=VLLM_BASE_URL,
            api_key=os.environ.get("VLLM_API_KEY", "token-local"),
        )
    return _client


# ── XML tool call parser ──────────────────────────────────────────────────────

_CALL_RE  = re.compile(r"<tool_call>(.*?)</tool_call>", re.DOTALL)
_FUNC_RE  = re.compile(r"<function=(\w+)>(.*?)</function>", re.DOTALL)
_PARAM_RE = re.compile(r"<parameter=(\w+)>(.*?)</parameter>", re.DOTALL)


def _parse_tool_calls(text: str) -> list[dict]:
    calls = []
    for block in _CALL_RE.findall(text):
        m = _FUNC_RE.search(block)
        if not m:
            continue
        name   = m.group(1)
        params = {k: v.strip() for k, v in _PARAM_RE.findall(m.group(2))}
        calls.append({"name": name, "args": params})
    return calls


def _strip_tool_calls(text: str) -> str:
    return _CALL_RE.sub("", text).strip()


# ── Core ReAct loop ───────────────────────────────────────────────────────────

def react(
    node: str,
    system: str,
    user: str,
    allowed_tools: list[str],
    max_tokens: int = 1200,
) -> tuple[str, int, int]:
    """
    Run a ReAct (Reason + Act) loop for an agent.
    Returns (final_text, total_tokens_in, total_tokens_out).
    """
    tool_section = tools_prompt(allowed_tools)
    full_system  = f"{system}\n\n{tool_section}"

    messages = [
        {"role": "system", "content": full_system},
        {"role": "user",   "content": user},
    ]

    total_in = total_out = 0

    for step in range(MAX_TOOL_STEPS):
        resp = _llm().chat.completions.create(
            model=MODEL,
            max_tokens=max_tokens,
            extra_body={"chat_template_kwargs": {"enable_thinking": False}},
            messages=messages,
        )
        msg_content = resp.choices[0].message.content or ""
        total_in  += resp.usage.prompt_tokens     if resp.usage else 0
        total_out += resp.usage.completion_tokens if resp.usage else 0

        calls = _parse_tool_calls(msg_content)

        if not calls:
            # no tool calls → final answer
            final = _strip_tool_calls(msg_content)
            return final, total_in, total_out

        # execute each tool call
        messages.append({"role": "assistant", "content": msg_content})
        tool_results = []

        for call in calls:
            name, args = call["name"], call["args"]
            _emit({
                "node":    node,
                "type":    "tool_call",
                "tool":    name,
                "args":    args,
            })

            result = execute_tool(name, args)

            _emit({
                "node":   node,
                "type":   "tool_result",
                "tool":   name,
                "result": result[:600],
            })

            tool_results.append(f"<tool_response>\n<function={name}>\n{result}\n</function>\n</tool_response>")

        messages.append({"role": "user", "content": "\n".join(tool_results)})

    # max steps hit — return whatever we have
    return _strip_tool_calls(messages[-2].get("content", "")), total_in, total_out


# ── Agent node functions ──────────────────────────────────────────────────────

RESEARCH_SYS = """You are a senior equity research analyst. Given a query about a stock, use tools to gather data, then write a structured research brief covering:
1. Company overview and competitive position
2. Key financial metrics with specific numbers
3. Bullish catalysts (with evidence)
4. Key risks and headwinds
5. Price target context

Be specific. Cite numbers. Under 400 words."""

def research_node(state: SessionState) -> dict:
    tickers = ", ".join(state["tickers"])
    user = f"Query: {state['query']}\nTickers: {tickers}\n\nGather the data you need and write a research brief."
    text, tin, tout = react("research", RESEARCH_SYS, user,
                            ["get_quote", "get_fundamentals", "get_analyst_targets", "get_news", "search_memory"])
    mem.store(f"research:{tickers}", text[:500])
    return {
        "research": text,
        "messages": [{"role": "assistant", "content": f"[research] {tin}in/{tout}out"}],
    }


SENTIMENT_SYS = """You are a market sentiment analyst. Use tools to get recent news, then assess sentiment.

Output format — first line must be:
SENTIMENT: BULLISH | NEUTRAL | BEARISH  (score: X.X between -1.0 and +1.0)

Then: key drivers, divergence from fundamentals, momentum direction. Under 200 words."""

def sentiment_node(state: SessionState) -> dict:
    tickers = ", ".join(state["tickers"])
    user = f"Query: {state['query']}\nTickers: {tickers}\n\nGet news and assess market sentiment."
    text, tin, tout = react("sentiment", SENTIMENT_SYS, user,
                            ["get_news", "get_quote", "search_memory"])
    return {
        "sentiment": text,
        "messages": [{"role": "assistant", "content": f"[sentiment] {tin}in/{tout}out"}],
    }


RISK_SYS = """You are a quantitative risk manager. Use tools to analyze price action, volatility, and technicals, then assess risk.

Cover:
1. Volatility regime (use beta, RSI, Bollinger position)
2. Specific risk factors (macro, sector, company)
3. Downside scenario and estimated max drawdown %
4. Position sizing recommendation (% of portfolio)
5. Risk rating: LOW / MEDIUM / HIGH / VERY_HIGH

Be blunt. Under 250 words."""

def risk_node(state: SessionState) -> dict:
    tickers = ", ".join(state["tickers"])
    user = f"""Query: {state['query']}
Tickers: {tickers}

Research context: {state.get('research', '')[:400]}
Sentiment: {state.get('sentiment', '')[:200]}

Fetch technical data and write a risk assessment."""
    text, tin, tout = react("risk", RISK_SYS, user,
                            ["get_price_history", "compute_technicals", "get_fundamentals", "get_quote"])
    return {
        "risk": text,
        "messages": [{"role": "assistant", "content": f"[risk] {tin}in/{tout}out"}],
    }


STRATEGY_SYS = """You are a systematic trading strategist. Based on the provided research, sentiment, and risk context, propose a concrete trade.

Output EXACTLY this structure (no extra sections):
ACTION: BUY | SELL | HOLD | HEDGE
CONVICTION: 1-10
HORIZON: intraday | swing (1-5 days) | position (weeks-months)
ENTRY: specific price level or condition
TARGET: price target with rationale
STOP: stop-loss level
THESIS: 2-3 sentences
EDGE: what specific advantage does this trade have?
INVALIDATION: what would prove this thesis wrong?"""

def strategy_node(state: SessionState) -> dict:
    critique_section = ""
    if state.get("critique"):
        try:
            c = json.loads(state["critique"][state["critique"].find("{"):state["critique"].rfind("}")+1])
            issues = "\n".join(f"- {i}" for i in c.get("blocking_issues", []))
            critique_section = f"\n\nPREVIOUS CRITIQUE (iteration {state['iteration']}) — you MUST fix these:\n{issues}"
        except Exception:
            critique_section = f"\n\nPREVIOUS CRITIQUE:\n{state['critique'][:400]}"

    tickers = ", ".join(state["tickers"])
    user = f"""Query: {state['query']}  |  Tickers: {tickers}

Research: {state.get('research', '')[:500]}
Sentiment: {state.get('sentiment', '')[:300]}
Risk: {state.get('risk', '')[:300]}
{critique_section}

You may use tools to verify any specific data points before proposing your strategy."""
    text, tin, tout = react("strategy", STRATEGY_SYS, user,
                            ["get_quote", "compute_technicals", "get_price_history", "search_memory"],
                            max_tokens=800)
    return {
        "strategy": text,
        "messages": [{"role": "assistant", "content": f"[strategy] iter={state['iteration']} {tin}in/{tout}out"}],
    }


CRITIC_SYS = """You are an adversarial critic. Score this trading strategy ruthlessly on a structured rubric.

Output ONLY a valid JSON object — no text before or after:
{
  "evidence_quality": <0-10>,
  "reasoning_coherence": <0-10>,
  "risk_consideration": <0-10>,
  "edge_clarity": <0-10>,
  "overall": <0-10>,
  "blocking_issues": ["issue1", "issue2"],
  "suggested_revisions": ["revision1", "revision2"],
  "summary": "one sentence verdict"
}

Score < 7.0 overall = strategy must be revised. Be harsh — generic theses, missing invalidation, or poor risk/reward score below 6."""

def critic_node(state: SessionState) -> dict:
    user = f"""Strategy to critique:
{state.get('strategy', '')}

Context:
Research: {state.get('research', '')[:300]}
Sentiment: {state.get('sentiment', '')[:200]}
Risk: {state.get('risk', '')[:200]}"""

    # critic does not need tools — it reasons over provided context
    resp = _llm().chat.completions.create(
        model=MODEL,
        max_tokens=700,
        extra_body={"chat_template_kwargs": {"enable_thinking": False}},
        messages=[
            {"role": "system", "content": CRITIC_SYS},
            {"role": "user",   "content": user},
        ],
    )
    text = resp.choices[0].message.content or ""
    tin  = resp.usage.prompt_tokens     if resp.usage else 0
    tout = resp.usage.completion_tokens if resp.usage else 0

    score = 5.0
    try:
        start = text.find("{")
        end   = text.rfind("}") + 1
        data  = json.loads(text[start:end])
        score = float(data.get("overall", 5.0))
    except Exception:
        pass

    return {
        "critique":     text,
        "critic_score": score,
        "iteration":    state["iteration"] + 1,
        "messages": [{"role": "assistant", "content": f"[critic] score={score:.1f} {tin}in/{tout}out"}],
    }


PM_SYS = """You are the Portfolio Manager making the final investment decision.

Synthesize research, sentiment, risk, and the approved strategy into a clear decision.

Format:
DECISION: BUY | SELL | HOLD | HEDGE <TICKER>
CONFIDENCE: X% (0-100)
POSITION_SIZE: X% of portfolio
RATIONALE: 3-4 sentences integrating all inputs.
KEY_RISKS: 2-3 bullet points to monitor
NEXT_REVIEW: when to re-evaluate"""

def decision_node(state: SessionState) -> dict:
    tickers = ", ".join(state["tickers"])
    user = f"""Query: {state['query']}  |  Tickers: {tickers}

Research: {state.get('research', '')[:500]}
Sentiment: {state.get('sentiment', '')[:300]}
Risk: {state.get('risk', '')[:300]}
Approved Strategy (critic score {state.get('critic_score', 0):.1f}/10): {state.get('strategy', '')[:400]}"""

    # PM uses store_memory to persist the decision
    text, tin, tout = react("decision", PM_SYS, user,
                            ["store_memory", "search_memory"],
                            max_tokens=600)

    # extract decision line and persist to memory
    for line in text.split("\n"):
        if line.startswith("DECISION:"):
            mem.save_decision(
                tickers=state["tickers"],
                decision=line.replace("DECISION:", "").strip(),
                summary=text[:300],
            )
            break

    return {
        "decision": text,
        "messages": [{"role": "assistant", "content": f"[pm] {tin}in/{tout}out"}],
    }


# ── Routing ───────────────────────────────────────────────────────────────────

def should_loop(state: SessionState) -> str:
    if state["critic_score"] < 7.0 and state["iteration"] < 3:
        return "revise"
    return "decide"
