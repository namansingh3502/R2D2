package llmclient

import (
	"github.com/naman/r2d2/config"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type LLMClient struct {
	client *openai.Client
}

func NewLLMClient(cfg *config.Config) (*LLMClient, error) {

	client := openai.NewClient(
		option.WithAPIKey(cfg.OpenAIAPIKey),
	)

	return &LLMClient{
		client: &client,
	}, nil

}

func (c *LLMClient) GenerateResponse(prompt []byte) []byte {

	// make LLM call

	return []byte("LLm Response")
}
