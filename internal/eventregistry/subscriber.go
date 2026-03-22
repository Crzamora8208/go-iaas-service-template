package eventregistry

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
)

const (
	defaultQueueGroup       = "workers"
	defaultDeadLetterSuffix = ".dlq"
)

// Subscriber wraps a NATS connection for consuming events.
type Subscriber struct {
	nc               *nats.Conn
	queueGroup       string
	deadLetterSuffix string
}

// SubscriberOption configures subscriber behavior.
type SubscriberOption func(*Subscriber)

// WithQueueGroup configures the queue group used by QueueSubscribe.
func WithQueueGroup(queueGroup string) SubscriberOption {
	return func(s *Subscriber) {
		s.queueGroup = strings.TrimSpace(queueGroup)
	}
}

// WithDeadLetterSuffix configures the suffix used for DLQ subjects.
// Set to empty string to disable dead-letter publishing.
func WithDeadLetterSuffix(suffix string) SubscriberOption {
	return func(s *Subscriber) {
		s.deadLetterSuffix = strings.TrimSpace(suffix)
	}
}

// NewSubscriber creates a new Subscriber. nc may be nil if NATS is unavailable.
func NewSubscriber(nc *nats.Conn, opts ...SubscriberOption) *Subscriber {
	s := &Subscriber{
		nc:               nc,
		queueGroup:       defaultQueueGroup,
		deadLetterSuffix: defaultDeadLetterSuffix,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Subscribe registers a queue-group handler for the given subject.
func (s *Subscriber) Subscribe(subject string, handler func(*nats.Msg) error) (*nats.Subscription, error) {
	subject = strings.TrimSpace(subject)
	eventLogger.Debug().Str("subject", subject).Bool("subscriber_nil", s == nil).Msg("subscribe_start")
	if s == nil || s.nc == nil {
		eventLogger.Error().Str("subject", subject).Msg("subscribe_failed: nats unavailable")
		return nil, nats.ErrConnectionClosed
	}
	if subject == "" {
		err := errors.New("eventregistry: subject is required")
		eventLogger.Error().Err(err).Msg("subscribe_failed")
		return nil, err
	}
	if !IsKnownSubject(subject) {
		err := fmt.Errorf("eventregistry: unknown NATS subject %q", subject)
		eventLogger.Error().Err(err).Str("subject", subject).Msg("subscribe_failed")
		return nil, err
	}
	if handler == nil {
		err := errors.New("eventregistry: handler is required")
		eventLogger.Error().Err(err).Str("subject", subject).Msg("subscribe_failed")
		return nil, err
	}
	queueGroup := strings.TrimSpace(s.queueGroup)
	if queueGroup == "" {
		err := errors.New("eventregistry: queue group is required")
		eventLogger.Error().Err(err).Str("subject", subject).Msg("subscribe_failed")
		return nil, err
	}

	sub, err := s.nc.QueueSubscribe(subject, queueGroup, func(m *nats.Msg) {
		eventLogger.Debug().Str("subject", subject).Str("queue_group", queueGroup).Str("reply", m.Reply).Int("payload_size", len(m.Data)).Msg("subscribe_message_received")
		if err := handler(m); err != nil {
			eventLogger.Error().Err(err).Str("subject", subject).Str("queue_group", queueGroup).Msg("subscribe_handler_failed")
			s.publishDeadLetter(subject, m, err)
		}
	})
	if err != nil {
		eventLogger.Error().Err(err).Str("subject", subject).Str("queue_group", queueGroup).Msg("subscribe_failed")
		return nil, err
	}
	eventLogger.Debug().Str("subject", subject).Str("queue_group", queueGroup).Msg("subscribe_success")
	return sub, nil
}

// SubscribeSubject registers a queue-group handler using a typed subject.
func (s *Subscriber) SubscribeSubject(subject Subject, handler func(*nats.Msg) error) (*nats.Subscription, error) {
	return s.Subscribe(subject.String(), handler)
}

// SubscribeJSON registers a typed JSON handler for the given subject.
func SubscribeJSON[T any](s *Subscriber, subject Subject, handler func(*nats.Msg, T) error) (*nats.Subscription, error) {
	return s.SubscribeSubject(subject, func(m *nats.Msg) error {
		var payload T
		if err := json.Unmarshal(m.Data, &payload); err != nil {
			return fmt.Errorf("eventregistry: failed to decode message payload: %w", err)
		}
		return handler(m, payload)
	})
}

func (s *Subscriber) publishDeadLetter(subject string, msg *nats.Msg, handlerErr error) {
	suffix := strings.TrimSpace(s.deadLetterSuffix)
	if suffix == "" {
		eventLogger.Debug().Str("subject", subject).Msg("subscribe_handler_failed_dlq_disabled")
		return
	}
	dlqSubject := subject + suffix
	dlqMsg := &nats.Msg{
		Subject: dlqSubject,
		Data:    msg.Data,
		Header:  nats.Header{},
	}
	dlqMsg.Header.Set("x-original-subject", subject)
	dlqMsg.Header.Set("x-handler-error", handlerErr.Error())
	if msg.Reply != "" {
		dlqMsg.Header.Set("x-original-reply", msg.Reply)
	}
	if err := s.nc.PublishMsg(dlqMsg); err != nil {
		eventLogger.Error().Err(err).Str("subject", subject).Str("dlq_subject", dlqSubject).Msg("subscribe_dead_letter_publish_failed")
		return
	}
	eventLogger.Warn().Str("subject", subject).Str("dlq_subject", dlqSubject).Msg("subscribe_dead_letter_published")
}
