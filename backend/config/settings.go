package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port     string
	Host     string
	Database DatabaseConfig
	API      APIConfig
	JWT      JWTConfig
	App      AppConfig
}

type DatabaseConfig struct {
	URL  string
	Path string
}

type APIConfig struct {
	OpenWeatherMap OpenWeatherMapConfig
}

type OpenWeatherMapConfig struct {
	APIKey  string
	BaseURL string
}

type JWTConfig struct {
	Secret     string
	ExpiryHours int
}

type AppConfig struct {
	CacheDurationMinutes    int
	RateLimitRequests       int
	RateLimitWindowMinutes  int
}

func LoadConfig() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port: getEnv("PORT", "8080"),
		Host: getEnv("HOST", "localhost"),
		Database: DatabaseConfig{
			URL:  getEnv("DATABASE_URL", "./weather_drying_app.db"),
			Path: getEnv("DATABASE_PATH", "./data/weather_drying_app.db"),
		},
		API: APIConfig{
			OpenWeatherMap: OpenWeatherMapConfig{
				APIKey:  getEnv("OPENWEATHER_API_KEY", ""),
				BaseURL: getEnv("OPENWEATHER_BASE_URL", "https://api.openweathermap.org/data/2.5"),
			},
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key"),
			ExpiryHours: getEnvAsInt("JWT_EXPIRY_HOURS", 24),
		},
		App: AppConfig{
			CacheDurationMinutes:   getEnvAsInt("CACHE_DURATION_MINUTES", 30),
			RateLimitRequests:      getEnvAsInt("RATE_LIMIT_REQUESTS", 100),
			RateLimitWindowMinutes: getEnvAsInt("RATE_LIMIT_WINDOW_MINUTES", 15),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue := parseInt(value); intValue != 0 {
			return intValue
		}
	}
	return defaultValue
}

func parseInt(s string) int {
	var result int
	for _, char := range s {
		if char >= '0' && char <= '9' {
			result = result*10 + int(char-'0')
		} else {
			return 0
		}
	}
	return result
}