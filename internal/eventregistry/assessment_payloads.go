package eventregistry

import "time"

type AssessmentStartedEvent struct {
	AttemptID    string    `json:"attempt_id"`
	AssessmentID string    `json:"assessment_id"`
	LearnerID    string    `json:"learner_id"`
	StartedAt    time.Time `json:"started_at"`
}

type AssessmentCompletedEvent struct {
	AttemptID    string    `json:"attempt_id"`
	AssessmentID string    `json:"assessment_id"`
	LearnerID    string    `json:"learner_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
	Score        float64   `json:"score"`
}
