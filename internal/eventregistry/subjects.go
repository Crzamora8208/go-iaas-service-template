package eventregistry

import "sort"

// Subject represents a typed NATS subject identifier.
type Subject string

// Subject naming rule:
//
//	<service>.<version>.<entity>.<action>
//
// Example:
//
//	template.v1.dummy_entity.created
const (
	SubjectDummyEntityCreated Subject = "template.v1.dummy_entity.created"
	SubjectDummyEntityUpdated Subject = "template.v1.dummy_entity.updated"
	SubjectDummyEntityDeleted Subject = "template.v1.dummy_entity.deleted"
)

var knownSubjects = map[Subject]struct{}{
	SubjectDummyEntityCreated: {},
	SubjectDummyEntityUpdated: {},
	SubjectDummyEntityDeleted: {},
}

// Subjects returns all registered event subjects for discovery/documentation.
func Subjects() []Subject {
	out := make([]Subject, 0, len(knownSubjects))
	for subject := range knownSubjects {
		out = append(out, subject)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// String returns the wire-format NATS subject.
func (s Subject) String() string {
	return string(s)
}

// IsKnownSubject reports whether a subject is part of the registry.
func IsKnownSubject(subject string) bool {
	_, ok := knownSubjects[Subject(subject)]
	return ok
}
