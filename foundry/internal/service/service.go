package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/bazelment/hajime/foundry/internal/config"
	"github.com/bazelment/hajime/foundry/internal/feature"
	"github.com/bazelment/hajime/foundry/internal/observability"
	foundryv1 "github.com/bazelment/hajime/foundry/proto/foundry/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FoundryService struct {
	foundryv1.UnimplementedFoundryServiceServer

	cfg    config.Config
	flags  *feature.Client
	logger *slog.Logger
}

func New(cfg config.Config, flags *feature.Client, logger *slog.Logger) *FoundryService {
	return &FoundryService{
		cfg:    cfg,
		flags:  flags,
		logger: logger,
	}
}

func (s *FoundryService) SayHello(ctx context.Context, req *foundryv1.SayHelloRequest) (*foundryv1.SayHelloResponse, error) {
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	evaluation, err := s.flags.EvaluateBoolean(ctx, feature.NewGreetingFlagKey, false, name, map[string]any{
		"service":     s.cfg.ServiceName,
		"environment": s.cfg.Environment,
		"revision":    s.cfg.Revision,
	})
	if err != nil {
		s.logger.WarnContext(ctx, "feature flag evaluation returned default",
			slog.String("flag.key", evaluation.FlagKey),
			slog.String("flag.reason", evaluation.Reason),
			slog.String("flag.error_code", evaluation.ErrorCode),
			slog.String("flag.error_message", evaluation.ErrorMessage),
		)
	}

	message := "Hello " + name + " from Foundry."
	if evaluation.Enabled {
		message = "Greetings " + name + ". Foundry's new greeting experiment is enabled."
	}

	s.logger.DebugContext(ctx, "evaluated greeting experiment",
		slog.String("flag.key", evaluation.FlagKey),
		slog.Bool("flag.enabled", evaluation.Enabled),
		slog.String("flag.variant", evaluation.Variant),
		slog.String("flag.reason", evaluation.Reason),
	)

	return &foundryv1.SayHelloResponse{
		Message:           message,
		ExperimentEnabled: evaluation.Enabled,
		RequestId:         observability.RequestID(ctx),
	}, nil
}

func (s *FoundryService) GetExperiment(ctx context.Context, req *foundryv1.GetExperimentRequest) (*foundryv1.GetExperimentResponse, error) {
	flagKey := strings.TrimSpace(req.GetFlagKey())
	if flagKey == "" {
		flagKey = feature.NewGreetingFlagKey
	}
	if flagKey != feature.NewGreetingFlagKey {
		return nil, status.Errorf(codes.NotFound, "unknown flag %q", flagKey)
	}

	evaluation, err := s.flags.EvaluateBoolean(ctx, flagKey, false, strings.TrimSpace(req.GetTargetingKey()), map[string]any{
		"service":     s.cfg.ServiceName,
		"environment": s.cfg.Environment,
		"revision":    s.cfg.Revision,
	})
	if err != nil && evaluation.ErrorCode == "" {
		return nil, status.Errorf(codes.Internal, "evaluate flag: %v", err)
	}

	return &foundryv1.GetExperimentResponse{
		FlagKey:      evaluation.FlagKey,
		Enabled:      evaluation.Enabled,
		Variant:      evaluation.Variant,
		Reason:       evaluation.Reason,
		ErrorCode:    evaluation.ErrorCode,
		ErrorMessage: evaluation.ErrorMessage,
	}, nil
}

func (s *FoundryService) GetRuntimeInfo(ctx context.Context, req *foundryv1.GetRuntimeInfoRequest) (*foundryv1.GetRuntimeInfoResponse, error) {
	return RuntimeInfo(s.cfg), nil
}

func RuntimeInfo(cfg config.Config) *foundryv1.GetRuntimeInfoResponse {
	return &foundryv1.GetRuntimeInfoResponse{
		ServiceName:    cfg.ServiceName,
		Version:        cfg.Version,
		Commit:         cfg.Commit,
		Environment:    cfg.Environment,
		Revision:       cfg.Revision,
		PodName:        cfg.PodName,
		PodNamespace:   cfg.PodNamespace,
		DebugEndpoints: cfg.DebugEndpointNames,
		Labels:         cfg.Labels(),
	}
}
