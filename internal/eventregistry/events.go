package eventregistry

// DummyEntityCreatedEvent is emitted when a dummy entity is created.
type DummyEntityCreatedEvent struct {
	ID         string `json:"id"`
	ProjectID  int64  `json:"project_id"`
	OccurredAt string `json:"occurred_at"` // RFC3339 UTC
}

// DummyEntityUpdatedEvent is emitted when a dummy entity is updated.
type DummyEntityUpdatedEvent struct {
	ID         string `json:"id"`
	ProjectID  int64  `json:"project_id"`
	OccurredAt string `json:"occurred_at"` // RFC3339 UTC
}

// DummyEntityDeletedEvent is emitted when a dummy entity is deleted.
type DummyEntityDeletedEvent struct {
	ID         string `json:"id"`
	ProjectID  int64  `json:"project_id"`
	OccurredAt string `json:"occurred_at"` // RFC3339 UTC
}
