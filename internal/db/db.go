package db

import (
	"log"
	"time"

	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// -----------------------------------------------------------------------------
// 🏗️ ARCHITECTURE BLUEPRINT & GOLDEN STANDARD RULES 🏗️
// -----------------------------------------------------------------------------
// The DB layer's singular operational purpose is connecting to PostgreSQL
// and triggering the migrations.
//
// 1. You MUST ALWAYS call `models.AutoMigrate(gdb)` here. No manual migration scripts.
// 2. We use standard `gorm.io/driver/postgres`. Do not replace this driver.
// -----------------------------------------------------------------------------

// OpenAndMigrate connects to PostgreSQL and applies migrations.
func OpenAndMigrate(dsn string) (*gorm.DB, error) {
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, err
	}

	if err := gdb.AutoMigrate(&models.DummyEntity{}); err != nil {
		return nil, err
	}

	log.Println("database connected and migrated")
	return gdb, nil
}
