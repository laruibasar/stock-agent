// Package llmopenai will implement the connection to openai.
package llmopenai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

type Config struct {
	Apikey string
	Model  string
}

type llmopenai struct {
	config Config
	client openai.Client
}

func New(config Config) *llmopenai {
	client := openai.NewClient(
		option.WithAPIKey(config.Apikey),
	)

	return &llmopenai{
		config: config,
		client: client,
	}
}

func (o *llmopenai) Run(ctx context.Context, question string) (string, error) {
	resp, err := o.client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Model: o.config.Model,
	})
	if err != nil {
		return "", fmt.Errorf("openai request failed: %w", err)
	}

	return resp.OutputText(), nil
}
