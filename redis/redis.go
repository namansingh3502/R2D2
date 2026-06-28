package redis

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/naman/r2d2/chat"
	"github.com/naman/r2d2/config"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client *redis.Client
}

func NewRedisClient(cfg *config.Config) (*Redis, error) {

	redis := redis.NewClient(
		&redis.Options{
			Addr: cfg.RedisURL,
		},
	)

	_, err := redis.Ping(context.Background()).Result()

	if err != nil {
		return nil, err
	}

	return &Redis{
		Client: redis,
	}, nil
}

func (r *Redis) StoreChat(chat *chat.Chat) error {

	jsonBytes, err := json.Marshal(chat)
	if err != nil {
		slog.Error("Error while parsing chat", "chat_id", chat.Id, "error", err.Error())
		return err
	}

	err = r.Client.Set(context.Background(), chat.Id.String(), jsonBytes, 24*time.Hour).Err()
	if err != nil {
		slog.Error("Error while saving chat", "chat_id", chat.Id, "error", err.Error())
		return err
	}

	return nil
}

func (r *Redis) GetChat(chatId uuid.UUID) (*chat.Chat, error) {

	chatData, err := r.Client.Get(context.Background(), chatId.String()).Result()
	if errors.Is(err, redis.Nil) {
		slog.Error("Chat not found", "chat_id", chatId)
		return nil, err
	}
	if err != nil {
		slog.Error("Error while getting chat", "chat_id", chatId, "error", err.Error())
		return nil, err
	}

	var sessionChat chat.Chat
	err = json.Unmarshal([]byte(chatData), &sessionChat)
	if err != nil {
		slog.Error("Error while parsing chat", "chat_id", chatId, "error", err.Error())
		return nil, err
	}
	return &sessionChat, nil
}
