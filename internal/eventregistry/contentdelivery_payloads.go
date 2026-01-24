package eventregistry

type ContentDeliveryContentCreatedEvent struct {
	ContentID   string `json:"content_id"`
	Title       string `json:"title"`
	DocumentID  string `json:"document_id"`
	PublishedAt string `json:"published_at"`
	CreatedAt   string `json:"created_at"`
}

type ContentDeliveryContentProgressUpdatedEvent struct {
	ContentID       string  `json:"content_id"`
	UserID          string  `json:"user_id"`
	ProgressPercent float64 `json:"progress_percent"`
	ResumeState     string  `json:"resume_state"`
	UpdatedAt       string  `json:"updated_at"`
}
