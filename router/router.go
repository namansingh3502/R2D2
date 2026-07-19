package router

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	cm "github.com/naman/r2d2/conversation_manager"
	"github.com/naman/r2d2/redis"
	vehiclemovementcontrol "github.com/naman/r2d2/vehicle_movement_control"
	voiceclient "github.com/naman/r2d2/voice_client"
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

type TTSRequest struct {
	Text string `json:"text"`
}

type STTResponse struct {
	Transcript string `json:"transcript"`
}

type VoiceChatResponse struct {
	Transcript string `json:"transcript"`
	Response   string `json:"response"`
	Audio      string `json:"audio"`
	MimeType   string `json:"mime_type"`
}

type MovementRequest struct {
	Direction vehiclemovementcontrol.Direction `json:"direction"`
}

type CapabilitiesResponse struct {
	Voice    VoiceCapabilities    `json:"voice"`
	Movement MovementCapabilities `json:"movement"`
}

type VoiceCapabilities struct {
	InputEncoding    string `json:"input_encoding"`
	InputSampleRate  int    `json:"input_sample_rate"`
	OutputEncoding   string `json:"output_encoding"`
	OutputSampleRate int    `json:"output_sample_rate"`
	OutputMimeType   string `json:"output_mime_type"`
}

type MovementCapabilities struct {
	Directions []vehiclemovementcontrol.Direction `json:"directions"`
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
			return
		}

		Success(
			w,
			http.StatusOK,
			chat_resp,
		)
	}
}

