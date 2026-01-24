package eventregistry

type GradeSubmittedEvent struct {
	CourseID      string  `json:"course_id"`
	LearnerUserID string  `json:"learner_user_id"`
	GradeID       string  `json:"grade_id"`
	GradeItemID   string  `json:"grade_item_id"`
	AssignmentID  string  `json:"assignment_id"`
	AssessmentID  string  `json:"assessment_id"`
	Score         float64 `json:"score"`
	MaxScore      float64 `json:"max_score"`
	TsUnix        int64   `json:"ts_unix"`
}

type GradeFinalizedEvent struct {
	CourseID       string  `json:"course_id"`
	LearnerUserID  string  `json:"learner_user_id"`
	GradeID        string  `json:"grade_id"`
	FinalPercent   float64 `json:"final_percent"` // 0..1
	ManualOverride bool    `json:"manual_override"`
	TsUnix         int64   `json:"ts_unix"`
}
