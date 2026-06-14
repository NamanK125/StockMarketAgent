from typing import TypedDict, Optional, Annotated
import operator


class SessionState(TypedDict):
    session_id: str
    query: str
    tickers: list[str]

    # Agent outputs — populated as the graph progresses
    market_data: Optional[str]
    research: Optional[str]
    sentiment: Optional[str]
    risk: Optional[str]
    strategy: Optional[str]
    critique: Optional[str]
    critic_score: float
    decision: Optional[str]

    # Control
    iteration: int
    messages: Annotated[list[dict], operator.add]
