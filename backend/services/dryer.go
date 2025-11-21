package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"cuacacuci/api"
)

type DryingService struct {
	weatherService *WeatherService
	calculator     *DryingCalculator
	db             *sql.DB
}

func NewDryingService(weatherService *WeatherService, calculator *DryingCalculator, db *sql.DB) *DryingService {
	return &DryingService{
		weatherService: weatherService,
		calculator:     calculator,
		db:             db,
	}
}

func (ds *DryingService) GetDryingScore(lat, lon float64, date time.Time) (*api.DryingScore, error) {
	// Check cache first
	if cached, err := ds.getCachedScore(lat, lon, date); err == nil && cached != nil {
		return cached, nil
	}

	// Get weather data
	weather, err := ds.weatherService.GetForecast(lat, lon)
	if err != nil {
		return nil, fmt.Errorf("failed to get weather data: %w", err)
	}

	// Calculate drying score
	score := ds.calculator.CalculateDryingScore(weather, date)

	// Cache the result
	if err := ds.cacheScore(score); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to cache drying score: %v\n", err)
	}

	return score, nil
}

func (ds *DryingService) GetRecommendations(lat, lon float64, days int) ([]api.DryingScore, error) {
	var recommendations []api.DryingScore
	
	// Get weather forecast
	weather, err := ds.weatherService.GetForecast(lat, lon)
	if err != nil {
		return nil, fmt.Errorf("failed to get weather data: %w", err)
	}

	// Calculate scores for each day
	for i := 0; i < days && i < len(weather.Forecast); i++ {
		forecastDate := weather.Forecast[i].Date
		score := ds.calculator.CalculateDryingScore(weather, forecastDate)
		recommendations = append(recommendations, *score)
	}

	return recommendations, nil
}

func (ds *DryingService) GetBestTimes(lat, lon float64, date time.Time) ([]api.TimeWindow, error) {
	score, err := ds.GetDryingScore(lat, lon, date)
	if err != nil {
		return nil, err
	}

	return score.BestTimes, nil
}

func (ds *DryingService) getCachedScore(lat, lon float64, date time.Time) (*api.DryingScore, error) {
	query := `
		SELECT score, classification, sunshine_factor, cloud_coverage_factor, 
			   precipitation_factor, wind_speed_factor, humidity_factor, 
			   best_times, recommendation
		FROM drying_scores 
		WHERE latitude = ? AND longitude = ? AND date = ? AND created_at > datetime('now', '-1 hour')
	`
	
	var score api.DryingScore
	var bestTimesJSON string
	
	err := ds.db.QueryRow(query, lat, lon, date.Format("2006-01-02")).Scan(
		&score.Score,
		&score.Classification,
		&score.Factors.Sunshine,
		&score.Factors.CloudCoverage,
		&score.Factors.Precipitation,
		&score.Factors.WindSpeed,
		&score.Factors.Humidity,
		&bestTimesJSON,
		&score.Recommendation,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil // No cached data found
	}
	
	if err != nil {
		return nil, err
	}

	// Parse best times JSON
	if bestTimesJSON != "" {
		if err := json.Unmarshal([]byte(bestTimesJSON), &score.BestTimes); err != nil {
			return nil, err
		}
	}

	score.Location = api.Location{
		Latitude:  lat,
		Longitude: lon,
	}
	
	parsedDate, _ := time.Parse("2006-01-02", date.Format("2006-01-02"))
	score.Date = parsedDate

	return &score, nil
}

func (ds *DryingService) cacheScore(score *api.DryingScore) error {
	// Convert best times to JSON
	bestTimesJSON, err := json.Marshal(score.BestTimes)
	if err != nil {
		return err
	}

	query := `
		INSERT OR REPLACE INTO drying_scores 
		(latitude, longitude, date, score, classification, sunshine_factor, 
		 cloud_coverage_factor, precipitation_factor, wind_speed_factor, 
		 humidity_factor, best_times, recommendation)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err = ds.db.Exec(query,
		score.Location.Latitude,
		score.Location.Longitude,
		score.Date.Format("2006-01-02"),
		score.Score,
		score.Classification,
		score.Factors.Sunshine,
		score.Factors.CloudCoverage,
		score.Factors.Precipitation,
		score.Factors.WindSpeed,
		score.Factors.Humidity,
		string(bestTimesJSON),
		score.Recommendation,
	)

	return err
}