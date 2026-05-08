package main

import (
	"context"
	"database/sql"
	"net"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/dynamicops-ltd/go-iaas-service-template/gen/template/v1"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/config"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/db"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/eventregistry"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/obs"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/repo"
	"github.com/dynamicops-ltd/go-iaas-service-template/internal/server"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

// -----------------------------------------------------------------------------
// 🚨 ARCHITECTURE BLUEPRINT & RULES FOR AI AGENTS 🚨
// -----------------------------------------------------------------------------
// The Main file binds everything together. It must NEVER contain business logic.
//
// You MUST follow this precise boot sequence:
// 1. obs.Init()
// 2. config.Load()
// 3. db.OpenAndMigrate()
// 4. nats.Connect() → eventregistry.NewPublisher(nc)
// 5. net.Listen()
// 6. grpc.NewServer(grpc.UnaryInterceptor(obs.UnaryServerInterceptor))
// 7. health.NewServer()
// 8. Register internal Repo and Service
// 9. pb.RegisterServiceServer()
// 10. reflection.Register()
// 11. Start serving via Goroutine.
// 12. Graceful Shutdown catch (SIGTERM/SIGINT) sequence.
// -----------------------------------------------------------------------------

func main() {
	obs.Init()
	logger := obs.Logger("template", "main")
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("invalid startup configuration")
	}

	gormDB, err := db.OpenAndMigrate(cfg.PostgresDSN())
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect database (ensure Postgres is running)")
	}

	if sqldb, err := gormDB.DB(); err == nil {
		defer func(dbx *sql.DB) { _ = dbx.Close() }(sqldb)
	}

	var nc *nats.Conn
	nc, err = nats.Connect(cfg.NatsURL)
	if err != nil {
		logger.Warn().Err(err).Msg("nats_connect_failed — continuing without events")
	}
	if nc != nil {
		defer nc.Drain()
	}
	publisher := eventregistry.NewPublisher(nc)
	subscriber := eventregistry.NewSubscriber(nc, eventregistry.WithQueueGroup(cfg.NatsQueueGroup))

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to listen")
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(obs.UnaryServerInterceptor(logger)),
	)

	hs := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, hs)
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	modelRepo := repo.NewTemplateRepository(gormDB)
	_ = publisher  // TODO: pass to service when events are integrated
	_ = subscriber // TODO: register async subscriptions when handlers are integrated
	svc := server.NewTemplateService(modelRepo)
	pb.RegisterTemplateServiceServer(grpcServer, svc)

	reflection.Register(grpcServer)

	serveErr := make(chan error, 1)
	go func() {
		logger.Info().Str("addr", cfg.GRPCAddr).Msg("template service listening")
		serveErr <- grpcServer.Serve(lis)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serveErr:
		if err != nil {
			logger.Fatal().Err(err).Msg("server error")
		}
		logger.Info().Msg("server stopped")
		return
	case <-ctx.Done():
		logger.Warn().Msg("shutdown signal received, commencing graceful shutdown...")
	}

	hs.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)

	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		logger.Info().Msg("gRPC server gracefully stopped")
	case <-time.After(10 * time.Second):
		logger.Warn().Dur("timeout", 10*time.Second).Msg("graceful stop timed out, forcing stop")
		grpcServer.Stop()
	}
	_ = lis.Close()
}
