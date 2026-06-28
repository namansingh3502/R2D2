package chat

import (
	"github.com/google/uuid"
)

type Message struct {
	Role    string `json:"role"`
	Message string `json:"message"`
}

type Chat struct {
	Id         uuid.UUID `json:"id"`
	MsgHistory []Message `json:"msg_history"`
}

type ChatResponse struct {
	Id      uuid.UUID `json:"id"`
	Content string    `json:"content"`
}
