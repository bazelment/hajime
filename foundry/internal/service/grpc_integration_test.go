package service

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/bazelment/hajime/foundry/internal/feature"
	"github.com/bazelment/hajime/foundry/internal/observability"
	foundryv1 "github.com/bazelment/hajime/foundry/proto/foundry/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/test/bufconn"
)

func TestGRPCServerHealthReflectionAndMetrics(t *testing.T) {
	flags, err := feature.NewClient(true)
	if err != nil {
		t.Fatalf("new feature client: %v", err)
	}

	registry, serverMetrics := observability.NewPrometheusRegistry("foundry-test", "test")
	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(
		observability.RequestIDUnaryInterceptor(),
		serverMetrics.UnaryServerInterceptor(),
	))

	RegisterFoundryServiceServer := foundryv1.RegisterFoundryServiceServer
	RegisterFoundryServiceServer(grpcServer, New(testConfig(), flags, slog.New(slog.NewTextHandler(io.Discard, nil))))
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("foundry.v1.FoundryService", healthpb.HealthCheckResponse_SERVING)
	reflection.Register(grpcServer)
	serverMetrics.InitializeMetrics(grpcServer)

	listener := bufconn.Listen(1024 * 1024)
	go func() {
		_ = grpcServer.Serve(listener)
	}()
	t.Cleanup(func() {
		grpcServer.Stop()
		_ = listener.Close()
	})

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, address string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc dial: %v", err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
	})

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs(observability.RequestIDMetadataKey, "test-request"))
	resp, err := foundryv1.NewFoundryServiceClient(conn).SayHello(ctx, &foundryv1.SayHelloRequest{Name: "Grace"})
	if err != nil {
		t.Fatalf("SayHello returned error: %v", err)
	}
	if resp.GetRequestId() != "test-request" {
		t.Fatalf("request id = %q, want test-request", resp.GetRequestId())
	}

	healthResp, err := healthpb.NewHealthClient(conn).Check(context.Background(), &healthpb.HealthCheckRequest{Service: "foundry.v1.FoundryService"})
	if err != nil {
		t.Fatalf("health check returned error: %v", err)
	}
	if healthResp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("health = %v, want SERVING", healthResp.GetStatus())
	}

	serviceInfo := grpcServer.GetServiceInfo()
	if _, ok := serviceInfo["foundry.v1.FoundryService"]; !ok {
		t.Fatalf("registered services missing FoundryService: %v", serviceInfo)
	}
	if !hasReflectionService(serviceInfo) {
		t.Fatalf("registered services missing reflection service: %v", serviceInfo)
	}

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	hasHandledMetric := false
	for _, family := range families {
		if family.GetName() == "grpc_server_handled_total" {
			hasHandledMetric = true
			break
		}
	}
	if !hasHandledMetric {
		t.Fatal("missing grpc_server_handled_total metric")
	}
}

func hasReflectionService(info map[string]grpc.ServiceInfo) bool {
	for name := range info {
		if strings.Contains(name, "ServerReflection") {
			return true
		}
	}
	return false
}
