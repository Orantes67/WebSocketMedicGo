package port

// EventPublisher is the contract the WebSocket hub must implement.
// The application layer depends only on this interface — it never imports
// the infrastructure/websocket package directly (Dependency Inversion Principle).
//
// Implementations:
//   - infrastructure/websocket.Hub   → real publisher, emits to connected clients
//   - NoopPublisher                  → discards every event (used when hub is absent)
type EventPublisher interface {
	// Publish sends an event to all relevant connected clients.
	// The call is fire-and-forget: if publishing fails the caller must NOT
	// roll back any already-persisted changes.  The DB is always the source of truth.
	Publish(event interface{}) error
}

// NoopPublisher satisfies EventPublisher by silently discarding every event.
// Inject it when no WebSocket hub is registered so the REST API works standalone.
type NoopPublisher struct{}

func NewNoopPublisher() *NoopPublisher { return &NoopPublisher{} }

func (n *NoopPublisher) Publish(_ interface{}) error { return nil }
