# go-grpc-template

Template for building gRPC microservices with:
- `protobuf` contracts
- `gorm` + PostgreSQL persistence
- structured logging via `obs`
- optional async messaging via NATS

## What This Template Enforces
- UUIDs are represented as `string` in protobuf and `uuid.UUID` in models.
- `project_id` is the required tenant boundary for list operations.
- Date/time fields are exchanged as RFC3339 strings and normalized to UTC.
- Service layer handles validation and mapping.
- Repository layer handles persistence and query scoping.

## Prerequisites
- Go `1.25+`
- PostgreSQL running locally
- `buf` (for protobuf generation)
- `protoc` with doc plugin (optional, for `make docs`)
- NATS server (optional for async flows)

## Setup
1. Copy env template:
```bash
cp .env.example .env
```
2. Update `.env` values:
```env
GRPC_ADDR=0.0.0.0:50050
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=template_db
DB_SSLMODE=disable
NATS_URL=nats://localhost:4222
NATS_QUEUE_GROUP=workers
LOG_LEVEL=info
```
3. Ensure Postgres database exists and credentials are valid.

## Local Run
Run the service:
```bash
make run
```
Equivalent:
```bash
go run cmd/template/main.go
```

Behavior notes:
- Service auto-migrates DB schema on startup.
- If NATS is unavailable, service logs a warning and continues.
- Set `LOG_LEVEL=debug` for verbose request/repository/event logs.

## Code Generation
Regenerate protobuf Go stubs after editing `.proto`:
```bash
make proto
```
(uses `buf generate`)

Generate HTML protobuf docs:
```bash
make docs
```

## Test and Validation
Run all tests:
```bash
go test ./...
```

Run static compile check:
```bash
go build ./...
```

## gRPC API Examples
Examples below use `grpcurl` against `localhost:50050`.

### CreateDummyEntity
Request:
```bash
grpcurl -plaintext -d '{
  "dummyEntity": {
    "projectId": 101,
    "title": "first record",
    "description": "demo",
    "startDate": "2026-03-21T10:00:00Z",
    "relatedEntityIds": ["a1", "b2"]
  }
}' localhost:50050 template.v1.TemplateService/CreateDummyEntity
```
Response shape:
```json
{
  "dummyEntity": {
    "id": "<uuid>",
    "projectId": "101",
    "title": "first record",
    "description": "demo",
    "startDate": "2026-03-21T10:00:00Z",
    "relatedEntityIds": ["a1", "b2"],
    "createdAt": "2026-03-21T10:00:01Z",
    "updatedAt": "2026-03-21T10:00:01Z"
  }
}
```

### GetDummyEntity
Request:
```bash
grpcurl -plaintext -d '{"id":"<uuid>"}' localhost:50050 template.v1.TemplateService/GetDummyEntity
```
Response:
```json
{
  "dummyEntity": {
    "id": "<uuid>",
    "projectId": "101",
    "title": "first record",
    "description": "demo",
    "startDate": "2026-03-21T10:00:00Z",
    "relatedEntityIds": ["a1", "b2"],
    "createdAt": "2026-03-21T10:00:01Z",
    "updatedAt": "2026-03-21T10:00:01Z"
  }
}
```

### ListDummyEntities
Request (first page):
```bash
grpcurl -plaintext -d '{"projectId":101,"limit":2}' localhost:50050 template.v1.TemplateService/ListDummyEntities
```
Response shape:
```json
{
  "dummyEntities": [
    {"id":"<uuid-1>","projectId":"101","title":"..."},
    {"id":"<uuid-2>","projectId":"101","title":"..."}
  ],
  "nextPageToken": "v1:<opaque-cursor>",
  "totalCount": "12"
}
```
Request (next page):
```bash
grpcurl -plaintext -d '{"projectId":101,"limit":2,"pageToken":"v1:<opaque-cursor>"}' localhost:50050 template.v1.TemplateService/ListDummyEntities
```

Pagination contract:
- `project_id` is required.
- `limit=0` defaults to `50`.
- valid `limit` range is `1..1000`.
- `page_token` supports the current versioned cursor format; malformed tokens are rejected.

### UpdateDummyEntity
Request:
```bash
grpcurl -plaintext -d '{
  "dummyEntity": {
    "id": "<uuid>",
    "projectId": 101,
    "title": "updated title",
    "description": "updated",
    "startDate": "2026-03-22T10:00:00Z",
    "relatedEntityIds": ["x", "y"]
  }
}' localhost:50050 template.v1.TemplateService/UpdateDummyEntity
```

