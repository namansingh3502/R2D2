package router

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	cm "github.com/naman/r2d2/conversation_manager"
	"github.com/naman/r2d2/redis"
)

// represents single path in application
type Route struct {
	Path        string           // endpoint
	Method      string           // GET, POST
	Handler     http.HandlerFunc // method to handle the request
	Description string           // endpoint description
}

type APIResponse struct {
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

type ChatRequest struct {
	Message string `json:"message"`
}

func JSONResponse(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

func Success(
	w http.ResponseWriter,
	status int,
	data any,
) {
	JSONResponse(w, status, data)
}

func Error(
	w http.ResponseWriter,
	status int,
	err string,
) {
	JSONResponse(w, status, APIResponse{
		Message: err,
	})
}

func health_check(w http.ResponseWriter, r *http.Request) {
	Success(
		w,
		http.StatusOK,
		map[string]any{
			"message": "service is health",
		},
	)
}

func pong(w http.ResponseWriter, r *http.Request) {
	Success(
		w,
		http.StatusOK,
		map[string]any{
			"message": "pong",
		},
	)
}

func new_chat_handler(
	conversation_manager *cm.ConversationManager,
	redis *redis.Redis,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		chat_resp, err := conversation_manager.InitializeNewChat(redis)

		if err != nil {
			Error(
				w,
				http.StatusInternalServerError,
				err.Error(),
			)
			return
		}

		Success(
			w,
			http.StatusOK,
			chat_resp,
		)
	}
}

func chat_handler(
	cm *cm.ConversationManager,
	redis *redis.Redis,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		chatID, err := uuid.Parse(r.PathValue("id"))
		var req ChatRequest

		if err != nil {
			slog.Error("ChatHandler: Invalid chat ID", "error", err.Error())
			Error(
				w,
				http.StatusBadRequest,
				err.Error(),
			)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			slog.Error("ChatHandler: Invalid request body", "error", err.Error())
			Error(
				w,
				http.StatusBadRequest,
				err.Error(),
			)
			return
		}

		chat_resp, err := cm.ProcessMessage(chatID, req.Message, redis)
		if err != nil {
			slog.Error("ChatHandler: ", "error", err.Error())
			Error(
				w,
				http.StatusInternalServerError,
				err.Error(),
			)
		}

		Success(
			w,
			http.StatusOK,
			chat_resp,
		)
	}
}

// initialize all routes groups
func InitializeRoutes(
	conversation_manager *cm.ConversationManager,
	redis *redis.Redis,
) (router *chi.Mux) {

	router = chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	// health check api
	router.Get("/health", health_check)
	router.Get("/ping", pong)
	router.Post("/new-chat", new_chat_handler(conversation_manager, redis))
	router.Post("/chat/{id}", chat_handler(conversation_manager, redis))

	return router
}
