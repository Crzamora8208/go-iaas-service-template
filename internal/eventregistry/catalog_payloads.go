package eventregistry

import "time"

// Event payloads
type CourseEvent struct {
	ID          string    `json:"id"`
	Title       string    `json:"title,omitempty"`
	Description string    `json:"description,omitempty"`
	Level       string    `json:"level,omitempty"`
	Status      string    `json:"status,omitempty"`
	ContentIDs  []string  `json:"content_ids,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CoursePublishedDraftEvent struct {
	ID          string   `json:"course_id"`
	Title       string   `json:"course_title"`
	Code        string   `json:"course_code"`
	Description string   `json:"description"`
	Level       string   `json:"level"`
	ContentIDs  []string `json:"content_ids"`
}

type PolicyChangedEvent struct {
	// Kept generic; downstream services can decide action.
	Reason string `json:"reason,omitempty"`
}

// LearningPathEvent mirrors CourseEvent for symmetry
type LearningPathEvent struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at"`
}
