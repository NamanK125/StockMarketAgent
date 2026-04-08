package eventbus

import (
	"fmt"
	"time"
)

// EventType is an enum for all possible event types in the system.
// Events flow through the EventBus to decouple components.
type EventType string

const (
	// Thesis events
	EventThesisProposed   EventType = "thesis.proposed"
	EventThesisAccepted   EventType = "thesis.accepted"
	EventThesisRejected   EventType = "thesis.rejected"
	EventThesisExpired    EventType = "thesis.expired"

	// Order intent events
	EventOrderIntentCreated   EventType = "order.intent.created"
	EventOrderSubmitted       EventType = "order.submitted"
	EventOrderFilled          EventType = "order.filled"
	EventOrderBrokerRejected  EventType = "order.broker_rejected"
	EventOrderCancelled       EventType = "order.cancelled"

	// Position events
	EventPositionOpened       EventType = "position.opened"
	EventPositionUpdated      EventType = "position.updated"
	EventPositionExitTriggered EventType = "position.exit_triggered"
	EventPositionClosed       EventType = "position.closed"

	// Circuit breaker events
	EventCircuitModeChanged EventType = "circuit.mode_changed"
	EventCircuitLockdown    EventType = "circuit.lockdown"

	// Risk events
	EventRiskBudgetExhausted EventType = "risk.budget_exhausted"

	// Governance events
	EventGovernanceBlocked      EventType = "governance.blocked"
	EventGovernanceSectorCap    EventType = "governance.sector_cap"
	EventGovernanceCorrelation  EventType = "governance.correlation"
	EventGovernanceConflict     EventType = "governance.conflict"

	// Price feed events
	EventPriceUpdated     EventType = "price.updated"
	EventPriceFeedDown    EventType = "price.feed_down"
	EventPriceFeedRestored EventType = "price.feed_restored"

	// Portfolio events
	EventPortfolioRefreshed  EventType = "portfolio.refreshed"
	EventPortfolioEquityChanged EventType = "portfolio.equity_changed"

	// Agent events
	EventAgentSpawned        EventType = "agent.spawned"
	EventAgentStopped        EventType = "agent.stopped"
	EventAgentCrashed        EventType = "agent.crashed"
	EventAgentBudgetUpdated  EventType = "agent.budget_updated"
	EventAgentCapabilityReady EventType = "agent.capability_ready"

	// Kernel events
	EventKernelStarted   EventType = "kernel.started"
	EventKernelShutdown  EventType = "kernel.shutdown"
	EventKernelReconciled EventType = "kernel.reconciled"
)

// AgentID is a unique identifier for an agent.
type AgentID string

// Event is the base event struct that flows through the EventBus.
type Event struct {
	ID        string        // Unique event ID (UUID)
	Type      EventType     // Type of event
	Source    AgentID       // Which agent/component published it
	Timestamp time.Time     // When it was published
	Payload   any           // Event-specific payload (can be nil)
}

// ThesisProposedPayload is the payload for EventThesisProposed.
type ThesisProposedPayload struct {
	ThesisID      string    // Thesis ID
	Symbol        string    // Stock symbol
	Direction     string    // "BUY" or "SELL"
	EntryPrice    float64   // Proposed entry price
	StopPrice     float64   // Proposed stop-loss
	TakeProfit    float64   // Proposed take-profit
	Conviction    float64   // Confidence 0-100
	Rationale     string    // Why this thesis
	ScanSkillIDs  []string  // Which scan skills generated this
	EntrySkillIDs []string  // Which entry skills can validate
	ExitSkillIDs  []string  // Which exit skills can monitor
}

// ThesisAcceptedPayload is the payload for EventThesisAccepted.
type ThesisAcceptedPayload struct {
	ThesisID string // Thesis ID
	IntentID string // Associated OrderIntent ID
}

// ThesisRejectedPayload is the payload for EventThesisRejected.
type ThesisRejectedPayload struct {
	ThesisID string // Thesis ID
	Reason   string // Why it was rejected
}

// ThesisExpiredPayload is the payload for EventThesisExpired.
type ThesisExpiredPayload struct {
	ThesisID string  // Thesis ID
	Conviction float64 // Conviction at expiry
	DecayFactor float64 // Exponential decay factor
}

// OrderIntentCreatedPayload is the payload for EventOrderIntentCreated.
type OrderIntentCreatedPayload struct {
	IntentID      string    // Order intent ID
	Symbol        string    // Stock symbol
	Direction     string    // "BUY" or "SELL"
	PlannedQty    float64   // Intended quantity
	EntryPrice    float64   // Entry price
	StopLossPrice float64   // Stop-loss price
	ScanSkillIDs  []string  // Skills that generated this
	EntrySkillIDs []string  // Skills validating entry
	ExitSkillIDs  []string  // Skills governing exit
}

