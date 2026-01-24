package eventregistry

import "time"

type CertificateIssuedEvent struct {
	CertificateID string    `json:"certificate_id"`
	LearnerID     string    `json:"learner_id"`
	EnrollmentID  string    `json:"enrollment_id"`
	IssuedAt      time.Time `json:"issued_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	CECredits     float32   `json:"ce_credits"`
	PDPoints      float32   `json:"pd_points"`
}

type CertificateRevokedEvent struct {
	CertificateID string    `json:"certificate_id"`
	Reason        string    `json:"reason"`
	RevokedAt     time.Time `json:"revoked_at"`
}
