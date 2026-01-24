package eventregistry

type EnrollmentCreatedEvent struct {
	EnrollmentID string `json:"enrollment_id"`
	UserID       string `json:"user_id"`
	CourseID     string `json:"course_id"`
}

type EnrollmentCancelledEvent struct {
	EnrollmentID string `json:"enrollment_id"`
	Reason       string `json:"reason"`
}

type SeatLimitReachedEvent struct {
	CourseID string `json:"course_id"`
	Limit    uint32 `json:"limit"`
}
