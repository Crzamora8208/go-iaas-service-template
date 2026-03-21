# 🏗️ Definitive Guide: How to Create a New Microservice ("Golden Standard")

This repository (`go-grpc-template`) contains the strict and clean base architecture that all Eric platform microservices must follow.

Below, you will find the exact step-by-step process to **clone this repository and create a new functional microservice**, applying the infrastructure, database, and Protobuf rules.

---

## 🚀 Step 1: Clone and Prepare the Repository

1. **Copy the Template:**
   Make a full local copy of this folder and rename it to your new service name (for example, `go-iaas-service-mydomain`).

2. **Replace the Module Name:**
   Open the `go.mod` file and change the first line:
   ```go
   module github.com/dynamicops-ltd/go-iaas-service-mydomain
   ```
   *Note: You must do a global Find/Replace across the whole project, changing `go-grpc-template` to `go-iaas-service-mydomain` (so imports do not break in the code).*

3. **Rename core directories and files:**
   - Rename the `proto/template` folder to `proto/mydomain`.
   - Rename `cmd/template` to `cmd/mydomain`.

---

## 📜 Step 2: Define the Contract (Protobuf)

Design always starts with the `.proto` file. Go to the `proto/` directory (now `proto/mydomain/v1/mydomain.proto`) and define your messages following these **Unbreakable Golden Rules**:

1. **System IDs:** Every primary key (`id`, `user_id`) must be **`string`** (under the hood they will be UUIDs).
2. **Project Isolation (ProjectID):** This is the **ONLY** ID in the entire system that must be **`int64`**.
3. **Dates:** Every `created_at`, `updated_at`, or business date must travel through gRPC as **`string`** (RFC3339 UTC format).
4. **Relations (Golden Rule #4):** Relationship arrays (IDs from other entities) are **ALWAYS** defined as **`repeated string related_ids`**.
   *   **⚠️ WARNING:** The client (Bruno/Frontend) **MUST** send a plain text list `["id-1", "id-2"]`. If it sends objects `[{"id": "id-1"}]`, the system will fail or store garbage (`[object Object]`).

**Example of a Perfect Proto:**
```protobuf
syntax = "proto3";

message Entity {
  string id = 1;
  int64 project_id = 2; // REQUIRED INT64
  string name = 3;
  repeated string tag_ids = 4; // List of text values, NOT objects
  string created_at = 5; // REQUIRED STRING
  string updated_at = 6;
}
```

---

## ⚙️ Step 3: Compile Contracts (Makefile)

Every time you change a `.proto`, you must recompile the Go stubs so backend code updates method signatures.

Run in the project root:
```bash
make proto
```

---

## 🐘 Step 4: Database (Strict .env and config Connection)

Your microservices need a hardened PostgreSQL connection using a URL-format DSN.

1. **Create a local `.env` file:**
   ```env
   GRPC_ADDR=0.0.0.0:50051  # Or with the unique port assigned by your network
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=localpass  # CRITICAL: Never leave this empty or without an equals sign
   DB_NAME=iaas_db
   DB_SSLMODE=disable
   ```

2. **Module `internal/config/config.go`:**
   This template file already parses integers correctly. You should not modify it beyond ensuring it reads variables from this `.env`.

---

## 🛠️ Step 5: Standardize the Relational Model (GORM)

Go to `internal/models/mydomain.go`. This is your physical database model.
Your fields **MUST** inherit these strict GORM tags:
(*Note: The folder is ALWAYS plural: `models`*).

```go
type Entity struct {
	ID        uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID int64     `gorm:"index;not null"`
	Name      string    `gorm:"type:text;not null"`

	// Many-to-many relationships are "flattened" into comma-separated text:
	TagIDs    string    `gorm:"type:text"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// REQUIRED: UUID generator for record creation
func (m *Entity) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == uuid.Nil { // or m.ID == "" if it were string
		m.ID = uuid.New()
	}
	return nil
}
```

---

Here you build the gRPC server that maps between Proto Requests and your GORM DB. This is where your `business logic` lives.

**Golden Rule of Observability:**
- Injecting `logger` fields into the service struct is **FORBIDDEN**.
- The platform uses a centralized system in the `obs` package (via gRPC interceptors).
- The struct should only have `repo` and `publisher`.

```go
type MyService struct {
	pb.UnimplementedMyServiceServer
	repo      repo.MyRepository
	publisher eventregistry.EventPublisher
}
```

**Critical Mapping Rule (Service Layer):**
Databases use `time.Time` and flat `string` for relationships. Protobuf uses `string` and `repeated string`.

```go
func modelToProto(m *model.Entity) *pb.Entity {
	p := &pb.Entity{
		Id:        m.ID.String(),
		ProjectId: m.ProjectID,
		Name:      m.Name,
		CreatedAt: m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: m.UpdatedAt.UTC().Format(time.RFC3339),
	}

    // Relationship Mapping (Rule 4):
    if len(m.TagIDs) > 0 {
        p.TagIds = strings.Split(m.TagIDs, ",")
    }

    return p
}

func protoToModel(p *pb.Entity) *model.Entity {
    m := &model.Entity{
        ProjectID: p.ProjectId,
        Name:      p.Name,
        // ...
    }

    // Reverse relationship mapping:
    m.TagIDs = strings.Join(p.GetTagIds(), ",")

    return m
}
```

---

## 📡 Step 7: Event Registration (EventRegistry)

To keep consistency in async communication (NATS), each service must have 4 files in `internal/eventregistry/`:

1.  **`events.go`**: Defines payload `struct`s (example: `MyEventPayload`).
2.  **`subjects.go`**: Defines subject constants with version prefix: `mydomain.v1.created`.
3.  **`publisher.go`**: Standardized publishing logic.
4.  **`subscriber.go`**: Standardized subscription/listening logic.

---

## ✅ Step 8: Validate the Build

After completing the previous steps, your gRPC microservice will be perfect.

Test its integrity with:
```bash
go build ./...
```
If the result shows no red error text, **you have completed the Golden Standard**. You can now sign your Git commits and push your PR.

---

# Added improvements
## 1. Add configuration validation
- Validate required env vars at startup instead of relying only on defaults.
- Fail fast if critical settings like database or gRPC address are invalid.
- Added a `Validate()` method on the config struct.

## 2. Make error handling more consistent in gRPC handlers
- Prefer returning structured gRPC status errors for all request validation failures.
- Keep error messages consistent across create/get/update/delete methods.
- Map “not found” cases to `codes.NotFound` instead of generic errors.
- Add more verbose debug logging. 

## 3.  Improve repository update behavior
- Replace full-object saves with more explicit update logic where appropriate.
- Avoid accidental overwrites of fields that the client did not intend to change.
- Returning a clear error when an update target does not exist.

## 4. Tighten pagination behavior
- Use a more explicit pagination contract than a raw page token string.
- Parse and validate the token carefully.
- Returning metadata such as total count or next-page cursor.

##  5. Make list filtering rules more explicit
- Enforce tenant/project filtering consistently at the service boundary and repository boundary.
- Rejecting requests that omit required project scope rather than silently broadening results.

## 6. Improve NATS subscriber safety
- Guard against nil NATS connections before subscribing.
- Surface handler failures via structured logging and dead-letter publish attempts.
- Make queue-group subscription configurable via `NATS_QUEUE_GROUP`.
