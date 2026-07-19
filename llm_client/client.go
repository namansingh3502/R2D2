package llmclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/naman/r2d2/chat"
	"github.com/naman/r2d2/config"
	vehiclemovementcontrol "github.com/naman/r2d2/vehicle_movement_control"
)

type LLMClient struct {
	Model    string
	URL      string
	Movement *vehiclemovementcontrol.Client
}

type ChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Message ollamaMessage `json:"message"`
	Done    bool          `json:"done"`
}

type movementClassification struct {
	Intent    string                           `json:"intent"`
	Direction vehiclemovementcontrol.Direction `json:"direction"`
	Reason    string                           `json:"reason"`
	Duration  time.Duration                    `json:"-"`
	Steps     []movementStep                   `json:"-"`
}

type movementStep struct {
	Direction vehiclemovementcontrol.Direction
	Duration  time.Duration
}

type llmMovementClassification struct {
	Intent string            `json:"intent"`
	Reason string            `json:"reason"`
	Steps  []llmMovementStep `json:"steps"`
}

type llmMovementStep struct {
	Direction  vehiclemovementcontrol.Direction `json:"direction"`
	DurationMS int                              `json:"duration_ms"`
}

func NewLLMClient(cfg *config.Config) (*LLMClient, error) {
	slog.Info("configuring LLM client", "ollama_url_set", cfg.OllamaURL != "", "model", cfg.Model, "movement_api_url", cfg.MovementAPIURL)
	movement, err := vehiclemovementcontrol.NewClient(cfg.MovementAPIURL)
	if err != nil {
		return nil, err
	}
	slog.Info("vehicle movement control configured", "socket_url", movement.SocketURL())

	return &LLMClient{
		Model:    cfg.Model,
		URL:      cfg.OllamaURL,
		Movement: movement,
	}, nil
}

func (c *LLMClient) Close() error {
	if c.Movement == nil {
		return nil
	}
	return c.Movement.Close()
}

func (c *LLMClient) sendRequest(path string, payload any, result any) error {
	if c.URL == "" {
		return fmt.Errorf("ollama URL is required")
	}

	requestBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := strings.TrimRight(c.URL, "/") + path
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 2 * time.Minute}
	httpResp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return err
	}

	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("ollama request failed: status=%d message=%s", httpResp.StatusCode, ollamaErrorMessage(body))
	}

	if err := json.Unmarshal(body, result); err != nil {
		return err
	}

	return nil
}

func ollamaErrorMessage(body []byte) string {
	var outer struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &outer); err != nil || outer.Error == "" {
		return string(body)
	}

	var nested struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(outer.Error), &nested); err == nil && nested.Error.Message != "" {
		return nested.Error.Message
	}

	return outer.Error
}

func (c *LLMClient) Chat(
	session_chat *chat.Chat,
) (*chat.Message, error) {
	userMessage := latestUserMessage(session_chat)
	if userMessage != "" {
		classification := classifyMovementLocally(userMessage)
		if classification.Intent != "none" {
			if classification.Intent == "ambiguous" {
				fallback, err := c.classifyMovementWithLLM(userMessage)
				if err != nil {
					slog.Warn("LLM movement fallback failed; using local classification", "chat_id", session_chat.Id, "reason", classification.Reason, "error", err)
				} else if fallback.Intent != "none" {
					classification = fallback
				}
			}

			slog.Info(
				"movement command prefix detected",
				"chat_id", session_chat.Id,
				"intent", classification.Intent,
				"direction", classification.Direction,
				"reason", classification.Reason,
				"duration", classification.Duration.String(),
				"steps", len(classification.Steps),
			)
		}

		switch classification.Intent {
		case "movement":
			slog.Info("movement intent accepted; executing sequence", "chat_id", session_chat.Id, "steps", len(classification.Steps))
			return c.executeMovement(classification)
		case "ambiguous":
			slog.Info("movement intent rejected as ambiguous", "chat_id", session_chat.Id, "reason", classification.Reason)
			return &chat.Message{
				Role:    "assistant",
				Message: "Use one movement after 'jarvis move': forward, back, left, right, rotate clockwise, rotate counterclockwise, or stop.",
			}, nil
		}
	}

	if c.Model == "" {
		return nil, fmt.Errorf("ollama model is required")
	}

	messages := make([]ollamaMessage, 0, len(session_chat.MsgHistory))
	for _, msg := range session_chat.MsgHistory {
		messages = append(messages, ollamaMessage{
			Role:    msg.Role,
			Content: msg.Message,
		})
	}

	request := ChatRequest{
		Model:    c.Model,
		Messages: messages,
		Stream:   false,
	}
	var response chatResponse
	if err := c.sendRequest("/api/chat", request, &response); err != nil {
		return nil, err
	}
	slog.Info("normal Ollama chat completed", "chat_id", session_chat.Id, "response_role", response.Message.Role)

	return &chat.Message{
		Role:    response.Message.Role,
		Message: response.Message.Content,
	}, nil
}

