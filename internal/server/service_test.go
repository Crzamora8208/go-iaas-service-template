package server

import (
	"context"
	"errors"
	"testing"
	"time"

	pb "github.com/dynamicops-ltd/go-iaas-service-template/gen/template/v1"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/repo"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// mockRepo is a structural mock of the Repository interface.
// It allows us to inject custom behavior (functions) for each test case without a real database.
type mockRepo struct {
	createFn func(context.Context, *models.DummyEntity) error
	getFn    func(context.Context, uuid.UUID) (*models.DummyEntity, error)
	countFn  func(context.Context, int64) (int64, error)
	listFn   func(context.Context, int64, int64, int64) ([]models.DummyEntity, error)
	updateFn func(context.Context, *models.DummyEntity) error
	deleteFn func(context.Context, uuid.UUID) error
}

func (m *mockRepo) CreateDummyEntity(ctx context.Context, o *models.DummyEntity) error {
	if m.createFn != nil {
		return m.createFn(ctx, o)
	}
	return nil
}
func (m *mockRepo) GetDummyEntity(ctx context.Context, id uuid.UUID) (*models.DummyEntity, error) {
	if m.getFn != nil {
		return m.getFn(ctx, id)
	}
	return nil, nil
}
func (m *mockRepo) CountDummyEntities(ctx context.Context, projectID int64) (int64, error) {
	if m.countFn != nil {
		return m.countFn(ctx, projectID)
	}
	return 0, nil
}
func (m *mockRepo) ListDummyEntities(ctx context.Context, limit, offset, projectID int64) ([]models.DummyEntity, error) {
	if m.listFn != nil {
		return m.listFn(ctx, limit, offset, projectID)
	}
	return nil, nil
}
func (m *mockRepo) UpdateDummyEntity(ctx context.Context, o *models.DummyEntity) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, o)
	}
	return nil
}
func (m *mockRepo) DeleteDummyEntity(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

// TestCreateDummyEntitySuccess verifies the "Happy Path" for creating an entity.
func TestCreateDummyEntitySuccess(t *testing.T) {
	var repoCalled bool

	// 1. Setup the mock repository with expected behavior for this specific test
	svc := NewTemplateService(&mockRepo{createFn: func(_ context.Context, o *models.DummyEntity) error {
		repoCalled = true

		// Rule: Ensure the service layer correctly normalizes dates to UTC
		if o.StartDate == nil || o.StartDate.Location() != time.UTC {
			t.Fatalf("expected start date normalized to UTC, got %#v", o.StartDate)
		}

		// Simulate DB assigning an ID and Timestamps
		o.ID = uuid.MustParse("11111111-1111-1111-1111-111111111111")
		now := time.Date(2026, 3, 22, 10, 0, 0, 0, time.UTC)
		o.CreatedAt = now
		o.UpdatedAt = now
		return nil
	}})

	// 2. Execute the service method with a realistic request
	resp, err := svc.CreateDummyEntity(context.Background(), &pb.CreateDummyEntityRequest{DummyEntity: &pb.DummyEntity{
		ProjectId:        5,
		Title:            "title",
		Description:      "desc",
		StartDate:        "2026-03-22T12:00:00+02:00", // Passing a non-UTC date to test normalization
		RelatedEntityIds: []string{"x", "y"},
	}})

	// 3. Assertions
	if err != nil {
		t.Fatalf("CreateDummyEntity error: %v", err)
	}
	if !repoCalled {
		t.Fatal("expected repository create to be called")
	}
	// Verify that the mapped response contains the simulated ID
	if resp.GetDummyEntity().GetId() != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("unexpected id: %s", resp.GetDummyEntity().GetId())
	}
}

// TestListDummyEntitiesRejectsMissingProjectScope verifies that the API enforces multi-tenancy.
func TestListDummyEntitiesRejectsMissingProjectScope(t *testing.T) {
	svc := NewTemplateService(&mockRepo{})
	_, err := svc.ListDummyEntities(context.Background(), &pb.ListDummyEntitiesRequest{ProjectId: 0})

	// Rule: Missing project_id must return InvalidArgument
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
}

// TestListDummyEntitiesRejectsInvalidToken verifies that corrupted or invalid page tokens are rejected.
func TestListDummyEntitiesRejectsInvalidToken(t *testing.T) {
	svc := NewTemplateService(&mockRepo{})
	_, err := svc.ListDummyEntities(context.Background(), &pb.ListDummyEntitiesRequest{
		ProjectId: 1,
		PageToken: "bad-token!",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
}

// TestUpdateDummyEntityMapsNotFound verifies that the service correctly maps repository "Not Found" to gRPC "NotFound".
func TestUpdateDummyEntityMapsNotFound(t *testing.T) {
	svc := NewTemplateService(&mockRepo{getFn: func(context.Context, uuid.UUID) (*models.DummyEntity, error) {
		return nil, gorm.ErrRecordNotFound
	}})
	_, err := svc.UpdateDummyEntity(context.Background(), &pb.UpdateDummyEntityRequest{DummyEntity: &pb.DummyEntity{
		Id:        uuid.NewString(),
		ProjectId: 1,
		Title:     "t",
		StartDate: "2026-03-22T10:00:00Z",
	}})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

// TestListDummyEntitiesSuccessPagination verifies that pagination logic works and returns valid tokens.
func TestListDummyEntitiesSuccessPagination(t *testing.T) {
	items := []models.DummyEntity{{ID: uuid.New(), ProjectID: 9, Title: "one"}, {ID: uuid.New(), ProjectID: 9, Title: "two"}}
	svc := NewTemplateService(&mockRepo{
		countFn: func(context.Context, int64) (int64, error) { return 3, nil },
		listFn: func(_ context.Context, limit, offset, projectID int64) ([]models.DummyEntity, error) {
			// Verify that the service passed the correct limit, offset and scope to the repo
			if limit != 2 || offset != 0 || projectID != 9 {
				return nil, errors.New("unexpected paging args")
			}
			return items, nil
		},
	})

	resp, err := svc.ListDummyEntities(context.Background(), &pb.ListDummyEntitiesRequest{ProjectId: 9, Limit: 2})
	if err != nil {
		t.Fatalf("ListDummyEntities error: %v", err)
	}
	if len(resp.GetDummyEntities()) != 2 || resp.GetTotalCount() != 3 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	// Rule: If more items exist, NextPageToken MUST NOT be empty
	if resp.GetNextPageToken() == "" {
		t.Fatal("expected next page token")
	}
}

func TestListDummyEntitiesMapsRepoScopeError(t *testing.T) {
	svc := NewTemplateService(&mockRepo{
		countFn: func(context.Context, int64) (int64, error) {
			return 0, repo.ErrProjectScopeRequired
		},
	})
	_, err := svc.ListDummyEntities(context.Background(), &pb.ListDummyEntitiesRequest{ProjectId: 1})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", err)
	}
}
