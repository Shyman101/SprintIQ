package services

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"sprintiq/backend/internal/models"
	"gorm.io/gorm"
)

type AnalyticsService struct {
	db *gorm.DB
}

func NewAnalyticsService(db *gorm.DB) *AnalyticsService {
	return &AnalyticsService{db: db}
}

func (s *AnalyticsService) AnalyzeSprint(sprintID uuid.UUID) (*models.SprintAnalytics, error) {
	var sprint models.Sprint
	if err := s.db.Preload("Tasks").Preload("Tasks.Developer").First(&sprint, sprintID).Error; err != nil {
		return nil, err
	}

	// Calculate completion score
	completionScore := 0.0
	if sprint.PlannedTasks > 0 {
		completionScore = (float64(sprint.CompletedTasks) / float64(sprint.PlannedTasks)) * 100
	}

	// Analyze tasks
	var delayedTasks, onTimeTasks, techDebtResolved, productTasksDone int
	var whatWentWell, whatDidntGoWell, bottlenecks []string

	for _, task := range sprint.Tasks {
		// Count task types
		if task.Type == "tech_debt" && task.Status == "done" {
			techDebtResolved++
		}
		if task.Type == "product" && task.Status == "done" {
			productTasksDone++
		}

		// Check for delays
		if task.CompletedAt != nil && task.CompletedAt.After(sprint.EndDate) {
			delayedTasks++
			whatDidntGoWell = append(whatDidntGoWell, fmt.Sprintf("Task '%s' was completed after sprint end", task.Title))
		} else if task.Status == "done" {
			onTimeTasks++
		}

		// Identify bottlenecks
		if task.Status == "blocked" {
			bottlenecks = append(bottlenecks, fmt.Sprintf("Task '%s' is blocked", task.Title))
		}

		// What went well
		if task.Status == "done" && task.CompletedAt != nil && task.CompletedAt.Before(sprint.EndDate) {
			whatWentWell = append(whatWentWell, fmt.Sprintf("Task '%s' completed on time", task.Title))
		}
	}

	// Calculate velocity (tasks completed per day)
	days := sprint.EndDate.Sub(sprint.StartDate).Hours() / 24
	velocity := 0.0
	if days > 0 {
		velocity = float64(sprint.CompletedTasks) / days
	}

	// Generate recommendations
	recommendations := s.generateRecommendations(sprint, delayedTasks, bottlenecks)

	analytics := &models.SprintAnalytics{
		SprintID:          sprintID,
		CompletionScore:   completionScore,
		Velocity:          velocity,
		WhatWentWell:      whatWentWell,
		WhatDidntGoWell:   whatDidntGoWell,
		Bottlenecks:       bottlenecks,
		Recommendations:   recommendations,
		DelayedTasks:      delayedTasks,
		OnTimeTasks:       onTimeTasks,
		TechDebtResolved: techDebtResolved,
		ProductTasksDone:  productTasksDone,
	}

	// Save or update analytics
	var existing models.SprintAnalytics
	if err := s.db.Where("sprint_id = ?", sprintID).First(&existing).Error; err == nil {
		analytics.ID = existing.ID
		s.db.Save(analytics)
	} else {
		s.db.Create(analytics)
	}

	return analytics, nil
}

func (s *AnalyticsService) generateRecommendations(sprint models.Sprint, delayedTasks int, bottlenecks []string) []string {
	var recommendations []string

	if delayedTasks > 0 {
		recommendations = append(recommendations, fmt.Sprintf("Consider reducing sprint scope or extending sprint duration. %d tasks were delayed.", delayedTasks))
	}

	if len(bottlenecks) > 0 {
		recommendations = append(recommendations, "Address blocked tasks immediately. Consider reassigning or breaking down complex tasks.")
	}

	if sprint.CompletionScore < 80 {
		recommendations = append(recommendations, "Sprint completion rate is below 80%. Review planning process and task estimation accuracy.")
	}

	return recommendations
}

func (s *AnalyticsService) GetSprintAnalytics(sprintID string) (*models.SprintAnalytics, error) {
	var analytics models.SprintAnalytics
	if err := s.db.Preload("Sprint").Where("sprint_id = ?", sprintID).First(&analytics).Error; err != nil {
		return nil, err
	}
	return &analytics, nil
}

func (s *AnalyticsService) GetDeveloperAnalytics(developerID string) (map[string]interface{}, error) {
	devUUID, err := uuid.Parse(developerID)
	if err != nil {
		return nil, err
	}

	var activities []models.DeveloperActivity
	s.db.Where("developer_id = ?", devUUID).Find(&activities)

	analytics := map[string]interface{}{
		"total_activities": len(activities),
		"activities":       activities,
	}

	return analytics, nil
}

func (s *AnalyticsService) GetDeveloperSummary(developerID uuid.UUID, year int) (map[string]interface{}, error) {
	startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(year, 12, 31, 23, 59, 59, 999, time.UTC)

	// Get all tasks completed by developer in the year
	var tasks []models.Task
	s.db.Where("developer_id = ? AND completed_at BETWEEN ? AND ?", developerID, startDate, endDate).
		Preload("Sprint").Find(&tasks)

	// Count by type
	techDebtCount := 0
	productTaskCount := 0
	bugCount := 0
	featureCount := 0

	// Get unique projects/sprints
	projectMap := make(map[string]bool)
	var projects []string

	for _, task := range tasks {
		if task.SprintID != nil {
			var sprint models.Sprint
			if err := s.db.First(&sprint, *task.SprintID).Error; err == nil {
				if !projectMap[sprint.Name] {
					projects = append(projects, sprint.Name)
					projectMap[sprint.Name] = true
				}
			}
		}

		switch task.Type {
		case "tech_debt":
			techDebtCount++
		case "product":
			productTaskCount++
		case "bug":
			bugCount++
		case "feature":
			featureCount++
		}
	}

	// Get PRs and commits from activities
	var activities []models.DeveloperActivity
	s.db.Where("developer_id = ? AND created_at BETWEEN ? AND ?", developerID, startDate, endDate).
		Find(&activities)

	prCount := 0
	commitCount := 0
	for _, activity := range activities {
		if activity.Type == "pr_created" || activity.Type == "pr_merged" {
			prCount++
		}
		if activity.Type == "commit" {
			commitCount++
		}
	}

	summary := map[string]interface{}{
		"year":                year,
		"total_tasks":         len(tasks),
		"tech_debt_resolved": techDebtCount,
		"product_tasks":       productTaskCount,
		"bugs_fixed":          bugCount,
		"features_completed":  featureCount,
		"projects_worked_on":  projects,
		"pull_requests":       prCount,
		"commits":             commitCount,
		"total_activities":    len(activities),
	}

	return summary, nil
}

