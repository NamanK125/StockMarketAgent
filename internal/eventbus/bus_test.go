package eventbus

import (
	"context"
	"testing"
	"time"
)

func TestEventBusPublishSubscribe(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := bus.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	// Create a subscriber
	subscriber := AgentID("test-agent")
	events := bus.Subscribe(subscriber, EventThesisProposed, 10)

	// Publish an event
	payload := &ThesisProposedPayload{
		ThesisID:      "thesis-123",
		Symbol:        "AAPL",
		Direction:     "BUY",
		EntryPrice:    150.0,
		StopPrice:     145.0,
		TakeProfit:    160.0,
		Conviction:    85.0,
		Rationale:     "Technical breakout",
		ScanSkillIDs:  []string{"scan_momentum"},
		EntrySkillIDs: []string{"entry_breakout"},
		ExitSkillIDs:  []string{"exit_trailing"},
	}

	event := Event{
		Type:    EventThesisProposed,
		Source:  AgentID("brain"),
		Payload: payload,
	}
	bus.Publish(event)

	// Subscriber should receive it
	select {
	case received := <-events:
		if received.Type != EventThesisProposed {
			t.Errorf("expected EventThesisProposed, got %s", received.Type)
		}
		if received.Source != AgentID("brain") {
			t.Errorf("expected source brain, got %s", received.Source)
		}
		if payload, ok := received.Payload.(*ThesisProposedPayload); ok {
			if payload.ThesisID != "thesis-123" {
				t.Errorf("expected thesis-123, got %s", payload.ThesisID)
			}
		} else {
			t.Errorf("payload not of expected type")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for event")
	}
}

func TestEventBusMultipleSubscribers(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := bus.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	// Create two subscribers to the same event type
	sub1 := bus.Subscribe(AgentID("agent-1"), EventOrderSubmitted, 10)
	sub2 := bus.Subscribe(AgentID("agent-2"), EventOrderSubmitted, 10)

	// Publish an event
	payload := &OrderSubmittedPayload{
		IntentID:      "intent-456",
		BrokerOrderID: "broker-789",
		Symbol:        "TSLA",
		Qty:           100.0,
	}

	event := Event{
		Type:    EventOrderSubmitted,
		Source:  AgentID("hands"),
		Payload: payload,
	}
	bus.Publish(event)

	// Both subscribers should receive it
	received1, ok1 := false, false
	received2, ok2 := false, false

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !received1 {
			select {
			case e := <-sub1:
				if e.Type == EventOrderSubmitted {
					received1 = true
					ok1 = true
				}
			default:
			}
		}

		if !received2 {
			select {
			case e := <-sub2:
				if e.Type == EventOrderSubmitted {
					received2 = true
					ok2 = true
				}
			default:
			}
		}

		if received1 && received2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if !ok1 {
		t.Error("subscriber 1 did not receive event")
	}
	if !ok2 {
		t.Error("subscriber 2 did not receive event")
	}
}

func TestEventBusUnsubscribe(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := bus.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	// Create two subscribers
	agent1 := AgentID("agent-1")
	agent2 := AgentID("agent-2")

	sub1 := bus.Subscribe(agent1, EventPositionOpened, 10)
	sub2 := bus.Subscribe(agent2, EventPositionOpened, 10)

	// Publish first event
	event1 := Event{
		Type:   EventPositionOpened,
		Source: AgentID("eyes"),
	}
	bus.Publish(event1)

	// Both should receive it
	<-sub1
	<-sub2

	// Unsubscribe agent 1
	bus.Unsubscribe(agent1)

	// Publish second event
	event2 := Event{
		Type:   EventPositionOpened,
		Source: AgentID("eyes"),
	}
	bus.Publish(event2)

	// Agent 2 should still receive it
	received := false
	select {
	case <-sub2:
		received = true
	case <-time.After(1 * time.Second):
	}

	if !received {
		t.Error("agent 2 did not receive second event after agent 1 unsubscribed")
	}

	// Agent 1 should not receive the second event (unsubscribed)
	// Give a little time for any pending messages to be sent
	time.Sleep(100 * time.Millisecond)
	select {
	case msg := <-sub1:
		// If we receive anything, it should not be the second event
		if msg.ID == event2.ID {
			t.Error("agent 1 should not receive events after unsubscribe")
		}
	case <-time.After(100 * time.Millisecond):
		// Expected: no more messages
	}
}

func TestEventBusSubscribeMulti(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := bus.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	// Subscribe to multiple event types
	agent := AgentID("governance")
	events := bus.SubscribeMulti(agent, []EventType{
		EventGovernanceBlocked,
		EventGovernanceSectorCap,
		EventGovernanceConflict,
	}, 20)

	// Publish different event types
	event1 := Event{Type: EventGovernanceBlocked, Source: AgentID("governance")}
	event2 := Event{Type: EventGovernanceSectorCap, Source: AgentID("governance")}

	bus.Publish(event1)
	bus.Publish(event2)

	// Should receive both
	received := 0
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && received < 2 {
		select {
		case e := <-events:
			if e.Type == EventGovernanceBlocked || e.Type == EventGovernanceSectorCap {
				received++
			}
		case <-time.After(100 * time.Millisecond):
		}
	}

	if received != 2 {
		t.Errorf("expected 2 events, got %d", received)
	}
}

func TestEventBusStats(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := bus.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	// Create a subscriber
	bus.Subscribe(AgentID("agent-1"), EventCircuitModeChanged, 10)

	// Publish some events
	for i := 0; i < 5; i++ {
		event := Event{
			Type:   EventCircuitModeChanged,
			Source: AgentID("circuit"),
		}
		bus.Publish(event)
	}

	// Give time for dispatch
	time.Sleep(100 * time.Millisecond)

	stats := bus.Stats()
	if stats.PublishedCount < 5 {
		t.Errorf("expected at least 5 published events, got %d", stats.PublishedCount)
	}
	if stats.SubscriberCount != 1 {
		t.Errorf("expected 1 subscriber, got %d", stats.SubscriberCount)
	}
}

func TestEventBusStopTimeout(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	// Stop with timeout should succeed
	err = bus.Stop(2 * time.Second)
	if err != nil {
		t.Errorf("unexpected error on stop: %v", err)
	}
}

func TestDeadLetterQueue(t *testing.T) {
	dlq := NewDeadLetterQueue(10)

	// Record some entries
	event1 := Event{Type: EventThesisProposed, Source: AgentID("brain")}
	event2 := Event{Type: EventOrderSubmitted, Source: AgentID("hands")}

	dlq.Record(event1, "buffer full", AgentID("agent-1"))
	dlq.Record(event2, "buffer full", AgentID("agent-2"))

	entries := dlq.Entries()
	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}

	if entries[0].FailedOwner != AgentID("agent-1") {
		t.Errorf("expected agent-1, got %s", entries[0].FailedOwner)
	}

	// Clear
	dlq.Clear()
	entries = dlq.Entries()
	if len(entries) != 0 {
		t.Errorf("expected 0 entries after clear, got %d", len(entries))
	}
}

