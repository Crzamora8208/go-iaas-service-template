package eventregistry

import "time"

// Event payloads
type DraftCreatedEvent struct {
	CourseID  string `json:"course_id"`
	VersionID string `json:"version_id"`
	Code      string `json:"code"`
	Title     string `json:"title"`
}

// authoring.v1.draft.published
type DraftPublishedEvent struct {
	CourseID    string                  `json:"course_id"`
	CourseCode  string                  `json:"course_code"`
	CourseTitle string                  `json:"course_title"`
	VersionID   string                  `json:"version_id"`
	PublishedAt *time.Time              `json:"published_at"`
	Sections    []DraftPublishedSection `json:"sections"`
}

type DraftPublishedSection struct {
	ID       string               `json:"id"`
	Title    string               `json:"title"`
	Position int                  `json:"position"`
	Units    []DraftPublishedUnit `json:"units"`
}

type DraftPublishedUnit struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	DocumentID string `json:"document_id"`
	Position   int    `json:"position"`
}

// authoring.v1.section.added
type SectionAddedEvent struct {
	VersionID string `json:"version_id"`
	SectionID string `json:"section_id"`
	Title     string `json:"title"`
	Position  int    `json:"position"`
}

// authoring.v1.unit.added
type UnitAddedEvent struct {
	SectionID  string `json:"section_id"`
	UnitID     string `json:"unit_id"`
	Title      string `json:"title"`
	Position   int    `json:"position"`
	DocumentID string `json:"document_id"`
}

// authoring.v1.section.updated
type SectionUpdatedEvent struct {
	SectionID string `json:"section_id"`
	Title     string `json:"title"`
	Position  int    `json:"position"`
}

// authoring.v1.section.deleted
type SectionDeletedEvent struct {
	SectionID string `json:"section_id"`
}

// authoring.v1.unit.updated
type UnitUpdatedEvent struct {
	UnitID     string `json:"unit_id"`
	Title      string `json:"title"`
	Position   int    `json:"position"`
	DocumentID string `json:"document_id"`
}

// authoring.v1.unit.deleted
type UnitDeletedEvent struct {
	UnitID string `json:"unit_id"`
}

// authoring.v1.course.unpublished
type CourseUnpublishedEvent struct {
	CourseID  string `json:"course_id"`
	VersionID string `json:"version_id"`
}

// authoring.v1.instructor.created
type InstructorCreatedEvent struct {
	InstructorID string `json:"instructor_id"`
	UserID       string `json:"user_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
}

// authoring.v1.instructor.updated
type InstructorUpdatedEvent struct {
	InstructorID string `json:"instructor_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
}

// authoring.v1.instructor.deleted
type InstructorDeletedEvent struct {
	InstructorID string `json:"instructor_id"`
}

// authoring.v1.draft.updated
type DraftUpdatedEvent struct {
	CourseID  string `json:"course_id"`
	VersionID string `json:"version_id"`
	Title     string `json:"title"`
}

// authoring.v1.draft.deleted
type DraftDeletedEvent struct {
	CourseID  string `json:"course_id"`
	VersionID string `json:"version_id"`
}

// authoring.v1.draftfromversion.created
type DraftFromVersionCreatedEvent struct {
	CourseID        string  `json:"course_id"`
	VersionID       string  `json:"version_id"`
	SourceVersion   *string `json:"source_version"`
	Version         string  `json:"version"`
	InstructorCount int     `json:"instructor_count"`
}
