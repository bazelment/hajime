package logging

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"

	"github.com/google/uuid"
)

type contextKey struct{}

func Setup(level, serviceName, version string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})

	logger := slog.New(handler).With(
		slog.String("service.name", serviceName),
		slog.String("service.version", version),
	)

	slog.SetDefault(logger)
	return logger
}

func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(contextKey{}).(string); ok {
		return v
	}
	return ""
}

func ContextWithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, contextKey{}, requestID)
}

func UnaryServerInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		requestID := extractOrGenerateRequestID(ctx)
		ctx = ContextWithRequestID(ctx, requestID)

		peerAddr := ""
		if p, ok := peer.FromContext(ctx); ok {
			peerAddr = p.Addr.String()
		}

		logger.InfoContext(ctx, "rpc started",
			slog.String("request_id", requestID),
			slog.String("method", info.FullMethod),
			slog.String("peer", peerAddr),
		)

		resp, err := handler(ctx, req)

		if err != nil {
			logger.WarnContext(ctx, "rpc failed",
				slog.String("request_id", requestID),
				slog.String("method", info.FullMethod),
				slog.String("error", err.Error()),
			)
		} else {
			logger.InfoContext(ctx, "rpc completed",
				slog.String("request_id", requestID),
				slog.String("method", info.FullMethod),
			)
		}

		return resp, err
	}
}

func extractOrGenerateRequestID(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-request-id"); len(vals) > 0 {
			return vals[0]
		}
	}
	return uuid.New().String()
}
