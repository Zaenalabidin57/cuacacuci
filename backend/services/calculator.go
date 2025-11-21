package services

import (
	"math"
	"time"

	"cuacacuci/api"
)

type DryingCalculator struct {
	sunshineWeight    float64
	cloudWeight       float64
	precipWeight      float64
	windWeight        float64
	humidityWeight    float64
}

func NewDryingCalculator() *DryingCalculator {
	return &DryingCalculator{
		sunshineWeight: 0.40,
		cloudWeight:    0.25,
		precipWeight:   0.20,
		windWeight:     0.10,
		humidityWeight: 0.05,
	}
}

func (dc *DryingCalculator) CalculateDryingScore(weather *api.WeatherData, date time.Time) *api.DryingScore {
	score := &api.DryingScore{
		Location: weather.Location,
		Date:     date,
		Factors:  api.ScoreFactors{},
	}

	// Get weather data for the specific date
	var targetForecast *api.ForecastDay
	var hourlyData []api.HourlyData

	for _, forecast := range weather.Forecast {
		if forecast.Date.Format("2006-01-02") == date.Format("2006-01-02") {
			targetForecast = &forecast
			break
		}
	}

	// Filter hourly data for the target date
	for _, hour := range weather.Hourly {
		if hour.Timestamp.Format("2006-01-02") == date.Format("2006-01-02") {
			hourlyData = append(hourlyData, hour)
		}
	}

	if targetForecast == nil && len(hourlyData) == 0 {
		// If no forecast data available, use current weather for today
		if date.Format("2006-01-02") == time.Now().Format("2006-01-02") {
			return dc.calculateFromCurrent(weather, date)
		}
		
		// No data available
		score.Score = 0
		score.Classification = "No Data"
		score.Recommendation = "Weather data not available for this date"
		return score
	}

	// Calculate factors
	sunshineScore := dc.calculateSunshineScore(hourlyData)
	cloudScore := dc.calculateCloudScore(targetForecast, hourlyData)
	precipScore := dc.calculatePrecipitationScore(targetForecast, hourlyData)
	windScore := dc.calculateWindScore(targetForecast, hourlyData)
	humidityScore := dc.calculateHumidityScore(targetForecast, hourlyData)

	score.Factors.Sunshine = sunshineScore
	score.Factors.CloudCoverage = cloudScore
	score.Factors.Precipitation = precipScore
	score.Factors.WindSpeed = windScore
	score.Factors.Humidity = humidityScore

	// Calculate weighted score
	finalScore := (sunshineScore * dc.sunshineWeight) +
		(cloudScore * dc.cloudWeight) +
		(precipScore * dc.precipWeight) +
		(windScore * dc.windWeight) +
		(humidityScore * dc.humidityWeight)

	score.Score = int(math.Round(finalScore))
	score.Classification = dc.getClassification(score.Score)
	score.Recommendation = dc.getRecommendation(score.Classification)
	score.BestTimes = dc.findBestTimeWindows(hourlyData)

	return score
}

func (dc *DryingCalculator) calculateFromCurrent(weather *api.WeatherData, date time.Time) *api.DryingScore {
	score := &api.DryingScore{
		Location: weather.Location,
		Date:     date,
		Factors:  api.ScoreFactors{},
	}

	current := weather.Current
	
	// Calculate factors from current weather
	sunshineScore := dc.calculateCurrentSunshine(&current)
	cloudScore := dc.calculateCurrentCloud(&current)
	precipScore := dc.calculateCurrentPrecipitation(&current)
	windScore := dc.calculateCurrentWind(&current)
	humidityScore := dc.calculateCurrentHumidity(&current)

	score.Factors.Sunshine = sunshineScore
	score.Factors.CloudCoverage = cloudScore
	score.Factors.Precipitation = precipScore
	score.Factors.WindSpeed = windScore
	score.Factors.Humidity = humidityScore

	// Calculate weighted score
	finalScore := (sunshineScore * dc.sunshineWeight) +
		(cloudScore * dc.cloudWeight) +
		(precipScore * dc.precipWeight) +
		(windScore * dc.windWeight) +
		(humidityScore * dc.humidityWeight)

	score.Score = int(math.Round(finalScore))
	score.Classification = dc.getClassification(score.Score)
	score.Recommendation = dc.getRecommendation(score.Classification)

	return score
}

