package voiceclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/naman/r2d2/config"
)

const (
	cartesiaBaseWSS = "wss://api.cartesia.ai"
	writeWait       = 10 * time.Second
	readWait        = 2 * time.Minute
)

type VoiceClient struct {
	apiKey        string
	apiVersion    string
	ttsModel      string
	ttsVoiceID    string
	ttsLanguage   string
	ttsEncoding   string
	ttsSampleRate int
	sttModel      string
	sttEncoding   string
	sttSampleRate int
	dialer        *websocket.Dialer
}

type outputFormat struct {
	Container  string `json:"container"`
	Encoding   string `json:"encoding"`
	SampleRate int    `json:"sample_rate"`
}

type ttsRequest struct {
	ModelID      string       `json:"model_id"`
	Transcript   string       `json:"transcript"`
	Voice        voiceRequest `json:"voice"`
	Language     string       `json:"language,omitempty"`
	ContextID    string       `json:"context_id"`
	OutputFormat outputFormat `json:"output_format"`
	Continue     bool         `json:"continue"`
}

type voiceRequest struct {
	Mode string `json:"mode"`
	ID   string `json:"id"`
}

type ttsResponse struct {
	Type       string `json:"type"`
	Data       string `json:"data,omitempty"`
	Done       bool   `json:"done,omitempty"`
	Title      string `json:"title,omitempty"`
	Message    string `json:"message,omitempty"`
	ErrorCode  string `json:"error_code,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	ContextID  string `json:"context_id,omitempty"`
}

type sttCloseCommand struct {
	Type string `json:"type"`
}

type sttResponse struct {
	Type       string `json:"type"`
	Transcript string `json:"transcript,omitempty"`
	Title      string `json:"title,omitempty"`
	Message    string `json:"message,omitempty"`
	ErrorCode  string `json:"error_code,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
}

func NewVoiceClient(cfg *config.Config) (*VoiceClient, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	return &VoiceClient{
		apiKey:        cfg.Cartesia.APIKey,
		apiVersion:    cfg.Cartesia.APIVersion,
		ttsModel:      cfg.Cartesia.TTSModel,
		ttsVoiceID:    cfg.Cartesia.TTSVoiceID,
		ttsLanguage:   cfg.Cartesia.TTSLanguage,
		ttsEncoding:   cfg.Cartesia.TTSEncoding,
		ttsSampleRate: cfg.Cartesia.TTSSampleRate,
		sttModel:      cfg.Cartesia.STTModel,
		sttEncoding:   cfg.Cartesia.STTEncoding,
		sttSampleRate: cfg.Cartesia.STTSampleRate,
		dialer:        websocket.DefaultDialer,
	}, nil
}

func (vc *VoiceClient) ParseAudioToText(requestAudioBytes []byte) []byte {
	text, err := vc.Transcribe(context.Background(), requestAudioBytes)
	if err != nil {
		return []byte("")
	}
	return []byte(text)
}

func (vc *VoiceClient) ParseTextToAudio(responseTextBytes []byte) []byte {
	audio, err := vc.Synthesize(context.Background(), string(responseTextBytes))
	if err != nil {
		return []byte{}
	}
	return audio
}

func (vc *VoiceClient) TTSSampleRate() int {
	return vc.ttsSampleRate
}

func (vc *VoiceClient) TTSEncoding() string {
	return vc.ttsEncoding
}

func (vc *VoiceClient) STTSampleRate() int {
	return vc.sttSampleRate
}

func (vc *VoiceClient) STTEncoding() string {
	return vc.sttEncoding
}

func (vc *VoiceClient) Transcribe(ctx context.Context, audio []byte) (string, error) {
	if len(audio) == 0 {
		return "", fmt.Errorf("audio is required")
	}
	if err := vc.validate(); err != nil {
		return "", err
	}

	conn, err := vc.dial(ctx, "/stt/turns/websocket", url.Values{
		"model":       []string{vc.sttModel},
		"encoding":    []string{vc.sttEncoding},
		"sample_rate": []string{fmt.Sprintf("%d", vc.sttSampleRate)},
	})
	if err != nil {
		return "", err
	}
	defer func() {
		_ = conn.Close()
	}()

	chunkSize := bytesPer100ms(vc.sttEncoding, vc.sttSampleRate)
	if chunkSize <= 0 {
		chunkSize = 3200
	}

	for start := 0; start < len(audio); start += chunkSize {
		end := start + chunkSize
		if end > len(audio) {
			end = len(audio)
		}
		if err := writeMessage(ctx, conn, websocket.BinaryMessage, audio[start:end]); err != nil {
			return "", err
		}
	}

	closePayload, err := json.Marshal(sttCloseCommand{Type: "close"})
	if err != nil {
		return "", err
	}
	if err := writeMessage(ctx, conn, websocket.TextMessage, closePayload); err != nil {
		return "", err
	}

	var latestTranscript string
	for {
		messageType, payload, err := readMessage(ctx, conn)
		if err != nil {
			return "", err
		}
		if messageType != websocket.TextMessage {
			continue
		}

		var event sttResponse
		if err := json.Unmarshal(payload, &event); err != nil {
			return "", err
		}

		switch event.Type {
		case "turn.update", "turn.eager_end":
			if event.Transcript != "" {
				latestTranscript = event.Transcript
			}
		case "turn.end":
			if event.Transcript != "" {
				return event.Transcript, nil
			}
			return latestTranscript, nil
		case "error":
			return "", cartesiaError(event.Title, event.Message, event.ErrorCode, event.StatusCode)
		}
	}
}

