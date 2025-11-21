package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"weather-drying-app/config"
	"weather-drying-app/services"
)

type WeatherHandler struct {
	db     *sql.DB
	config *config.Config
	service *services.WeatherService
}

func NewWeatherHandler(db *sql.DB, cfg *config.Config) *WeatherHandler {
	return &WeatherHandler{
		db:      db,
		config:  cfg,
		service: services.NewWeatherService(cfg),
	}
}

func (h *WeatherHandler) GetCurrentWeather(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	weather, err := h.service.GetCurrentWeather(location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, weather)
}

func (h *WeatherHandler) GetForecast(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	daysStr := c.DefaultQuery("days", "5")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 || days > 7 {
		days = 5
	}

	forecast, err := h.service.GetForecast(location, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, forecast)
}

func (h *WeatherHandler) GetHourlyForecast(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	hoursStr := c.DefaultQuery("hours", "48")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil || hours < 1 || hours > 168 {
		hours = 48
	}

	hourly, err := h.service.GetHourlyForecast(location, hours)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, hourly)
}