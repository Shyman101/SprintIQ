package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprintiq/backend/internal/services"
)

func (h *Handlers) GetSprintAnalytics(c *gin.Context) {
	sprintID := c.Param("id")

	analyticsService := services.NewAnalyticsService(h.DB)
	analytics, err := analyticsService.GetSprintAnalytics(sprintID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get sprint analytics"})
		return
	}

	c.JSON(http.StatusOK, analytics)
}

func (h *Handlers) GetDeveloperAnalytics(c *gin.Context) {
	developerID := c.Param("id")

	analyticsService := services.NewAnalyticsService(h.DB)
	analytics, err := analyticsService.GetDeveloperAnalytics(developerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get developer analytics"})
		return
	}

	c.JSON(http.StatusOK, analytics)
}

