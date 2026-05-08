package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// openRepoTestDB helper initializes an in-memory SQLite database for repository integration tests.
func openRepoTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	// 1. Open a new in-memory SQLite connection
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		NowFunc: func() time.Time { return time.Now().UTC() }, // Force UTC for timestamps
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	// 2. Mock the DB schema for the test environment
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

// TestRepositoryCreateGetAndDeleteDummyEntity verifies the basic CRUD cycle against a real (though in-memory) database.
func TestRepositoryCreateGetAndDeleteDummyEntity(t *testing.T) {
	ctx := context.Background()
	r := NewTemplateRepository(openRepoTestDB(t))
	start := time.Date(2026, 3, 22, 11, 0, 0, 0, time.UTC)

	// 1. Create Preparation
	entity := &models.DummyEntity{
		ProjectID:        10,
		Title:            "repo-test",
		Description:      "desc",
		StartDate:        &start,
		RelatedEntityIDs: "a,b",
	}

	// 2. Test Create
	if err := r.CreateDummyEntity(ctx, entity); err != nil {
		t.Fatalf("CreateDummyEntity error: %v", err)
	}
	// Verify that the model's hook generated a UUID
	if entity.ID == uuid.Nil {
		t.Fatal("expected generated ID")
	}

	// 3. Test Get (Fetch by ID)
	got, err := r.GetDummyEntity(ctx, entity.ID)
	if err != nil {
		t.Fatalf("GetDummyEntity error: %v", err)
	}
	if got.Title != entity.Title || got.ProjectID != entity.ProjectID {
		t.Fatalf("unexpected loaded entity: %+v", got)
	}

	// 4. Test Delete
	if err := r.DeleteDummyEntity(ctx, entity.ID); err != nil {
		t.Fatalf("DeleteDummyEntity error: %v", err)
	}

	// 5. Verify Deletion (Should return gorm.ErrRecordNotFound)
	_, err = r.GetDummyEntity(ctx, entity.ID)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
	}
}

// TestRepositoryListAndCountRequireProjectScope ensures that repo methods explicitly reject requests without a project_id.
func TestRepositoryListAndCountRequireProjectScope(t *testing.T) {
	ctx := context.Background()
	r := NewTemplateRepository(openRepoTestDB(t))

	// Rule: Multi-tenancy must be enforced at the Repository level.
	if _, err := r.CountDummyEntities(ctx, 0); !errors.Is(err, ErrProjectScopeRequired) {
		t.Fatalf("expected ErrProjectScopeRequired for count, got %v", err)
	}
	if _, err := r.ListDummyEntities(ctx, 10, 0, 0); !errors.Is(err, ErrProjectScopeRequired) {
		t.Fatalf("expected ErrProjectScopeRequired for list, got %v", err)
	}
}

// TestRepositoryUpdateDummyEntityNotFound verifies that updating a non-existent ID returns the correct error.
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

	// Rule: Update on non-existent record MUST return gorm.ErrRecordNotFound.
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected gorm.ErrRecordNotFound, got %v", err)
	}
}
