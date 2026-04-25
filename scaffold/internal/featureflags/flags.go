package featureflags

import (
	"context"

	"github.com/open-feature/go-sdk/openfeature"
)

func Setup(ctx context.Context) *openfeature.Client {
	openfeature.SetProvider(openfeature.NoopProvider{})
	return openfeature.NewClient("greeter-service")
}