func voice_handler(
	cm *cm.ConversationManager,
	redis *redis.Redis,
	voiceClient *voiceclient.VoiceClient,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chatID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			slog.Error("VoiceHandler: Invalid chat ID", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}

		audio, err := io.ReadAll(r.Body)
		if err != nil {
			slog.Error("VoiceHandler: failed to read audio", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if len(audio) == 0 {
			Error(w, http.StatusBadRequest, "audio body is required")
			return
		}

		transcript, err := voiceClient.Transcribe(r.Context(), audio)
		if err != nil {
			slog.Error("VoiceHandler: failed to transcribe audio", "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		chatResp, err := cm.ProcessMessage(chatID, transcript, redis)
		if err != nil {
			slog.Error("VoiceHandler: conversation failed", "error", err.Error())
			Error(w, http.StatusInternalServerError, err.Error())
			return
		}

		responseAudio, err := voiceClient.Synthesize(r.Context(), chatResp.Content)
		if err != nil {
			slog.Error("VoiceHandler: failed to synthesize response", "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		contentType := audioContentType(voiceClient)
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Transcript", transcript)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(formatAudioResponse(responseAudio, voiceClient))
	}
}

func tts_handler(
	voiceClient *voiceclient.VoiceClient,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req TTSRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			slog.Error("TTSHandler: Invalid request body", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}

		audio, err := voiceClient.Synthesize(r.Context(), req.Text)
		if err != nil {
			slog.Error("TTSHandler: failed to synthesize response", "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		w.Header().Set("Content-Type", audioContentType(voiceClient))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(formatAudioResponse(audio, voiceClient))
	}
}

func stt_handler(
	voiceClient *voiceclient.VoiceClient,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audio, err := io.ReadAll(r.Body)
		if err != nil {
			slog.Error("STTHandler: failed to read audio", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if len(audio) == 0 {
			Error(w, http.StatusBadRequest, "audio body is required")
			return
		}

		transcript, err := voiceClient.Transcribe(r.Context(), audio)
		if err != nil {
			slog.Error("STTHandler: failed to transcribe audio", "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		Success(w, http.StatusOK, STTResponse{Transcript: transcript})
	}
}

func voice_chat_handler(
	cm *cm.ConversationManager,
	redis *redis.Redis,
	voiceClient *voiceclient.VoiceClient,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chatID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			slog.Error("VoiceChatHandler: Invalid chat ID", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}

		audio, err := io.ReadAll(r.Body)
		if err != nil {
			slog.Error("VoiceChatHandler: failed to read audio", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if len(audio) == 0 {
			Error(w, http.StatusBadRequest, "audio body is required")
			return
		}

		transcript, err := voiceClient.Transcribe(r.Context(), audio)
		if err != nil {
			slog.Error("VoiceChatHandler: failed to transcribe audio", "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		chatResp, err := cm.ProcessMessage(chatID, transcript, redis)
		if err != nil {
			slog.Error("VoiceChatHandler: conversation failed", "error", err.Error())
			Error(w, http.StatusInternalServerError, err.Error())
			return
		}

		responseAudio, err := voiceClient.Synthesize(r.Context(), chatResp.Content)
		if err != nil {
			slog.Error("VoiceChatHandler: failed to synthesize response", "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		formattedAudio := formatAudioResponse(responseAudio, voiceClient)
		Success(w, http.StatusOK, VoiceChatResponse{
			Transcript: transcript,
			Response:   chatResp.Content,
			Audio:      base64.StdEncoding.EncodeToString(formattedAudio),
			MimeType:   audioContentType(voiceClient),
		})
	}
}

func movement_handler(
	movement *vehiclemovementcontrol.Client,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req MovementRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			slog.Error("MovementHandler: Invalid request body", "error", err.Error())
			Error(w, http.StatusBadRequest, err.Error())
			return
		}

		if !vehiclemovementcontrol.IsValidDirection(req.Direction) {
			Error(w, http.StatusBadRequest, "unsupported movement direction")
			return
		}

		resp, err := movement.SendCommand(req.Direction)
		if err != nil {
			slog.Error("MovementHandler: command failed", "direction", req.Direction, "error", err.Error())
			Error(w, http.StatusBadGateway, err.Error())
			return
		}

		Success(w, http.StatusOK, resp)
	}
}

func movement_status_handler(
	movement *vehiclemovementcontrol.Client,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Success(w, http.StatusOK, map[string]any{
			"socket_url":  movement.SocketURL(),
			"directions":  movementDirections(),
			"status_hint": "send POST /api/movement with a direction to connect and receive motor status",
		})
	}
}

func capabilities_handler(
	voiceClient *voiceclient.VoiceClient,
	movement *vehiclemovementcontrol.Client,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Success(w, http.StatusOK, CapabilitiesResponse{
			Voice: VoiceCapabilities{
				InputEncoding:    voiceClient.STTEncoding(),
				InputSampleRate:  voiceClient.STTSampleRate(),
				OutputEncoding:   voiceClient.TTSEncoding(),
				OutputSampleRate: voiceClient.TTSSampleRate(),
				OutputMimeType:   audioContentType(voiceClient),
			},
			Movement: MovementCapabilities{
				Directions: movementDirections(),
			},
		})
	}
}

func ui_handler() http.HandlerFunc {
	staticDir := http.Dir("web")
	fileServer := http.FileServer(staticDir)

	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join("web", "index.html"))
			return
		}
		fileServer.ServeHTTP(w, r)
	}
}

func movementDirections() []vehiclemovementcontrol.Direction {
	return []vehiclemovementcontrol.Direction{
		vehiclemovementcontrol.DirectionForward,
		vehiclemovementcontrol.DirectionBackward,
		vehiclemovementcontrol.DirectionLeft,
		vehiclemovementcontrol.DirectionRight,
		vehiclemovementcontrol.DirectionRotateCW,
		vehiclemovementcontrol.DirectionRotateCCW,
		vehiclemovementcontrol.DirectionStop,
	}
}

func audioContentType(voiceClient *voiceclient.VoiceClient) string {
	if voiceClient.TTSEncoding() == "pcm_s16le" {
		return "audio/wav"
	}
	return "application/octet-stream"
}

func formatAudioResponse(audio []byte, voiceClient *voiceclient.VoiceClient) []byte {
	if voiceClient.TTSEncoding() != "pcm_s16le" {
		return audio
	}
	return wavBytes(audio, voiceClient.TTSSampleRate(), 1, 16)
}

func wavBytes(pcm []byte, sampleRate int, channels int, bitsPerSample int) []byte {
	byteRate := sampleRate * channels * bitsPerSample / 8
	blockAlign := channels * bitsPerSample / 8
	dataSize := uint32(len(pcm))

	buf := bytes.NewBuffer(make([]byte, 0, 44+len(pcm)))
	_, _ = buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(36+dataSize))
	_, _ = buf.WriteString("WAVE")
	_, _ = buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(buf, binary.LittleEndian, uint32(byteRate))
	_ = binary.Write(buf, binary.LittleEndian, uint16(blockAlign))
	_ = binary.Write(buf, binary.LittleEndian, uint16(bitsPerSample))
	_, _ = buf.WriteString("data")
	_ = binary.Write(buf, binary.LittleEndian, dataSize)
	_, _ = buf.Write(pcm)
	return buf.Bytes()
}

// initialize all routes groups
func InitializeRoutes(
	conversation_manager *cm.ConversationManager,
	redis *redis.Redis,
	voiceClient *voiceclient.VoiceClient,
	movement *vehiclemovementcontrol.Client,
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
	router.Post("/voice/{id}", voice_handler(conversation_manager, redis, voiceClient))
	router.Post("/api/tts", tts_handler(voiceClient))
	router.Post("/api/stt", stt_handler(voiceClient))
	router.Post("/api/voice-chat/{id}", voice_chat_handler(conversation_manager, redis, voiceClient))
	router.Get("/api/capabilities", capabilities_handler(voiceClient, movement))
	router.Get("/api/movement/status", movement_status_handler(movement))
	router.Post("/api/movement", movement_handler(movement))
	router.Get("/*", ui_handler())

	return router
}
