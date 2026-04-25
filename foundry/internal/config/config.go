package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultServiceName = "foundry"
	DefaultVersion     = "dev"
	DefaultEnvironment = "local"
	DefaultRevision    = "local"
	DefaultGRPCAddr    = ":50051"
	DefaultHTTPAddr    = ":8080"
)

type Config struct {
	ServiceName           string
	Version               string
	Commit                string
	Environment           string
	Revision              string
	PodName               string
	PodNamespace          string
	GRPCAddr              string
	HTTPAddr              string
	LogLevel              slog.Level
	NewGreeting           bool
	ShutdownGracePeriod   time.Duration
	DebugEndpointNames    []string
	KubernetesServiceName string
}

func Load() Config {
	return Config{
		ServiceName:           getenv("FOUNDRY_SERVICE_NAME", DefaultServiceName),
		Version:               getenv("FOUNDRY_VERSION", DefaultVersion),
		Commit:                getenv("FOUNDRY_COMMIT", "unknown"),
		Environment:           getenv("FOUNDRY_ENVIRONMENT", DefaultEnvironment),
		Revision:              getenv("FOUNDRY_REVISION", DefaultRevision),
		PodName:               getenv("POD_NAME", getenv("HOSTNAME", "local")),
		PodNamespace:          getenv("POD_NAMESPACE", "local"),
		GRPCAddr:              getenv("FOUNDRY_GRPC_ADDR", DefaultGRPCAddr),
		HTTPAddr:              getenv("FOUNDRY_HTTP_ADDR", DefaultHTTPAddr),
		LogLevel:              parseLogLevel(getenv("FOUNDRY_LOG_LEVEL", "info")),
		NewGreeting:           parseBool(getenv("FEATURE_FOUNDRY_NEW_GREETING", "false")),
		ShutdownGracePeriod:   parseDuration(getenv("FOUNDRY_SHUTDOWN_GRACE_PERIOD", "20s")),
		DebugEndpointNames:    DefaultDebugEndpoints(),
		KubernetesServiceName: getenv("FOUNDRY_KUBERNETES_SERVICE_NAME", "foundry"),
	}
}

func DefaultDebugEndpoints() []string {
	return []string{
		"/admin",
		"/admin/info",
		"/admin/live",
		"/admin/ready",
		"/metrics",
		"/debug/pprof/",
		"/debug/vars",
		"/debug/rpcz",
		"/debug/tracez",
	}
}

func (c Config) Labels() map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":       c.KubernetesServiceName,
		"app.kubernetes.io/component":  "service",
		"app.kubernetes.io/version":    c.Version,
		"foundry.dev/environment":      c.Environment,
		"foundry.dev/revision":         c.Revision,
		"foundry.dev/feature-platform": "openfeature",
	}
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func parseBool(value string) bool {
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false
	}
	return parsed
}

func parseDuration(value string) time.Duration {
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return 20 * time.Second
	}
	return parsed
}

func parseLogLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
