package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	Debug          bool
	RedisURL       string
	Model          string
	OllamaURL      string
	MovementAPIURL string
	Cartesia       CartesiaConfig
}

type CartesiaConfig struct {
	APIKey        string
	APIVersion    string
	TTSModel      string
	TTSVoiceID    string
	TTSLanguage   string
	TTSEncoding   string
	TTSSampleRate int
	STTModel      string
	STTEncoding   string
	STTSampleRate int
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	b, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return b
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	i, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return i
}

func Load() (*Config, error) {

	_ = godotenv.Load()
	movementAPIURL := getEnv("MOVEMENT_API_URL", "http://127.0.0.1:8000")

	cfg := &Config{
		Port:           getEnv("PORT", "8080"),
		Debug:          getEnvBool("DEBUG", false),
		RedisURL:       getEnv("REDIS_URL", "localhost:6379"),
		Model:          getEnv("OLLAMA_MODEL", ""),
		OllamaURL:      getEnv("OLLAMA_URL", ""),
		MovementAPIURL: movementAPIURL,
		Cartesia: CartesiaConfig{
			APIKey:        getEnv("CARTESIA_API_KEY", ""),
			APIVersion:    getEnv("CARTESIA_API_VERSION", "2026-03-01"),
			TTSModel:      getEnv("CARTESIA_TTS_MODEL", "sonic-3.5"),
			TTSVoiceID:    getEnv("CARTESIA_TTS_VOICE_ID", "f786b574-daa5-4673-aa0c-cbe3e8534c02"),
			TTSLanguage:   getEnv("CARTESIA_TTS_LANGUAGE", "en"),
			TTSEncoding:   getEnv("CARTESIA_TTS_ENCODING", "pcm_s16le"),
			TTSSampleRate: getEnvInt("CARTESIA_TTS_SAMPLE_RATE", 16000),
			STTModel:      getEnv("CARTESIA_STT_MODEL", "ink-2"),
			STTEncoding:   getEnv("CARTESIA_STT_ENCODING", "pcm_s16le"),
			STTSampleRate: getEnvInt("CARTESIA_STT_SAMPLE_RATE", 16000),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	port, err := strconv.Atoi(c.Port)
	if err != nil {
		return fmt.Errorf("invalid PORT: %s", c.Port)
	}

	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid PORT: %s", c.Port)
	}
	return nil
}
