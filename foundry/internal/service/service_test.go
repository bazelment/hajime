package service

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/bazelment/hajime/foundry/internal/config"
	"github.com/bazelment/hajime/foundry/internal/feature"
	foundryv1 "github.com/bazelment/hajime/foundry/proto/foundry/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSayHelloUsesFeatureFlag(t *testing.T) {
	tests := []struct {
		name       string
		enabled    bool
		wantPrefix string
	}{
		{name: "default greeting", enabled: false, wantPrefix: "Hello Ada"},
		{name: "new greeting", enabled: true, wantPrefix: "Greetings Ada"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(t, tt.enabled)

			resp, err := svc.SayHello(context.Background(), &foundryv1.SayHelloRequest{Name: "Ada"})
			if err != nil {
				t.Fatalf("SayHello returned error: %v", err)
			}
			if !strings.HasPrefix(resp.GetMessage(), tt.wantPrefix) {
				t.Fatalf("message = %q, want prefix %q", resp.GetMessage(), tt.wantPrefix)
			}
			if resp.GetExperimentEnabled() != tt.enabled {
				t.Fatalf("experiment enabled = %v, want %v", resp.GetExperimentEnabled(), tt.enabled)
			}
		})
	}
}

func TestSayHelloRejectsMissingName(t *testing.T) {
	svc := newTestService(t, false)

	_, err := svc.SayHello(context.Background(), &foundryv1.SayHelloRequest{Name: "  "})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status = %v, want %v", status.Code(err), codes.InvalidArgument)
	}
}

func TestGetExperimentAndRuntimeInfo(t *testing.T) {
	svc := newTestService(t, true)

	experiment, err := svc.GetExperiment(context.Background(), &foundryv1.GetExperimentRequest{})
	if err != nil {
		t.Fatalf("GetExperiment returned error: %v", err)
	}
	if experiment.GetFlagKey() != feature.NewGreetingFlagKey {
		t.Fatalf("flag key = %q, want %q", experiment.GetFlagKey(), feature.NewGreetingFlagKey)
	}
	if !experiment.GetEnabled() || experiment.GetVariant() != "on" {
		t.Fatalf("experiment = enabled %v variant %q, want enabled on", experiment.GetEnabled(), experiment.GetVariant())
	}

	info, err := svc.GetRuntimeInfo(context.Background(), &foundryv1.GetRuntimeInfoRequest{})
	if err != nil {
		t.Fatalf("GetRuntimeInfo returned error: %v", err)
	}
	if info.GetServiceName() != "foundry-test" || info.GetRevision() != "rev-a" {
		t.Fatalf("runtime info = service %q revision %q", info.GetServiceName(), info.GetRevision())
	}
	if len(info.GetDebugEndpoints()) == 0 {
		t.Fatal("runtime info has no debug endpoints")
	}
}

func TestGetExperimentRejectsUnknownFlag(t *testing.T) {
	svc := newTestService(t, false)

	_, err := svc.GetExperiment(context.Background(), &foundryv1.GetExperimentRequest{FlagKey: "unknown"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status = %v, want %v", status.Code(err), codes.NotFound)
	}
}

func newTestService(t *testing.T, newGreeting bool) *FoundryService {
	t.Helper()

	flags, err := feature.NewClient(newGreeting)
	if err != nil {
		t.Fatalf("new feature client: %v", err)
	}

	return New(testConfig(), flags, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func testConfig() config.Config {
	return config.Config{
		ServiceName:           "foundry-test",
		Version:               "test",
		Commit:                "abc123",
		Environment:           "test",
		Revision:              "rev-a",
		PodName:               "pod-a",
		PodNamespace:          "ns-a",
		DebugEndpointNames:    config.DefaultDebugEndpoints(),
		KubernetesServiceName: "foundry",
	}
}
