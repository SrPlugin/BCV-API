package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	BCVURL          string
	HTTPTimeout     time.Duration
	CacheTTL        time.Duration
	UserAgent       string
	RateLimitPerMin int
}

func Load() *Config {
	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		BCVURL:          getEnv("BCV_URL", "https://www.bcv.org.ve"),
		HTTPTimeout:     getDurationEnv("HTTP_TIMEOUT", 30*time.Second),
		CacheTTL:         getDurationEnv("CACHE_TTL", 5*time.Minute),
		UserAgent:        getEnv("USER_AGENT", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		RateLimitPerMin: getIntEnv("RATE_LIMIT_PER_MIN", 60),
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

