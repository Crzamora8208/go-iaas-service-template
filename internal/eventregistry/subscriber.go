package eventregistry

import "github.com/nats-io/nats.go"

// internal/eventregistry/subscriber.go
type Subscriber struct{ nc *nats.Conn }

func NewSubscriber(nc *nats.Conn) *Subscriber { return &Subscriber{nc: nc} }

func (s *Subscriber) Subscribe(subject string, handler func(*nats.Msg) error) (*nats.Subscription, error) {
	// Same runtime guard as Publish
	return s.nc.QueueSubscribe(subject, "workers", func(m *nats.Msg) {
		// generic error handling wrapper
		if err := handler(m); err != nil {
			// send to DLQ, log, etc.
		}
	})
}
