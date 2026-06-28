package llmclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/naman/r2d2/chat"
	"github.com/naman/r2d2/config"
)

type LLMClient struct {
	Model string
	URL   string
}

type ChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Message ollamaMessage `json:"message"`
	Done    bool          `json:"done"`
}

func NewLLMClient(cfg *config.Config) (*LLMClient, error) {
	return &LLMClient{
		Model: cfg.Model,
		URL:   cfg.OllamaURL,
	}, nil
}

func (c *LLMClient) sendRequest(path string, payload any, result any) error {
	if c.URL == "" {
		return fmt.Errorf("ollama URL is required")
	}

	requestBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := strings.TrimRight(c.URL, "/") + path
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 2 * time.Minute}
	httpResp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return err
	}

	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("ollama request failed: status=%d body=%s", httpResp.StatusCode, string(body))
	}

	if err := json.Unmarshal(body, result); err != nil {
		return err
	}

	return nil
}

func (c *LLMClient) Chat(
	session_chat *chat.Chat,
) (*chat.Message, error) {
	if c.Model == "" {
		return nil, fmt.Errorf("ollama model is required")
	}

	messages := make([]ollamaMessage, 0, len(session_chat.MsgHistory))
	for _, msg := range session_chat.MsgHistory {
		messages = append(messages, ollamaMessage{
			Role:    msg.Role,
			Content: msg.Message,
		})
	}

	request := ChatRequest{
		Model:    c.Model,
		Messages: messages,
		Stream:   false,
	}
	var response chatResponse
	if err := c.sendRequest("/api/chat", request, &response); err != nil {
		return nil, err
	}

	return &chat.Message{
		Role:    response.Message.Role,
		Message: response.Message.Content,
	}, nil
}