func latestUserMessage(sessionChat *chat.Chat) string {
	for i := len(sessionChat.MsgHistory) - 1; i >= 0; i-- {
		if sessionChat.MsgHistory[i].Role == "user" {
			return sessionChat.MsgHistory[i].Message
		}
	}
	return ""
}

func classifyMovementLocally(message string) *movementClassification {
	normalized := normalizeMovementText(message)
	if normalized == "" {
		return &movementClassification{Intent: "none"}
	}
	command, ok := movementCommand(normalized)
	if !ok {
		return &movementClassification{Intent: "none", Reason: "missing movement command prefix"}
	}
	if command == "" {
		return &movementClassification{Intent: "ambiguous", Reason: "movement request has no supported direction"}
	}

	stepTexts := splitMovementSteps(command)
	if len(stepTexts) == 0 {
		return &movementClassification{Intent: "ambiguous", Reason: "movement request has no supported direction"}
	}

	steps := make([]movementStep, 0, len(stepTexts))
	for _, stepText := range stepTexts {
		step, err := parseMovementStep(stepText)
		if err != nil {
			return &movementClassification{Intent: "ambiguous", Reason: err.Error()}
		}
		steps = append(steps, step)
	}

	return &movementClassification{
		Intent:    "movement",
		Direction: steps[0].Direction,
		Reason:    movementSequenceReason(steps),
		Duration:  steps[0].Duration,
		Steps:     steps,
	}
}

func movementCommand(message string) (string, bool) {
	if strings.HasPrefix(message, " jarvis move ") {
		return strings.TrimSpace(strings.TrimPrefix(message, " jarvis move ")), true
	}
	if strings.HasPrefix(message, " jarvis go ") {
		return strings.TrimSpace(strings.TrimPrefix(message, " jarvis go ")), true
	}
	if strings.HasPrefix(message, " jarvis turn ") {
		return strings.TrimSpace(strings.TrimPrefix(message, " jarvis turn ")), true
	}
	if strings.HasPrefix(message, " jarvis ") && strings.HasSuffix(message, " jao ") {
		return strings.TrimSpace(strings.TrimPrefix(message, " jarvis ")), true
	}
	if strings.HasPrefix(message, " jarvis ") && strings.HasSuffix(message, " ghumo ") {
		return strings.TrimSpace(strings.TrimPrefix(message, " jarvis ")), true
	}
	return "", false
}

func splitMovementSteps(command string) []string {
	command = strings.ReplaceAll(command, " phir ", " then ")
	command = strings.ReplaceAll(command, " fir ", " then ")
	parts := strings.Split(command, " then ")
	steps := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			steps = append(steps, part)
		}
	}
	return steps
}

