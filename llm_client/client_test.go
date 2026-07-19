package llmclient

import (
	"testing"
	"time"

	vehiclemovementcontrol "github.com/naman/r2d2/vehicle_movement_control"
)

func TestClassifyMovementLocally(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		intent    string
		direction vehiclemovementcontrol.Direction
		duration  time.Duration
		steps     int
	}{
		{
			name:      "forward",
			message:   "jarvis move forward",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "go straight",
			message:   "jarvis move straight",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move front",
			message:   "jarvis move front",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "hinglish aage jao",
			message:   "jarvis move aage jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move front for one sec",
			message:   "jarvis move front for one sec",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move front for 500 milliseconds",
			message:   "jarvis move front for 500 milliseconds",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  500 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "move front for 500 ms",
			message:   "jarvis move front for 500 ms",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  500 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "move back",
			message:   "jarvis move back",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "hinglish piche jao",
			message:   "jarvis move piche jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move back for two seconds",
			message:   "jarvis move back for two seconds",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  2 * time.Second,
			steps:     1,
		},
		{
			name:      "go forward command",
			message:   "jarvis go forward",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "go backward command",
			message:   "jarvis go backward",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "left",
			message:   "jarvis move left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "hinglish baaye",
			message:   "jarvis move baaye",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn left command",
			message:   "jarvis turn left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "right",
			message:   "jarvis move right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn right command",
			message:   "jarvis turn right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "hinglish daaye",
			message:   "jarvis move daaye",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "go right",
			message:   "jarvis move go right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "rotate left",
			message:   "jarvis move rotate left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "rotate clockwise",
			message:   "jarvis move rotate clockwise",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn cw command",
			message:   "jarvis turn cw",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn acw command",
			message:   "jarvis turn acw",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "rotate right",
			message:   "jarvis move spin right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "multiple directions",
			message:   "jarvis move forward then left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     2,
		},
		{
			name:      "hinglish phir sequence",
			message:   "jarvis move aage phir daaye",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     2,
		},
		{
			name:      "duration supported",
			message:   "jarvis move forward for 2 seconds",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  2 * time.Second,
			steps:     1,
		},
		{
			name:    "unsupported minute duration is ambiguous",
			message: "jarvis move forward for 1 minute",
			intent:  "ambiguous",
		},
		{
			name:    "unparsed duration cue is ambiguous",
			message: "jarvis move forward for a little bit",
			intent:  "ambiguous",
		},
		{
			name:    "normal chat is not movement",
			message: "move forward",
			intent:  "none",
		},
		{
			name:      "bare hinglish jarvis jao command is movement",
			message:   "jarvis aage jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "bare hinglish jarvis piche jao command is movement",
			message:   "jarvis piche jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "bare hinglish jarvis peeche jao command is movement",
			message:   "jarvis peeche jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "bare right jao is right turn",
			message:   "jarvis right jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare right ghumo is right turn",
			message:   "jarvis right ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare daaye ghumo is right turn",
			message:   "jarvis daaye ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare left ghumo is left turn",
			message:   "jarvis left ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare baaye ghumo is left turn",
			message:   "jarvis baaye ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "hinglish stop",
			message:   "jarvis move ruko",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionStop,
			steps:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			classification := classifyMovementLocally(tt.message)
			if classification.Intent != tt.intent {
				t.Fatalf("Intent = %q, want %q", classification.Intent, tt.intent)
			}
			if tt.direction != "" && classification.Direction != tt.direction {
				t.Fatalf("Direction = %q, want %q", classification.Direction, tt.direction)
			}
			if classification.Duration != tt.duration {
				t.Fatalf("Duration = %s, want %s", classification.Duration, tt.duration)
			}
			if tt.steps != 0 && len(classification.Steps) != tt.steps {
				t.Fatalf("len(Steps) = %d, want %d", len(classification.Steps), tt.steps)
			}
		})
	}
}

func TestValidateLLMMovementClassification(t *testing.T) {
	classification, err := validateLLMMovementClassification(llmMovementClassification{
		Intent: "movement",
		Reason: "parsed",
		Steps: []llmMovementStep{
			{Direction: vehiclemovementcontrol.DirectionForward},
			{Direction: vehiclemovementcontrol.DirectionRight, DurationMS: 500},
			{Direction: vehiclemovementcontrol.DirectionStop, DurationMS: 1000},
		},
	})
	if err != nil {
		t.Fatalf("validateLLMMovementClassification returned error: %v", err)
	}

	want := []movementStep{
		{Direction: vehiclemovementcontrol.DirectionForward, Duration: time.Second},
		{Direction: vehiclemovementcontrol.DirectionRight, Duration: 500 * time.Millisecond},
		{Direction: vehiclemovementcontrol.DirectionStop},
	}
	if len(classification.Steps) != len(want) {
		t.Fatalf("len(Steps) = %d, want %d", len(classification.Steps), len(want))
	}
	for i := range want {
		if classification.Steps[i] != want[i] {
			t.Fatalf("Steps[%d] = %+v, want %+v", i, classification.Steps[i], want[i])
		}
	}
}

func TestClassifyMovementLocallySequenceSteps(t *testing.T) {
	classification := classifyMovementLocally("jarvis move forward then right for 500 ms then stop")
	if classification.Intent != "movement" {
		t.Fatalf("Intent = %q, want movement", classification.Intent)
	}
	if len(classification.Steps) != 3 {
		t.Fatalf("len(Steps) = %d, want 3", len(classification.Steps))
	}

	want := []movementStep{
		{Direction: vehiclemovementcontrol.DirectionForward, Duration: time.Second},
		{Direction: vehiclemovementcontrol.DirectionRight, Duration: 500 * time.Millisecond},
		{Direction: vehiclemovementcontrol.DirectionStop},
	}
	for i := range want {
		if classification.Steps[i] != want[i] {
			t.Fatalf("Steps[%d] = %+v, want %+v", i, classification.Steps[i], want[i])
		}
	}
}

func TestMotorReadyChecksNestedMotorStatus(t *testing.T) {
	motorError := "gpio unavailable"

	tests := []struct {
		name     string
		response *vehiclemovementcontrol.CommandResponse
		want     bool
	}{
		{
			name: "ready",
			response: &vehiclemovementcontrol.CommandResponse{
				MotorAvailable: true,
				Motor:          &vehiclemovementcontrol.MotorStatus{Available: true},
			},
			want: true,
		},
		{
			name: "top level unavailable",
			response: &vehiclemovementcontrol.CommandResponse{
				MotorAvailable: false,
				Motor:          &vehiclemovementcontrol.MotorStatus{Available: true},
			},
			want: false,
		},
		{
			name: "top level error",
			response: &vehiclemovementcontrol.CommandResponse{
				MotorAvailable: true,
				MotorError:     &motorError,
				Motor:          &vehiclemovementcontrol.MotorStatus{Available: true},
			},
			want: false,
		},
		{
			name: "nested unavailable",
			response: &vehiclemovementcontrol.CommandResponse{
				MotorAvailable: true,
				Motor:          &vehiclemovementcontrol.MotorStatus{Available: false},
			},
			want: false,
		},
		{
			name: "nested error",
			response: &vehiclemovementcontrol.CommandResponse{
				MotorAvailable: true,
				Motor:          &vehiclemovementcontrol.MotorStatus{Available: true, Error: &motorError},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := motorReady(tt.response); got != tt.want {
				t.Fatalf("motorReady() = %v, want %v", got, tt.want)
			}
		})
	}
}
