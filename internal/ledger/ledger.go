package ledger

import (
	"context"
	"time"
)

// OrderLedger defines the contract for order persistence.
// Implementations must be thread-safe.
type OrderLedger interface {
	// Create stores a new OrderIntent in the ledger.
	Create(ctx context.Context, intent *OrderIntent) error

	// UpdateStatus updates the status and optional fields of an order intent.
	UpdateStatus(ctx context.Context, intentID string, status OrderStatus, fields map[string]any) error

	// GetByStatus retrieves all intents with a given status (e.g., MONITORING, FILLED).
	GetByStatus(ctx context.Context, status OrderStatus) ([]OrderIntent, error)

	// GetByID retrieves a single intent by its ID.
	GetByID(ctx context.Context, intentID string) (*OrderIntent, error)

	// GetByAgentID retrieves all intents created by a specific agent.
	GetByAgentID(ctx context.Context, agentID string) ([]OrderIntent, error)

	// ListAll retrieves intents with pagination.
	ListAll(ctx context.Context, limit, offset int) ([]OrderIntent, error)

	// GetBySymbol retrieves all intents for a given symbol (open and closed).
	GetBySymbol(ctx context.Context, symbol string) ([]OrderIntent, error)

	// GetOpenPositions retrieves all currently MONITORING intents.
	// Critical for Eyes to discover positions without relying on EventBus.
	GetOpenPositions(ctx context.Context) ([]OrderIntent, error)

	// Close all resources (DB connections, etc.).
	Close(ctx context.Context) error
}

// AuditEntry represents a record of an action taken in the system.
type AuditEntry struct {
	EntryID   string    // Unique ID
	Timestamp time.Time // When this action occurred
	AgentID   string    // Which agent took the action
	Action    string    // Type of action (e.g., "ORDER_SUBMITTED", "EXIT_TRIGGERED")
	IntentID  string    // Reference to order intent (if applicable)
	Decision  string    // The decision made (e.g., "ACCEPTED", "REJECTED")
	Reason    string    // Why (validation failure, governance block, etc.)
	RiskLevel string    // Risk assessment at time of action
}

// AuditLog defines the contract for audit trail persistence.
type AuditLog interface {
	// Log records an action to the audit trail.
	Log(ctx context.Context, entry *AuditEntry) error

	// GetByIntentID retrieves all audit entries for a given order intent.
	GetByIntentID(ctx context.Context, intentID string) ([]AuditEntry, error)

	// GetByAgent retrieves all audit entries from a specific agent.
	GetByAgent(ctx context.Context, agentID string, limit, offset int) ([]AuditEntry, error)
}
