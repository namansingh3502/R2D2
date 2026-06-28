package conversationmanager

import (
	"log/slog"

	"github.com/google/uuid"
	"github.com/naman/r2d2/chat"
	llmclient "github.com/naman/r2d2/llm_client"
	"github.com/naman/r2d2/redis"
	"github.com/naman/r2d2/utils"
)

// Owns the conversation lifecycle.
// Speech->Text->Context->LLM->Response->Speech
type ConversationManager struct {
	llm_client *llmclient.LLMClient
}

func NewConversationManager(
	llm *llmclient.LLMClient,
) (*ConversationManager, error) {

	return &ConversationManager{
		llm_client: llm,
	}, nil
}

func (cm *ConversationManager) InitializeNewChat(
	redis *redis.Redis,
) (*chat.ChatResponse, error) {

	// set a new hello msg
	systemPrompt := chat.Message{
		Role:    "assistant",
		Message: utils.SystemPrompt,
	}

	// set a new hello msg
	greeting := chat.Message{
		Role:    "assistant",
		Message: utils.GetStartupMessage(),
	}

	// create a new session with system prompt and greeting and update cache
	sessionChat := &chat.Chat{
		Id: uuid.New(),
		MsgHistory: []chat.Message{
			systemPrompt,
			greeting,
		},
	}
	if err := redis.StoreChat(sessionChat); err != nil {
		slog.Error("InitializeNewChat: failed to store chat", "error", err.Error())
		return nil, err
	}

	return &chat.ChatResponse{
		Id:      sessionChat.Id,
		Content: sessionChat.MsgHistory[len(sessionChat.MsgHistory)-1].Message,
	}, nil
}

func (cm *ConversationManager) ProcessMessage(
	chatID uuid.UUID,
	message string,
	r *redis.Redis,
) (*chat.ChatResponse, error) {

	// fetch older history of chat
	session_chat, err := r.GetChat(chatID)
	if err != nil {
		slog.Error("ProcessMessage: ", "error", err.Error())
		return nil, err
	}

	// create new message and store in session chat history
	msg := chat.Message{
		Role:    "user",
		Message: message,
	}
	session_chat.MsgHistory = append(session_chat.MsgHistory, msg)

	// call LLM to process request
	resp, err := cm.llm_client.Chat(session_chat)
	if err != nil {
		slog.Error("ProcessMessage: LLM request failed", "error", err.Error())
		return nil, err
	}

	// store LLM response in chat history and update cache
	session_chat.MsgHistory = append(session_chat.MsgHistory, *resp)
	if err := r.StoreChat(session_chat); err != nil {
		slog.Error("ProcessMessage: failed to store chat", "error", err.Error())
		return nil, err
	}

	return &chat.ChatResponse{
		Id:      session_chat.Id,
		Content: session_chat.MsgHistory[len(session_chat.MsgHistory)-1].Message,
	}, nil
}
