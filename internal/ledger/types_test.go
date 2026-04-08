package ledger

import (
	"testing"
	"time"
)

func TestOrderIntentIsActive(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected bool
	}{
		{name: "FILLED is active", status: OrderStatusFilled, expected: true},
		{name: "MONITORING is active", status: OrderStatusMonitoring, expected: true},
		{name: "EXIT_TRIGGERED is active", status: OrderStatusExitTriggered, expected: true},
		{name: "CLOSED is not active", status: OrderStatusClosed, expected: false},
		{name: "REJECTED is not active", status: OrderStatusRejected, expected: false},
		{name: "CANCELLED is not active", status: OrderStatusCancelled, expected: false},
		{name: "CREATED is not active", status: OrderStatusCreated, expected: false},
		{name: "SUBMITTED is not active", status: OrderStatusSubmitted, expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			intent := &OrderIntent{Status: tt.status}
			if intent.IsActive() != tt.expected {
				t.Errorf("IsActive() = %v, want %v", intent.IsActive(), tt.expected)
			}
		})
	}
}

func TestOrderIntentIsClosed(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected bool
	}{
		{name: "CLOSED is closed", status: OrderStatusClosed, expected: true},
		{name: "REJECTED is closed", status: OrderStatusRejected, expected: true},
		{name: "CANCELLED is closed", status: OrderStatusCancelled, expected: true},
		{name: "FILLED is not closed", status: OrderStatusFilled, expected: false},
		{name: "MONITORING is not closed", status: OrderStatusMonitoring, expected: false},
		{name: "EXIT_TRIGGERED is not closed", status: OrderStatusExitTriggered, expected: false},
		{name: "CREATED is not closed", status: OrderStatusCreated, expected: false},
		{name: "SUBMITTED is not closed", status: OrderStatusSubmitted, expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			intent := &OrderIntent{Status: tt.status}
			if intent.IsClosed() != tt.expected {
				t.Errorf("IsClosed() = %v, want %v", intent.IsClosed(), tt.expected)
			}
		})
	}
}

func TestOrderIntentRiskAmount(t *testing.T) {
	tests := []struct {
		name           string
		direction      string
		entryPrice     float64
		stopPrice      float64
		qty            float64
		expectedRisk   float64
	}{
		{
			name:         "BUY order risk",
			direction:    "BUY",
			entryPrice:   100.0,
			stopPrice:    95.0,
			qty:          10.0,
			expectedRisk: 50.0, // (100-95)*10
		},
		{
			name:         "SELL order risk",
			direction:    "SELL",
			entryPrice:   100.0,
			stopPrice:    105.0,
			qty:          10.0,
			expectedRisk: 50.0, // (105-100)*10
		},
		{
			name:         "zero quantity",
			direction:    "BUY",
			entryPrice:   100.0,
			stopPrice:    95.0,
			qty:          0.0,
			expectedRisk: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			intent := &OrderIntent{
				Direction:      tt.direction,
				AvgEntryPrice:  tt.entryPrice,
				StopLossPrice:  tt.stopPrice,
				FilledQty:      tt.qty,
			}
			risk := intent.RiskAmount()
			if risk != tt.expectedRisk {
				t.Errorf("RiskAmount() = %f, want %f", risk, tt.expectedRisk)
			}
		})
	}
}

func TestOrderIntentPositionValue(t *testing.T) {
	intent := &OrderIntent{
		FilledQty: 10.0,
	}

	currentPrice := 105.0
	expectedValue := 1050.0 // 10 * 105

	value := intent.PositionValue(currentPrice)
	if value != expectedValue {
		t.Errorf("PositionValue() = %f, want %f", value, expectedValue)
	}
}

func TestOrderStatusEnum(t *testing.T) {
	// Verify status constants are defined
	statuses := []OrderStatus{
		OrderStatusCreated,
		OrderStatusSubmitted,
		OrderStatusFilled,
		OrderStatusMonitoring,
		OrderStatusExitTriggered,
		OrderStatusClosed,
		OrderStatusRejected,
		OrderStatusCancelled,
	}

	for _, status := range statuses {
		if status == "" {
			t.Errorf("empty order status found")
		}
	}
}

func TestExitReasonEnum(t *testing.T) {
	// Verify exit reason constants are defined
	reasons := []ExitReason{
		ExitReasonStopLoss,
		ExitReasonTakeProfit,
		ExitReasonTrailingStop,
		ExitReasonManual,
		ExitReasonThesisExpiry,
		ExitReasonCircuitBreaker,
		ExitReasonGovernance,
	}

	for _, reason := range reasons {
		if reason == "" {
			t.Errorf("empty exit reason found")
		}
	}
}

func TestOrderIntentTimestamps(t *testing.T) {
	now := time.Now()
	intent := &OrderIntent{
		IntentID:   "test1",
		CreatedAt:  now,
		SubmittedAt: now.Add(1 * time.Second),
		FilledAt:   now.Add(2 * time.Second),
		ClosedAt:   now.Add(3 * time.Second),
		UpdatedAt:  now.Add(3 * time.Second),
	}

	if intent.CreatedAt.After(intent.SubmittedAt) {
		t.Errorf("CreatedAt should be before SubmittedAt")
	}
	if intent.SubmittedAt.After(intent.FilledAt) {
		t.Errorf("SubmittedAt should be before FilledAt")
	}
	if intent.FilledAt.After(intent.ClosedAt) {
		t.Errorf("FilledAt should be before ClosedAt")
	}
}

func TestOrderIntentSkillIDs(t *testing.T) {
	intent := &OrderIntent{
		ScanSkillIDs:  []string{"scan1", "scan2"},
		EntrySkillIDs: []string{"entry1"},
		ExitSkillIDs:  []string{"exit1", "exit2"},
	}

	// Verify skill IDs are stored correctly
	if len(intent.ScanSkillIDs) != 2 {
		t.Errorf("ScanSkillIDs length = %d, want 2", len(intent.ScanSkillIDs))
	}
	if len(intent.EntrySkillIDs) != 1 {
		t.Errorf("EntrySkillIDs length = %d, want 1", len(intent.EntrySkillIDs))
	}
	if len(intent.ExitSkillIDs) != 2 {
		t.Errorf("ExitSkillIDs length = %d, want 2", len(intent.ExitSkillIDs))
	}
}
