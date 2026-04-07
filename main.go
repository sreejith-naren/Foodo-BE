package main

import (
	"foodo-ai/app"
	"foodo-ai/config"
	"foodo-ai/urls"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize application
	application := app.Initialize()
	defer application.Close()

	// Load configuration
	cfg := config.LoadConfig()

	// Setup router
	router := gin.Default()

	// Setup routes
	urls.SetupRoutes(router, application)

	// Start server
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
