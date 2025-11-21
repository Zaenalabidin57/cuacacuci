package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port               string
	Host               string
	DatabaseURL        string
	OpenWeatherAPIKey  string
	OpenWeatherBaseURL string
	JWTSecret          string
	JWTExpiryHours     time.Duration
	CacheDuration      time.Duration
	RateLimitRequests  int
	RateLimitWindow    time.Duration
}

func Load() *Config {
	return &Config{
		Port:               getEnv("PORT", "8080"),
		Host:               getEnv("HOST", "localhost"),
		DatabaseURL:        getEnv("DATABASE_URL", "./data/weather_drying_app.db"),
		OpenWeatherAPIKey:  getEnv("OPENWEATHER_API_KEY", ""),
		OpenWeatherBaseURL: getEnv("OPENWEATHER_BASE_URL", "https://api.openweathermap.org/data/2.5"),
		JWTSecret:          getEnv("JWT_SECRET", "your_jwt_secret_here"),
		JWTExpiryHours:     getDurationEnv("JWT_EXPIRY_HOURS", 24*time.Hour),
		CacheDuration:      getDurationEnv("CACHE_DURATION_MINUTES", 30*time.Minute),
		RateLimitRequests:  getIntEnv("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:    getDurationEnv("RATE_LIMIT_WINDOW_MINUTES", 15*time.Minute),
	}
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
		if intValue, err := strconv.Atoi(value); err == nil {
			return time.Duration(intValue) * time.Minute
		}
	}
	return defaultValue
}