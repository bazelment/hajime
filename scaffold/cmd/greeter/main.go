package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/channelz/service"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"

	grpcrecovery "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"

	pb "github.com/bazelment/hajime/grpc_example/proto/greeter"
	"github.com/bazelment/hajime/scaffold/greeterservice"
	"github.com/bazelment/hajime/scaffold/internal/admin"
	"github.com/bazelment/hajime/scaffold/internal/auth"
	"github.com/bazelment/hajime/scaffold/internal/database"
	scerrors "github.com/bazelment/hajime/scaffold/internal/errors"
	"github.com/bazelment/hajime/scaffold/internal/featureflags"
	"github.com/bazelment/hajime/scaffold/internal/logging"
	"github.com/bazelment/hajime/scaffold/internal/observability"
	"github.com/bazelment/hajime/scaffold/internal/ratelimit"
	"github.com/bazelment/hajime/scaffold/internal/version"
)

var (
	grpcPort     = flag.Int("grpc-port", envInt("GRPC_PORT", 50051), "gRPC listen port")
	adminPort    = flag.Int("admin-port", envInt("ADMIN_PORT", 8081), "Admin HTTP port")
	logLevel     = flag.String("log-level", envStr("LOG_LEVEL", "info"), "Log level (debug, info, warn, error)")
	databaseURL  = flag.String("database-url", envStr("DATABASE_URL", ""), "PostgreSQL connection URL")
	otelEndpoint = flag.String("otel-endpoint", envStr("OTEL_EXPORTER_OTLP_ENDPOINT", ""), "OTLP exporter endpoint")
	rateLimitRPS = flag.Int("rate-limit", envInt("RATE_LIMIT", 100), "Max requests per second")
)

func main() {
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	logger := logging.Setup(*logLevel, "greeter-service", version.Version)
	logger.Info("starting service",
		slog.String("version", version.Version),
		slog.String("commit", version.Commit),
		slog.String("build_time", version.BuildTime),
	)

	telemetry, err := observability.Setup(ctx, "greeter-service", version.Version)
	if err != nil {
		logger.Error("failed to setup observability", slog.String("error", err.Error()))
		os.Exit(1)
	}

	flagClient := featureflags.Setup(ctx)

	pool, err := database.Connect(ctx, *databaseURL)
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if pool != nil {
		logger.Info("connected to database")
	} else {
		logger.Info("running without database")
	}

	limiter := ratelimit.New(*rateLimitRPS)

	s := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			grpcrecovery.UnaryServerInterceptor(),
			limiter.UnaryServerInterceptor(),
			auth.UnaryServerInterceptor(),
			logging.UnaryServerInterceptor(logger),
			scerrors.UnaryServerInterceptor(logger),
		),
		grpc.ChainStreamInterceptor(
			grpcrecovery.StreamServerInterceptor(),
			auth.StreamServerInterceptor(),
		),
	)

	pb.RegisterGreeterServer(s, greeterservice.New(logger, flagClient, pool))

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	reflection.Register(s)
	service.RegisterChannelzServiceToServer(s)

	adminSrv := admin.NewServer(fmt.Sprintf(":%d", *adminPort), telemetry.Registry)
	go func() {
		logger.Info("admin server listening", slog.Int("port", *adminPort))
		if err := adminSrv.ListenAndServe(); err != nil {
			logger.Error("admin server error", slog.String("error", err.Error()))
		}
	}()

	if pool != nil {
		go func() {
			ticker := time.NewTicker(10 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if err := database.HealthCheck(ctx, pool); err != nil {
						healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
						logger.Warn("database health check failed", slog.String("error", err.Error()))
					} else {
						healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
					}
				}
			}
		}()
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *grpcPort))
	if err != nil {
		logger.Error("failed to listen", slog.String("error", err.Error()))
		os.Exit(1)
	}

	go func() {
		logger.Info("gRPC server listening", slog.Int("port", *grpcPort))
		if err := s.Serve(lis); err != nil {
			logger.Error("gRPC server error", slog.String("error", err.Error()))
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	time.Sleep(5 * time.Second)

	s.GracefulStop()
	logger.Info("gRPC server stopped")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	adminSrv.Shutdown(shutdownCtx)
	logger.Info("admin server stopped")

	database.Close(pool)
	telemetry.Shutdown(shutdownCtx)
	logger.Info("shutdown complete")
}

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
