package eventregistry

import "time"

type ClassSessionScheduledEvent struct {
	SessionID string    `json:"session_id"`
	CourseID  string    `json:"course_id"`
	CohortID  string    `json:"cohort_id"`
	StartISO  time.Time `json:"start_iso"`
	EndISO    time.Time `json:"end_iso"`
	TimeZone  string    `json:"time_zone"`
	RoomID    string    `json:"room_id,omitempty"`
}

type SessionCancelledEvent struct {
	SessionID string `json:"session_id"`
	Reason    string `json:"reason,omitempty"`
}

type CourseStartTriggerEvent struct {
	CourseID  string    `json:"course_id"`
	CohortID  string    `json:"cohort_id,omitempty"`
	SessionID string    `json:"session_id,omitempty"`
	StartISO  time.Time `json:"start_iso"`
	TimeZone  string    `json:"time_zone"`
}

type CourseEndTriggerEvent struct {
	CourseID  string    `json:"course_id"`
	CohortID  string    `json:"cohort_id,omitempty"`
	SessionID string    `json:"session_id,omitempty"`
	EndISO    time.Time `json:"end_iso"`
	TimeZone  string    `json:"time_zone"`
}

type SessionStartingReminderEvent struct {
	SessionID    string    `json:"session_id"`
	CourseID     string    `json:"course_id"`
	CohortID     string    `json:"cohort_id"`
	StartISO     time.Time `json:"start_iso"`
	TimeZone     string    `json:"time_zone"`
	MinutesUntil int       `json:"minutes_until"`
	RoomID       string    `json:"room_id,omitempty"`
	LearnerIDs   []string  `json:"learner_ids,omitempty"`
}

type SessionEndingReminderEvent struct {
	SessionID    string    `json:"session_id"`
	CourseID     string    `json:"course_id"`
	CohortID     string    `json:"cohort_id"`
	EndISO       time.Time `json:"end_iso"`
	TimeZone     string    `json:"time_zone"`
	MinutesUntil int       `json:"minutes_until"`
}

type CourseUpdateReminderEvent struct {
	CourseID      string   `json:"course_id"`
	CohortID      string   `json:"cohort_id,omitempty"`
	UpdateType    string   `json:"update_type"` // "session_scheduled", "session_cancelled", "room_changed", etc.
	Message       string   `json:"message"`
	SessionID     string   `json:"session_id,omitempty"`
	AffectedUsers []string `json:"affected_users,omitempty"`
}
