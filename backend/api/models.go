package api

import (
	"time"
)

// Weather Data Models
type WeatherData struct {
	Location    Location     `json:"location"`
	Current     CurrentWeather `json:"current"`
	Forecast    []ForecastDay `json:"forecast"`
	Hourly      []HourlyData  `json:"hourly"`
	Timestamp   time.Time     `json:"timestamp"`
}

type Location struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
}

type CurrentWeather struct {
	Temperature       float64 `json:"temperature"`
	FeelsLike         float64 `json:"feels_like"`
	Humidity          int     `json:"humidity"`
	Pressure          int     `json:"pressure"`
	WindSpeed         float64 `json:"wind_speed"`
	WindDirection     int     `json:"wind_direction"`
	CloudCoverage     int     `json:"cloud_coverage"`
	Visibility        int     `json:"visibility"`
	UVIndex           float64 `json:"uv_index"`
	Condition         string  `json:"condition"`
	Icon              string  `json:"icon"`
	Sunrise           time.Time `json:"sunrise"`
	Sunset            time.Time `json:"sunset"`
}

type ForecastDay struct {
	Date          time.Time `json:"date"`
	Temperature   Temperature `json:"temperature"`
	Humidity      int       `json:"humidity"`
	WindSpeed     float64   `json:"wind_speed"`
	CloudCoverage int       `json:"cloud_coverage"`
	Precipitation float64   `json:"precipitation"`
	Condition     string    `json:"condition"`
	Icon          string    `json:"icon"`
	Sunrise       time.Time `json:"sunrise"`
	Sunset        time.Time `json:"sunset"`
}

type HourlyData struct {
	Timestamp    time.Time `json:"timestamp"`
	Temperature  float64   `json:"temperature"`
	FeelsLike    float64   `json:"feels_like"`
	Humidity     int       `json:"humidity"`
	WindSpeed    float64   `json:"wind_speed"`
	CloudCoverage int      `json:"cloud_coverage"`
	Precipitation float64  `json:"precipitation"`
	Condition    string    `json:"condition"`
	Icon         string    `json:"icon"`
}

type Temperature struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
	Morning float64 `json:"morning"`
	Day float64 `json:"day"`
	Evening float64 `json:"evening"`
	Night float64 `json:"night"`
}

// Drying Score Models
type DryingScore struct {
	Location      Location    `json:"location"`
	Date          time.Time   `json:"date"`
	Score         int         `json:"score"`
	Classification string     `json:"classification"`
	Factors       ScoreFactors `json:"factors"`
	BestTimes     []TimeWindow `json:"best_times"`
	Recommendation string      `json:"recommendation"`
}

type ScoreFactors struct {
	Sunshine      float64 `json:"sunshine"`
	CloudCoverage float64 `json:"cloud_coverage"`
	Precipitation float64 `json:"precipitation"`
	WindSpeed     float64 `json:"wind_speed"`
	Humidity      float64 `json:"humidity"`
}

type TimeWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Score int       `json:"score"`
}

// User Models
type User struct {
	ID           int       `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Name         string    `json:"name" db:"name"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type UserPreferences struct {
	UserID           int      `json:"user_id" db:"user_id"`
	Units            string   `json:"units" db:"units"`
	MinTemperature   float64  `json:"min_temperature" db:"min_temperature"`
	MaxTemperature   float64  `json:"max_temperature" db:"max_temperature"`
	WindTolerance    string   `json:"wind_tolerance" db:"wind_tolerance"`
	CloudThreshold   int      `json:"cloud_threshold" db:"cloud_threshold"`
	OptimalDays      bool     `json:"optimal_days" db:"optimal_days"`
	WeatherChanges   bool     `json:"weather_changes" db:"weather_changes"`
	MorningForecast  bool     `json:"morning_forecast" db:"morning_forecast"`
}

type SavedLocation struct {
	ID       int     `json:"id" db:"id"`
	UserID   int     `json:"user_id" db:"user_id"`
	Name     string  `json:"name" db:"name"`
	Latitude float64 `json:"latitude" db:"latitude"`
	Longitude float64 `json:"longitude" db:"longitude"`
	IsDefault bool   `json:"is_default" db:"is_default"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// API Request/Response Models
type WeatherRequest struct {
	Latitude  float64 `json:"lat" binding:"required"`
	Longitude float64 `json:"lon" binding:"required"`
}

type LocationRequest struct {
	Name string `json:"name" binding:"required"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type SuccessResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}