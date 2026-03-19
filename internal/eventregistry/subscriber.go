package eventregistry

import "github.com/nats-io/nats.go"

// Subscriber wraps a NATS connection for consuming events.
type Subscriber struct{ nc *nats.Conn }

// NewSubscriber creates a new Subscriber. nc may be nil if NATS is unavailable.
func NewSubscriber(nc *nats.Conn) *Subscriber { return &Subscriber{nc: nc} }

// Subscribe registers a queue-group handler for the given subject.
func (s *Subscriber) Subscribe(subject string, handler func(*nats.Msg) error) (*nats.Subscription, error) {
	return s.nc.QueueSubscribe(subject, "workers", func(m *nats.Msg) {
		if err := handler(m); err != nil {
			// TODO: log or send to DLQ
		}
	})
}