// OrderSubmittedPayload is the payload for EventOrderSubmitted.
type OrderSubmittedPayload struct {
	IntentID      string    // Order intent ID
	BrokerOrderID string    // Broker's order ID
	Symbol        string    // Stock symbol
	Qty           float64   // Submitted quantity
}

// OrderFilledPayload is the payload for EventOrderFilled.
type OrderFilledPayload struct {
	IntentID      string    // Order intent ID
	BrokerOrderID string    // Broker's order ID
	Symbol        string    // Stock symbol
	FilledQty     float64   // Quantity filled
	AvgPrice      float64   // Average fill price
}

// OrderBrokerRejectedPayload is the payload for EventOrderBrokerRejected.
type OrderBrokerRejectedPayload struct {
	IntentID      string // Order intent ID
	BrokerOrderID string // Broker's order ID
	Reason        string // Why it was rejected
}

// OrderCancelledPayload is the payload for EventOrderCancelled.
type OrderCancelledPayload struct {
	IntentID      string // Order intent ID
	BrokerOrderID string // Broker's order ID
	Reason        string // Why it was cancelled
}

// PositionOpenedPayload is the payload for EventPositionOpened.
type PositionOpenedPayload struct {
	IntentID        string    // Order intent ID
	Symbol          string    // Stock symbol
	Qty             float64   // Quantity held
	AvgEntryPrice   float64   // Entry price
	EntryTime       time.Time // When position opened
	ExitSkillIDs    []string  // Which skills govern exit
}

// PositionUpdatedPayload is the payload for EventPositionUpdated.
type PositionUpdatedPayload struct {
	IntentID       string  // Order intent ID
	Symbol         string  // Stock symbol
	CurrentPrice   float64 // Current market price
	UnrealizedPnL  float64 // Current P&L
	HighestPrice   float64 // Highest price since entry (for trailing)
}

// PositionExitTriggeredPayload is the payload for EventPositionExitTriggered.
type PositionExitTriggeredPayload struct {
	IntentID      string  // Order intent ID
	Symbol        string  // Stock symbol
	ExitReason    string  // STOP_LOSS, TAKE_PROFIT, TRAILING_STOP, etc.
	TriggerPrice  float64 // Price that triggered the exit
	ExitSkillID   string  // Which skill triggered this
}

// PositionClosedPayload is the payload for EventPositionClosed.
type PositionClosedPayload struct {
	IntentID       string  // Order intent ID
	Symbol         string  // Stock symbol
	FilledQty      float64 // Quantity closed
	AvgExitPrice   float64 // Exit price
	RealizedPnLUSD float64 // P&L in dollars
	ExitTime       time.Time // When position closed
}

// CircuitModeChangedPayload is the payload for EventCircuitModeChanged.
type CircuitModeChangedPayload struct {
	PrevMode          string  // Previous risk mode (NORMAL, CAUTIOUS, DEFENSIVE, LOCKDOWN)
	NewMode           string  // New risk mode
	DrawdownPercent   float64 // Current drawdown %
	SizingMultiplier  float64 // New sizing multiplier
}

// CircuitLockdownPayload is the payload for EventCircuitLockdown.
type CircuitLockdownPayload struct {
	DrawdownPercent float64 // Drawdown that triggered lockdown
	Reason          string  // Why lockdown was triggered
}

// RiskBudgetExhaustedPayload is the payload for EventRiskBudgetExhausted.
type RiskBudgetExhaustedPayload struct {
	AgentID       string  // Which agent exhausted its budget
	RemainingBudget float64 // Remaining risk budget
}

// GovernanceBlockedPayload is the payload for EventGovernanceBlocked.
type GovernanceBlockedPayload struct {
	IntentID  string // Order intent ID
	Reason    string // Why it was blocked
	RuleType  string // Type of rule (sector, correlation, conflict)
}

// GovernanceSectorCapPayload is the payload for EventGovernanceSectorCap.
type GovernanceSectorCapPayload struct {
	Symbol          string  // Stock symbol
	Sector          string  // Sector name
	CurrentExposure float64 // Current sector exposure %
	MaxCap          float64 // Max allowed %
}

// GovernanceCorrelationPayload is the payload for EventGovernanceCorrelation.
type GovernanceCorrelationPayload struct {
	Symbol1     string  // First symbol
	Symbol2     string  // Second symbol
	Correlation float64 // Correlation coefficient
	MaxAllowed  float64 // Max allowed correlation
}

// GovernanceConflictPayload is the payload for EventGovernanceConflict.
type GovernanceConflictPayload struct {
	Symbol    string // Stock symbol
	Direction1 string // First direction (BUY/SELL)
	Direction2 string // Second direction (BUY/SELL)
	AgentID1  string // First agent
	AgentID2  string // Second agent
}

// PriceUpdatedPayload is the payload for EventPriceUpdated.
type PriceUpdatedPayload struct {
	Symbol string    // Stock symbol
	Price  float64   // Current price
	Time   time.Time // Quote timestamp
	Bid    float64   // Bid price
	Ask    float64   // Ask price
}

