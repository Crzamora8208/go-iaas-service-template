package eventregistry

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
)

// EventPublisher defines the interface for publishing events.
type EventPublisher interface {
	Publish(subject string, payload any) error
}

// Publisher implements EventPublisher using a shared NATS connection.
type Publisher struct{ nc *nats.Conn }

// NewPublisher creates a Publisher. nc may be nil (Publish becomes a no-op).
func NewPublisher(nc *nats.Conn) *Publisher { return &Publisher{nc: nc} }

// Publish marshals payload and sends it to the given NATS subject.
func (p *Publisher) Publish(subject string, payload interface{}) error {
	if p == nil || p.nc == nil {
		return nil
	}
	if _, ok := knownSubjects[subject]; !ok {
		return fmt.Errorf("eventregistry: unknown NATS subject %q", subject)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("eventregistry: marshal error: %w", err)
	}
	return p.nc.Publish(subject, data)
}
