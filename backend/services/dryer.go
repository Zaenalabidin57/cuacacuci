package services

import (
	"database/sql"
	"fmt"
	"math"
	"time"

	"weather-drying-app/config"
)

type DryingService struct {
	db     *sql.DB
	config *config.Config
	weatherService *WeatherService
}

type DryingScore struct {
	Location       string    `json:"location"`
	Date           time.Time `json:"date"`
	Score          int       `json:"score"`          // 0-100
	Classification string    `json:"classification"` // excellent, good, fair, poor, bad
	Factors        Factors   `json:"factors"`
	Recommendation string    `json:"recommendation"`
}

type Factors struct {
	Sunshine      int     `json:"sunshine"`      // 0-100, 40% weight
	CloudCover    int     `json:"cloudCover"`    // 0-100, 25% weight
	Precipitation int     `json:"precipitation"` // 0-100, 20% weight
	WindSpeed     int     `json:"windSpeed"`     // 0-100, 10% weight
	Humidity      int     `json:"humidity"`      // 0-100, 5% weight
}

type Recommendation struct {
	Location      string       `json:"location"`
	Period        string       `json:"period"`        // today, tomorrow, week
	Recommendations []DayRecommendation `json:"recommendations"`
}

type DayRecommendation struct {
	Date           time.Time `json:"date"`
	Score          int       `json:"score"`
	Classification string    `json:"classification"`
	Recommendation string    `json:"recommendation"`
	BestTimes      []string  `json:"bestTimes"`
}

type BestTime struct {
	Location string    `json:"location"`
	Date     time.Time `json:"date"`
	TimeSlots []TimeSlot `json:"timeSlots"`
}

type TimeSlot struct {
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Score    int       `json:"score"`
	Reason   string    `json:"reason"`
}

func NewDryingService(db *sql.DB, cfg *config.Config) *DryingService {
	return &DryingService{
		db:             db,
		config:         cfg,
		weatherService: NewWeatherService(cfg),
	}
}

func (s *DryingService) CalculateDryingScore(location string) (*DryingScore, error) {
	// Get current weather
	weather, err := s.weatherService.GetCurrentWeather(location)
	if err != nil {
		return nil, fmt.Errorf("failed to get weather data: %w", err)
	}

	// Calculate individual factors
	factors := s.calculateFactors(weather)

	// Calculate weighted score
	score := s.calculateWeightedScore(factors)

	// Determine classification
	classification := s.getClassification(score)

	// Generate recommendation
	recommendation := s.generateRecommendation(classification, factors)

	dryingScore := &DryingScore{
		Location:       location,
		Date:           time.Now(),
		Score:          score,
		Classification: classification,
		Factors:        factors,
		Recommendation: recommendation,
	}

	// Cache the result
	s.cacheDryingScore(dryingScore)

	return dryingScore, nil
}

func (s *DryingService) GetRecommendations(location string, days int) (*Recommendation, error) {
	forecast, err := s.weatherService.GetForecast(location, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get forecast data: %w", err)
	}

	var recommendations []DayRecommendation

	for _, day := range forecast.Days {
		// Simulate hourly data for the day
		hourlyData := s.simulateHourlyData(day)
		
		// Calculate factors for the day
		factors := s.calculateFactorsFromHourly(hourlyData)
		score := s.calculateWeightedScore(factors)
		classification := s.getClassification(score)
		
		// Find best times for drying
		bestTimes := s.findBestTimes(hourlyData)
		
		dayRec := DayRecommendation{
			Date:           day.Date,
			Score:          score,
			Classification: classification,
			Recommendation: s.generateRecommendation(classification, factors),
			BestTimes:      bestTimes,
		}
		
		recommendations = append(recommendations, dayRec)
	}

	return &Recommendation{
		Location:        location,
		Period:          fmt.Sprintf("%d days", days),
		Recommendations: recommendations,
	}, nil
}

func (s *DryingService) GetBestTimes(location string, date string) (*BestTime, error) {
	var targetDate time.Time
	var err error

	if date == "today" {
		targetDate = time.Now().Truncate(24 * time.Hour)
	} else if date == "tomorrow" {
		targetDate = time.Now().AddDate(0, 0, 1).Truncate(24 * time.Hour)
	} else {
		targetDate, err = time.Parse("2006-01-02", date)
		if err != nil {
			return nil, fmt.Errorf("invalid date format: %w", err)
		}
	}

	// Get hourly forecast for the day
	hourly, err := s.weatherService.GetHourlyForecast(location, 24)
	if err != nil {
		return nil, fmt.Errorf("failed to get hourly forecast: %w", err)
	}

	// Filter for the target date
	var dayHours []HourlyData
	for _, hour := range hourly.Hours {
		if hour.Time.Truncate(24 * time.Hour).Equal(targetDate) {
			dayHours = append(dayHours, hour)
		}
	}

	timeSlots := s.findBestTimeSlots(dayHours)

	return &BestTime{
		Location:  location,
		Date:      targetDate,
		TimeSlots: timeSlots,
	}, nil
}

