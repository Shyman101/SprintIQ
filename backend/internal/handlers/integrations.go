package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprintiq/backend/internal/services"
)

func (h *Handlers) ConnectGitHub(c *gin.Context) {
	var req struct {
		TeamID  string `json:"team_id" binding:"required"`
		Token   string `json:"token" binding:"required"`
		OrgName string `json:"org_name"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	integrationService := services.NewIntegrationService(h.DB, h.Config)
	if err := integrationService.ConnectGitHub(req.TeamID, req.Token, req.OrgName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect GitHub"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "GitHub connected successfully"})
}

func (h *Handlers) ConnectJira(c *gin.Context) {
	var req struct {
		TeamID string `json:"team_id" binding:"required"`
		Email  string `json:"email" binding:"required"`
		Token  string `json:"token" binding:"required"`
		BaseURL string `json:"base_url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	integrationService := services.NewIntegrationService(h.DB, h.Config)
	if err := integrationService.ConnectJira(req.TeamID, req.Email, req.Token, req.BaseURL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect Jira"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Jira connected successfully"})
}

func (h *Handlers) ConnectSlack(c *gin.Context) {
	var req struct {
		TeamID string `json:"team_id" binding:"required"`
		Token  string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	integrationService := services.NewIntegrationService(h.DB, h.Config)
	if err := integrationService.ConnectSlack(req.TeamID, req.Token); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect Slack"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Slack connected successfully"})
}

func (h *Handlers) GetIntegrationStatus(c *gin.Context) {
	teamID := c.Query("team_id")
	if teamID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "team_id is required"})
		return
	}

	integrationService := services.NewIntegrationService(h.DB, h.Config)
	status, err := integrationService.GetIntegrationStatus(teamID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get integration status"})
		return
	}

	c.JSON(http.StatusOK, status)
}