func parseMovementStep(stepText string) (movementStep, error) {
	stepText = " " + strings.Join(strings.Fields(stepText), " ") + " "

	duration, durationMatched := movementDuration(stepText)
	if hasUnsupportedMovementDetail(stepText) || hasUnparsedDurationDetail(stepText, durationMatched) {
		return movementStep{}, fmt.Errorf("unsupported movement detail")
	}

	matches := matchedDirections(stepText)
	if len(matches) == 0 {
		return movementStep{}, fmt.Errorf("movement step has no supported direction")
	}
	if len(matches) > 1 {
		return movementStep{}, fmt.Errorf("movement step has multiple directions")
	}

	direction := matches[0]
	if direction != vehiclemovementcontrol.DirectionStop && !durationMatched {
		duration = defaultMovementDuration(direction)
	}

	return movementStep{
		Direction: direction,
		Duration:  duration,
	}, nil
}

func (c *LLMClient) classifyMovementWithLLM(message string) (*movementClassification, error) {
	if c.Model == "" {
		return nil, fmt.Errorf("ollama model is required")
	}

	request := ChatRequest{
		Model: c.Model,
		Messages: []ollamaMessage{
			{
				Role:    "system",
				Content: movementFallbackPrompt,
			},
			{
				Role:    "user",
				Content: message,
			},
		},
		Stream: false,
	}

	var response chatResponse
	if err := c.sendRequest("/api/chat", request, &response); err != nil {
		return nil, err
	}

	var llmResponse llmMovementClassification
	if err := unmarshalJSONObject(response.Message.Content, &llmResponse); err != nil {
		return nil, err
	}

	return validateLLMMovementClassification(llmResponse)
}

func validateLLMMovementClassification(llmResponse llmMovementClassification) (*movementClassification, error) {
	switch llmResponse.Intent {
	case "movement":
	case "ambiguous":
		return &movementClassification{Intent: "ambiguous", Reason: llmResponse.Reason}, nil
	case "none":
		return &movementClassification{Intent: "none", Reason: llmResponse.Reason}, nil
	default:
		return nil, fmt.Errorf("unsupported movement fallback intent: %s", llmResponse.Intent)
	}

	if len(llmResponse.Steps) == 0 {
		return nil, fmt.Errorf("movement fallback returned no steps")
	}

	steps := make([]movementStep, 0, len(llmResponse.Steps))
	for _, llmStep := range llmResponse.Steps {
		if !vehiclemovementcontrol.IsValidDirection(llmStep.Direction) {
			return nil, fmt.Errorf("movement fallback returned unsupported direction: %s", llmStep.Direction)
		}

		duration := time.Duration(llmStep.DurationMS) * time.Millisecond
		if llmStep.Direction == vehiclemovementcontrol.DirectionStop {
			duration = 0
		} else if duration <= 0 {
			duration = defaultMovementDuration(llmStep.Direction)
		} else if duration < 100*time.Millisecond {
			duration = 100 * time.Millisecond
		} else if duration > 5*time.Second {
			duration = 5 * time.Second
		}

		steps = append(steps, movementStep{
			Direction: llmStep.Direction,
			Duration:  duration,
		})
	}

	return &movementClassification{
		Intent:    "movement",
		Direction: steps[0].Direction,
		Reason:    "LLM movement fallback",
		Duration:  steps[0].Duration,
		Steps:     steps,
	}, nil
}

func unmarshalJSONObject(content string, result any) error {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end == -1 || end < start {
		return fmt.Errorf("LLM response was not JSON: %s", content)
	}

	return json.Unmarshal([]byte(content[start:end+1]), result)
}

