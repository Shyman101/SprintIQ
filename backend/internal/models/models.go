package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Team represents a development team
type Team struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Developer represents a developer in the system
type Developer struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TeamID        uuid.UUID `gorm:"type:uuid;not null" json:"team_id"`
	Email         string    `gorm:"uniqueIndex;not null" json:"email"`
	Name          string    `gorm:"not null" json:"name"`
	GithubUsername string   `json:"github_username"`
	JiraAccountID  string   `json:"jira_account_id"`
	SlackUserID    string   `json:"slack_user_id"`
	Role          string    `json:"role"`
	Metadata      JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	Team Team `gorm:"foreignKey:TeamID" json:"team,omitempty"`
}

// Sprint represents a sprint
type Sprint struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TeamID         uuid.UUID `gorm:"type:uuid;not null" json:"team_id"`
	Name           string    `gorm:"not null" json:"name"`
	Goal           string    `json:"goal"`
	StartDate      time.Time `gorm:"not null" json:"start_date"`
	EndDate        time.Time `gorm:"not null" json:"end_date"`
	Status         string    `gorm:"default:'planning'" json:"status"` // planning, active, completed, cancelled
	CompletionScore float64  `json:"completion_score"`
	PlannedTasks   int       `gorm:"default:0" json:"planned_tasks"`
	CompletedTasks int       `gorm:"default:0" json:"completed_tasks"`
	Metadata       JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	Team  Team   `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Tasks []Task `gorm:"foreignKey:SprintID" json:"tasks,omitempty"`
}

// Task represents a task in a sprint
type Task struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SprintID      uuid.UUID `gorm:"type:uuid;not null" json:"sprint_id"`
	DeveloperID   *uuid.UUID `gorm:"type:uuid" json:"developer_id"`
	Title         string    `gorm:"not null" json:"title"`
	Description   string    `json:"description"`
	Type          string    `json:"type"` // product, tech_debt, bug, feature
	Status        string    `gorm:"default:'todo'" json:"status"` // todo, in_progress, done, blocked
	Priority      string    `json:"priority"` // low, medium, high, critical
	EstimatedHours float64  `json:"estimated_hours"`
	ActualHours   float64   `json:"actual_hours"`
	GitHubPRURL   string    `json:"github_pr_url"`
	JiraTicketID  string    `json:"jira_ticket_id"`
	CompletedAt   *time.Time `json:"completed_at"`
	Metadata      JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	Sprint    Sprint     `gorm:"foreignKey:SprintID" json:"sprint,omitempty"`
	Developer *Developer `gorm:"foreignKey:DeveloperID" json:"developer,omitempty"`
}

// Integration represents an integration with external services
type Integration struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TeamID      uuid.UUID `gorm:"type:uuid;not null" json:"team_id"`
	Type        string    `gorm:"not null" json:"type"` // github, jira, slack, googledocs
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	Credentials JSONB     `gorm:"type:jsonb" json:"-"` // Encrypted credentials
	Metadata    JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Team Team `gorm:"foreignKey:TeamID" json:"team,omitempty"`
}

// DeveloperActivity tracks individual developer activities
type DeveloperActivity struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	DeveloperID uuid.UUID `gorm:"type:uuid;not null" json:"developer_id"`
	SprintID    *uuid.UUID `gorm:"type:uuid" json:"sprint_id"`
	Type        string    `gorm:"not null" json:"type"` // pr_created, pr_merged, commit, ticket_resolved, etc.
	Source      string    `json:"source"` // github, jira, slack
	Description string    `json:"description"`
	Metadata    JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt   time.Time `json:"created_at"`

	Developer Developer `gorm:"foreignKey:DeveloperID" json:"developer,omitempty"`
	Sprint    *Sprint   `gorm:"foreignKey:SprintID" json:"sprint,omitempty"`
}

// SprintAnalytics stores computed analytics for a sprint
type SprintAnalytics struct {
	ID                uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SprintID          uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"sprint_id"`
	CompletionScore   float64   `json:"completion_score"`
	Velocity          float64   `json:"velocity"`
	WhatWentWell      []string  `gorm:"type:text[]" json:"what_went_well"`
	WhatDidntGoWell   []string  `gorm:"type:text[]" json:"what_didnt_go_well"`
	Bottlenecks       []string  `gorm:"type:text[]" json:"bottlenecks"`
	Recommendations   []string  `gorm:"type:text[]" json:"recommendations"`
	DelayedTasks      int       `json:"delayed_tasks"`
	OnTimeTasks       int       `json:"on_time_tasks"`
	TechDebtResolved  int       `json:"tech_debt_resolved"`
	ProductTasksDone  int       `json:"product_tasks_done"`
	Metadata          JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Sprint Sprint `gorm:"foreignKey:SprintID" json:"sprint,omitempty"`
}

// JSONB is a type alias for handling JSONB in GORM
type JSONB map[string]interface{}

