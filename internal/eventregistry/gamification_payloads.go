package eventregistry

type GamificationEvent struct {
	UserID         string `json:"user_id"`
	Type           string `json:"type"` // POINTS_EARNED, LEVEL_UP
	Points         int64  `json:"points"`
	Level          int32  `json:"level"`
	OccurredAtUnix int64  `json:"occurred_at_unix"`
}