const movementFallbackPrompt = `Parse only jarvis movement commands.

The user message must use one of the supported jarvis movement command forms. Return JSON only:
{"intent":"movement|ambiguous|none","reason":"short","steps":[{"direction":"forward|backward|left|right|rotate_cw|rotate_ccw|stop","duration_ms":1000}]}

Rules:
- If the message starts with "jarvis move" or "jarvis go" or "jarvis turn", parse it as a movement command.
- If the message matches "jarvis * jao" or "jarvis * ghumo", parse it as a movement command.
- Otherwise return intent "none".
- Each step must contain exactly one supported direction.
- Split multi-step commands into ordered steps when the user says then, phir, jake, jaake, or fir.
- Use duration_ms 1000 by default for forward/backward steps.
- Use duration_ms 100 by default for left/right/rotate_cw/rotate_ccw steps.
- Use duration_ms 0 for stop.
- Only use duration units of seconds or milliseconds. Clamp movement durations to 100..5000 ms.
- Return ambiguous for unsupported speed, distance, angle, or unclear movement.

Direction aliases:
- forward: forward, front, ahead, straight, aage, aage jao, samne, saamne
- backward: back, backward, reverse, piche, peeche, piche jao, peeche jao
- left: left, baaye, baye, baayen, left jao, left ghumo, baaye ghumo
- right: right, daaye, daye, daayen, right jao, right ghumo, daaye ghumo
- rotate_cw: cw, clockwise, rotate clockwise, spin clockwise, ghum clockwise, right rotate
- rotate_ccw: acw, counterclockwise, rotate counterclockwise, rotate anticlockwise, anticlockwise, ghum anticlockwise, left rotate
- stop: stop, halt, brake, ruk, ruko, roko, bas`

func normalizeMovementText(message string) string {
	replacer := strings.NewReplacer(
		".", " ",
		",", " ",
		"!", " ",
		"?", " ",
		";", " ",
		":", " ",
		"-", " ",
		"_", " ",
		"/", " ",
	)
	return " " + strings.Join(strings.Fields(replacer.Replace(strings.ToLower(message))), " ") + " "
}

func hasUnsupportedMovementDetail(message string) bool {
	unsupportedTerms := []string{
		" meter ", " meters ", " metre ", " metres ", " feet ", " foot ", " inch ", " inches ",
		" degree ", " degrees ", " speed ", " fast ", " faster ", " slow ", " slower ",
		" minute ", " minutes ", " min ", " mins ", " hour ", " hours ",
	}
	for _, term := range unsupportedTerms {
		if strings.Contains(message, term) {
			return true
		}
	}
	return false
}

func hasUnparsedDurationDetail(message string, durationMatched bool) bool {
	if durationMatched {
		return false
	}

	durationTerms := []string{
		" for ", " sec ", " secs ", " second ", " seconds ",
		" ms ", " millisecond ", " milliseconds ",
	}
	for _, term := range durationTerms {
		if strings.Contains(message, term) {
			return true
		}
	}
	return false
}

func movementSequenceReason(steps []movementStep) string {
	if len(steps) > 1 {
		return "local movement sequence"
	}
	if len(steps) == 1 && steps[0].Duration > 0 {
		return "local single-direction match with client-side stop timer"
	}
	return "local single-direction match"
}

func defaultMovementDuration(direction vehiclemovementcontrol.Direction) time.Duration {
	switch direction {
	case vehiclemovementcontrol.DirectionLeft,
		vehiclemovementcontrol.DirectionRight,
		vehiclemovementcontrol.DirectionRotateCW,
		vehiclemovementcontrol.DirectionRotateCCW:
		return 100 * time.Millisecond
	case vehiclemovementcontrol.DirectionStop:
		return 0
	default:
		return time.Second
	}
}

