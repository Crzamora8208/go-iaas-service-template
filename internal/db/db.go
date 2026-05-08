package db

import (
	"time"

	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/obs"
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
	logger := obs.Logger("template", "db")
	logger.Debug().Msg("open_and_migrate_start")
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		logger.Debug().Err(err).Msg("open_and_migrate_failed: gorm open")
		return nil, err
	}

	if err := gdb.AutoMigrate(&models.DummyEntity{}); err != nil {
		logger.Debug().Err(err).Msg("open_and_migrate_failed: auto migrate")
		return nil, err
	}

	logger.Info().Msg("database connected and migrated")
	return gdb, nil
}
