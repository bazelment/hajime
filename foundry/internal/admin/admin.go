package admin

import (
	"encoding/json"
	"expvar"
	"net/http"
	"net/http/pprof"
	"time"

	"github.com/bazelment/hajime/foundry/internal/config"
	"github.com/bazelment/hajime/foundry/internal/service"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opencensus.io/zpages"
)

type HandlerConfig struct {
	Config   config.Config
	Ready    func() bool
	Registry *prometheus.Registry
}

func NewHandler(cfg HandlerConfig) http.Handler {
	mux := http.NewServeMux()
	ready := cfg.Ready
	if ready == nil {
		ready = func() bool { return true }
	}

	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":   cfg.Config.ServiceName,
			"version":   cfg.Config.Version,
			"revision":  cfg.Config.Revision,
			"endpoints": cfg.Config.DebugEndpointNames,
		})
	})
	mux.HandleFunc("/admin/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, service.RuntimeInfo(cfg.Config))
	})
	mux.HandleFunc("/admin/live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "live", "time": time.Now().UTC().Format(time.RFC3339)})
	})
	mux.HandleFunc("/admin/ready", func(w http.ResponseWriter, r *http.Request) {
		if !ready() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
	})

	if cfg.Registry != nil {
		mux.Handle("/metrics", promhttp.HandlerFor(cfg.Registry, promhttp.HandlerOpts{}))
	}

	registerPprof(mux)
	mux.Handle("/debug/vars", expvar.Handler())
	zpages.Handle(mux, "/debug")

	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func registerPprof(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}
