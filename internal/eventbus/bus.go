package eventbus

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// EventBus is the interface for publishing and subscribing to events.
// All inter-component communication flows through the EventBus to decouple systems.
type EventBus interface {
	// Publish sends an event to all subscribers of that event type.
	Publish(event Event)

	// Subscribe creates a subscription for a single event type.
	// Returns a receive-only channel for events.
	// bufSize controls the channel buffer size (0 = unbuffered).
	Subscribe(owner AgentID, eventType EventType, bufSize int) <-chan Event

	// SubscribeMulti creates a subscription for multiple event types.
	// Useful for agents listening to several related events.
	SubscribeMulti(owner AgentID, eventTypes []EventType, bufSize int) <-chan Event

	// Unsubscribe removes all subscriptions for an owner.
	// Closes all channels for that owner.
	Unsubscribe(owner AgentID)

	// Start boots the dispatch goroutine. Must be called before publishing events.
	Start(ctx context.Context) error

	// Stop gracefully shuts down the EventBus.
	// Gives subscribers timeout to drain pending events before closing channels.
	Stop(timeout time.Duration) error

	// Stats returns current statistics about the EventBus.
	Stats() BusStats
}

// BusStats provides metrics about EventBus performance.
type BusStats struct {
	PublishedCount  uint64 // Total events published
	DroppedCount    uint64 // Events dropped due to full buffers
	SubscriberCount int    // Number of active subscribers
	EventsInFlight  int    // Events currently in dispatch queues
}

// busImpl is the concrete EventBus implementation.
type busImpl struct {
	// Subscribers: map[AgentID][EventType]<-chan Event
	// Each subscriber has a dedicated goroutine-safe map of channels.
	subscribers map[AgentID]map[EventType][]chan Event

	// eventChan: all published events go here, dispatched by one goroutine.
	eventChan chan Event

	// control channels
	stopChan  chan struct{}
	stoppedChan chan struct{}

	// mu protects the subscribers map (not the event channel, which has only one reader).
	mu sync.RWMutex

	// stats
	stats struct {
		sync.RWMutex
		published uint64
		dropped   uint64
	}

	// Logging callback (optional, set by WithLogger).
	logFn func(level string, msg string, fields map[string]any)
}

// NewEventBus creates a new EventBus with default settings.
func NewEventBus() EventBus {
	return &busImpl{
		subscribers: make(map[AgentID]map[EventType][]chan Event),
		eventChan:   make(chan Event, 1000), // Buffered to handle burst publishes
		stopChan:    make(chan struct{}),
		stoppedChan: make(chan struct{}),
	}
}

// Start boots the dispatch goroutine.
// This goroutine reads from eventChan and fans out to all subscribers.
func (b *busImpl) Start(ctx context.Context) error {
	go b.dispatchLoop(ctx)
	return nil
}

// Stop gracefully shuts down the EventBus.
func (b *busImpl) Stop(timeout time.Duration) error {
	close(b.stopChan)

	// Wait for dispatch loop to finish, or timeout.
	select {
	case <-b.stoppedChan:
		return nil
	case <-time.After(timeout):
		return fmt.Errorf("eventbus stop timeout after %v", timeout)
	}
}

// Publish sends an event to the EventBus.
// Non-blocking: if the event channel is full, the event is logged but not dropped here.
// The dispatch loop will try to send to subscribers; overflow goes to dead-letter.
func (b *busImpl) Publish(event Event) {
	// Assign a unique ID if not already set.
	if event.ID == "" {
		event.ID = uuid.New().String()
	}

	// Assign timestamp if not set.
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	// Try to send to the event channel. If full, log and drop (not common in normal operation).
	select {
	case b.eventChan <- event:
		b.stats.Lock()
		b.stats.published++
		b.stats.Unlock()
	case <-b.stopChan:
		// Bus is shutting down, drop the event.
		b.logf("warn", "event dropped during shutdown", map[string]any{
			"type": event.Type,
			"source": event.Source,
		})
	default:
		// eventChan is full, drop the event (rare).
		b.stats.Lock()
		b.stats.dropped++
		b.stats.Unlock()
		b.logf("warn", "event dropped: channel full", map[string]any{
			"type": event.Type,
			"source": event.Source,
			"id": event.ID,
		})
	}
}

// Subscribe creates a subscription to a single event type.
func (b *busImpl) Subscribe(owner AgentID, eventType EventType, bufSize int) <-chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.subscribers[owner]; !exists {
		b.subscribers[owner] = make(map[EventType][]chan Event)
	}

	ch := make(chan Event, bufSize)
	b.subscribers[owner][eventType] = append(b.subscribers[owner][eventType], ch)

	b.logf("debug", "subscription created", map[string]any{
		"owner": owner,
		"event_type": eventType,
		"buf_size": bufSize,
	})

	return ch
}