func (dc *DryingCalculator) calculateSunshineScore(hourlyData []api.HourlyData) float64 {
	if len(hourlyData) == 0 {
		return 50 // Default score
	}

	daylightHours := 0
	sunnyHours := 0

	for _, hour := range hourlyData {
		hourOfDay := hour.Timestamp.Hour()
		
		// Consider daylight hours (6 AM to 8 PM)
		if hourOfDay >= 6 && hourOfDay <= 20 {
			daylightHours++
			
			// Check if it's sunny (low cloud coverage, no precipitation)
			if hour.CloudCoverage < 30 && hour.Precipitation < 10 {
				sunnyHours++
			}
		}
	}

	if daylightHours == 0 {
		return 50
	}

	sunshineRatio := float64(sunnyHours) / float64(daylightHours)
	return sunshineRatio * 100
}

func (dc *DryingCalculator) calculateCloudScore(forecast *api.ForecastDay, hourlyData []api.HourlyData) float64 {
	var avgCloudCoverage float64
	
	if forecast != nil {
		avgCloudCoverage = float64(forecast.CloudCoverage)
	} else if len(hourlyData) > 0 {
		total := 0
		for _, hour := range hourlyData {
			total += hour.CloudCoverage
		}
		avgCloudCoverage = float64(total) / float64(len(hourlyData))
	} else {
		return 50
	}

	// Lower cloud coverage = higher score
	if avgCloudCoverage <= 10 {
		return 100
	} else if avgCloudCoverage <= 25 {
		return 85
	} else if avgCloudCoverage <= 40 {
		return 70
	} else if avgCloudCoverage <= 60 {
		return 50
	} else if avgCloudCoverage <= 80 {
		return 30
	} else {
		return 10
	}
}

func (dc *DryingCalculator) calculatePrecipitationScore(forecast *api.ForecastDay, hourlyData []api.HourlyData) float64 {
	var avgPrecipitation float64
	
	if forecast != nil {
		avgPrecipitation = forecast.Precipitation
	} else if len(hourlyData) > 0 {
		total := 0.0
		for _, hour := range hourlyData {
			total += hour.Precipitation
		}
		avgPrecipitation = total / float64(len(hourlyData))
	} else {
		return 50
	}

	// Lower precipitation = higher score
	if avgPrecipitation <= 5 {
		return 100
	} else if avgPrecipitation <= 15 {
		return 80
	} else if avgPrecipitation <= 30 {
		return 60
	} else if avgPrecipitation <= 50 {
		return 40
	} else if avgPrecipitation <= 70 {
		return 20
	} else {
		return 0
	}
}

func (dc *DryingCalculator) calculateWindScore(forecast *api.ForecastDay, hourlyData []api.HourlyData) float64 {
	var avgWindSpeed float64
	
	if forecast != nil {
		avgWindSpeed = forecast.WindSpeed
	} else if len(hourlyData) > 0 {
		total := 0.0
		for _, hour := range hourlyData {
			total += hour.WindSpeed
		}
		avgWindSpeed = total / float64(len(hourlyData))
	} else {
		return 50
	}

	// Moderate wind is good for drying, too strong is bad
	if avgWindSpeed >= 2.0 && avgWindSpeed <= 8.0 {
		return 100
	} else if avgWindSpeed >= 1.0 && avgWindSpeed < 2.0 {
		return 80
	} else if avgWindSpeed > 8.0 && avgWindSpeed <= 12.0 {
		return 70
	} else if avgWindSpeed < 1.0 {
		return 50
	} else {
		return 30
	}
}

func (dc *DryingCalculator) calculateHumidityScore(forecast *api.ForecastDay, hourlyData []api.HourlyData) float64 {
	var avgHumidity float64
	
	if forecast != nil {
		avgHumidity = float64(forecast.Humidity)
	} else if len(hourlyData) > 0 {
		total := 0
		for _, hour := range hourlyData {
			total += hour.Humidity
		}
		avgHumidity = float64(total) / float64(len(hourlyData))
	} else {
		return 50
	}

	// Lower humidity = higher score
	if avgHumidity <= 30 {
		return 100
	} else if avgHumidity <= 45 {
		return 85
	} else if avgHumidity <= 60 {
		return 70
	} else if avgHumidity <= 75 {
		return 50
	} else if avgHumidity <= 85 {
		return 30
	} else {
		return 10
	}
}

