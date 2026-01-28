package config

import (
	"os"
	"strconv"
)

type Config struct {
	TelegramToken string
	AIProvider    string // "stable_diffusion", "dalle", "midjourney"
	AIAPIKey      string
	AIAPIURL      string
	DatabaseURL   string
	RedisURL      string
	MaxWorkers    int
	RateLimit     int // запросов в минуту
}

func Load() (*Config, error) {
	return &Config{
		TelegramToken: getEnv("TELEGRAM_TOKEN", ""),
		AIProvider:    getEnv("AI_PROVIDER", "stable_diffusion"),
		AIAPIKey:      getEnv("AI_API_KEY", ""),
		AIAPIURL:      getEnv("AI_API_URL", "http://localhost:7860"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:pass@localhost:5432/bot_db"),
		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		MaxWorkers:    getEnvAsInt("MAX_WORKERS", 5),
		RateLimit:     getEnvAsInt("RATE_LIMIT", 10),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