func TestLoggingMiddleware(t *testing.T) {
	bus := NewEventBus()
	logCalls := 0

	logFn := func(level string, msg string, fields map[string]any) {
		logCalls++
	}

	middleware := NewLoggingMiddleware(bus, logFn)
	ctx := context.Background()

	err := middleware.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := middleware.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	// Create subscription and publish
	middleware.Subscribe(AgentID("test"), EventThesisProposed, 10)
	middleware.Publish(Event{Type: EventThesisProposed, Source: AgentID("brain")})

	// Give time for async operations
	time.Sleep(100 * time.Millisecond)

	// logFn should have been called (at least for Start, Subscribe, Publish)
	if logCalls < 2 {
		t.Errorf("expected multiple log calls, got %d", logCalls)
	}
}

func TestEventBusEventIDGeneration(t *testing.T) {
	bus := NewEventBus()
	ctx := context.Background()

	err := bus.Start(ctx)
	if err != nil {
		t.Fatalf("failed to start bus: %v", err)
	}

	defer func() {
		err := bus.Stop(5 * time.Second)
		if err != nil {
			t.Logf("stop error: %v", err)
		}
	}()

	subscriber := bus.Subscribe(AgentID("test"), EventOrderFilled, 10)

	// Publish event without ID
	event := Event{
		Type:   EventOrderFilled,
		Source: AgentID("broker"),
	}
	bus.Publish(event)

	// Received event should have an ID
	select {
	case received := <-subscriber:
		if received.ID == "" {
			t.Error("event ID was not generated")
		}
		if received.Timestamp.IsZero() {
			t.Error("event timestamp was not generated")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for event")
	}
}

func TestEventBusEventTypeValidation(t *testing.T) {
	validTypes := []EventType{
		EventThesisProposed,
		EventOrderSubmitted,
		EventPositionOpened,
		EventCircuitModeChanged,
		EventAgentSpawned,
		EventKernelStarted,
	}

	for _, et := range validTypes {
		if !IsValidEventType(et) {
			t.Errorf("event type %s should be valid", et)
		}
	}

	invalidType := EventType("invalid.event.type")
	if IsValidEventType(invalidType) {
		t.Errorf("event type %s should be invalid", invalidType)
	}
}
