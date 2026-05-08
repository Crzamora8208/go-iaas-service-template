package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	// pb: Generated gRPC code from Protobuf definitions
	pb "github.com/dynamicops-ltd/go-iaas-service-template/gen/template/v1"
	// models: GORM database models
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/models"
	// obs: Observability package (logging, tracing)
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/obs"
	// repo: Repository layer interface
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/repo"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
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
//
// 6. MULTI-TENANCY:
//    The `ProjectId` field is ALWAYS MANDATORY for every create and list operation to ensure project isolation.
// -----------------------------------------------------------------------------

// TemplateService implements the gRPC server interface and bridges the API and Repository layers.
type TemplateService struct {
	pb.UnimplementedTemplateServiceServer // Required for forward compatibility
	repo repo.TemplateRepository          // Interface for database operations
}

const (
	defaultListLimit = 50     // Default number of items returned in a list request
	maxListLimit     = 1000   // Maximum allowed limit to prevent resource exhaustion
	pageTokenPrefix  = "v1:" // Prefix for base64 encoded pagination tokens
)

// listCursor defines the structure used for cursor-based pagination.
type listCursor struct {
	Version int `json:"v"`      // Versioning the cursor structure for future changes
	Offset  int `json:"offset"` // Offset for the database query
}

// NewTemplateService initializes the service with a repository dependency.
func NewTemplateService(r repo.TemplateRepository) *TemplateService {
	return &TemplateService{repo: r}
}

// -----------------------------------------------------------------------------
// Mapping Functions
// -----------------------------------------------------------------------------

// pbToDummyEntity maps a Protobuf message to a GORM database model.
// This is critical for data integrity and decoupling the API from the DB schema.
func pbToDummyEntity(p *pb.DummyEntity) *models.DummyEntity {
	m := &models.DummyEntity{
		ProjectID:        p.GetProjectId(),                          // Project ID is ALWAYS mandatory for multi-tenant isolation
		Title:            p.GetTitle(),                              // Strings map directly
		Description:      p.GetDescription(),                        // Strings map directly
		RelatedEntityIDs: strings.Join(p.GetRelatedEntityIds(), ","), // Flatten array of strings to a single comma-separated string
	}

	// Rule: Map ID string to UUID. Ignore errors here as validation should catch invalid IDs.
	if p.GetId() != "" {
		if id, err := uuid.Parse(p.GetId()); err == nil {
			m.ID = id
		}
	}

	// Rule: Map RFC3339 strings to time.Time pointers (*time.Time).
	// Always normalize to UTC to ensure consistency across regions.
	if p.GetStartDate() != "" {
		if t, err := time.Parse(time.RFC3339, p.GetStartDate()); err == nil {
			tUTC := t.UTC()
			m.StartDate = &tUTC
		}
	}
	return m
}

