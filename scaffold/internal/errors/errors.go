package errors

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func InvalidArgument(field, description string) error {
	st := status.New(codes.InvalidArgument, fmt.Sprintf("invalid %s", field))
	st, err := st.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{
			{Field: field, Description: description},
		},
	})
	if err != nil {
		return status.Error(codes.InvalidArgument, description)
	}
	return st.Err()
}

func NotFound(resourceType, resourceID string) error {
	st := status.New(codes.NotFound, fmt.Sprintf("%s not found: %s", resourceType, resourceID))
	st, err := st.WithDetails(&errdetails.ResourceInfo{
		ResourceType: resourceType,
		ResourceName: resourceID,
		Description:  fmt.Sprintf("the requested %s was not found", resourceType),
	})
	if err != nil {
		return status.Error(codes.NotFound, resourceType+" not found")
	}
	return st.Err()
}

func RateLimited(retryAfter time.Duration) error {
	st := status.New(codes.ResourceExhausted, "rate limit exceeded")
	st, err := st.WithDetails(&errdetails.RetryInfo{
		RetryDelay: durationpb.New(retryAfter),
	})
	if err != nil {
		return status.Error(codes.ResourceExhausted, "rate limit exceeded")
	}
	return st.Err()
}

func Internal(err error) error {
	st := status.New(codes.Internal, "internal error")
	st, withErr := st.WithDetails(&errdetails.DebugInfo{
		StackEntries: []string{string(debug.Stack())},
		Detail:       err.Error(),
	})
	if withErr != nil {
		return status.Error(codes.Internal, "internal error")
	}
	return st.Err()
}

func UnaryServerInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err == nil {
			return resp, nil
		}

		span := trace.SpanFromContext(ctx)
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())

		st := status.Convert(err)
		if isClientError(st.Code()) {
			logger.WarnContext(ctx, "client error",
				slog.String("method", info.FullMethod),
				slog.String("code", st.Code().String()),
				slog.String("message", st.Message()),
			)
		} else {
			logger.ErrorContext(ctx, "server error",
				slog.String("method", info.FullMethod),
				slog.String("code", st.Code().String()),
				slog.String("message", st.Message()),
			)
		}

		return resp, err
	}
}

func isClientError(c codes.Code) bool {
	switch c {
	case codes.InvalidArgument, codes.NotFound, codes.AlreadyExists,
		codes.PermissionDenied, codes.Unauthenticated, codes.FailedPrecondition,
		codes.OutOfRange, codes.ResourceExhausted:
		return true
	}
	return false
}