### DeleteDummyEntity
Request:
```bash
grpcurl -plaintext -d '{"id":"<uuid>"}' localhost:50050 template.v1.TemplateService/DeleteDummyEntity
```
Response:
```json
{}
```

## Project Isolation and Layer Responsibilities

### Project Isolation Rules
- `project_id` is the tenant boundary.
- List/count queries are rejected if `project_id <= 0`.
- Repository methods enforce scoped filtering (`WHERE project_id = ?`) for list/count.
- Service boundary validates project scope before calling repository.

### Service Layer Responsibilities (`internal/server`)
- Validate incoming gRPC requests.
- Parse UUID/date strings and map protobuf <-> model.
- Normalize and map domain/repository errors to gRPC status codes.
- Orchestrate repository calls and response shaping.
- Keep business logic out of `cmd/` bootstrap.

### Repository Layer Responsibilities (`internal/repo`)
- Execute database operations only.
- Enforce tenant scoping rules for list/count.
- Return `gorm.ErrRecordNotFound` when update/delete targets are absent.
- Use explicit update maps to avoid unintended field overwrites.

## Observability
- Logging is centralized under `internal/obs`.
- Unary interceptor logs method, status, and duration.
- Request-scoped debug logs are enabled with `LOG_LEVEL=debug`.
- Avoid embedding loggers as service struct fields.

## NATS Subscriber Safety
- Subscriber guards nil connections and invalid subscription inputs.
- Queue group is configurable via `NATS_QUEUE_GROUP`.
- Handler failures are logged and dead-letter publish is attempted to `<subject>.dlq`.

## Event Registry Conventions
Subject naming is service-specific and versioned:
- format: `<service>.<version>.<entity>.<action>`
- example: `template.v1.dummy_entity.created`

Typed subjects are defined in `internal/eventregistry/subjects.go`:
- `SubjectDummyEntityCreated`
- `SubjectDummyEntityUpdated`
- `SubjectDummyEntityDeleted`

Typed event payloads are defined in `internal/eventregistry/events.go` to avoid ad-hoc stringly payload usage.

Discovery and guardrails:
- `eventregistry.Subjects()` returns all registered subjects.
- publisher/subscriber reject unknown subjects.

Example publish:
```go
evt := eventregistry.DummyEntityCreatedEvent{
	ID: "8a3f2f45-1d5d-4dc2-8bff-cc1e8c4f18ea",
	ProjectID: 101,
	OccurredAt: "2026-03-21T10:00:00Z",
}
_ = publisher.PublishSubject(eventregistry.SubjectDummyEntityCreated, evt)
```

Example subscribe (typed JSON):
```go
_, _ = eventregistry.SubscribeJSON[eventregistry.DummyEntityCreatedEvent](
	subscriber,
	eventregistry.SubjectDummyEntityCreated,
	func(_ *nats.Msg, evt eventregistry.DummyEntityCreatedEvent) error {
		// handle event
		return nil
	},
)
```

## Troubleshooting

### Invalid startup configuration
Symptom:
- startup fails with `invalid startup configuration`.

Checks:
- all required env vars are present in `.env`.
- `GRPC_ADDR` is valid `host:port`.
- `DB_PORT` is numeric and reachable.
- `NATS_URL` is a valid URL.
- `NATS_QUEUE_GROUP` is non-empty.

### Database connection or migration failure
Symptom:
- `failed to connect database` or migration errors on startup.

Checks:
- PostgreSQL is running.
- credentials and `DB_NAME` are correct.
- Postgres extension/function availability matches schema expectations (for UUID default generation).

### Protobuf changes not reflected in Go code
Symptom:
- compile errors after editing `.proto`.

Fix:
```bash
make proto
go test ./...
```

### Pagination request rejected
Symptom:
- `InvalidArgument` for list requests.

Checks:
- `projectId` is provided and > 0.
- `limit` in valid range (`1..1000`, or `0` for default).
- `pageToken` is a valid returned cursor.

### Verbose logs not visible
Symptom:
- expected debug logs do not show.

Fix:
- set `LOG_LEVEL=debug` in environment and restart service.

## Useful Commands
```bash
make proto      # regenerate protobuf code
make docs       # generate HTML contract docs
make run        # run service
make tidy       # tidy go modules
go test ./...   # run tests
go build ./...  # compile all packages
```
