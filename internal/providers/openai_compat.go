package providers

import (
	"context"
	"errors"
)

// OpenAICompat is a stub for any OpenAI-compatible /v1/chat/completions endpoint.
// Fill in BaseURL/APIKey and implement the HTTP call to go beyond mocks.
type OpenAICompat struct {
	ID, BaseURL, APIKey, Model string
	CostPer1KTokens            float64
}

func (o *OpenAICompat) Name() string { return o.ID }

func (o *OpenAICompat) Complete(ctx context.Context, prompt, input string) (Response, error) {
	return Response{}, errors.New("openai-compatible adapter not configured (TODO)")
}
