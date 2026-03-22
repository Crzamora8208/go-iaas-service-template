package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dynamicops-ltd/go-grpc-template/internal/models"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openRepoTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	createTableSQL := `
CREATE TABLE dummy_entities (
	id TEXT PRIMARY KEY,
	project_id INTEGER NOT NULL,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	start_date TIMESTAMP NOT NULL,
	related_entity_ids TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL
);`
	if err := gdb.Exec(createTableSQL).Error; err != nil {
		t.Fatalf("create schema: %v", err)
	}
	return gdb
}

func TestRepositoryCreateGetAndDeleteDummyEntity(t *testing.T) {
	ctx := context.Background()
	r := NewTemplateRepository(openRepoTestDB(t))
	start := time.Date(2026, 3, 22, 11, 0, 0, 0, time.UTC)
	entity := &models.DummyEntity{
		ProjectID:        10,
		Title:            "repo-test",
		Description:      "desc",
		StartDate:        &start,
		RelatedEntityIDs: "a,b",
	}

	if err := r.CreateDummyEntity(ctx, entity); err != nil {
		t.Fatalf("CreateDummyEntity error: %v", err)
	}
	if entity.ID == uuid.Nil {
		t.Fatal("expected generated ID")
	}

	got, err := r.GetDummyEntity(ctx, entity.ID)
	if err != nil {
		t.Fatalf("GetDummyEntity error: %v", err)
	}
	if got.Title != entity.Title || got.ProjectID != entity.ProjectID {
		t.Fatalf("unexpected loaded entity: %+v", got)
	}

	if err := r.DeleteDummyEntity(ctx, entity.ID); err != nil {
		t.Fatalf("DeleteDummyEntity error: %v", err)
	}
	_, err = r.GetDummyEntity(ctx, entity.ID)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
	}
}

func TestRepositoryListAndCountRequireProjectScope(t *testing.T) {
	ctx := context.Background()
	r := NewTemplateRepository(openRepoTestDB(t))

	if _, err := r.CountDummyEntities(ctx, 0); !errors.Is(err, ErrProjectScopeRequired) {
		t.Fatalf("expected ErrProjectScopeRequired for count, got %v", err)
	}
	if _, err := r.ListDummyEntities(ctx, 10, 0, 0); !errors.Is(err, ErrProjectScopeRequired) {
		t.Fatalf("expected ErrProjectScopeRequired for list, got %v", err)
	}
}

func TestRepositoryUpdateDummyEntityNotFound(t *testing.T) {
	ctx := context.Background()
	r := NewTemplateRepository(openRepoTestDB(t))

	start := time.Date(2026, 3, 22, 11, 0, 0, 0, time.UTC)
	err := r.UpdateDummyEntity(ctx, &models.DummyEntity{
		ID:               uuid.New(),
		ProjectID:        1,
		Title:            "missing",
		Description:      "missing",
		StartDate:        &start,
		RelatedEntityIDs: "",
	})
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
	}
}