func (s *DryingService) calculateFactors(weather *CurrentWeather) Factors {
	return Factors{
		Sunshine:      s.calculateSunshine(weather),
		CloudCover:    s.calculateCloudScore(weather.CloudCover),
		Precipitation: s.calculatePrecipitationScore(0), // Current weather doesn't have precipitation
		WindSpeed:     s.calculateWindScore(weather.WindSpeed),
		Humidity:      s.calculateHumidityScore(weather.Humidity),
	}
}

func (s *DryingService) calculateFactorsFromHourly(hourlyData []HourlyData) Factors {
	if len(hourlyData) == 0 {
		return Factors{}
	}

	var totalSunshine, totalCloudCover, totalPrecipitation, totalWindSpeed, totalHumidity int

	for _, hour := range hourlyData {
		totalSunshine += s.calculateSunshineFromHour(hour)
		totalCloudCover += s.calculateCloudScore(hour.CloudCover)
		totalPrecipitation += s.calculatePrecipitationScore(hour.Precipitation)
		totalWindSpeed += s.calculateWindScore(hour.WindSpeed)
		totalHumidity += s.calculateHumidityScore(hour.Humidity)
	}

	count := len(hourlyData)
	return Factors{
		Sunshine:      totalSunshine / count,
		CloudCover:    totalCloudCover / count,
		Precipitation: totalPrecipitation / count,
		WindSpeed:     totalWindSpeed / count,
		Humidity:      totalHumidity / count,
	}
}

func (s *DryingService) calculateSunshine(weather *CurrentWeather) int {
	// Simple calculation based on cloud cover and time of day
	hour := time.Now().Hour()
	
	// No sunshine at night
	if hour < 6 || hour > 18 {
		return 0
	}
	
	// Peak sunshine at noon
	var timeFactor float64
	if hour >= 12 {
		timeFactor = float64(18 - hour) / 6.0
	} else {
		timeFactor = float64(hour - 6) / 6.0
	}
	
	cloudFactor := float64(100 - weather.CloudCover) / 100.0
	sunshine := int(timeFactor * cloudFactor * 100)
	
	return max(0, min(100, sunshine))
}

func (s *DryingService) calculateSunshineFromHour(hour HourlyData) int {
	hourOfDay := hour.Time.Hour()
	
	// No sunshine at night
	if hourOfDay < 6 || hourOfDay > 18 {
		return 0
	}
	
	// Peak sunshine at noon
	var timeFactor float64
	if hourOfDay >= 12 {
		timeFactor = float64(18 - hourOfDay) / 6.0
	} else {
		timeFactor = float64(hourOfDay - 6) / 6.0
	}
	
	cloudFactor := float64(100 - hour.CloudCover) / 100.0
	sunshine := int(timeFactor * cloudFactor * 100)
	
	return max(0, min(100, sunshine))
}

func (s *DryingService) calculateCloudScore(cloudCover int) int {
	// Lower cloud cover is better for drying
	return max(0, 100-cloudCover)
}

func (s *DryingService) calculatePrecipitationScore(precipitation float64) int {
	// Any precipitation is bad for drying
	if precipitation > 0 {
		return max(0, 100-int(precipitation*20))
	}
	return 100
}

func (s *DryingService) calculateWindScore(windSpeed float64) int {
	// Moderate wind is good, too much wind is bad
	if windSpeed < 2 {
		// Too little wind
		return int(windSpeed * 25)
	} else if windSpeed <= 8 {
		// Ideal wind speed
		return 100
	} else {
		// Too much wind
		return max(0, 100-int((windSpeed-8)*10))
	}
}

func (s *DryingService) calculateHumidityScore(humidity int) int {
	// Lower humidity is better for drying
	if humidity <= 30 {
		return 100
	} else if humidity <= 60 {
		return 100 - (humidity-30)*2
	} else {
		return max(0, 40 - (humidity-60))
	}
}

func (s *DryingService) calculateWeightedScore(factors Factors) int {
	score := int(
		float64(factors.Sunshine)*0.40 +
		float64(factors.CloudCover)*0.25 +
		float64(factors.Precipitation)*0.20 +
		float64(factors.WindSpeed)*0.10 +
		float64(factors.Humidity)*0.05,
	)
	return max(0, min(100, score))
}

