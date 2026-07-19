package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/naman/r2d2/config"
	conversationmanager "github.com/naman/r2d2/conversation_manager"
	llmclient "github.com/naman/r2d2/llm_client"
	"github.com/naman/r2d2/redis"
	"github.com/naman/r2d2/router"
	voiceclient "github.com/naman/r2d2/voice_client"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Error while loading env")
		return
	}
	logger.Info("env file loaded successfully")

	logger.Info("Seting up system components....")

	// LLM
	logger.Info("Setting up LLM client")
	llm_client, err := llmclient.NewLLMClient(cfg)
	if err != nil {
		logger.Error("Failed to setup LLM LLM Client")
		return
	}
	defer func() {
		if err := llm_client.Close(); err != nil {
			logger.Error("Error while closing LLM client", "error", err)
		}
	}()

	logger.Info("LLM client setup successful")

	// LLM Conversation + BOT movement control (future)
	logger.Info("Setting up Coversation Manager")
	conversation_manager, err := conversationmanager.NewConversationManager(
		llm_client,
	)
	if err != nil {
		logger.Error("Failed to setup coversation manager")
		return
	}
	logger.Info("Conversation manager setup successful")

	logger.Info("Setting up voice client")
	voiceClient, err := voiceclient.NewVoiceClient(cfg)
	if err != nil {
		logger.Error("Failed to setup voice client", "error", err)
		return
	}
	logger.Info("Voice client setup successful")

	// Redis storage for storing chat history
	logger.Info("Setting up Redis Storage")
	redisStore, err := redis.NewRedisClient(cfg)
	if err != nil {
		logger.Error("Error while setting up redis", "error", err)
		return
	}
	defer func() {
		if err := redisStore.Client.Close(); err != nil {
			logger.Error("Error while closing redis", "error", err)
		}
	}()
	logger.Info("Redis setup successful")

	// api endpoints
	logger.Info("Setting up api endpoints")
	api_router := router.InitializeRoutes(conversation_manager, redisStore, voiceClient, llm_client.Movement)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api_router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err = server.ListenAndServe(); err != nil {
		logger.Error("server failed", "error", err)
		return
	}
}
