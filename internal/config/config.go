package config

import "os"

type Config struct {
	HTTPPort     string
	LLMBaseURL   string
	OpenAIAPIKey string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		HTTPPort:     getEnv("HTTP_PORT", "8080"),
		LLMBaseURL:   getEnv("LLM_BASE_URL", "http://localhost:8000"),
		OpenAIAPIKey: getEnv("OPENAI_API_KEY", ""),
	}
	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	v := os.Getenv(key)
	if v != "" {
		return v
	}
	return defaultValue
}
