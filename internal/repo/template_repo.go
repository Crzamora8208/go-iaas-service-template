package repo

import (
	"context"
	"errors"

	"github.com/dynamicops-ltd/go-grpc-template/internal/models"
	"github.com/dynamicops-ltd/go-grpc-template/internal/obs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// -----------------------------------------------------------------------------
// 🚨 ARCHITECTURE BLUEPRINT & RULES FOR AI AGENTS 🚨
// -----------------------------------------------------------------------------
// The Repository Layer strictly isolates the GORM handlers from the gRPC Service.
//
// 1. You MUST define an Interface mapping all CRUD operations first.
// 2. The `Get` and `Delete` methods MUST accept a `uuid.UUID` type, never a string.
// 3. The `List` method MUST ALWAYS filter by `ProjectID`. The architecture operates
//    under strict multi-tenant project isolation.
// -----------------------------------------------------------------------------

type TemplateRepository interface {
	CreateDummyEntity(ctx context.Context, o *models.DummyEntity) error
	GetDummyEntity(ctx context.Context, id uuid.UUID) (*models.DummyEntity, error)
	CountDummyEntities(ctx context.Context, projectID int64) (int64, error)
	ListDummyEntities(ctx context.Context, limit, offset, projectID int64) ([]models.DummyEntity, error)
	UpdateDummyEntity(ctx context.Context, o *models.DummyEntity) error
	DeleteDummyEntity(ctx context.Context, id uuid.UUID) error
}

type gormTemplateRepository struct {
	db *gorm.DB
}

var ErrProjectScopeRequired = errors.New("project scope is required")

// NewTemplateRepository creates a new repository instance interacting directly with GORM.
func NewTemplateRepository(db *gorm.DB) TemplateRepository {
	return &gormTemplateRepository{db: db}
}

// CreateDummyEntity inserts a new record. The UUID is generated automatically by the model's BeforeCreate hook.
func (r *gormTemplateRepository) CreateDummyEntity(ctx context.Context, o *models.DummyEntity) error {
	logger := obs.LoggerFromContext(ctx).With().Str("layer", "repository").Str("repo.method", "CreateDummyEntity").Logger()
	logger.Debug().Interface("entity", o).Msg("repository_create_dummy_entity_start")
	err := r.db.WithContext(ctx).Create(o).Error
	if err != nil {
		logger.Debug().Err(err).Msg("repository_create_dummy_entity_failed")
		return err
	}
	logger.Debug().Str("id", o.ID.String()).Msg("repository_create_dummy_entity_success")
	return nil
}

func (r *gormTemplateRepository) GetDummyEntity(ctx context.Context, id uuid.UUID) (*models.DummyEntity, error) {
	logger := obs.LoggerFromContext(ctx).With().Str("layer", "repository").Str("repo.method", "GetDummyEntity").Logger()
	logger.Debug().Str("id", id.String()).Msg("repository_get_dummy_entity_start")
	var m models.DummyEntity
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if err != nil {
		logger.Debug().Err(err).Str("id", id.String()).Msg("repository_get_dummy_entity_failed")
		return &m, err
	}
	logger.Debug().Str("id", id.String()).Msg("repository_get_dummy_entity_success")
	return &m, err
}

func (r *gormTemplateRepository) CountDummyEntities(ctx context.Context, pID int64) (int64, error) {
	logger := obs.LoggerFromContext(ctx).With().Str("layer", "repository").Str("repo.method", "CountDummyEntities").Logger()
	logger.Debug().Int64("project_id", pID).Msg("repository_count_dummy_entities_start")
	if pID <= 0 {
		logger.Debug().Int64("project_id", pID).Msg("repository_count_dummy_entities_failed: missing project scope")
		return 0, ErrProjectScopeRequired
	}
	q := r.db.WithContext(ctx).Model(&models.DummyEntity{})
	q = q.Where("project_id = ?", pID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		logger.Debug().Err(err).Int64("project_id", pID).Msg("repository_count_dummy_entities_failed")
		return 0, err
	}
	logger.Debug().Int64("project_id", pID).Int64("total_count", total).Msg("repository_count_dummy_entities_success")
	return total, nil
}

func (r *gormTemplateRepository) ListDummyEntities(ctx context.Context, limit, offset, pID int64) ([]models.DummyEntity, error) {
	logger := obs.LoggerFromContext(ctx).With().Str("layer", "repository").Str("repo.method", "ListDummyEntities").Logger()
	logger.Debug().
		Int64("limit", limit).
		Int64("offset", offset).
		Int64("project_id", pID).
		Msg("repository_list_dummy_entities_start")
	if pID <= 0 {
		logger.Debug().Int64("project_id", pID).Msg("repository_list_dummy_entities_failed: missing project scope")
		return nil, ErrProjectScopeRequired
	}
	var list []models.DummyEntity
	q := r.db.WithContext(ctx).Model(&models.DummyEntity{}).Where("project_id = ?", pID)

	// Standard Pagination
	if limit > 0 {
		q = q.Limit(int(limit))
	}
	if offset > 0 {
		q = q.Offset(int(offset))
	}

	err := q.Order("created_at DESC").Find(&list).Error
	if err != nil {
		logger.Debug().Err(err).Msg("repository_list_dummy_entities_failed")
		return list, err
	}
	logger.Debug().Int("result_count", len(list)).Msg("repository_list_dummy_entities_success")
	return list, err
}

func (r *gormTemplateRepository) UpdateDummyEntity(ctx context.Context, o *models.DummyEntity) error {
	logger := obs.LoggerFromContext(ctx).With().Str("layer", "repository").Str("repo.method", "UpdateDummyEntity").Logger()
	logger.Debug().Str("id", o.ID.String()).Interface("entity", o).Msg("repository_update_dummy_entity_start")
	updates := map[string]interface{}{
		"project_id":         o.ProjectID,
		"title":              o.Title,
		"description":        o.Description,
		"start_date":         o.StartDate,
		"related_entity_ids": o.RelatedEntityIDs,
	}
	tx := r.db.WithContext(ctx).
		Model(&models.DummyEntity{}).
		Where("id = ?", o.ID).
		Updates(updates)
	if tx.Error != nil {
		logger.Debug().Err(tx.Error).Str("id", o.ID.String()).Msg("repository_update_dummy_entity_failed")
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		logger.Debug().Str("id", o.ID.String()).Msg("repository_update_dummy_entity_not_found")
		return gorm.ErrRecordNotFound
	}
	logger.Debug().Str("id", o.ID.String()).Msg("repository_update_dummy_entity_success")
	return nil
}

func (r *gormTemplateRepository) DeleteDummyEntity(ctx context.Context, id uuid.UUID) error {
	logger := obs.LoggerFromContext(ctx).With().Str("layer", "repository").Str("repo.method", "DeleteDummyEntity").Logger()
	logger.Debug().Str("id", id.String()).Msg("repository_delete_dummy_entity_start")
	tx := r.db.WithContext(ctx).Delete(&models.DummyEntity{}, "id = ?", id)
	if tx.Error != nil {
		logger.Debug().Err(tx.Error).Str("id", id.String()).Msg("repository_delete_dummy_entity_failed")
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		logger.Debug().Str("id", id.String()).Msg("repository_delete_dummy_entity_not_found")
		return gorm.ErrRecordNotFound
	}
	logger.Debug().Str("id", id.String()).Int64("rows_affected", tx.RowsAffected).Msg("repository_delete_dummy_entity_success")
	return nil
}
