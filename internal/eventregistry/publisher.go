package eventregistry

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
)

type EventPublisher interface {
	Publish(subject string, payload any) error
}

type Publisher struct{ nc *nats.Conn }

func NewPublisher(nc *nats.Conn) *Publisher { return &Publisher{nc: nc} }

func (p *Publisher) Publish(subject string, payload interface{}) error {
	if p == nil || p.nc == nil {
		return nil
	}
	// Ensure the subject exists in the registry (optional runtime guard)
	if _, ok := knownSubjects[subject]; !ok {
		return fmt.Errorf("unknown NATS subject %s", subject)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return p.nc.Publish(subject, data)
}
