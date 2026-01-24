package eventregistry

type AssignmentCreatedEvent struct {
	ID           string `json:"id"`
	CourseID     string `json:"course_id"`
	InstructorID string `json:"instructor_id"`
	Title        string `json:"title"`
}

type AssignmentUpdatedEvent struct {
	ID           string `json:"id"`
	CourseID     string `json:"course_id"`
	InstructorID string `json:"instructor_id"`
	Title        string `json:"title"`
}

type AssignmentDeletedEvent struct {
	ID string `json:"id"`
}
