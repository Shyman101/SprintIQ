package services

import (
	"fmt"
	"time"

	"github.com/andygrunwald/go-jira"
	"github.com/google/uuid"
	"sprintiq/backend/internal/models"
	"gorm.io/gorm"
)

type JiraService struct {
	db     *gorm.DB
	client *jira.Client
	baseURL string
}

func NewJiraService(db *gorm.DB, baseURL, email, token string) (*JiraService, error) {
	tp := jira.BasicAuthTransport{
		Username: email,
		Password: token,
	}

	client, err := jira.NewClient(tp.Client(), baseURL)
	if err != nil {
		return nil, err
	}

	return &JiraService{
		db:      db,
		client:  client,
		baseURL: baseURL,
	}, nil
}

// SyncTickets fetches and stores Jira ticket data for a sprint
func (s *JiraService) SyncTickets(teamID uuid.UUID, sprintID uuid.UUID, jql string) error {
	// Get issues using JQL query
	issues, _, err := s.client.Issue.Search(jql, nil)
	if err != nil {
		return fmt.Errorf("failed to search issues: %w", err)
	}

	// Get developers for this team
	var developers []models.Developer
	s.db.Where("team_id = ?", teamID).Find(&developers)

	developerMap := make(map[string]uuid.UUID)
	for _, dev := range developers {
		if dev.JiraAccountID != "" {
			developerMap[dev.JiraAccountID] = dev.ID
		}
	}

	// Process issues
	for _, issue := range issues {
		if issue.Fields == nil || issue.Fields.Assignee == nil {
			continue
		}

		assigneeID := issue.Fields.Assignee.AccountID
		developerID, exists := developerMap[assigneeID]
		if !exists {
			continue
		}

		// Create or update task
		var task models.Task
		s.db.Where("jira_ticket_id = ?", issue.Key).First(&task)

		task.SprintID = sprintID
		task.DeveloperID = &developerID
		task.Title = issue.Fields.Summary
		if issue.Fields.Description != nil {
			task.Description = *issue.Fields.Description
		}
		task.JiraTicketID = issue.Key
		
		if issue.Fields.Status != nil {
			task.Status = mapJiraStatus(issue.Fields.Status.Name)
		}
		
		if issue.Fields.Type != nil {
			task.Type = mapJiraType(issue.Fields.Type.Name)
		}

		if issue.Fields.Resolutiondate != nil {
			completedAt := issue.Fields.Resolutiondate.Time
			task.CompletedAt = &completedAt
		}

		if task.ID == uuid.Nil {
			s.db.Create(&task)
		} else {
			s.db.Save(&task)
		}

		// Create activity
		activity := models.DeveloperActivity{
			DeveloperID: developerID,
			SprintID:    &sprintID,
			Type:        "ticket_resolved",
			Source:      "jira",
			Description: fmt.Sprintf("Resolved %s: %s", issue.Key, issue.Fields.Summary),
			Metadata: models.JSONB{
				"ticket_key": issue.Key,
				"ticket_url": fmt.Sprintf("%s/browse/%s", s.baseURL, issue.Key),
			},
		}

		if issue.Fields.Updated != nil {
			activity.CreatedAt = issue.Fields.Updated.Time
		}

		s.db.Create(&activity)
	}

	return nil
}

func mapJiraStatus(status string) string {
	switch status {
	case "Done", "Resolved", "Closed":
		return "done"
	case "In Progress", "In Review":
		return "in_progress"
	case "Blocked":
		return "blocked"
	default:
		return "todo"
	}
}

func mapJiraType(issueType string) string {
	switch issueType {
	case "Bug":
		return "bug"
	case "Story", "Task":
		return "product"
	case "Technical Debt":
		return "tech_debt"
	default:
		return "feature"
	}
}