// PriceFeedDownPayload is the payload for EventPriceFeedDown.
type PriceFeedDownPayload struct {
	Symbols []string // Symbols affected
	Reason  string   // Why feed went down
}

// PriceFeedRestoredPayload is the payload for EventPriceFeedRestored.
type PriceFeedRestoredPayload struct {
	Symbols []string // Symbols restored
}

// PortfolioRefreshedPayload is the payload for EventPortfolioRefreshed.
type PortfolioRefreshedPayload struct {
	TotalEquity       float64   // Total account value
	CashBalance       float64   // Available cash
	BuyingPower       float64   // Buying power
	UnrealizedPnL     float64   // P&L on open positions
	RefreshTime       time.Time // When portfolio was refreshed
}

// PortfolioEquityChangedPayload is the payload for EventPortfolioEquityChanged.
type PortfolioEquityChangedPayload struct {
	PrevEquity  float64 // Previous equity
	NewEquity   float64 // New equity
	ChangeDelta float64 // Change amount
	ChangePercent float64 // Change %
}

// AgentSpawnedPayload is the payload for EventAgentSpawned.
type AgentSpawnedPayload struct {
	AgentID        string   // Agent ID
	AgentType      string   // Agent type (investment_advisory, trade_execution, etc.)
	SkillIDs       []string // Skills assigned to this agent
	InitialBudget  float64  // Initial risk budget in dollars
}

// AgentStoppedPayload is the payload for EventAgentStopped.
type AgentStoppedPayload struct {
	AgentID string // Agent ID
	Reason  string // Why it was stopped
}

// AgentCrashedPayload is the payload for EventAgentCrashed.
type AgentCrashedPayload struct {
	AgentID    string // Agent ID
	Error      string // Error message
	StackTrace string // Go stacktrace (if available)
}

// AgentBudgetUpdatedPayload is the payload for EventAgentBudgetUpdated.
type AgentBudgetUpdatedPayload struct {
	AgentID           string  // Agent ID
	PrevBudget        float64 // Previous budget
	NewBudget         float64 // New budget
	SizingMultiplier  float64 // Updated sizing multiplier (from circuit breaker)
}

// AgentCapabilityReadyPayload is the payload for EventAgentCapabilityReady.
type AgentCapabilityReadyPayload struct {
	AgentID       string   // Agent ID
	AgentType     string   // Agent type
	SkillIDs      []string // Skills this agent can use
	ScanSkills    []string // Scan skill IDs
	EntrySkills   []string // Entry skill IDs
	ExitSkills    []string // Exit skill IDs
}

// KernelStartedPayload is the payload for EventKernelStarted.
type KernelStartedPayload struct {
	StartTime   time.Time // Boot time
	Version     string    // Kernel version
	DBPath      string    // SQLite path
	Broker      string    // Broker type (paper, alpaca, kite)
	HTTPPort    int       // HTTP server port
}

// KernelShutdownPayload is the payload for EventKernelShutdown.
type KernelShutdownPayload struct {
	ShutdownTime time.Time // Shutdown time
	Reason       string    // Why it shut down
	Uptime       string    // How long it ran
}

// KernelReconciledPayload is the payload for EventKernelReconciled.
type KernelReconciledPayload struct {
	OpenPositions   int       // Number of open positions found
	GhostPositions  int       // Orphaned positions cleaned up
	ReconcileTime   time.Time // When reconciliation happened
	DiscrepanciesFixed int     // Number of discrepancies fixed
}

// IsValidEventType checks if an event type is defined.
func IsValidEventType(et EventType) bool {
	switch et {
	case EventThesisProposed, EventThesisAccepted, EventThesisRejected, EventThesisExpired,
		EventOrderIntentCreated, EventOrderSubmitted, EventOrderFilled, EventOrderBrokerRejected, EventOrderCancelled,
		EventPositionOpened, EventPositionUpdated, EventPositionExitTriggered, EventPositionClosed,
		EventCircuitModeChanged, EventCircuitLockdown,
		EventRiskBudgetExhausted,
		EventGovernanceBlocked, EventGovernanceSectorCap, EventGovernanceCorrelation, EventGovernanceConflict,
		EventPriceUpdated, EventPriceFeedDown, EventPriceFeedRestored,
		EventPortfolioRefreshed, EventPortfolioEquityChanged,
		EventAgentSpawned, EventAgentStopped, EventAgentCrashed, EventAgentBudgetUpdated, EventAgentCapabilityReady,
		EventKernelStarted, EventKernelShutdown, EventKernelReconciled:
		return true
	}
	return false
}

// String returns the string representation of EventType.
func (e EventType) String() string {
	return string(e)
}

// String returns a debug representation of Event.
func (e Event) String() string {
	return fmt.Sprintf("Event{ID=%s, Type=%s, Source=%s, Timestamp=%s}", e.ID, e.Type, e.Source, e.Timestamp.Format(time.RFC3339Nano))
}
