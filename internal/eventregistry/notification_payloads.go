package eventregistry

// notifications.sent
type NotificationSentEvent struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Success   bool   `json:"success"`
	Timestamp int64  `json:"timestamp"` // Unix seconds (UTC)
}
