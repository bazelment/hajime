package feature

import (
	"context"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

const NewGreetingFlagKey = "foundry.new_greeting"

type Client struct {
	client *openfeature.Client
}

type Evaluation struct {
	FlagKey      string
	Enabled      bool
	Variant      string
	Reason       string
	ErrorCode    string
	ErrorMessage string
}

func NewClient(newGreeting bool) (*Client, error) {
	defaultVariant := "off"
	if newGreeting {
		defaultVariant = "on"
	}

	provider := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		NewGreetingFlagKey: {
			Key:            NewGreetingFlagKey,
			State:          memprovider.Enabled,
			DefaultVariant: defaultVariant,
			Variants: map[string]any{
				"off": false,
				"on":  true,
			},
		},
	})

	if err := openfeature.SetNamedProviderAndWait("foundry", provider); err != nil {
		return nil, err
	}

	return &Client{client: openfeature.NewClient("foundry")}, nil
}

func (c *Client) EvaluateBoolean(ctx context.Context, flagKey string, defaultValue bool, targetingKey string, attrs map[string]any) (Evaluation, error) {
	if flagKey == "" {
		flagKey = NewGreetingFlagKey
	}
	if attrs == nil {
		attrs = map[string]any{}
	}

	details, err := c.client.BooleanValueDetails(
		ctx,
		flagKey,
		defaultValue,
		openfeature.NewEvaluationContext(targetingKey, attrs),
	)

	return Evaluation{
		FlagKey:      flagKey,
		Enabled:      details.Value,
		Variant:      details.Variant,
		Reason:       string(details.Reason),
		ErrorCode:    string(details.ErrorCode),
		ErrorMessage: details.ErrorMessage,
	}, err
}
