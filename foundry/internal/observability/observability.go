package observability

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"strconv"
	"time"

	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const RequestIDMetadataKey = "x-request-id"

type requestIDKey struct{}

func NewLogger(level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(handler)
}

func NewPrometheusRegistry(serviceName, version string) (*prometheus.Registry, *grpcprom.ServerMetrics) {
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	constLabels := prometheus.Labels{
		"service": serviceName,
		"version": version,
	}
	serverMetrics := grpcprom.NewServerMetrics(
		grpcprom.WithServerCounterOptions(grpcprom.WithConstLabels(constLabels)),
		grpcprom.WithServerHandlingTimeHistogram(
			grpcprom.WithHistogramConstLabels(constLabels),
			grpcprom.WithHistogramBuckets([]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}),
		),
	)
	registry.MustRegister(serverMetrics)

	return registry, serverMetrics
}

func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey{}).(string)
	return value
}

func RequestIDUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx = contextWithRequestID(ctx)
		_ = grpc.SetHeader(ctx, metadata.Pairs(RequestIDMetadataKey, RequestID(ctx)))
		return handler(ctx, req)
	}
}

func RequestIDStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := contextWithRequestID(stream.Context())
		_ = grpc.SetHeader(ctx, metadata.Pairs(RequestIDMetadataKey, RequestID(ctx)))
		return handler(srv, wrappedServerStream{ServerStream: stream, ctx: ctx})
	}
}

func LoggingFields(ctx context.Context, call interceptors.CallMeta) logging.Fields {
	fields := logging.Fields{}
	if id := RequestID(ctx); id != "" {
		fields = fields.AppendUnique(logging.Fields{"request.id", id})
	}
	if call.Service == "grpc.health.v1.Health" {
		fields = fields.AppendUnique(logging.Fields{"log.sampled", false})
	}
	return fields
}

func InterceptorLogger(logger *slog.Logger) logging.LoggerFunc {
	return func(ctx context.Context, level logging.Level, msg string, fields ...any) {
		logger.LogAttrs(ctx, slogLevel(level), msg, slogAttrs(fields)...)
	}
}

func contextWithRequestID(ctx context.Context) context.Context {
	id := requestIDFromMetadata(ctx)
	if id == "" {
		id = fmt.Sprintf("foundry-%d-%06d", time.Now().UnixNano(), rand.IntN(1000000))
	}
	return context.WithValue(ctx, requestIDKey{}, id)
}

func requestIDFromMetadata(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get(RequestIDMetadataKey)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func slogLevel(level logging.Level) slog.Level {
	switch {
	case level <= logging.LevelDebug:
		return slog.LevelDebug
	case level >= logging.LevelError:
		return slog.LevelError
	case level >= logging.LevelWarn:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}

func slogAttrs(fields []any) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		key, ok := fields[i].(string)
		if !ok || key == "" {
			continue
		}
		var value any = ""
		if i+1 < len(fields) {
			value = fields[i+1]
		}
		switch typed := value.(type) {
		case string:
			attrs = append(attrs, slog.String(key, typed))
		case bool:
			attrs = append(attrs, slog.Bool(key, typed))
		case int:
			attrs = append(attrs, slog.Int(key, typed))
		case int64:
			attrs = append(attrs, slog.Int64(key, typed))
		case float64:
			attrs = append(attrs, slog.Float64(key, typed))
		case float32:
			attrs = append(attrs, slog.Float64(key, float64(typed)))
		case time.Duration:
			attrs = append(attrs, slog.Duration(key, typed))
		default:
			attrs = append(attrs, slog.String(key, fmt.Sprint(typed)))
		}
	}
	return attrs
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w wrappedServerStream) Context() context.Context {
	return w.ctx
}

func BuildInfoAttrs(serviceName, version, environment, revision string) []any {
	return []any{
		"service", serviceName,
		"version", version,
		"environment", environment,
		"revision", revision,
		"pid", strconv.Itoa(os.Getpid()),
	}
}
