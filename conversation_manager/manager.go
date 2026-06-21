package conversationmanager

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	llmclient "github.com/naman/r2d2/llm_client"
	"github.com/naman/r2d2/prompt"
	"github.com/naman/r2d2/utils"
	"github.com/redis/go-redis/v9"
)

// Owns the conversation lifecycle.
// Speech->Text->Context->LLM->Response->Speech
type ConversationManager struct {
	prompt_manager *prompt.PromptManager
	llm_client     *llmclient.LLMClient
	// voice_clientt VoiceClient
}

type Chat struct {
	Id         uuid.UUID `json:"id"`
	MsgHistory []string  `json:"msg_history"`
}

type ChatResponse struct {
	Id      uuid.UUID `json:"id"`
	Content string    `json:"content"`
}

func NewConversationManager(
	pm *prompt.PromptManager,
	llm *llmclient.LLMClient,
) (*ConversationManager, error) {

	return &ConversationManager{
		llm_client:     llm,
		prompt_manager: pm,
	}, nil
}

func (cm *ConversationManager) InitializeNewChat(redis *redis.Client) (*ChatResponse, error) {

	chat := &Chat{
		Id:         uuid.New(),
		MsgHistory: []string{},
	}

	startup_msg := utils.GetStartupMessage()
	chat.MsgHistory = append(chat.MsgHistory, startup_msg)

	jsonBytes, err := json.Marshal(chat)
	if err != nil {
		slog.Error("Error while parsing chat", "chat_id", chat.Id, "error", err.Error())
		return nil, err
	}

	err = redis.Set(context.Background(), chat.Id.String(), jsonBytes, 24*time.Hour).Err()
	if err != nil {
		slog.Error("Error while saving chat", "chat_id", chat.Id, "error", err.Error())
		return nil, err
	}

	return &ChatResponse{
		Id:      chat.Id,
		Content: startup_msg,
	}, nil
}

func (cm *ConversationManager) ProcessMessage(request_bytes []byte) []byte {

	// parse voice message to text
	// build prompt
	// make LLM call
	// build response
	// format audio bytes

	response_bytes := []byte("Response")

	return response_bytes
}
