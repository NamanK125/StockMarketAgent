from langgraph.graph import StateGraph, START, END
from .state import SessionState
from .agents import (
    research_node,
    sentiment_node,
    risk_node,
    strategy_node,
    critic_node,
    decision_node,
    should_loop,
)


def build_graph() -> StateGraph:
    g = StateGraph(SessionState)

    g.add_node("research",  research_node)
    g.add_node("sentiment", sentiment_node)
    g.add_node("risk",      risk_node)
    g.add_node("strategy",  strategy_node)
    g.add_node("critic",    critic_node)
    g.add_node("decision",  decision_node)

    # research + sentiment run independently, both feed into risk
    g.add_edge(START,      "research")
    g.add_edge(START,      "sentiment")
    g.add_edge("research", "risk")
    g.add_edge("sentiment","risk")
    g.add_edge("risk",     "strategy")
    g.add_edge("strategy", "critic")

    g.add_conditional_edges(
        "critic",
        should_loop,
        {"revise": "strategy", "decide": "decision"},
    )

    g.add_edge("decision", END)
    return g.compile()


_compiled = None

def get_graph():
    global _compiled
    if _compiled is None:
        _compiled = build_graph()
    return _compiled
