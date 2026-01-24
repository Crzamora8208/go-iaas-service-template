package eventregistry

import "time"

type ProctoringSessionStartedEvent struct {
	SessionID    string    `json:"session_id"`
	AssessmentID string    `json:"assessment_id,omitempty"`
	UserID       string    `json:"user_id,omitempty"`
	IncidentID   string    `json:"incident_id,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
}
type ProctoringSessionEndedEvent struct {
	SessionID    string    `json:"session_id"`
	AssessmentID string    `json:"assessment_id,omitempty"`
	UserID       string    `json:"user_id,omitempty"`
	IncidentID   string    `json:"incident_id,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
}
type ProctoringIncidentFlagEvent struct {
	SessionID    string    `json:"session_id"`
	AssessmentID string    `json:"assessment_id,omitempty"`
	UserID       string    `json:"user_id,omitempty"`
	IncidentID   string    `json:"incident_id,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
}
