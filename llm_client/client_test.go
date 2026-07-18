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
			message:   "r2d2 move forward",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "go straight",
			message:   "r2d2 move straight",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move front",
			message:   "r2d2 move front",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "hinglish aage jao",
			message:   "r2d2 move aage jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move front for one sec",
			message:   "r2d2 move front for one sec",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move front for 500 milliseconds",
			message:   "r2d2 move front for 500 milliseconds",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  500 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "move front for 500 ms",
			message:   "r2d2 move front for 500 ms",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  500 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "move back",
			message:   "r2d2 move back",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "hinglish piche jao",
			message:   "r2d2 move piche jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "move back for two seconds",
			message:   "r2d2 move back for two seconds",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  2 * time.Second,
			steps:     1,
		},
		{
			name:      "go forward command",
			message:   "r2d2 go forward",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "go backward command",
			message:   "r2d2 go backward",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "left",
			message:   "r2d2 move left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "hinglish baaye",
			message:   "r2d2 move baaye",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn left command",
			message:   "r2d2 turn left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "right",
			message:   "r2d2 move right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn right command",
			message:   "r2d2 turn right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "hinglish daaye",
			message:   "r2d2 move daaye",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "go right",
			message:   "r2d2 move go right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "rotate left",
			message:   "r2d2 move rotate left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "rotate clockwise",
			message:   "r2d2 move rotate clockwise",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn cw command",
			message:   "r2d2 turn cw",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "turn acw command",
			message:   "r2d2 turn acw",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "rotate right",
			message:   "r2d2 move spin right",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRotateCW,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "multiple directions",
			message:   "r2d2 move forward then left",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     2,
		},
		{
			name:      "hinglish phir sequence",
			message:   "r2d2 move aage phir daaye",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     2,
		},
		{
			name:      "duration supported",
			message:   "r2d2 move forward for 2 seconds",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  2 * time.Second,
			steps:     1,
		},
		{
			name:    "unsupported minute duration is ambiguous",
			message: "r2d2 move forward for 1 minute",
			intent:  "ambiguous",
		},
		{
			name:    "unparsed duration cue is ambiguous",
			message: "r2d2 move forward for a little bit",
			intent:  "ambiguous",
		},
		{
			name:    "normal chat is not movement",
			message: "move forward",
			intent:  "none",
		},
		{
			name:      "bare hinglish r2d2 jao command is movement",
			message:   "r2d2 aage jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionForward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "bare hinglish r2d2 piche jao command is movement",
			message:   "r2d2 piche jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "bare hinglish r2d2 peeche jao command is movement",
			message:   "r2d2 peeche jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionBackward,
			duration:  time.Second,
			steps:     1,
		},
		{
			name:      "bare right jao is right turn",
			message:   "r2d2 right jao",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare right ghumo is right turn",
			message:   "r2d2 right ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare daaye ghumo is right turn",
			message:   "r2d2 daaye ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionRight,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare left ghumo is left turn",
			message:   "r2d2 left ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "bare baaye ghumo is left turn",
			message:   "r2d2 baaye ghumo",
			intent:    "movement",
			direction: vehiclemovementcontrol.DirectionLeft,
			duration:  100 * time.Millisecond,
			steps:     1,
		},
		{
			name:      "hinglish stop",
			message:   "r2d2 move ruko",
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
	classification := classifyMovementLocally("r2d2 move forward then right for 500 ms then stop")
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
