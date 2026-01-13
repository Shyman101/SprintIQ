package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-github/v57/github"
	"github.com/google/uuid"
	"sprintiq/backend/internal/models"
	"gorm.io/gorm"
)

type GitHubService struct {
	db   *gorm.DB
	client *github.Client
}

func NewGitHubService(db *gorm.DB, token string) *GitHubService {
	client := github.NewClient(nil).WithAuthToken(token)
	return &GitHubService{
		db:     db,
		client: client,
	}
}

// SyncPRs fetches and stores PR data for a sprint
func (s *GitHubService) SyncPRs(teamID uuid.UUID, orgName string, startDate, endDate time.Time) error {
	ctx := context.Background()
	
	// Get all repositories in the organization
	repos, _, err := s.client.Repositories.ListByOrg(ctx, orgName, nil)
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}

	// Get developers for this team
	var developers []models.Developer
	s.db.Where("team_id = ?", teamID).Find(&developers)

	developerMap := make(map[string]uuid.UUID)
	for _, dev := range developers {
		if dev.GithubUsername != "" {
			developerMap[dev.GithubUsername] = dev.ID
		}
	}

	// Fetch PRs from all repositories
	for _, repo := range repos {
		prs, _, err := s.client.PullRequests.List(ctx, orgName, repo.GetName(), &github.PullRequestListOptions{
			State: "all",
			Sort:  "updated",
			ListOptions: github.ListOptions{
				PerPage: 100,
			},
		})
		if err != nil {
			continue // Skip repos with errors
		}

		for _, pr := range prs {
			// Check if PR is within sprint date range
			prDate := pr.GetUpdatedAt()
			if prDate.Before(startDate) || prDate.After(endDate) {
				continue
			}

			// Find developer by GitHub username
			author := pr.GetUser().GetLogin()
			developerID, exists := developerMap[author]
			if !exists {
				continue
			}

			// Create or update activity
			activity := models.DeveloperActivity{
				DeveloperID: developerID,
				Type:        "pr_merged",
				Source:      "github",
				Description: fmt.Sprintf("PR #%d: %s", pr.GetNumber(), pr.GetTitle()),
				Metadata: models.JSONB{
					"pr_number":  pr.GetNumber(),
					"pr_url":     pr.GetHTMLURL(),
					"repository": repo.GetName(),
					"state":      pr.GetState(),
				},
			}

			if pr.GetMergedAt() != nil {
				activity.CreatedAt = pr.GetMergedAt().Time
			} else {
				activity.CreatedAt = prDate
			}

			s.db.Create(&activity)
		}
	}

	return nil
}

// SyncCommits fetches and stores commit data
func (s *GitHubService) SyncCommits(teamID uuid.UUID, orgName string, startDate, endDate time.Time) error {
	ctx := context.Background()
	
	var developers []models.Developer
	s.db.Where("team_id = ?", teamID).Find(&developers)

	developerMap := make(map[string]uuid.UUID)
	for _, dev := range developers {
		if dev.GithubUsername != "" {
			developerMap[dev.GithubUsername] = dev.ID
		}
	}

	// Get all repositories
	repos, _, err := s.client.Repositories.ListByOrg(ctx, orgName, nil)
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}

	for _, repo := range repos {
		commits, _, err := s.client.Repositories.ListCommits(ctx, orgName, repo.GetName(), &github.CommitsListOptions{
			Since: startDate,
			Until: endDate,
			ListOptions: github.ListOptions{
				PerPage: 100,
			},
		})
		if err != nil {
			continue
		}

		for _, commit := range commits {
			author := commit.GetAuthor().GetLogin()
			developerID, exists := developerMap[author]
			if !exists {
				continue
			}

			activity := models.DeveloperActivity{
				DeveloperID: developerID,
				Type:        "commit",
				Source:      "github",
				Description: commit.GetCommit().GetMessage(),
				Metadata: models.JSONB{
					"sha":        commit.GetSHA(),
					"repository": repo.GetName(),
					"url":        commit.GetHTMLURL(),
				},
				CreatedAt: commit.GetCommit().GetAuthor().GetDate(),
			}

			s.db.Create(&activity)
		}
	}

	return nil
}