// dummyEntityToPb maps a GORM database model back to a Protobuf message for the response.
func dummyEntityToPb(m *models.DummyEntity) *pb.DummyEntity {
	p := &pb.DummyEntity{
		Id:          m.ID.String(), // UUID back to string
		ProjectId:   m.ProjectID,   // Direct mapping
		Title:       m.Title,
		Description: m.Description,
	}

	// Reinflate the comma-separated string back into a slice of strings for Protobuf.
	if m.RelatedEntityIDs != "" {
		p.RelatedEntityIds = strings.Split(m.RelatedEntityIDs, ",")
	}

	// Format dates back to RFC3339 strings in UTC.
	if m.StartDate != nil {
		p.StartDate = m.StartDate.Format(time.RFC3339)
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

// validateDummyEntity performs business logic validation on the incoming Protobuf message.
// Every public service method SHOULD call a validation helper like this.
func (s *TemplateService) validateDummyEntity(ctx context.Context, p *pb.DummyEntity) error {
	// 1. Initialize logger with method context for traceability
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "validateDummyEntity").
		Logger()

	logger.Debug().Bool("dummy_entity_nil", p == nil).Msg("validating_dummy_entity_start")

	// 2. Check for nil pointers to avoid panics
	if p == nil {
		logger.Debug().Msg("validating_dummy_entity_failed: missing dummy_entity")
		return status.Error(codes.InvalidArgument, "dummy_entity is required")
	}

	// 3. Log important fields at debug level for troubleshooting
	logger.Debug().
		Int64("project_id", p.GetProjectId()).
		Str("title", p.GetTitle()).
		Str("start_date", p.GetStartDate()).
		Int("related_entity_count", len(p.GetRelatedEntityIds())).
		Msg("validating_dummy_entity_fields")

	// 4. Validate mandatory project scope
	if p.GetProjectId() == 0 {
		logger.Debug().Msg("validating_dummy_entity_failed: missing project_id")
		return status.Error(codes.InvalidArgument, "dummy_entity.project_id is required")
	}

	// 5. Validate mandatory string fields
	if p.GetTitle() == "" {
		logger.Debug().Msg("validating_dummy_entity_failed: missing title")
		return status.Error(codes.InvalidArgument, "dummy_entity.title is required")
	}

	// 6. Validate mandatory date fields and their format
	if p.GetStartDate() == "" {
		logger.Debug().Msg("validating_dummy_entity_failed: missing start_date")
		return status.Error(codes.InvalidArgument, "dummy_entity.start_date is required")
	}
	if _, err := time.Parse(time.RFC3339, p.GetStartDate()); err != nil {
		logger.Debug().Err(err).Msg("validating_dummy_entity_failed: invalid start_date format")
		return debugStatusError(codes.InvalidArgument, "dummy_entity.start_date must be RFC3339", err)
	}

	logger.Debug().Msg("validating_dummy_entity_success")
	return nil
}

func parseDummyEntityID(ctx context.Context, rawID string) (uuid.UUID, error) {
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "parseDummyEntityID").
		Logger()
	logger.Debug().Str("raw_id", rawID).Msg("parsing_dummy_entity_id")
	if rawID == "" {
		logger.Debug().Msg("parsing_dummy_entity_id_failed: id is empty")
		return uuid.Nil, status.Error(codes.InvalidArgument, "dummy_entity.id is required")
	}
	id, err := uuid.Parse(rawID)
	if err != nil {
		logger.Debug().Err(err).Msg("parsing_dummy_entity_id_failed: invalid uuid")
		return uuid.Nil, debugStatusError(codes.InvalidArgument, "dummy_entity.id must be a valid UUID", err)
	}
	logger.Debug().Str("parsed_id", id.String()).Msg("parsing_dummy_entity_id_success")
	return id, nil
}

func isDebugErrorsEnabled() bool {
	return obs.IsDebugEnabled()
}

func debugStatusError(code codes.Code, publicMessage string, debugErr error) error {
	if debugErr == nil || !isDebugErrorsEnabled() {
		return status.Error(code, publicMessage)
	}
	return status.Errorf(code, "%s: %v", publicMessage, debugErr)
}

// mapRepoError translates internal database/repository errors into meaningful gRPC status codes.
// This prevents leaking database implementation details while providing clear feedback to the client.
func mapRepoError(ctx context.Context, err error, action string) error {
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "mapRepoError").
		Logger()

	if err == nil {
		return nil
	}

	logger.Debug().Err(err).Str("action", action).Msg("mapping_repo_error")

	// Map GORM 'record not found' to gRPC 'NotFound'
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Debug().Str("action", action).Msg("mapped_repo_error_not_found")
		return status.Error(codes.NotFound, "dummy_entity not found")
	}

	// Map custom domain errors to 'InvalidArgument'
	if errors.Is(err, repo.ErrProjectScopeRequired) {
		logger.Debug().Str("action", action).Msg("mapped_repo_error_invalid_scope")
		return status.Error(codes.InvalidArgument, "project_id is required")
	}

	// Fallback to 'Internal' for unexpected errors. Includes full error details if debug is enabled.
	logger.Debug().Str("action", action).Msg("mapped_repo_error_internal")
	return debugStatusError(codes.Internal, fmt.Sprintf("failed to %s dummy_entity", action), err)
}

