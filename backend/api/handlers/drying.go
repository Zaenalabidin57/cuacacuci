package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"weather-drying-app/config"
	"weather-drying-app/services"
)

type DryingHandler struct {
	db      *sql.DB
	config  *config.Config
	service *services.DryingService
}

func NewDryingHandler(db *sql.DB, cfg *config.Config) *DryingHandler {
	return &DryingHandler{
		db:      db,
		config:  cfg,
		service: services.NewDryingService(db, cfg),
	}
}

func (h *DryingHandler) GetDryingScore(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	score, err := h.service.CalculateDryingScore(location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, score)
}

func (h *DryingHandler) GetRecommendations(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	daysStr := c.DefaultQuery("days", "7")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 || days > 14 {
		days = 7
	}

	recommendations, err := h.service.GetRecommendations(location, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, recommendations)
}

func (h *DryingHandler) GetBestTimes(c *gin.Context) {
	location := c.Param("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Location is required"})
		return
	}

	date := c.DefaultQuery("date", "today")
	
	bestTimes, err := h.service.GetBestTimes(location, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bestTimes)
}