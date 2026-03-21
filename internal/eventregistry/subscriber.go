package eventregistry

import "github.com/nats-io/nats.go"

// Subscriber wraps a NATS connection for consuming events.
type Subscriber struct{ nc *nats.Conn }

// NewSubscriber creates a new Subscriber. nc may be nil if NATS is unavailable.
func NewSubscriber(nc *nats.Conn) *Subscriber { return &Subscriber{nc: nc} }

// Subscribe registers a queue-group handler for the given subject.
func (s *Subscriber) Subscribe(subject string, handler func(*nats.Msg) error) (*nats.Subscription, error) {
	eventLogger.Debug().Str("subject", subject).Bool("subscriber_nil", s == nil).Msg("subscribe_start")
	if s == nil || s.nc == nil {
		eventLogger.Debug().Str("subject", subject).Msg("subscribe_failed: nats unavailable")
		return nil, nats.ErrConnectionClosed
	}
	sub, err := s.nc.QueueSubscribe(subject, "workers", func(m *nats.Msg) {
		eventLogger.Debug().Str("subject", subject).Str("reply", m.Reply).Int("payload_size", len(m.Data)).Msg("subscribe_message_received")
		if err := handler(m); err != nil {
			eventLogger.Debug().Err(err).Str("subject", subject).Msg("subscribe_handler_failed")
		}
	})
	if err != nil {
		eventLogger.Debug().Err(err).Str("subject", subject).Msg("subscribe_failed")
		return nil, err
	}
	eventLogger.Debug().Str("subject", subject).Msg("subscribe_success")
	return sub, nil
}
