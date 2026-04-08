package ledger

import (
	"time"
)

// OrderStatus represents the lifecycle state of an order intent.
type OrderStatus string

const (
	OrderStatusCreated        OrderStatus = "CREATED"        // Initial state, just created
	OrderStatusSubmitted      OrderStatus = "SUBMITTED"      // Sent to broker, awaiting fill
	OrderStatusFilled         OrderStatus = "FILLED"         // Fully or partially filled
	OrderStatusMonitoring     OrderStatus = "MONITORING"     // Filled, now being monitored for exits
	OrderStatusExitTriggered  OrderStatus = "EXIT_TRIGGERED" // Exit signal fired (stop-loss, TP, or trail)
	OrderStatusClosed         OrderStatus = "CLOSED"         // Position fully exited
	OrderStatusRejected       OrderStatus = "REJECTED"       // Failed validation before submission
	OrderStatusCancelled      OrderStatus = "CANCELLED"      // User cancelled or broker rejected
)

// ExitReason describes why a position was exited.
type ExitReason string

const (
	ExitReasonStopLoss      ExitReason = "STOP_LOSS"       // Hit stop-loss price
	ExitReasonTakeProfit    ExitReason = "TAKE_PROFIT"     // Hit take-profit target
	ExitReasonTrailingStop  ExitReason = "TRAILING_STOP"   // Trailing stop triggered
	ExitReasonManual        ExitReason = "MANUAL"          // User cancelled
	ExitReasonThesisExpiry  ExitReason = "THESIS_EXPIRY"   // Thesis conviction decayed below threshold
	ExitReasonCircuitBreaker ExitReason = "CIRCUIT_BREAKER" // Circuit breaker triggered
	ExitReasonGovernance    ExitReason = "GOVERNANCE"      // Governance rule violation
)

// OrderIntent represents a complete trade thesis and its lifecycle through the system.
type OrderIntent struct {
	// Identity
	IntentID string // Unique ID for this order intent
	AgentID  string // Which agent created this intent
	ThesisID string // Reference to the thesis that prompted this order

	// Trade Definition
	Symbol          string  // Stock symbol (e.g., "AAPL")
	Direction       string  // "BUY" or "SELL"
	PlannedQty      float64 // Intended quantity to buy/sell
	FilledQty       float64 // Actual quantity filled
	AvgEntryPrice   float64 // Average fill price
	StopLossPrice   float64 // Hard stop-loss level
	TrailingStopPct float64 // Trailing stop percentage (e.g., 0.05 for 5%)
	TrailingStopLvl float64 // Current trailing stop level
	HighestSinceEntry float64 // Highest price since entry (for trailing calcs)

	// Skills
	ScanSkillIDs  []string // Which scan skills produced this thesis
	EntrySkillIDs []string // Which entry skills validated this entry
	ExitSkillIDs  []string // Which exit skills govern monitoring

	// Broker Integration
	BrokerOrderID string // Broker's order ID (once submitted)

	// Exit Tracking
	ExitReason      ExitReason // Why the position was exited
	AvgExitPrice    float64    // Average exit price
	RealizedPnLUSD  float64    // P&L in dollars
	RiskRatioActual float64    // Actual risk:reward ratio

	// Status
	Status OrderStatus // Current lifecycle state

	// Timestamps
	CreatedAt  time.Time // When this intent was created
	SubmittedAt time.Time // When submitted to broker
	FilledAt   time.Time // When first fill occurred
	ClosedAt   time.Time // When position fully closed
	UpdatedAt  time.Time // Last update timestamp
}

// IsActive returns true if the position is still open (not fully exited).
func (o *OrderIntent) IsActive() bool {
	return o.Status == OrderStatusFilled || o.Status == OrderStatusMonitoring || o.Status == OrderStatusExitTriggered
}

// IsClosed returns true if the position is fully closed.
func (o *OrderIntent) IsClosed() bool {
	return o.Status == OrderStatusClosed || o.Status == OrderStatusRejected || o.Status == OrderStatusCancelled
}

// RiskAmount returns the dollar amount at risk (entry - stop).
func (o *OrderIntent) RiskAmount() float64 {
	if o.Direction == "BUY" {
		return (o.AvgEntryPrice - o.StopLossPrice) * o.FilledQty
	}
	// SELL: risk is stop - entry
	return (o.StopLossPrice - o.AvgEntryPrice) * o.FilledQty
}

// CurrentPrice returns the most recent price for this position (for monitoring).
// Note: this would be fetched from PriceCache at runtime.
func (o *OrderIntent) PositionValue(currentPrice float64) float64 {
	return currentPrice * o.FilledQty
}
