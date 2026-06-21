package conversationmanager

import (
	"github.com/google/uuid"
	llmclient "github.com/naman/r2d2/llm_client"
	"github.com/naman/r2d2/prompt"
	"github.com/naman/r2d2/utils"
)

// Owns the conversation lifecycle.
// Speech->Text->Context->LLM->Response->Speech
type ConversationManager struct {
	prompt_manager *prompt.PromptManager
	llm_client     *llmclient.LLMClient
	// voice_clientt VoiceClient
}

type NewChatResponse struct {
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

func (cm *ConversationManager) InitializeNewChat() NewChatResponse {
	return NewChatResponse{
		Id:      uuid.New(),
		Content: utils.GetStartupMessage(),
	}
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
