package eventregistry

type ZoomMeetingCreatedEvent struct {
	ConferenceID string `json:"conferenceId"`
	MeetingID    string `json:"meetingId"`
	JoinURL      string `json:"joinUrl"`
}

type ZoomMeetingUpdatedEvent struct {
	ConferenceID string `json:"conferenceId"`
	MeetingID    string `json:"meetingId"`
}

type ZoomMeetingEndedEvent struct {
	ConferenceID string `json:"conferenceId"`
	MeetingID    string `json:"meetingId"`
}

type ConferenceErrorEvent struct {
	ConferenceID string `json:"conferenceId"`
	Code         string `json:"code"`
	Message      string `json:"message"`
}