func (vc *VoiceClient) Synthesize(ctx context.Context, text string) ([]byte, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("text is required")
	}
	if err := vc.validate(); err != nil {
		return nil, err
	}
	if vc.ttsVoiceID == "" {
		return nil, fmt.Errorf("cartesia TTS voice ID is required")
	}

	conn, err := vc.dial(ctx, "/tts/websocket", nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = conn.Close()
	}()

	request := ttsRequest{
		ModelID:    vc.ttsModel,
		Transcript: text,
		Voice: voiceRequest{
			Mode: "id",
			ID:   vc.ttsVoiceID,
		},
		Language:  vc.ttsLanguage,
		ContextID: uuid.NewString(),
		OutputFormat: outputFormat{
			Container:  "raw",
			Encoding:   vc.ttsEncoding,
			SampleRate: vc.ttsSampleRate,
		},
		Continue: false,
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	if err := writeMessage(ctx, conn, websocket.TextMessage, payload); err != nil {
		return nil, err
	}

	var audio []byte
	for {
		messageType, payload, err := readMessage(ctx, conn)
		if err != nil {
			return nil, err
		}
		if messageType != websocket.TextMessage {
			continue
		}

		var event ttsResponse
		if err := json.Unmarshal(payload, &event); err != nil {
			return nil, err
		}

		switch event.Type {
		case "chunk":
			chunk, err := base64.StdEncoding.DecodeString(event.Data)
			if err != nil {
				return nil, err
			}
			audio = append(audio, chunk...)
		case "done":
			return audio, nil
		case "error":
			return nil, cartesiaError(event.Title, event.Message, event.ErrorCode, event.StatusCode)
		}
	}
}

func (vc *VoiceClient) validate() error {
	if vc == nil {
		return fmt.Errorf("voice client is nil")
	}
	if vc.apiKey == "" {
		return fmt.Errorf("CARTESIA_API_KEY is required")
	}
	if vc.apiVersion == "" {
		return fmt.Errorf("Cartesia API version is required")
	}
	return nil
}

func (vc *VoiceClient) dial(ctx context.Context, path string, query url.Values) (*websocket.Conn, error) {
	endpoint, err := url.Parse(cartesiaBaseWSS + path)
	if err != nil {
		return nil, err
	}
	if query == nil {
		query = url.Values{}
	}
	query.Set("cartesia_version", vc.apiVersion)
	endpoint.RawQuery = query.Encode()

	headers := http.Header{}
	headers.Set("X-API-Key", vc.apiKey)
	headers.Set("Cartesia-Version", vc.apiVersion)

	conn, resp, err := vc.dialer.DialContext(ctx, endpoint.String(), headers)
	if err != nil {
		if resp != nil {
			return nil, fmt.Errorf("cartesia websocket dial failed: status=%d error=%w", resp.StatusCode, err)
		}
		return nil, err
	}
	return conn, nil
}

func writeMessage(ctx context.Context, conn *websocket.Conn, messageType int, payload []byte) error {
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetWriteDeadline(deadline)
	} else {
		_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
	}
	return conn.WriteMessage(messageType, payload)
}

func readMessage(ctx context.Context, conn *websocket.Conn) (int, []byte, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetReadDeadline(deadline)
	} else {
		_ = conn.SetReadDeadline(time.Now().Add(readWait))
	}
	return conn.ReadMessage()
}

func bytesPer100ms(encoding string, sampleRate int) int {
	bytesPerSample := 0
	switch encoding {
	case "pcm_s16le", "pcm_f16le":
		bytesPerSample = 2
	case "pcm_s32le", "pcm_f32le":
		bytesPerSample = 4
	case "pcm_mulaw", "pcm_alaw":
		bytesPerSample = 1
	}
	return sampleRate * bytesPerSample / 10
}

func cartesiaError(title, message, code string, status int) error {
	parts := []string{"cartesia request failed"}
	if status != 0 {
		parts = append(parts, fmt.Sprintf("status=%d", status))
	}
	if code != "" {
		parts = append(parts, "code="+code)
	}
	if title != "" {
		parts = append(parts, "title="+title)
	}
	if message != "" {
		parts = append(parts, "message="+message)
	}
	return fmt.Errorf("%s", strings.Join(parts, " "))
}
