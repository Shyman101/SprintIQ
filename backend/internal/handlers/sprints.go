package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"sprintiq/backend/internal/models"
	"sprintiq/backend/internal/services"
)

func (h *Handlers) GetSprints(c *gin.Context) {
	var sprints []models.Sprint
	teamID := c.Query("team_id")

	query := h.DB.Preload("Team").Preload("Tasks")
	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}

	if err := query.Find(&sprints).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sprints"})
		return
	}

	c.JSON(http.StatusOK, sprints)
}

func (h *Handlers) GetSprint(c *gin.Context) {
	id := c.Param("id")
	var sprint models.Sprint

	if err := h.DB.Preload("Team").Preload("Tasks").Preload("Tasks.Developer").
		First(&sprint, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sprint not found"})
		return
	}

	c.JSON(http.StatusOK, sprint)
}

func (h *Handlers) CreateSprint(c *gin.Context) {
	var sprint models.Sprint
	if err := c.ShouldBindJSON(&sprint); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.Create(&sprint).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sprint"})
		return
	}

	c.JSON(http.StatusCreated, sprint)
}

func (h *Handlers) UpdateSprint(c *gin.Context) {
	id := c.Param("id")
	var sprint models.Sprint

	if err := h.DB.First(&sprint, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sprint not found"})
		return
	}

	if err := c.ShouldBindJSON(&sprint); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.Save(&sprint).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update sprint"})
		return
	}

	c.JSON(http.StatusOK, sprint)
}

func (h *Handlers) DeleteSprint(c *gin.Context) {
	id := c.Param("id")

	if err := h.DB.Delete(&models.Sprint{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete sprint"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sprint deleted successfully"})
}

func (h *Handlers) AnalyzeSprint(c *gin.Context) {
	id := c.Param("id")
	var sprint models.Sprint

	if err := h.DB.Preload("Tasks").Preload("Tasks.Developer").
		First(&sprint, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sprint not found"})
		return
	}

	// Use analytics service to analyze sprint
	analyticsService := services.NewAnalyticsService(h.DB)
	analytics, err := analyticsService.AnalyzeSprint(sprint.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze sprint"})
		return
	}

	c.JSON(http.StatusOK, analytics)
}

