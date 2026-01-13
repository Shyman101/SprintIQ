package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"sprintiq/backend/internal/config"
	"sprintiq/backend/internal/database"
	"sprintiq/backend/internal/handlers"
	"sprintiq/backend/internal/middleware"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Set up Gin router
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "ok",
			"timestamp": gin.H{},
		})
	})

	// Initialize handlers
	h := handlers.New(db, cfg)

	// API routes
	api := router.Group("/api")
	{
		api.GET("/sprints", h.GetSprints)
		api.GET("/sprints/:id", h.GetSprint)
		api.POST("/sprints", h.CreateSprint)
		api.PUT("/sprints/:id", h.UpdateSprint)
		api.DELETE("/sprints/:id", h.DeleteSprint)
		api.POST("/sprints/:id/analyze", h.AnalyzeSprint)

		api.GET("/developers", h.GetDevelopers)
		api.GET("/developers/:id", h.GetDeveloper)
		api.POST("/developers", h.CreateDeveloper)
		api.PUT("/developers/:id", h.UpdateDeveloper)
		api.GET("/developers/:id/summary", h.GetDeveloperSummary)

		api.POST("/integrations/github/connect", h.ConnectGitHub)
		api.POST("/integrations/jira/connect", h.ConnectJira)
		api.POST("/integrations/slack/connect", h.ConnectSlack)
		api.GET("/integrations/status", h.GetIntegrationStatus)

		api.GET("/analytics/sprint/:id", h.GetSprintAnalytics)
		api.GET("/analytics/developer/:id", h.GetDeveloperAnalytics)
	}

	// Start server
	port := cfg.Server.Port
	if port == "" {
		port = "3001"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

