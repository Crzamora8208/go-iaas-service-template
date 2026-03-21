package repo

import (
	"context"

	"github.com/dynamicops-ltd/go-grpc-template/internal/models"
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
	ListDummyEntities(ctx context.Context, limit, offset, projectID int64) ([]models.DummyEntity, error)
	UpdateDummyEntity(ctx context.Context, o *models.DummyEntity) error
	DeleteDummyEntity(ctx context.Context, id uuid.UUID) error
}

type gormTemplateRepository struct {
	db *gorm.DB
}

// NewTemplateRepository creates a new repository instance interacting directly with GORM.
func NewTemplateRepository(db *gorm.DB) TemplateRepository {
	return &gormTemplateRepository{db: db}
}

// CreateDummyEntity inserts a new record. The UUID is generated automatically by the model's BeforeCreate hook.
func (r *gormTemplateRepository) CreateDummyEntity(ctx context.Context, o *models.DummyEntity) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *gormTemplateRepository) GetDummyEntity(ctx context.Context, id uuid.UUID) (*models.DummyEntity, error) {
	var m models.DummyEntity
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return &m, err
}

func (r *gormTemplateRepository) ListDummyEntities(ctx context.Context, limit, offset, pID int64) ([]models.DummyEntity, error) {
	var list []models.DummyEntity
	q := r.db.WithContext(ctx).Model(&models.DummyEntity{})

	// CRITICAL: Always enforce project isolation where pID > 0
	if pID > 0 {
		q = q.Where("project_id = ?", pID)
	}

	// Standard Pagination
	if limit > 0 {
		q = q.Limit(int(limit))
	}
	if offset > 0 {
		q = q.Offset(int(offset))
	}

	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *gormTemplateRepository) UpdateDummyEntity(ctx context.Context, o *models.DummyEntity) error {
	return r.db.WithContext(ctx).Save(o).Error
}

func (r *gormTemplateRepository) DeleteDummyEntity(ctx context.Context, id uuid.UUID) error {
	tx := r.db.WithContext(ctx).Delete(&models.DummyEntity{}, "id = ?", id)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
