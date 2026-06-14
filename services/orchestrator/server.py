"""FastAPI server — streams agent events via SSE to the browser."""

import os
import sys
import json
import uuid
import asyncio
import time
from pathlib import Path
from dotenv import load_dotenv

load_dotenv(Path(__file__).parent.parent.parent / ".env")

from fastapi import FastAPI
from fastapi.responses import StreamingResponse, HTMLResponse
from fastapi.staticfiles import StaticFiles
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel

app = FastAPI(title="Stock Market AI OS")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"], allow_headers=["*"])

STATIC_DIR = Path(__file__).parent / "static"
app.mount("/static", StaticFiles(directory=STATIC_DIR), name="static")

# ── request / response models ─────────────────────────────────────────────────

class AnalyzeRequest(BaseModel):
    tickers: list[str]
    query: str


# ── helpers ───────────────────────────────────────────────────────────────────

AGENT_FIELD_MAP = {
    "research":  "research",
    "sentiment": "sentiment",
    "risk":      "risk",
    "strategy":  "strategy",
    "critic":    "critique",
    "decision":  "decision",
}


def _build_event(node_name: str, updates: dict) -> dict:
    """Turn a LangGraph node update into a clean SSE payload."""
    # tool-call / tool-result events come straight through
    if updates.get("type") in ("tool_call", "tool_result"):
        return updates

    content_field = AGENT_FIELD_MAP.get(node_name)
    content = updates.get(content_field, "") if content_field else ""

    event = {
        "node":    node_name,
        "type":    "agent_output",
        "content": content or "",
    }

    if node_name == "critic":
        event["score"]     = updates.get("critic_score", 0)
        event["iteration"] = updates.get("iteration", 1)

    for msg in updates.get("messages", []):
        text = msg.get("content", "")
        if "in/" in text and "out" in text:
            event["tokens"] = text.split("] ", 1)[-1] if "] " in text else text

    return event


# ── routes ────────────────────────────────────────────────────────────────────

@app.get("/", response_class=HTMLResponse)
async def index():
    html_path = STATIC_DIR / "index.html"
    return HTMLResponse(html_path.read_text())


@app.post("/analyze")
async def analyze(req: AnalyzeRequest):
    loop = asyncio.get_running_loop()
    q: asyncio.Queue = asyncio.Queue()

    def run_graph():
        try:
            from smaios_orch.graph import get_graph
            from smaios_orch.agents import set_event_callback
            from smaios_orch import memory as mem

            mem.clear_session()

            # wire tool-call events into the SSE queue
            def on_event(evt):
                asyncio.run_coroutine_threadsafe(q.put(evt), loop)

            set_event_callback(on_event)

            graph  = get_graph()
            tickers = [t.strip().upper() for t in req.tickers]
            initial_state = {
                "session_id":   str(uuid.uuid4())[:8],
                "query":        req.query,
                "tickers":      tickers,
                "market_data":  None,
                "research":     None,
                "sentiment":    None,
                "risk":         None,
                "strategy":     None,
                "critique":     None,
                "critic_score": 0.0,
                "decision":     None,
                "iteration":    0,
                "messages":     [],
            }

            t0 = time.time()

            for step in graph.stream(initial_state, stream_mode="updates"):
                for node_name, updates in step.items():
                    if node_name == "fetch_market_data":
                        updates["tickers"] = tickers
                    event = _build_event(node_name, updates)
                    asyncio.run_coroutine_threadsafe(q.put(event), loop)

            set_event_callback(None)
            elapsed = round(time.time() - t0, 1)
            asyncio.run_coroutine_threadsafe(
                q.put({"done": True, "elapsed": elapsed}), loop
            )

        except Exception as e:
            import traceback
            asyncio.run_coroutine_threadsafe(
                q.put({"error": traceback.format_exc()}), loop
            )

    loop.run_in_executor(None, run_graph)

    async def generate():
        while True:
            event = await q.get()
            if event is None:
                break
            data = json.dumps(event)
            yield f"data: {data}\n\n"
            if event.get("done") or event.get("error"):
                break

    return StreamingResponse(
        generate(),
        media_type="text/event-stream",
        headers={
            "Cache-Control":    "no-cache",
            "X-Accel-Buffering": "no",
        },
    )


@app.get("/health")
async def health():
    return {"status": "ok"}


if __name__ == "__main__":
    import uvicorn
    port = int(os.environ.get("PORT", 7860))
    print(f"\n  Stock Market AI OS  →  http://localhost:{port}\n")
    uvicorn.run("server:app", host="0.0.0.0", port=port, reload=False)