func (s *DryingService) getClassification(score int) string {
	switch {
	case score >= 80:
		return "excellent"
	case score >= 60:
		return "good"
	case score >= 40:
		return "fair"
	case score >= 20:
		return "poor"
	default:
		return "bad"
	}
}

func (s *DryingService) generateRecommendation(classification string, factors Factors) string {
	switch classification {
	case "excellent":
		return "Perfect conditions for outdoor clothes drying. Low humidity, good sunshine, and ideal wind speed."
	case "good":
		return "Good conditions for drying clothes. You should get good results today."
	case "fair":
		return "Acceptable conditions for drying, but not ideal. Clothes may take longer to dry."
	case "poor":
		return "Not recommended for outdoor drying. Consider indoor alternatives."
	case "bad":
		return "Avoid outdoor drying. High humidity, precipitation, or poor conditions expected."
	default:
		return "Conditions unknown. Check weather before drying clothes outdoors."
	}
}

func (s *DryingService) cacheDryingScore(score *DryingScore) {
	// Implementation for caching drying scores in database
	// This would involve inserting/updating the drying_scores table
}

func (s *DryingService) simulateHourlyData(day ForecastDay) []HourlyData {
	var hourlyData []HourlyData
	
	for hour := 0; hour < 24; hour++ {
		time := time.Date(day.Date.Year(), day.Date.Month(), day.Date.Day(), hour, 0, 0, 0, time.UTC)
		
		// Simulate variations throughout the day
		tempVariation := math.Sin(float64(hour-14)*math.Pi/12) * 5 // Peak at 2 PM
		temperature := day.TempMin + (day.TempMax-day.TempMin)/2 + tempVariation
		
		humidity := day.Humidity
		if hour >= 6 && hour <= 18 {
			humidity = max(20, day.Humidity-10) // Lower humidity during day
		}
		
		hourlyData = append(hourlyData, HourlyData{
			Time:         time,
			Temperature:  temperature,
			Humidity:     humidity,
			WindSpeed:    day.WindSpeed,
			CloudCover:   day.CloudCover,
			Precipitation: day.Precipitation / 24, // Distribute precipitation
			Description:  day.Description,
			Icon:         day.Icon,
		})
	}
	
	return hourlyData
}

func (s *DryingService) findBestTimes(hourlyData []HourlyData) []string {
	var bestTimes []string
	
	for _, hour := range hourlyData {
		factors := Factors{
			Sunshine:      s.calculateSunshineFromHour(hour),
			CloudCover:    s.calculateCloudScore(hour.CloudCover),
			Precipitation: s.calculatePrecipitationScore(hour.Precipitation),
			WindSpeed:     s.calculateWindScore(hour.WindSpeed),
			Humidity:      s.calculateHumidityScore(hour.Humidity),
		}
		
		score := s.calculateWeightedScore(factors)
		
		if score >= 70 { // Good or better
			bestTimes = append(bestTimes, hour.Time.Format("15:04"))
		}
	}
	
	return bestTimes
}

func (s *DryingService) findBestTimeSlots(hourlyData []HourlyData) []TimeSlot {
	var slots []TimeSlot
	var currentSlot *TimeSlot
	
	for _, hour := range hourlyData {
		factors := Factors{
			Sunshine:      s.calculateSunshineFromHour(hour),
			CloudCover:    s.calculateCloudScore(hour.CloudCover),
			Precipitation: s.calculatePrecipitationScore(hour.Precipitation),
			WindSpeed:     s.calculateWindScore(hour.WindSpeed),
			Humidity:      s.calculateHumidityScore(hour.Humidity),
		}
		
		score := s.calculateWeightedScore(factors)
		
		if score >= 60 { // Fair or better
			if currentSlot == nil {
				currentSlot = &TimeSlot{
					Start: hour.Time,
					Score: score,
				}
			} else {
				// Update score to average of the slot
				currentSlot.Score = (currentSlot.Score + score) / 2
			}
		} else {
			if currentSlot != nil {
				currentSlot.End = hour.Time
				currentSlot.Reason = s.generateRecommendation(s.getClassification(currentSlot.Score), factors)
				slots = append(slots, *currentSlot)
				currentSlot = nil
			}
		}
	}
	
	// Close the last slot if it exists
	if currentSlot != nil {
		lastHour := hourlyData[len(hourlyData)-1]
		currentSlot.End = lastHour.Time.Add(time.Hour)
		slots = append(slots, *currentSlot)
	}
	
	return slots
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}