func movementDuration(message string) (time.Duration, bool) {
	secondUnits := []string{" sec ", " secs ", " second ", " seconds "}
	for _, unit := range secondUnits {
		unitIndex := strings.Index(message, unit)
		if unitIndex == -1 {
			continue
		}

		beforeUnit := strings.Fields(message[:unitIndex])
		if len(beforeUnit) == 0 {
			return time.Second, true
		}

		seconds, ok := durationNumber(beforeUnit[len(beforeUnit)-1])
		if !ok {
			return time.Second, true
		}
		if seconds < 1 {
			seconds = 1
		}
		if seconds > 5 {
			seconds = 5
		}
		return time.Duration(seconds) * time.Second, true
	}

	millisecondUnits := []string{" ms ", " millisecond ", " milliseconds "}
	for _, unit := range millisecondUnits {
		unitIndex := strings.Index(message, unit)
		if unitIndex == -1 {
			continue
		}

		beforeUnit := strings.Fields(message[:unitIndex])
		if len(beforeUnit) == 0 {
			return 500 * time.Millisecond, true
		}

		milliseconds, ok := durationNumber(beforeUnit[len(beforeUnit)-1])
		if !ok {
			return 500 * time.Millisecond, true
		}
		if milliseconds < 100 {
			milliseconds = 100
		}
		if milliseconds > 5000 {
			milliseconds = 5000
		}
		return time.Duration(milliseconds) * time.Millisecond, true
	}

	return 0, false
}

func durationNumber(value string) (int, bool) {
	if parsed, err := strconv.Atoi(value); err == nil {
		return parsed, true
	}

	switch value {
	case "1", "one", "a", "an":
		return 1, true
	case "2", "two":
		return 2, true
	case "3", "three":
		return 3, true
	case "4", "four":
		return 4, true
	case "5", "five":
		return 5, true
	default:
		return 0, false
	}
}

func matchedDirections(message string) []vehiclemovementcontrol.Direction {
	type directionPattern struct {
		direction vehiclemovementcontrol.Direction
		terms     []string
	}

	matches := make([]vehiclemovementcontrol.Direction, 0, 1)
	patterns := []directionPattern{
		{
			direction: vehiclemovementcontrol.DirectionRotateCW,
			terms:     []string{" clockwise ", " rotate right ", " spin right ", " cw "},
		},
		{
			direction: vehiclemovementcontrol.DirectionRotateCCW,
			terms:     []string{" counterclockwise ", " counter clockwise ", " anticlockwise ", " anti clockwise ", " rotate left ", " spin left ", " acw "},
		},
		{
			direction: vehiclemovementcontrol.DirectionForward,
			terms:     []string{" aage jao ", " aage ", " samne ", " saamne ", " forward ", " forwards ", " front ", " ahead ", " straight "},
		},
		{
			direction: vehiclemovementcontrol.DirectionBackward,
			terms:     []string{" peeche jao ", " piche jao ", " peeche ", " piche ", " backward ", " backwards ", " back ", " back up ", " reverse "},
		},
		{
			direction: vehiclemovementcontrol.DirectionLeft,
			terms:     []string{" baaye ", " baye ", " baayen ", " left "},
		},
		{
			direction: vehiclemovementcontrol.DirectionRight,
			terms:     []string{" daaye ", " daye ", " daayen ", " right "},
		},
		{
			direction: vehiclemovementcontrol.DirectionStop,
			terms:     []string{" ruk ", " ruko ", " roko ", " bas ", " stop ", " halt ", " brake ", " freeze "},
		},
	}

	for _, pattern := range patterns {
		for _, term := range pattern.terms {
			if strings.Contains(message, term) {
				matches = append(matches, pattern.direction)
				message = strings.ReplaceAll(message, term, " ")
				break
			}
		}
	}

	return matches
}

func (c *LLMClient) executeMovement(classification *movementClassification) (*chat.Message, error) {
	if c.Movement == nil {
		return nil, fmt.Errorf("movement client is not configured")
	}

	if len(classification.Steps) == 0 {
		classification.Steps = []movementStep{{
			Direction: classification.Direction,
			Duration:  classification.Duration,
		}}
	}

	for i, step := range classification.Steps {
		if err := c.executeMovementStep(i, len(classification.Steps), step); err != nil {
			return &chat.Message{
				Role:    "assistant",
				Message: fmt.Sprintf("Movement step %d failed: %s", i+1, err.Error()),
			}, nil
		}
	}

	if len(classification.Steps) == 1 {
		step := classification.Steps[0]
		if step.Duration > 0 && step.Direction != vehiclemovementcontrol.DirectionStop {
			return &chat.Message{
				Role:    "assistant",
				Message: fmt.Sprintf("%s for %s, then stop.", step.Direction, step.Duration.String()),
			}, nil
		}
		return &chat.Message{
			Role:    "assistant",
			Message: fmt.Sprintf("%s command accepted.", step.Direction),
		}, nil
	}

	return &chat.Message{
		Role:    "assistant",
		Message: fmt.Sprintf("%d movement steps completed.", len(classification.Steps)),
	}, nil
}

