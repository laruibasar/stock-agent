// Package llmgemini will implement the connection to gemini models.
package llmgemini

import (
	"context"
	"fmt"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)

type Config struct {
	Apikey string
	Model  string
}

type llmgemini struct {
	config    Config
	genconfig *genai.ClientConfig
	client    *genai.Client
}

func NewClient(ctx context.Context, config Config) (*llmgemini, error) {
	clientConfig := &genai.ClientConfig{
		APIKey:  config.Apikey,
		Backend: genai.BackendGeminiAPI,
	}

	client, err := genai.NewClient(ctx, clientConfig)
	if err != nil {
		return nil, err
	}

	return &llmgemini{
		config:    config,
		genconfig: clientConfig,
		client:    client,
	}, nil
}

func (g *llmgemini) Run(ctx context.Context, question string) (string, error) {
	body := operations.NewCreateInteractionRequestBody(
		interactions.CreateModelInteraction{
			Model: interactions.Model(g.config.Model),
			Input: genai.Ptr(interactions.NewInteractionsInput(question)),
		})

	res, err := g.client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		return "", fmt.Errorf("gemini request fail: %w", err)
	}

	if res.Interaction == nil {
		return "", fmt.Errorf("gemini request empty")
	}

	return *res.Interaction.OutputText, nil
}