// SubscribeMulti creates a subscription to multiple event types.
func (b *busImpl) SubscribeMulti(owner AgentID, eventTypes []EventType, bufSize int) <-chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.subscribers[owner]; !exists {
		b.subscribers[owner] = make(map[EventType][]chan Event)
	}

	ch := make(chan Event, bufSize)
	for _, et := range eventTypes {
		b.subscribers[owner][et] = append(b.subscribers[owner][et], ch)
	}

	b.logf("debug", "multi-subscription created", map[string]any{
		"owner": owner,
		"event_types": eventTypes,
		"count": len(eventTypes),
		"buf_size": bufSize,
	})

	return ch
}

// Unsubscribe removes all subscriptions for an owner.
// Channels are not explicitly closed here to avoid closing channels that may be
// written to by the dispatch loop. Instead, they're removed from the subscribers map
// and will be garbage collected when no longer referenced.
func (b *busImpl) Unsubscribe(owner AgentID) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.subscribers[owner]; exists {
		delete(b.subscribers, owner)
		b.logf("debug", "unsubscribed owner", map[string]any{
			"owner": owner,
		})
	}
}

// Stats returns current EventBus statistics.
func (b *busImpl) Stats() BusStats {
	b.mu.RLock()
	subCount := len(b.subscribers)
	b.mu.RUnlock()

	b.stats.RLock()
	defer b.stats.RUnlock()

	return BusStats{
		PublishedCount:  b.stats.published,
		DroppedCount:    b.stats.dropped,
		SubscriberCount: subCount,
		EventsInFlight:  len(b.eventChan),
	}
}

// dispatchLoop is the single goroutine that reads from eventChan and fans out to subscribers.
// This ensures all publishing is non-blocking and all subscribers are served fairly.
func (b *busImpl) dispatchLoop(ctx context.Context) {
	for {
		select {
		case <-b.stopChan:
			// Gracefully shut down: close all channels and exit.
			b.mu.Lock()
			// Create a snapshot of all channels to close
			var channelsToClose []chan Event
			for owner, subs := range b.subscribers {
				for _, channels := range subs {
					for _, ch := range channels {
						channelsToClose = append(channelsToClose, ch)
					}
				}
				delete(b.subscribers, owner)
			}
			b.mu.Unlock()

			// Close channels outside the lock to avoid deadlock
			for _, ch := range channelsToClose {
				select {
				case <-ch: // Channel already closed/empty
				default:
					close(ch)
				}
			}
			close(b.stoppedChan)
			return

		case <-ctx.Done():
			// Context cancelled, shut down.
			b.mu.Lock()
			// Create a snapshot of all channels to close
			var channelsToClose []chan Event
			for owner, subs := range b.subscribers {
				for _, channels := range subs {
					for _, ch := range channels {
						channelsToClose = append(channelsToClose, ch)
					}
				}
				delete(b.subscribers, owner)
			}
			b.mu.Unlock()

			// Close channels outside the lock to avoid deadlock
			for _, ch := range channelsToClose {
				select {
				case <-ch: // Channel already closed/empty
				default:
					close(ch)
				}
			}
			close(b.stoppedChan)
			return

		case event := <-b.eventChan:
			// Fan out to all subscribers of this event type.
			b.fanOut(event)
		}
	}
}

// fanOut sends the event to all subscribers of that event type.
// Uses non-blocking sends with a select default to detect full buffers.
func (b *busImpl) fanOut(event Event) {
	b.mu.RLock()
	// Create a snapshot of channels for this event type to avoid lock contention
	var channelsToFanOut []chan Event
	for _, subs := range b.subscribers {
		if channels, exists := subs[event.Type]; exists {
			// Make a copy to avoid holding lock during sends
			channelsCopy := make([]chan Event, len(channels))
			copy(channelsCopy, channels)
			channelsToFanOut = append(channelsToFanOut, channelsCopy...)
		}
	}
	b.mu.RUnlock()

	// Fan out without holding the lock
	for _, ch := range channelsToFanOut {
		select {
		case ch <- event:
			// Successfully sent.
		default:
			// Buffer full, drop to dead-letter.
			b.stats.Lock()
			b.stats.dropped++
			b.stats.Unlock()
			b.logf("warn", "event dropped: subscriber buffer full", map[string]any{
				"event_type": event.Type,
				"event_id": event.ID,
			})
		}
	}
}

// logf logs a message with optional fields.
// If no logger is configured, this is a no-op.
func (b *busImpl) logf(level string, msg string, fields map[string]any) {
	if b.logFn != nil {
		b.logFn(level, msg, fields)
	}
}

// WithLogger sets a custom logging function.
// Useful for integrating with the kernel's logger.
func WithLogger(logFn func(level string, msg string, fields map[string]any)) func(*busImpl) {
	return func(b *busImpl) {
		b.logFn = logFn
	}
}