func parseListPageToken(raw string) (int, error) {
	token := strings.TrimSpace(raw)
	if token == "" {
		return 0, nil
	}
	if strings.HasPrefix(token, pageTokenPrefix) {
		encoded := strings.TrimPrefix(token, pageTokenPrefix)
		if encoded == "" {
			return 0, status.Error(codes.InvalidArgument, "page_token is invalid")
		}
		b, err := base64.RawURLEncoding.DecodeString(encoded)
		if err != nil {
			return 0, status.Error(codes.InvalidArgument, "page_token is invalid")
		}
		var c listCursor
		if err := json.Unmarshal(b, &c); err != nil {
			return 0, status.Error(codes.InvalidArgument, "page_token is invalid")
		}
		if c.Version != 1 || c.Offset < 0 {
			return 0, status.Error(codes.InvalidArgument, "page_token is invalid")
		}
		return c.Offset, nil
	}
	for _, ch := range token {
		if ch < '0' || ch > '9' {
			return 0, status.Error(codes.InvalidArgument, "page_token is invalid")
		}
	}
	offset, err := strconv.Atoi(token)
	if err != nil || offset < 0 {
		return 0, status.Error(codes.InvalidArgument, "page_token is invalid")
	}
	return offset, nil
}

func formatListPageToken(nextOffset int) string {
	c := listCursor{Version: 1, Offset: nextOffset}
	b, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return pageTokenPrefix + base64.RawURLEncoding.EncodeToString(b)
}

func validateListLimit(raw int32) (int, error) {
	if raw == 0 {
		return defaultListLimit, nil
	}
	if raw < 0 || raw > maxListLimit {
		return 0, status.Errorf(codes.InvalidArgument, "limit must be between 1 and %d", maxListLimit)
	}
	return int(raw), nil
}

// CreateDummyEntity handles the creation of a new entity.
func (s *TemplateService) CreateDummyEntity(ctx context.Context, req *pb.CreateDummyEntityRequest) (*pb.CreateDummyEntityResponse, error) {
	// 1. Trace entry point with logger
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "CreateDummyEntity").
		Logger()
	logger.Debug().Bool("request_nil", req == nil).Msg("create_dummy_entity_start")

	// 2. Validate request presence
	if req == nil {
		logger.Debug().Msg("create_dummy_entity_failed: request is nil")
		return nil, status.Error(codes.InvalidArgument, "dummy_entity is required")
	}

	// 3. Validate business logic and mandatory fields
	if err := s.validateDummyEntity(ctx, req.GetDummyEntity()); err != nil {
		logger.Debug().Err(err).Msg("create_dummy_entity_failed: validation error")
		return nil, err
	}

	// 4. Map Protobuf request to internal database model
	m := pbToDummyEntity(req.GetDummyEntity())
	logger.Debug().Interface("entity", m).Msg("create_dummy_entity_repo_call")

	// 5. Invoke Repository layer for persistence
	if err := s.repo.CreateDummyEntity(ctx, m); err != nil {
		logger.Debug().Err(err).Msg("create_dummy_entity_failed: repository error")
		return nil, mapRepoError(ctx, err, "create")
	}

	// 6. Return mapped Protobuf response with the newly created ID and timestamps
	logger.Debug().Str("id", m.ID.String()).Msg("create_dummy_entity_success")
	return &pb.CreateDummyEntityResponse{DummyEntity: dummyEntityToPb(m)}, nil
}

