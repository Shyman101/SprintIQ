package services

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"sprintiq/backend/internal/config"
	"sprintiq/backend/internal/models"
	"gorm.io/gorm"
)

type IntegrationService struct {
	db   *gorm.DB
	cfg  *config.Config
}

func NewIntegrationService(db *gorm.DB, cfg *config.Config) *IntegrationService {
	return &IntegrationService{
		db:  db,
		cfg: cfg,
	}
}

func (s *IntegrationService) ConnectGitHub(teamID, token, orgName string) error {
	teamUUID, err := uuid.Parse(teamID)
	if err != nil {
		return err
	}

	credentials := map[string]interface{}{
		"token":    token,
		"org_name": orgName,
	}

	credentialsJSON, _ := json.Marshal(credentials)

	integration := models.Integration{
		TeamID:      teamUUID,
		Type:        "github",
		IsActive:    true,
		Credentials: models.JSONB(credentials),
		Metadata: models.JSONB{
			"org_name": orgName,
		},
	}

	// Check if integration already exists
	var existing models.Integration
	if err := s.db.Where("team_id = ? AND type = ?", teamUUID, "github").First(&existing).Error; err == nil {
		integration.ID = existing.ID
		return s.db.Save(&integration).Error
	}

	return s.db.Create(&integration).Error
}

func (s *IntegrationService) ConnectJira(teamID, email, token, baseURL string) error {
	teamUUID, err := uuid.Parse(teamID)
	if err != nil {
		return err
	}

	credentials := map[string]interface{}{
		"email":    email,
		"token":    token,
		"base_url": baseURL,
	}

	integration := models.Integration{
		TeamID:      teamUUID,
		Type:        "jira",
		IsActive:    true,
		Credentials: models.JSONB(credentials),
		Metadata: models.JSONB{
			"base_url": baseURL,
		},
	}

	// Check if integration already exists
	var existing models.Integration
	if err := s.db.Where("team_id = ? AND type = ?", teamUUID, "jira").First(&existing).Error; err == nil {
		integration.ID = existing.ID
		return s.db.Save(&integration).Error
	}

	return s.db.Create(&integration).Error
}

func (s *IntegrationService) ConnectSlack(teamID, token string) error {
	teamUUID, err := uuid.Parse(teamID)
	if err != nil {
		return err
	}

	credentials := map[string]interface{}{
		"token": token,
	}

	integration := models.Integration{
		TeamID:      teamUUID,
		Type:        "slack",
		IsActive:    true,
		Credentials: models.JSONB(credentials),
	}

	// Check if integration already exists
	var existing models.Integration
	if err := s.db.Where("team_id = ? AND type = ?", teamUUID, "slack").First(&existing).Error; err == nil {
		integration.ID = existing.ID
		return s.db.Save(&integration).Error
	}

	return s.db.Create(&integration).Error
}

func (s *IntegrationService) GetIntegrationStatus(teamID string) (map[string]bool, error) {
	teamUUID, err := uuid.Parse(teamID)
	if err != nil {
		return nil, err
	}

	var integrations []models.Integration
	s.db.Where("team_id = ? AND is_active = ?", teamUUID, true).Find(&integrations)

	status := map[string]bool{
		"github": false,
		"jira":   false,
		"slack":  false,
	}

	for _, integration := range integrations {
		status[integration.Type] = true
	}

	return status, nil
}

