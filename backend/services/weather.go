package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"weather-drying-app/api/models"
	"weather-drying-app/config"
	"weather-drying-app/database"
)

type WeatherService struct {
	apiConfig  config.OpenWeatherMapConfig
	cacheRepo  *database.CacheRepository
	httpClient *http.Client
}

func NewWeatherService(apiConfig config.OpenWeatherMapConfig, cacheRepo *database.CacheRepository) *WeatherService {
	return &WeatherService{
		apiConfig: apiConfig,
		cacheRepo: cacheRepo,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetCurrentWeather fetches current weather for a location
func (s *WeatherService) GetCurrentWeather(lat, lon float64) (*models.CurrentWeatherResponse, error) {
	locationKey := fmt.Sprintf("%.4f,%.4f", lat, lon)
	
	// Try to get from cache first
	if cached, err := s.cacheRepo.GetCache(locationKey, "current"); err == nil {
		log.Printf("Cache hit for current weather: %s", locationKey)
		var weather models.CurrentWeatherResponse
		if err := json.Unmarshal([]byte(cached.WeatherData), &weather); err == nil {
			return &weather, nil
		}
		log.Printf("Failed to unmarshal cached weather data: %v", err)
	}

	// Fetch from API
	weather, err := s.fetchCurrentWeatherFromAPI(lat, lon)
	if err != nil {
		return nil, err
	}

	// Cache the result
	weatherJSON, _ := json.Marshal(weather)
	expiresAt := time.Now().Add(time.Duration(s.apiConfig.CacheDurationMinutes) * time.Minute)
	if err := s.cacheRepo.SetCache(locationKey, "current", string(weatherJSON), expiresAt); err != nil {
		log.Printf("Failed to cache current weather: %v", err)
	}

	return weather, nil
}

// GetForecast fetches 5-day weather forecast for a location
func (s *WeatherService) GetForecast(lat, lon float64) (*models.ForecastResponse, error) {
	locationKey := fmt.Sprintf("%.4f,%.4f", lat, lon)
	
	// Try to get from cache first
	if cached, err := s.cacheRepo.GetCache(locationKey, "forecast"); err == nil {
		log.Printf("Cache hit for forecast: %s", locationKey)
		var forecast models.ForecastResponse
		if err := json.Unmarshal([]byte(cached.WeatherData), &forecast); err == nil {
			return &forecast, nil
		}
		log.Printf("Failed to unmarshal cached forecast data: %v", err)
	}

	// Fetch from API
	forecast, err := s.fetchForecastFromAPI(lat, lon)
	if err != nil {
		return nil, err
	}

	// Cache the result
	forecastJSON, _ := json.Marshal(forecast)
	expiresAt := time.Now().Add(time.Duration(s.apiConfig.CacheDurationMinutes) * time.Minute)
	if err := s.cacheRepo.SetCache(locationKey, "forecast", string(forecastJSON), expiresAt); err != nil {
		log.Printf("Failed to cache forecast: %v", err)
	}

	return forecast, nil
}

// GetHourlyForecast returns hourly forecast data (extracted from 5-day forecast)
func (s *WeatherService) GetHourlyForecast(lat, lon float64) (*models.ForecastResponse, error) {
	// For now, we'll use the same forecast data
	// In a production app, you might want to use the One Call API for more detailed hourly data
	return s.GetForecast(lat, lon)
}

// fetchCurrentWeatherFromAPI fetches current weather from OpenWeatherMap API
func (s *WeatherService) fetchCurrentWeatherFromAPI(lat, lon float64) (*models.CurrentWeatherResponse, error) {
	if s.apiConfig.APIKey == "" {
		return nil, fmt.Errorf("OpenWeatherMap API key is not configured")
	}

	endpoint := fmt.Sprintf("%s/weather?lat=%.6f&lon=%.6f&appid=%s&units=metric",
		s.apiConfig.BaseURL, lat, lon, url.QueryEscape(s.apiConfig.APIKey))

	resp, err := s.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch current weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var weather models.CurrentWeatherResponse
	if err := json.Unmarshal(body, &weather); err != nil {
		return nil, fmt.Errorf("failed to unmarshal weather response: %w", err)
	}

	return &weather, nil
}

// fetchForecastFromAPI fetches 5-day forecast from OpenWeatherMap API
func (s *WeatherService) fetchForecastFromAPI(lat, lon float64) (*models.ForecastResponse, error) {
	if s.apiConfig.APIKey == "" {
		return nil, fmt.Errorf("OpenWeatherMap API key is not configured")
	}

	endpoint := fmt.Sprintf("%s/forecast?lat=%.6f&lon=%.6f&appid=%s&units=metric",
		s.apiConfig.BaseURL, lat, lon, url.QueryEscape(s.apiConfig.APIKey))

	resp, err := s.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch forecast: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var forecast models.ForecastResponse
	if err := json.Unmarshal(body, &forecast); err != nil {
		return nil, fmt.Errorf("failed to unmarshal forecast response: %w", err)
	}

	return &forecast, nil
}

// ValidateLocation checks if the coordinates are valid
func (s *WeatherService) ValidateLocation(lat, lon float64) error {
	if lat < -90 || lat > 90 {
		return fmt.Errorf("invalid latitude: %.6f. Must be between -90 and 90", lat)
	}
	if lon < -180 || lon > 180 {
		return fmt.Errorf("invalid longitude: %.6f. Must be between -180 and 180", lon)
	}
	return nil
}