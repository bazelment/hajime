package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bazelment/hajime/foundry/internal/config"
	"github.com/bazelment/hajime/foundry/internal/observability"
)

func TestAdminEndpoints(t *testing.T) {
	registry, _ := observability.NewPrometheusRegistry("foundry-test", "test")
	ready := true
	handler := NewHandler(HandlerConfig{
		Config:   testConfig(),
		Ready:    func() bool { return ready },
		Registry: registry,
	})

	tests := []struct {
		path       string
		wantStatus int
		wantBody   string
	}{
		{path: "/admin", wantStatus: http.StatusOK, wantBody: "endpoints"},
		{path: "/admin/info", wantStatus: http.StatusOK, wantBody: "foundry-test"},
		{path: "/admin/live", wantStatus: http.StatusOK, wantBody: "live"},
		{path: "/admin/ready", wantStatus: http.StatusOK, wantBody: "ready"},
		{path: "/metrics", wantStatus: http.StatusOK, wantBody: "go_goroutines"},
		{path: "/debug/pprof/", wantStatus: http.StatusOK, wantBody: "profile"},
		{path: "/debug/vars", wantStatus: http.StatusOK, wantBody: "cmdline"},
		{path: "/debug/rpcz", wantStatus: http.StatusOK, wantBody: "RPC"},
		{path: "/debug/tracez", wantStatus: http.StatusOK, wantBody: "Trace"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), tt.wantBody) {
				t.Fatalf("body missing %q: %s", tt.wantBody, recorder.Body.String())
			}
		})
	}

	ready = false
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/ready", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("not ready status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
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
