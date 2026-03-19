package server

import (
	"context"
	"fmt"
	"strings"
	"time"

	pb "github.com/dynamicops-ltd/go-iaas-service-template/gen/template/v1"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/repo"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// -----------------------------------------------------------------------------
// 🚨 ARCHITECTURE BLUEPRINT & RULES FOR AI AGENTS 🚨
// -----------------------------------------------------------------------------
// The Service Layer handles the mapping between the raw Protobuf Structs (which you must generate)
// and the GORM database models.
//
// 1. You MUST ALWAYS write two explicit mappers:
//    a. `pbTo<ModelName>`
//    b. `<ModelName>ToPb`
//
// 2. PARSING IDs:
//    When taking in a request, the raw Protobuf ID will be a string.
//    You MUST use `uuid.Parse(p.GetId())` to map it to the respective `uuid.UUID` field in GORM.
//
// 3. PARSING DATES:
//    When taking in a request, the raw Protobuf Date will be an RFC3339 string.
//    You MUST parse it using `time.Parse(time.RFC3339, p.GetDate())` before assigning to `*time.Time`.
//
// 4. MAPPING OUT TO PROTOBUF:
//    When responding, you MUST convert the `uuid.UUID` back to string using `.String()`.
//    You MUST convert the `time.Time` or `*time.Time` back to string using `.Format(time.RFC3339)`.
//
// 5. MAPPING ARRAYS/MANY-TO-MANY:
//    When a field is a `repeated string` in Protobuf, use `strings.Join(array, ",")` to store it as text.
//    When responding, use `strings.Split(m.Field, ",")` (make sure it's not empty) to send it back.
// -----------------------------------------------------------------------------

type TemplateService struct {
	pb.UnimplementedTemplateServiceServer
	repo repo.TemplateRepository
}

func NewTemplateService(r repo.TemplateRepository) *TemplateService {
	return &TemplateService{repo: r}
}

// -----------------------------------------------------------------------------
// Mapping Functions
// -----------------------------------------------------------------------------

func pbToDummyEntity(p *pb.DummyEntity) *models.DummyEntity {
	m := &models.DummyEntity{
		ProjectID:        p.GetProjectId(), // The only field allowed to be int natively
		Title:            p.GetTitle(),
		Description:      p.GetDescription(),
		RelatedEntityIDs: strings.Join(p.GetRelatedEntityIds(), ","), // Flatten Protobuf Array to string
	}

	// Convert primary ID
	if p.GetId() != "" {
		if id, err := uuid.Parse(p.GetId()); err == nil {
			m.ID = id
		}
	}

	// Convert external dates
	if p.GetStartDate() != "" {
		if t, err := time.Parse(time.RFC3339, p.GetStartDate()); err == nil {
			m.StartDate = &t
		}
	}
	return m
}

func dummyEntityToPb(m *models.DummyEntity) *pb.DummyEntity {
	p := &pb.DummyEntity{
		Id:          m.ID.String(), // Back to string
		ProjectId:   m.ProjectID,   // Direct mapping
		Title:       m.Title,
		Description: m.Description,
	}

	if m.RelatedEntityIDs != "" {
		p.RelatedEntityIds = strings.Split(m.RelatedEntityIDs, ",") // Reinflate from string to Protobuf Array
	}

	if m.StartDate != nil {
		p.StartDate = m.StartDate.Format(time.RFC3339) // Pointer to string
	}
	if !m.CreatedAt.IsZero() {
		p.CreatedAt = m.CreatedAt.UTC().Format(time.RFC3339)
	}
	if !m.UpdatedAt.IsZero() {
		p.UpdatedAt = m.UpdatedAt.UTC().Format(time.RFC3339)
	}
	return p
}

// -----------------------------------------------------------------------------
// Endpoint Handlers
// -----------------------------------------------------------------------------

func (s *TemplateService) validateDummyEntity(p *pb.DummyEntity) error {
	if p == nil {
		return status.Error(codes.InvalidArgument, "entity is required")
	}
	if p.GetProjectId() == 0 {
		return status.Error(codes.InvalidArgument, "project_id is required")
	}
	if p.GetTitle() == "" {
		return status.Error(codes.InvalidArgument, "title is required")
	}
	if p.GetStartDate() == "" {
		return status.Error(codes.InvalidArgument, "start_date is required")
	}
	if _, err := time.Parse(time.RFC3339, p.GetStartDate()); err != nil {
		return status.Errorf(codes.InvalidArgument, "invalid start_date format: %v (expected RFC3339)", err)
	}
	return nil
}

func (s *TemplateService) CreateDummyEntity(ctx context.Context, req *pb.CreateDummyEntityRequest) (*pb.CreateDummyEntityResponse, error) {
	if err := s.validateDummyEntity(req.GetDummyEntity()); err != nil {
		return nil, err
	}
	m := pbToDummyEntity(req.GetDummyEntity())
	if err := s.repo.CreateDummyEntity(ctx, m); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create entity: %v", err)
	}
	return &pb.CreateDummyEntityResponse{DummyEntity: dummyEntityToPb(m)}, nil
}

func (s *TemplateService) GetDummyEntity(ctx context.Context, req *pb.GetDummyEntityRequest) (*pb.GetDummyEntityResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, fmt.Errorf("invalid id")
	}
	m, err := s.repo.GetDummyEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	return &pb.GetDummyEntityResponse{DummyEntity: dummyEntityToPb(m)}, nil
}

func (s *TemplateService) ListDummyEntities(ctx context.Context, req *pb.ListDummyEntitiesRequest) (*pb.ListDummyEntitiesResponse, error) {
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 1000 {
		limit = 50
	}
	offset := 0
	if req.GetPageToken() != "" {
		fmt.Sscanf(req.GetPageToken(), "%d", &offset)
	}
	items, err := s.repo.ListDummyEntities(ctx, int64(limit), int64(offset), req.GetProjectId())
	if err != nil {
		return nil, err
	}
	resp := &pb.ListDummyEntitiesResponse{DummyEntities: make([]*pb.DummyEntity, 0, len(items))}
	for i := range items {
		resp.DummyEntities = append(resp.DummyEntities, dummyEntityToPb(&items[i]))
	}
	if len(items) == limit {
		resp.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return resp, nil
}

func (s *TemplateService) UpdateDummyEntity(ctx context.Context, req *pb.UpdateDummyEntityRequest) (*pb.UpdateDummyEntityResponse, error) {
	if req.GetDummyEntity() == nil || req.GetDummyEntity().GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "entity with id required")
	}
	if err := s.validateDummyEntity(req.GetDummyEntity()); err != nil {
		return nil, err
	}
	m := pbToDummyEntity(req.GetDummyEntity())
	existing, err := s.repo.GetDummyEntity(ctx, m.ID)

	// Preserve Creation Time
	if err == nil {
		m.CreatedAt = existing.CreatedAt
	}

	if err := s.repo.UpdateDummyEntity(ctx, m); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update entity: %v", err)
	}
	return &pb.UpdateDummyEntityResponse{DummyEntity: dummyEntityToPb(m)}, nil
}

func (s *TemplateService) DeleteDummyEntity(ctx context.Context, req *pb.DeleteDummyEntityRequest) (*pb.DeleteDummyEntityResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, fmt.Errorf("invalid id")
	}
	if err := s.repo.DeleteDummyEntity(ctx, id); err != nil {
		return nil, err
	}
	return &pb.DeleteDummyEntityResponse{}, nil
}