func (dc *DryingCalculator) calculateCurrentSunshine(current *api.CurrentWeather) float64 {
	// Simple estimation based on current conditions
	if current.CloudCoverage < 20 {
		return 90
	} else if current.CloudCoverage < 40 {
		return 70
	} else if current.CloudCoverage < 60 {
		return 50
	} else if current.CloudCoverage < 80 {
		return 30
	} else {
		return 10
	}
}

func (dc *DryingCalculator) calculateCurrentCloud(current *api.CurrentWeather) float64 {
	return dc.calculateCloudScore(nil, []api.HourlyData{{CloudCoverage: current.CloudCoverage}})
}

func (dc *DryingCalculator) calculateCurrentPrecipitation(current *api.CurrentWeather) float64 {
	// Current weather doesn't include precipitation probability, so assume low if no rain
	return 90
}

func (dc *DryingCalculator) calculateCurrentWind(current *api.CurrentWeather) float64 {
	return dc.calculateWindScore(nil, []api.HourlyData{{WindSpeed: current.WindSpeed}})
}

func (dc *DryingCalculator) calculateCurrentHumidity(current *api.CurrentWeather) float64 {
	return dc.calculateHumidityScore(nil, []api.HourlyData{{Humidity: current.Humidity}})
}

func (dc *DryingCalculator) getClassification(score int) string {
	if score >= 80 {
		return "Excellent"
	} else if score >= 60 {
		return "Good"
	} else if score >= 40 {
		return "Fair"
	} else if score >= 20 {
		return "Poor"
	} else {
		return "Bad"
	}
}

func (dc *DryingCalculator) getRecommendation(classification string) string {
	switch classification {
	case "Excellent":
		return "Perfect conditions for outdoor clothes drying. Go for it!"
	case "Good":
		return "Good conditions for drying clothes. Recommended."
	case "Fair":
		return "Acceptable conditions, but not ideal. Monitor weather changes."
	case "Poor":
		return "Not recommended for outdoor drying. Consider indoor alternatives."
	case "Bad":
		return "Avoid outdoor drying. High chance of clothes getting wet."
	default:
		return "Unable to provide recommendation due to insufficient data."
	}
}

func (dc *DryingCalculator) findBestTimeWindows(hourlyData []api.HourlyData) []api.TimeWindow {
	var windows []api.TimeWindow
	
	if len(hourlyData) == 0 {
		return windows
	}

	// Find 3-hour windows with best drying conditions
	for i := 0; i <= len(hourlyData)-3; i++ {
		windowStart := hourlyData[i].Timestamp
		windowEnd := hourlyData[i+2].Timestamp
		
		// Calculate average score for this 3-hour window
		var avgScore float64
		for j := i; j < i+3; j++ {
			hour := hourlyData[j]
			
			// Simple scoring for this hour
			hourScore := 0.0
			
			// Sunshine factor (based on cloud coverage and time of day)
			hourOfDay := hour.Timestamp.Hour()
			if hourOfDay >= 8 && hourOfDay <= 18 {
				if hour.CloudCoverage < 30 {
					hourScore += 40
				} else if hour.CloudCoverage < 60 {
					hourScore += 25
				} else {
					hourScore += 10
				}
			}
			
			// Precipitation factor
			if hour.Precipitation < 10 {
				hourScore += 20
			} else if hour.Precipitation < 30 {
				hourScore += 10
			}
			
			// Wind factor
			if hour.WindSpeed >= 2 && hour.WindSpeed <= 8 {
				hourScore += 10
			} else if hour.WindSpeed >= 1 && hour.WindSpeed < 2 {
				hourScore += 7
			}
			
			// Humidity factor
			if hour.Humidity < 45 {
				hourScore += 5
			} else if hour.Humidity < 65 {
				hourScore += 3
			}
			
			avgScore += hourScore
		}
		
		avgScore = avgScore / 3
		
		// Only include windows with good scores
		if avgScore >= 60 {
			windows = append(windows, api.TimeWindow{
				Start: windowStart,
				End:   windowEnd,
				Score: int(avgScore),
			})
		}
	}
	
	// Sort windows by score (highest first) and limit to top 3
	if len(windows) > 3 {
		// Simple selection sort for top 3
		for i := 0; i < 3; i++ {
			maxIdx := i
			for j := i + 1; j < len(windows); j++ {
				if windows[j].Score > windows[maxIdx].Score {
					maxIdx = j
				}
			}
			windows[i], windows[maxIdx] = windows[maxIdx], windows[i]
		}
		windows = windows[:3]
	}
	
	return windows
}