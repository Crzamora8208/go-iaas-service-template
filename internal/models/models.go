package models

// Role represents user roles in LMS context
type Role string

const (
	RoleUnspecified Role = "unspecified"
	RoleLearner     Role = "learner"
	RoleInstructor  Role = "instructor"
	RoleAdmin       Role = "admin"
)

// StreamKind represents the type of stream
type StreamKind string

const (
	StreamKindDirect       StreamKind = "direct"
	StreamKindGroup        StreamKind = "group"
	StreamKindAnnouncement StreamKind = "announcement"
)
