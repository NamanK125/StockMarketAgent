package eventbus

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// DeadLetterQueue tracks events that couldn't be delivered to subscribers.
// Useful for debugging subscriber buffer overflows or slow subscribers.
type DeadLetterQueue struct {
	mu       sync.RWMutex
	events   []DeadLetterEntry
	maxSize  int // Maximum entries to keep (circular buffer)
	dropped  int // Count of entries discarded due to maxSize
}

// DeadLetterEntry represents a single dead-lettered event.
type DeadLetterEntry struct {
	Event       Event
	Reason      string
	Timestamp   time.Time
	FailedOwner AgentID // Agent that failed to receive it
}

// NewDeadLetterQueue creates a new DLQ with the given maximum size.
func NewDeadLetterQueue(maxSize int) *DeadLetterQueue {
	return &DeadLetterQueue{
		events:  make([]DeadLetterEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

// Record adds an entry to the DLQ.
func (d *DeadLetterQueue) Record(event Event, reason string, failedOwner AgentID) {
	d.mu.Lock()
	defer d.mu.Unlock()

	entry := DeadLetterEntry{
		Event:       event,
		Reason:      reason,
		Timestamp:   time.Now(),
		FailedOwner: failedOwner,
	}

	if len(d.events) >= d.maxSize {
		// Circular buffer: remove oldest entry.
		d.events = d.events[1:]
		d.dropped++
	}

	d.events = append(d.events, entry)
}

// Entries returns a copy of all current DLQ entries.
func (d *DeadLetterQueue) Entries() []DeadLetterEntry {
	d.mu.RLock()
	defer d.mu.RUnlock()

	entries := make([]DeadLetterEntry, len(d.events))
	copy(entries, d.events)
	return entries
}

// Clear removes all entries from the DLQ.
func (d *DeadLetterQueue) Clear() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.events = d.events[:0]
}

// Stats returns statistics about the DLQ.
func (d *DeadLetterQueue) Stats() DeadLetterStats {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return DeadLetterStats{
		EntriesCount: len(d.events),
		DroppedCount: d.dropped,
	}
}

// DeadLetterStats provides DLQ metrics.
type DeadLetterStats struct {
	EntriesCount int // Current entries in queue
	DroppedCount int // Entries discarded due to size limit
}

// LoggingMiddleware wraps an EventBus with structured logging.
// Every Publish/Subscribe/Unsubscribe operation is logged.
type LoggingMiddleware struct {
	bus    EventBus
	logFn  func(level string, msg string, fields map[string]any)
	dlq    *DeadLetterQueue
}

// NewLoggingMiddleware creates a logging middleware wrapper.
func NewLoggingMiddleware(bus EventBus, logFn func(level string, msg string, fields map[string]any)) *LoggingMiddleware {
	return &LoggingMiddleware{
		bus:   bus,
		logFn: logFn,
		dlq:   NewDeadLetterQueue(1000),
	}
}

// Publish logs the event and forwards to the wrapped bus.
func (m *LoggingMiddleware) Publish(event Event) {
	m.logFn("debug", "event published", map[string]any{
		"event_id": event.ID,
		"event_type": event.Type,
		"source": event.Source,
		"timestamp": event.Timestamp.Format(time.RFC3339Nano),
	})
	m.bus.Publish(event)
}

// Subscribe logs the subscription and forwards to the wrapped bus.
func (m *LoggingMiddleware) Subscribe(owner AgentID, eventType EventType, bufSize int) <-chan Event {
	m.logFn("debug", "subscription created", map[string]any{
		"owner": owner,
		"event_type": eventType,
		"buf_size": bufSize,
	})
	return m.bus.Subscribe(owner, eventType, bufSize)
}

// SubscribeMulti logs the multi-subscription and forwards to the wrapped bus.
func (m *LoggingMiddleware) SubscribeMulti(owner AgentID, eventTypes []EventType, bufSize int) <-chan Event {
	m.logFn("debug", "multi-subscription created", map[string]any{
		"owner": owner,
		"event_count": len(eventTypes),
		"buf_size": bufSize,
	})
	return m.bus.SubscribeMulti(owner, eventTypes, bufSize)
}

// Unsubscribe logs the unsubscription and forwards to the wrapped bus.
func (m *LoggingMiddleware) Unsubscribe(owner AgentID) {
	m.logFn("debug", "unsubscribed owner", map[string]any{
		"owner": owner,
	})
	m.bus.Unsubscribe(owner)
}

// Start forwards to the wrapped bus.
func (m *LoggingMiddleware) Start(ctx context.Context) error {
	m.logFn("info", "eventbus starting", nil)
	return m.bus.Start(ctx)
}

// Stop forwards to the wrapped bus.
func (m *LoggingMiddleware) Stop(timeout time.Duration) error {
	m.logFn("info", "eventbus stopping", map[string]any{
		"timeout_ms": timeout.Milliseconds(),
	})
	return m.bus.Stop(timeout)
}

// Stats forwards to the wrapped bus and augments with DLQ stats.
func (m *LoggingMiddleware) Stats() BusStats {
	return m.bus.Stats()
}

// DeadLetterStats returns DLQ statistics.
func (m *LoggingMiddleware) DeadLetterStats() DeadLetterStats {
	return m.dlq.Stats()
}

// GetDeadLetterEntries returns all current DLQ entries.
func (m *LoggingMiddleware) GetDeadLetterEntries() []DeadLetterEntry {
	return m.dlq.Entries()
}

// ClearDeadLetter clears the DLQ.
func (m *LoggingMiddleware) ClearDeadLetter() {
	m.dlq.Clear()
}

// MetricsCollector tracks event metrics per type.
// Useful for monitoring performance.
type MetricsCollector struct {
	mu          sync.RWMutex
	eventCounts map[EventType]uint64      // How many events of each type
	eventTimes  map[EventType][]time.Time // Recent timestamps for rate calculation
}

// NewMetricsCollector creates a new metrics collector.
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		eventCounts: make(map[EventType]uint64),
		eventTimes:  make(map[EventType][]time.Time),
	}
}

// RecordEvent records an event for metrics.
func (m *MetricsCollector) RecordEvent(eventType EventType) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.eventCounts[eventType]++

	// Keep last 100 timestamps per event type (for rate calculation).
	times := m.eventTimes[eventType]
	if len(times) >= 100 {
		times = times[1:]
	}
	times = append(times, time.Now())
	m.eventTimes[eventType] = times
}

// GetCount returns the count of events for a given type.
func (m *MetricsCollector) GetCount(eventType EventType) uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.eventCounts[eventType]
}

// GetEventsPerSecond calculates events/second for a given type.
func (m *MetricsCollector) GetEventsPerSecond(eventType EventType) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	times := m.eventTimes[eventType]
	if len(times) < 2 {
		return 0
	}

	// Calculate rate over the time span of the recorded events.
	oldest := times[0]
	newest := times[len(times)-1]
	duration := newest.Sub(oldest).Seconds()

	if duration == 0 {
		return 0
	}

	return float64(len(times)-1) / duration
}

// GetAllCounts returns counts for all event types.
func (m *MetricsCollector) GetAllCounts() map[EventType]uint64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	counts := make(map[EventType]uint64)
	for et, count := range m.eventCounts {
		counts[et] = count
	}
	return counts
}

// String returns a formatted summary of metrics.
func (m *MetricsCollector) String() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var summary string
	for et, count := range m.eventCounts {
		summary += fmt.Sprintf("%s: %d, ", et, count)
	}
	return summary
}
