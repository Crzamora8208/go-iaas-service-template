package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// -----------------------------------------------------------------------------
// 🏗️ ARCHITECTURE BLUEPRINT & GOLDEN STANDARD RULES 🏗️
// -----------------------------------------------------------------------------
// When defining a new Model that interacts with the gRPC service, strictly follow these types:
//
// 1. PRIMARY KEY: Must be named `ID`, typed `uuid.UUID`, and contain the GORM tag:
//    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
// 2. PROJECT ISOLATION: Must contain `ProjectID`, typed `int64`, with the GORM tag:
//    `gorm:"index;not null"`
//    (THIS IS THE ONLY INTEGER ID YOU ARE ALLOWED TO USE).
// 3. DATES: All Date/Time related fields MUST be typed as `*time.Time` (pointer so they can be null)
//    or `time.Time` for standard CreatedAt/UpdatedAt. Do not use strings in the DB layer for dates.
//    Configure GORM's NowFunc to time.Now().UTC() in the DB layer.
// 4. RELATIONSHIPS/ARRAYS: If a model relates to many other things (e.g. ManyToMany indicators),
//    the requested Protobuf payload will use `repeated string`. You MUST flatten this array
//    inside the Service layer into a comma-separated string to store in Postgres:
//    `RelatedEntityIDs string `gorm:"type:text"``
//    Do NOT create join-tables.
// 5. AUTO-MIGRATION: Do NOT define AutoMigrate here. Always place it in `internal/db/db.go`.
// 6. LOGGING: DO NOT include loggers in your service structs. Use interceptors from `obs`.
// -----------------------------------------------------------------------------

// DummyEntity represents a mock entity in the database to showcase the architectural rules.
type DummyEntity struct {
	ID               uuid.UUID  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID        int64      `gorm:"index;not null"`
	Title            string     `gorm:"type:text;not null"`
	Description      string     `gorm:"type:text;not null;default:''"`
	StartDate        *time.Time `gorm:"type:timestamp;not null"`
	RelatedEntityIDs string     `gorm:"type:text;not null;default:''"` // Comma-separated internally, mapped from Protobuf 'repeated string'
	CreatedAt        time.Time  `gorm:"type:timestamp;not null;autoCreateTime"`
	UpdatedAt        time.Time  `gorm:"type:timestamp;not null;autoUpdateTime"`
}

func (m *DummyEntity) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	m.normalizeUTC()
	return nil
}

func (m *DummyEntity) BeforeSave(tx *gorm.DB) (err error) {
	m.normalizeUTC()
	return nil
}

func (m *DummyEntity) normalizeUTC() {
	if m.StartDate != nil {
		t := m.StartDate.UTC()
		m.StartDate = &t
	}
	if !m.CreatedAt.IsZero() {
		m.CreatedAt = m.CreatedAt.UTC()
	}
	if !m.UpdatedAt.IsZero() {
		m.UpdatedAt = m.UpdatedAt.UTC()
	}
}
