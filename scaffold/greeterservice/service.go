package greeterservice

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/open-feature/go-sdk/openfeature"

	pb "github.com/bazelment/hajime/grpc_example/proto/greeter"
	"github.com/bazelment/hajime/scaffold/internal/database/db"
	scerrors "github.com/bazelment/hajime/scaffold/internal/errors"
	"github.com/bazelment/hajime/scaffold/internal/logging"
)

type Service struct {
	pb.UnimplementedGreeterServer
	logger *slog.Logger
	flags  *openfeature.Client
	pool   *pgxpool.Pool
}

func New(logger *slog.Logger, flags *openfeature.Client, pool *pgxpool.Pool) *Service {
	return &Service{
		logger: logger,
		flags:  flags,
		pool:   pool,
	}
}

func (s *Service) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	name := req.GetName()
	if name == "" {
		return nil, scerrors.InvalidArgument("name", "name must not be empty")
	}

	requestID := logging.RequestIDFromContext(ctx)
	s.logger.InfoContext(ctx, "handling greeting",
		slog.String("request_id", requestID),
		slog.String("name", name),
	)

	if s.pool != nil {
		dbLookup, _ := s.flags.BooleanValue(ctx, "greeting-db-lookup", false, openfeature.EvaluationContext{})
		if dbLookup {
			queries := db.New(s.pool)
			msg, err := queries.GetGreeting(ctx, name)
			if err == nil {
				return &pb.HelloReply{Message: msg}, nil
			}
			s.logger.DebugContext(ctx, "no db greeting found, using default",
				slog.String("request_id", requestID),
				slog.String("name", name),
			)
		}
	}

	message := fmt.Sprintf("Hello %s!", name)

	v2, _ := s.flags.BooleanValue(ctx, "greeting-v2", false, openfeature.EvaluationContext{})
	if v2 {
		message = fmt.Sprintf("Greetings, %s! Welcome to the scaffold service.", name)
	}

	if s.pool != nil {
		go func() {
			queries := db.New(s.pool)
			if err := queries.SaveGreeting(context.WithoutCancel(ctx), name, message); err != nil {
				s.logger.WarnContext(ctx, "failed to save greeting",
					slog.String("request_id", requestID),
					slog.String("error", err.Error()),
				)
			}
		}()
	}

	return &pb.HelloReply{Message: message}, nil
}
