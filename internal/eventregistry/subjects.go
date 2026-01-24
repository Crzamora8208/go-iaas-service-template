package eventregistry

// --- Catalog --------------------
const (
	CatalogCoursePublished       = "catalog.v1.course.published"
	CatalogCourseUpdated         = "catalog.v1.course.updated"
	CatalogCourseDeleted         = "catalog.v1.course.deleted"
	CatalogLearningPathPublished = "catalog.v1.learningpath.published"
	CatalogLearningPathUpdated   = "catalog.v1.learningpath.updated"
	CatalogLearningPathDeleted   = "catalog.v1.learningpath.deleted"
)

// --- Course Authoring --------------------
const (
	AuthoringDraftCreated            = "authoring.v1.draft.created"
	AuthoringDraftPublished          = "authoring.v1.draft.published"
	AuthoringSectionAdded            = "authoring.v1.section.added"
	AuthoringUnitAdded               = "authoring.v1.unit.added"
	AuthoringSectionUpdated          = "authoring.v1.section.updated"
	AuthoringSectionDeleted          = "authoring.v1.section.deleted"
	AuthoringUnitUpdated             = "authoring.v1.unit.updated"
	AuthoringUnitDeleted             = "authoring.v1.unit.deleted"
	AuthoringCourseUnpublished       = "authoring.v1.course.unpublished"
	AuthoringInstructorCreated       = "authoring.v1.instructor.created"
	AuthoringInstructorUpdated       = "authoring.v1.instructor.updated"
	AuthoringInstructorDeleted       = "authoring.v1.instructor.deleted"
	AuthoringDraftUpdated            = "authoring.v1.draft.updated"
	AuthoringDraftDeleted            = "authoring.v1.draft.deleted"
	AuthoringDraftFromVersionCreated = "authoring.v1.draftfromversion.created"
)

// --- Content Delivery --------------------
const (
	ContentDeliveryContentCreated         = "delivery.v1.content.created"
	ContentDeliveryContentProgressUpdated = "delivery.v1.content.progress_updated"
)

// --- Enrollment --------------------
const (
	EnrollmentCreated          = "enrollment.v1.created"
	EnrollmentCancelled        = "enrollment.v1.cancelled"
	EnrollmentSeatLimitReached = "enrollment.v1.seat_limit_reached"
)

// --- Assessment --------------------
const (
	AssessmentStarted   = "assessment.v1.started"
	AssessmentCompleted = "assessment.v1.completed"
)

// --- Assignments --------------------
const (
	AssignmentsCreated = "assignments.v1.created"
	AssignmentsUpdated = "assignments.v1.updated"
	AssignmentsDeleted = "assignments.v1.deleted"
)

// --- Gradebook --------------------
const (
	GradeSubmitted = "Grade.submitted"
	GradeFinalized = "Grade.finalized"
)

// --- Certification --------------------
const (
	CertificationIssued  = "certification.v1.issued"
	CertificationRevoked = "certification.v1.revoked"
)

// --- Scheduling --------------------
const (
	SchedulingSessionScheduled        = "scheduling.v1.session.scheduled"
	SchedulingSessionCancelled        = "scheduling.v1.session.cancelled"
	SchedulingCourseStartTrigger      = "scheduling.v1.trigger.course_start"
	SchedulingCourseEndTrigger        = "scheduling.v1.trigger.course_end"
	SchedulingSessionStartingReminder = "scheduling.v1.reminder.session_starting"
	SchedulingSessionEndingReminder   = "scheduling.v1.reminder.session_ending"
	SchedulingCourseUpdateReminder    = "scheduling.v1.reminder.course_update"
)

// --- Conferencing --------------------
const (
	ZoomMeetingCreated = "meeting.v1.created"
	ZoomMeetingUpdated = "meeting.v1.updated"
	ZoomMeetingEnded   = "meeting.v1.ended"
	ConferenceError    = "conference.v1.error"
)

// --- Notification --------------------
const (
	NotificationSent = "notification.v1.sent"
)

// --- RBAC --------------------
const (
	PolicyChanged = "rbac.v1.policy.changed"
)

// --- Discussion Forums --------------------
const (
	ForumActivityPosted    = "forum.v1.activity.posted"
	ForumActivityCommented = "forum.v1.activity.commented"
	ForumActivityReacted   = "forum.v1.activity.reacted"
)

// --- Gamification --------------------
const (
	GamificationActivity = "gamification.v1.event"
)

// --- Proctoring --------------------
const (
	ProctoringSessionStarted = "proctoring.v1.session_started"
	ProctoringSessionEnded   = "proctoring.v1.session_ended"
	ProctoringIncidentFlag   = "proctoring.v1.incident_flag"
)

var knownSubjects = map[string]struct{}{
	CatalogCoursePublished:       {},
	CatalogCourseUpdated:         {},
	CatalogCourseDeleted:         {},
	CatalogLearningPathPublished: {},
	CatalogLearningPathUpdated:   {},
	CatalogLearningPathDeleted:   {},

	AuthoringDraftCreated:            {},
	AuthoringDraftPublished:          {},
	AuthoringSectionAdded:            {},
	AuthoringUnitAdded:               {},
	AuthoringSectionUpdated:          {},
	AuthoringSectionDeleted:          {},
	AuthoringUnitUpdated:             {},
	AuthoringUnitDeleted:             {},
	AuthoringCourseUnpublished:       {},
	AuthoringInstructorCreated:       {},
	AuthoringInstructorUpdated:       {},
	AuthoringInstructorDeleted:       {},
	AuthoringDraftUpdated:            {},
	AuthoringDraftDeleted:            {},
	AuthoringDraftFromVersionCreated: {},

	ContentDeliveryContentCreated:         {},
	ContentDeliveryContentProgressUpdated: {},

	EnrollmentCreated:          {},
	EnrollmentCancelled:        {},
	EnrollmentSeatLimitReached: {},

	AssessmentStarted:   {},
	AssessmentCompleted: {},

	AssignmentsCreated: {},
	AssignmentsUpdated: {},
	AssignmentsDeleted: {},

	GradeSubmitted: {},
	GradeFinalized: {},

	CertificationIssued:  {},
	CertificationRevoked: {},

	SchedulingSessionScheduled:        {},
	SchedulingSessionCancelled:        {},
	SchedulingCourseStartTrigger:      {},
	SchedulingCourseEndTrigger:        {},
	SchedulingSessionStartingReminder: {},
	SchedulingSessionEndingReminder:   {},
	SchedulingCourseUpdateReminder:    {},

	ZoomMeetingCreated: {},
	ZoomMeetingUpdated: {},
	ZoomMeetingEnded:   {},
	ConferenceError:    {},

	NotificationSent: {},

	PolicyChanged: {},

	ForumActivityPosted:    {},
	ForumActivityCommented: {},
	ForumActivityReacted:   {},

	GamificationActivity: {},

	ProctoringSessionStarted: {},
	ProctoringSessionEnded:   {},
	ProctoringIncidentFlag:   {},
}