// GetDummyEntity retrieves a single entity by its unique ID.
func (s *TemplateService) GetDummyEntity(ctx context.Context, req *pb.GetDummyEntityRequest) (*pb.GetDummyEntityResponse, error) {
	// 1. Trace entry point
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "GetDummyEntity").
		Logger()
	logger.Debug().Bool("request_nil", req == nil).Msg("get_dummy_entity_start")

	// 2. Validate request
	if req == nil {
		logger.Debug().Msg("get_dummy_entity_failed: request is nil")
		return nil, status.Error(codes.InvalidArgument, "dummy_entity.id is required")
	}

	// 3. Parse and validate the ID format (must be a valid UUID)
	id, err := parseDummyEntityID(ctx, req.GetId())
	if err != nil {
		logger.Debug().Err(err).Msg("get_dummy_entity_failed: invalid id")
		return nil, err
	}

	// 4. Fetch from Repository
	logger.Debug().Str("id", id.String()).Msg("get_dummy_entity_repo_call")
	m, err := s.repo.GetDummyEntity(ctx, id)
	if err != nil {
		logger.Debug().Err(err).Msg("get_dummy_entity_failed: repository error")
		return nil, mapRepoError(ctx, err, "get")
	}

	// 5. Return mapped response
	logger.Debug().Str("id", m.ID.String()).Msg("get_dummy_entity_success")
	return &pb.GetDummyEntityResponse{DummyEntity: dummyEntityToPb(m)}, nil
}

// ListDummyEntities handles paginated listing of entities within a specific project scope.
func (s *TemplateService) ListDummyEntities(ctx context.Context, req *pb.ListDummyEntitiesRequest) (*pb.ListDummyEntitiesResponse, error) {
	// 1. Trace entry point
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "ListDummyEntities").
		Logger()
	logger.Debug().Bool("request_nil", req == nil).Msg("list_dummy_entities_start")

	// 2. Validate request
	if req == nil {
		logger.Debug().Msg("list_dummy_entities_failed: request is nil")
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	// 3. MANDATORY: Every list operation MUST be filtered by project_id (Multi-tenancy)
	if req.GetProjectId() <= 0 {
		logger.Debug().Int64("project_id", req.GetProjectId()).Msg("list_dummy_entities_failed: missing project scope")
		return nil, status.Error(codes.InvalidArgument, "project_id is required")
	}

	// 4. Validate and sanitize pagination limit
	limit, err := validateListLimit(req.GetLimit())
	if err != nil {
		logger.Debug().Err(err).Int("raw_limit", int(req.GetLimit())).Msg("list_dummy_entities_failed: invalid limit")
		return nil, err
	}

	// 5. Parse base64 page token into an offset
	offset, err := parseListPageToken(req.GetPageToken())
	if err != nil {
		logger.Debug().Err(err).Str("page_token", req.GetPageToken()).Msg("list_dummy_entities_failed: invalid page token")
		return nil, err
	}

	// 6. Get total count for metadata (required for UI pagination)
	totalCount, err := s.repo.CountDummyEntities(ctx, req.GetProjectId())
	if err != nil {
		logger.Debug().Err(err).Msg("list_dummy_entities_failed: count query error")
		return nil, mapRepoError(ctx, err, "list")
	}

	// 7. Fetch the current page of items
	logger.Debug().
		Int("limit", limit).
		Int("offset", offset).
		Int64("total_count", totalCount).
		Int64("project_id", req.GetProjectId()).
		Msg("list_dummy_entities_repo_call")
	items, err := s.repo.ListDummyEntities(ctx, int64(limit), int64(offset), req.GetProjectId())
	if err != nil {
		logger.Debug().Err(err).Msg("list_dummy_entities_failed: repository error")
		return nil, mapRepoError(ctx, err, "list")
	}

	// 8. Map results to Protobuf
	resp := &pb.ListDummyEntitiesResponse{
		DummyEntities: make([]*pb.DummyEntity, 0, len(items)),
		TotalCount:    totalCount,
	}
	for i := range items {
		resp.DummyEntities = append(resp.DummyEntities, dummyEntityToPb(&items[i]))
	}

	// 9. Generate next page token if more items are available
	nextOffset := int64(offset) + int64(len(items))
	if nextOffset < totalCount {
		resp.NextPageToken = formatListPageToken(int(nextOffset))
	}

	logger.Debug().
		Int("result_count", len(items)).
		Int64("total_count", resp.GetTotalCount()).
		Str("next_page_token", resp.GetNextPageToken()).
		Msg("list_dummy_entities_success")
	return resp, nil
}

