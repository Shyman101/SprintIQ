package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"sprintiq/backend/internal/models"
	"sprintiq/backend/internal/services"
)

func (h *Handlers) GetDevelopers(c *gin.Context) {
	var developers []models.Developer
	teamID := c.Query("team_id")

	query := h.DB.Preload("Team")
	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}

	if err := query.Find(&developers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch developers"})
		return
	}

	c.JSON(http.StatusOK, developers)
}

func (h *Handlers) GetDeveloper(c *gin.Context) {
	id := c.Param("id")
	var developer models.Developer

	if err := h.DB.Preload("Team").First(&developer, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Developer not found"})
		return
	}

	c.JSON(http.StatusOK, developer)
}

func (h *Handlers) CreateDeveloper(c *gin.Context) {
	var developer models.Developer
	if err := c.ShouldBindJSON(&developer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.Create(&developer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create developer"})
		return
	}

	c.JSON(http.StatusCreated, developer)
}

func (h *Handlers) UpdateDeveloper(c *gin.Context) {
	id := c.Param("id")
	var developer models.Developer

	if err := h.DB.First(&developer, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Developer not found"})
		return
	}

	if err := c.ShouldBindJSON(&developer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.Save(&developer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update developer"})
		return
	}

	c.JSON(http.StatusOK, developer)
}

func (h *Handlers) GetDeveloperSummary(c *gin.Context) {
	id := c.Param("id")
	yearStr := c.DefaultQuery("year", "")
	
	var year int
	if yearStr == "" {
		year = time.Now().Year()
	} else {
		var err error
		year, err = strconv.Atoi(yearStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid year parameter"})
			return
		}
	}

	var developer models.Developer
	if err := h.DB.First(&developer, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Developer not found"})
		return
	}

	// Use analytics service to get developer summary
	analyticsService := services.NewAnalyticsService(h.DB)
	summary, err := analyticsService.GetDeveloperSummary(developer.ID, year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate developer summary"})
		return
	}

	c.JSON(http.StatusOK, summary)
}

