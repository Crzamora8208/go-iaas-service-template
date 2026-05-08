package server

import (
	"context"
	"net"
	"testing"
	"time"

	pb "github.com/dynamicops-ltd/go-iaas-service-template/gen/template/v1"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/obs"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/repo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openIntegrationDB(t *testing.T) *gorm.DB {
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

func setupGRPCClient(t *testing.T) (pb.TemplateServiceClient, func()) {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(grpc.UnaryInterceptor(obs.UnaryServerInterceptor(obs.Logger("template", "test"))))
	repository := repo.NewTemplateRepository(openIntegrationDB(t))
	pb.RegisterTemplateServiceServer(server, NewTemplateService(repository))

	go func() {
		_ = server.Serve(lis)
	}()

	dialer := func(context.Context, string) (net.Conn, error) { return lis.Dial() }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(dialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	cancel()
	if err != nil {
		t.Fatalf("dial grpc: %v", err)
	}

	cleanup := func() {
		_ = conn.Close()
		server.Stop()
		_ = lis.Close()
	}
	return pb.NewTemplateServiceClient(conn), cleanup
}

func TestGRPCIntegrationCreateGetDeleteFlow(t *testing.T) {
	client, cleanup := setupGRPCClient(t)
	defer cleanup()

	ctx := context.Background()
	createResp, err := client.CreateDummyEntity(ctx, &pb.CreateDummyEntityRequest{DummyEntity: &pb.DummyEntity{
		ProjectId:   77,
		Title:       "integration",
		Description: "flow",
		StartDate:   "2026-03-22T10:00:00Z",
	}})
	if err != nil {
		t.Fatalf("CreateDummyEntity error: %v", err)
	}
	id := createResp.GetDummyEntity().GetId()
	if id == "" {
		t.Fatal("expected id in create response")
	}

	getResp, err := client.GetDummyEntity(ctx, &pb.GetDummyEntityRequest{Id: id})
	if err != nil {
		t.Fatalf("GetDummyEntity error: %v", err)
	}
	if getResp.GetDummyEntity().GetTitle() != "integration" {
		t.Fatalf("unexpected entity: %+v", getResp.GetDummyEntity())
	}

	if _, err := client.DeleteDummyEntity(ctx, &pb.DeleteDummyEntityRequest{Id: id}); err != nil {
		t.Fatalf("DeleteDummyEntity error: %v", err)
	}
	_, err = client.GetDummyEntity(ctx, &pb.GetDummyEntityRequest{Id: id})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound after delete, got %v", err)
	}
}

func TestGRPCIntegrationValidationErrors(t *testing.T) {
	client, cleanup := setupGRPCClient(t)
	defer cleanup()

	ctx := context.Background()

	_, err := client.CreateDummyEntity(ctx, &pb.CreateDummyEntityRequest{DummyEntity: &pb.DummyEntity{
		ProjectId: 1,
		Title:     "bad date",
		StartDate: "not-a-date",
	}})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument for bad start_date, got %v", err)
	}

	_, err = client.ListDummyEntities(ctx, &pb.ListDummyEntitiesRequest{ProjectId: 0})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument for missing project_id, got %v", err)
	}
}

func TestGRPCIntegrationListPagination(t *testing.T) {
	client, cleanup := setupGRPCClient(t)
	defer cleanup()
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, err := client.CreateDummyEntity(ctx, &pb.CreateDummyEntityRequest{DummyEntity: &pb.DummyEntity{
			ProjectId:   88,
			Title:       "item",
			Description: "item",
			StartDate:   "2026-03-22T10:00:00Z",
		}})
		if err != nil {
			t.Fatalf("create %d failed: %v", i, err)
		}
	}

	page1, err := client.ListDummyEntities(ctx, &pb.ListDummyEntitiesRequest{ProjectId: 88, Limit: 2})
	if err != nil {
		t.Fatalf("list page1 failed: %v", err)
	}
	if len(page1.GetDummyEntities()) != 2 || page1.GetTotalCount() != 3 {
		t.Fatalf("unexpected page1: %+v", page1)
	}
	if page1.GetNextPageToken() == "" {
		t.Fatal("expected next page token")
	}

	page2, err := client.ListDummyEntities(ctx, &pb.ListDummyEntitiesRequest{ProjectId: 88, Limit: 2, PageToken: page1.GetNextPageToken()})
	if err != nil {
		t.Fatalf("list page2 failed: %v", err)
	}
	if len(page2.GetDummyEntities()) != 1 {
		t.Fatalf("expected one item on page2, got %d", len(page2.GetDummyEntities()))
	}
}