func (c *LLMClient) executeMovementStep(index int, total int, step movementStep) error {
	direction := step.Direction
	slog.Info("sending vehicle movement command", "step", index+1, "total_steps", total, "direction", direction, "duration", step.Duration.String(), "socket_url", c.Movement.SocketURL())
	response, err := c.Movement.SendCommand(direction)
	if err != nil {
		slog.Error("vehicle movement command failed before response", "direction", direction, "socket_url", c.Movement.SocketURL(), "error", err)
		return err
	}

	slog.Info(
		"vehicle movement command response evaluated",
		"direction", direction,
		"response_direction", response.Direction,
		"status", response.Status,
		"message", response.Message,
		"motor_available", response.MotorAvailable,
		"motor_error", stringValue(response.MotorError),
		"nested_motor_available", nestedMotorAvailable(response.Motor),
		"nested_motor_error", nestedMotorError(response.Motor),
	)
	if response.Status == "accepted" && motorReady(response) {
		return c.waitAndStopMovementStep(step)
	}

	errorMessage := response.Message
	if response.MotorError != nil && *response.MotorError != "" {
		errorMessage = *response.MotorError
	}
	if errorMessage == "" && response.Motor != nil && response.Motor.Error != nil {
		errorMessage = *response.Motor.Error
	}
	if errorMessage == "" {
		errorMessage = "movement was not accepted by the motor controller"
	}

	return fmt.Errorf("%s", errorMessage)
}

func (c *LLMClient) waitAndStopMovementStep(step movementStep) error {
	if step.Duration <= 0 || step.Direction == vehiclemovementcontrol.DirectionStop {
		return nil
	}

	slog.Info("movement duration requested; waiting before stop", "direction", step.Direction, "duration", step.Duration.String())
	time.Sleep(step.Duration)
	slog.Info("sending timed movement stop command", "after_direction", step.Direction)
	stopResponse, stopErr := c.Movement.SendCommand(vehiclemovementcontrol.DirectionStop)
	if stopErr != nil {
		slog.Error("timed movement stop command failed", "after_direction", step.Direction, "error", stopErr)
		return fmt.Errorf("%s started, but stop failed after %s: %w", step.Direction, step.Duration.String(), stopErr)
	}
	slog.Info(
		"timed movement stop command completed",
		"after_direction", step.Direction,
		"status", stopResponse.Status,
		"motor_available", stopResponse.MotorAvailable,
		"motor_error", stringValue(stopResponse.MotorError),
	)
	if stopResponse.Status != "accepted" || !motorReady(stopResponse) {
		return fmt.Errorf("stop was not accepted after %s", step.Direction)
	}

	return nil
}

func motorReady(response *vehiclemovementcontrol.CommandResponse) bool {
	if !response.MotorAvailable || response.MotorError != nil {
		return false
	}
	if response.Motor == nil {
		return true
	}
	return response.Motor.Available && response.Motor.Error == nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nestedMotorAvailable(motor *vehiclemovementcontrol.MotorStatus) bool {
	if motor == nil {
		return false
	}
	return motor.Available
}

func nestedMotorError(motor *vehiclemovementcontrol.MotorStatus) string {
	if motor == nil || motor.Error == nil {
		return ""
	}
	return *motor.Error
}
