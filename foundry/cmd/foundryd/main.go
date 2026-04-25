package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/bazelment/hajime/foundry/internal/admin"
	"github.com/bazelment/hajime/foundry/internal/config"
	"github.com/bazelment/hajime/foundry/internal/feature"
	"github.com/bazelment/hajime/foundry/internal/observability"
	"github.com/bazelment/hajime/foundry/internal/service"
	foundryv1 "github.com/bazelment/hajime/foundry/proto/foundry/v1"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"google.golang.org/grpc"
	channelzservice "google.golang.org/grpc/channelz/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

const serviceFullName = "foundry.v1.FoundryService"

func main() {
	cfg := config.Load()
	logger := observability.NewLogger(cfg.LogLevel).With(observability.BuildInfoAttrs(
		cfg.ServiceName,
		cfg.Version,
		cfg.Environment,
		cfg.Revision,
	)...)

	if err := run(cfg, logger); err != nil {
		logger.Error("foundryd stopped", slog.String("error", err.Error()))
		panic(err)
	}
}

func run(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	flags, err := feature.NewClient(cfg.NewGreeting)
	if err != nil {
		return err
	}

	registry, serverMetrics := observability.NewPrometheusRegistry(cfg.ServiceName, cfg.Version)
	healthServer := health.NewServer()
	var ready atomic.Bool

	recoveryHandler := recovery.WithRecoveryHandlerContext(func(ctx context.Context, p any) error {
		logger.ErrorContext(ctx, "panic recovered", slog.Any("panic", p))
		return status.Error(codes.Internal, "internal server error")
	})

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			observability.RequestIDUnaryInterceptor(),
			serverMetrics.UnaryServerInterceptor(),
			logging.UnaryServerInterceptor(
				observability.InterceptorLogger(logger),
				logging.WithFieldsFromContextAndCallMeta(observability.LoggingFields),
				logging.WithLogOnEvents(logging.FinishCall),
			),
			recovery.UnaryServerInterceptor(recoveryHandler),
		),
		grpc.ChainStreamInterceptor(
			observability.RequestIDStreamInterceptor(),
			serverMetrics.StreamServerInterceptor(),
			logging.StreamServerInterceptor(
				observability.InterceptorLogger(logger),
				logging.WithFieldsFromContextAndCallMeta(observability.LoggingFields),
				logging.WithLogOnEvents(logging.FinishCall),
			),
			recovery.StreamServerInterceptor(recoveryHandler),
		),
	)

	foundryv1.RegisterFoundryServiceServer(grpcServer, service.New(cfg, flags, logger))
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	reflection.Register(grpcServer)
	channelzservice.RegisterChannelzServiceToServer(grpcServer)
	serverMetrics.InitializeMetrics(grpcServer)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           admin.NewHandler(admin.HandlerConfig{Config: cfg, Ready: ready.Load, Registry: registry}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcListener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}
	httpListener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		_ = grpcListener.Close()
		return err
	}

	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus(serviceFullName, healthpb.HealthCheckResponse_SERVING)
	ready.Store(true)

	errCh := make(chan error, 2)
	go func() {
		logger.Info("grpc listener started", slog.String("addr", grpcListener.Addr().String()))
		errCh <- grpcServer.Serve(grpcListener)
	}()
	go func() {
		logger.Info("admin listener started", slog.String("addr", httpListener.Addr().String()))
		errCh <- httpServer.Serve(httpListener)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err := <-errCh:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}

	ready.Store(false)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	healthServer.SetServingStatus(serviceFullName, healthpb.HealthCheckResponse_NOT_SERVING)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGracePeriod)
	defer cancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-shutdownCtx.Done():
		grpcServer.Stop()
	}

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return err
	}

	return nil
}
