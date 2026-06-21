package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/naman/r2d2/config"
	conversationmanager "github.com/naman/r2d2/conversation_manager"
	llmclient "github.com/naman/r2d2/llm_client"
	prompt "github.com/naman/r2d2/prompt"
	"github.com/naman/r2d2/redis"
	"github.com/naman/r2d2/router"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	fmt.Println("Booting up server.....")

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
	prompt_manager := prompt.PromptManager{}

	logger.Info("LLM client setup successful")

	// LLM Conversation + BOT movement control (future)
	logger.Info("Setting up Coversation Manager")
	conversation_manager, err := conversationmanager.NewConversationManager(
		&prompt_manager,
		llm_client,
	)
	if err != nil {
		logger.Error("Failed to setup coversation manager")
		return
	}
	logger.Info("Conversation manager setup successful")

	// Redis storage for storing chat history
	logger.Info("Setting up Redis Storage")
	redis, err := redis.NewRedisClient(cfg)
	if err != nil {
		logger.Error("Error while setting up redis", "error", err)
		return
	}
	defer redis.Close()
	logger.Info("Redis setup successfull")

	// api endpoints
	logger.Info("Setting up api endpoints")
	api_router := router.InitializeRoutes(conversation_manager, redis)

	err = http.ListenAndServe(":"+cfg.Port, api_router)
	if err != nil {
		logger.Error("server failed", "error", err)
		return
	}

	defer redis.Close()
}
