package vehiclemovementcontrol

import "testing"

func TestMovementSocketURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    string
	}{
		{
			name:    "http",
			baseURL: "http://127.0.0.1:8000",
			want:    "ws://127.0.0.1:8000/ws/movement",
		},
		{
			name:    "https",
			baseURL: "https://example.com",
			want:    "wss://example.com/ws/movement",
		},
		{
			name:    "existing base path",
			baseURL: "http://example.com/api",
			want:    "ws://example.com/api/ws/movement",
		},
		{
			name:    "websocket URL",
			baseURL: "ws://example.com",
			want:    "ws://example.com/ws/movement",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := movementSocketURL(tt.baseURL)
			if err != nil {
				t.Fatalf("movementSocketURL returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("movementSocketURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsValidDirection(t *testing.T) {
	validDirections := []Direction{
		DirectionForward,
		DirectionBackward,
		DirectionLeft,
		DirectionRight,
		DirectionRotateCW,
		DirectionRotateCCW,
		DirectionStop,
	}

	for _, direction := range validDirections {
		if !IsValidDirection(direction) {
			t.Fatalf("IsValidDirection(%q) = false, want true", direction)
		}
	}

	if IsValidDirection("forward_left") {
		t.Fatal("IsValidDirection(forward_left) = true, want false")
	}
}
