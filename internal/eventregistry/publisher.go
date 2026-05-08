package eventregistry

import (
	"encoding/json"
	"fmt"

	"github.com/dynamicops-ltd/go-iaas-service-template/internal/obs"
	"github.com/nats-io/nats.go"
)

var eventLogger = obs.Logger("template", "eventregistry")

// EventPublisher defines the interface for publishing events.
type EventPublisher interface {
	Publish(subject string, payload any) error
	PublishSubject(subject Subject, payload any) error
}

// Publisher implements EventPublisher using a shared NATS connection.
type Publisher struct{ nc *nats.Conn }

// NewPublisher creates a Publisher. nc may be nil (Publish becomes a no-op).
func NewPublisher(nc *nats.Conn) *Publisher { return &Publisher{nc: nc} }

// Publish marshals payload and sends it to the given NATS subject.
func (p *Publisher) Publish(subject string, payload interface{}) error {
	eventLogger.Debug().Str("subject", subject).Bool("publisher_nil", p == nil).Msg("publish_start")
	if p == nil || p.nc == nil {
		eventLogger.Debug().Str("subject", subject).Msg("publish_skipped: nats unavailable")
		return nil
	}
	if !IsKnownSubject(subject) {
		err := fmt.Errorf("eventregistry: unknown NATS subject %q", subject)
		eventLogger.Debug().Err(err).Str("subject", subject).Msg("publish_failed: unknown subject")
		return err
	}
	data, err := json.Marshal(payload)
	if err != nil {
		wrapErr := fmt.Errorf("eventregistry: marshal error: %w", err)
		eventLogger.Debug().Err(wrapErr).Str("subject", subject).Msg("publish_failed: marshal payload")
		return wrapErr
	}
	if err := p.nc.Publish(subject, data); err != nil {
		eventLogger.Debug().Err(err).Str("subject", subject).Msg("publish_failed: nats publish")
		return err
	}
	eventLogger.Debug().Str("subject", subject).Int("payload_size", len(data)).Msg("publish_success")
	return nil
}

// PublishSubject publishes payload to a typed subject.
func (p *Publisher) PublishSubject(subject Subject, payload any) error {
	return p.Publish(subject.String(), payload)
}