// UpdateDummyEntity handles the update of an existing entity.
func (s *TemplateService) UpdateDummyEntity(ctx context.Context, req *pb.UpdateDummyEntityRequest) (*pb.UpdateDummyEntityResponse, error) {
	// 1. Trace entry point
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "UpdateDummyEntity").
		Logger()
	logger.Debug().Bool("request_nil", req == nil).Bool("dummy_entity_nil", req != nil && req.GetDummyEntity() == nil).Msg("update_dummy_entity_start")

	// 2. Validate request
	if req == nil || req.GetDummyEntity() == nil {
		logger.Debug().Msg("update_dummy_entity_failed: request or entity is nil")
		return nil, status.Error(codes.InvalidArgument, "dummy_entity is required")
	}

	// 3. Parse and validate the existing ID
	id, err := parseDummyEntityID(ctx, req.GetDummyEntity().GetId())
	if err != nil {
		logger.Debug().Err(err).Msg("update_dummy_entity_failed: invalid id")
		return nil, err
	}

	// 4. Validate business logic and mandatory fields
	if err := s.validateDummyEntity(ctx, req.GetDummyEntity()); err != nil {
		logger.Debug().Err(err).Msg("update_dummy_entity_failed: validation error")
		return nil, err
	}

	// 5. Map to internal model and fix ID
	m := pbToDummyEntity(req.GetDummyEntity())
	m.ID = id

	// 6. Fetch existing record to preserve immutable metadata (e.g., CreatedAt)
	logger.Debug().Str("id", m.ID.String()).Msg("update_dummy_entity_fetch_existing")
	existing, err := s.repo.GetDummyEntity(ctx, m.ID)
	if err != nil {
		logger.Debug().Err(err).Msg("update_dummy_entity_failed: fetch existing error")
		return nil, mapRepoError(ctx, err, "update")
	}

	// Rule: Always preserve Creation Time during updates
	m.CreatedAt = existing.CreatedAt

	// 7. Invoke Repository update
	logger.Debug().Str("id", m.ID.String()).Msg("update_dummy_entity_repo_call")
	if err := s.repo.UpdateDummyEntity(ctx, m); err != nil {
		logger.Debug().Err(err).Msg("update_dummy_entity_failed: repository error")
		return nil, mapRepoError(ctx, err, "update")
	}

	// 8. Return mapped response
	logger.Debug().Str("id", m.ID.String()).Msg("update_dummy_entity_success")
	return &pb.UpdateDummyEntityResponse{DummyEntity: dummyEntityToPb(m)}, nil
}

// DeleteDummyEntity handles the hard delete of an entity by ID.
func (s *TemplateService) DeleteDummyEntity(ctx context.Context, req *pb.DeleteDummyEntityRequest) (*pb.DeleteDummyEntityResponse, error) {
	// 1. Trace entry point
	logger := obs.LoggerFromContext(ctx).With().
		Str("layer", "service").
		Str("service.method", "DeleteDummyEntity").
		Logger()
	logger.Debug().Bool("request_nil", req == nil).Msg("delete_dummy_entity_start")

	// 2. Validate request
	if req == nil {
		logger.Debug().Msg("delete_dummy_entity_failed: request is nil")
		return nil, status.Error(codes.InvalidArgument, "dummy_entity.id is required")
	}

	// 3. Parse and validate ID
	id, err := parseDummyEntityID(ctx, req.GetId())
	if err != nil {
		logger.Debug().Err(err).Msg("delete_dummy_entity_failed: invalid id")
		return nil, err
	}

	// 4. Invoke Repository delete
	logger.Debug().Str("id", id.String()).Msg("delete_dummy_entity_repo_call")
	if err := s.repo.DeleteDummyEntity(ctx, id); err != nil {
		logger.Debug().Err(err).Msg("delete_dummy_entity_failed: repository error")
		return nil, mapRepoError(ctx, err, "delete")
	}

	// 5. Return empty response on success
	logger.Debug().Str("id", id.String()).Msg("delete_dummy_entity_success")
	return &pb.DeleteDummyEntityResponse{}, nil
}
