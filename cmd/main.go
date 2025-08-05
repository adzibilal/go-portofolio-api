package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"portfolio-api/internal/config"
	"portfolio-api/internal/routes"
	"portfolio-api/pkg/database"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Set Gin mode
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize router
	router := gin.Default()

	// Setup routes
	routes.SetupRoutes(router)

	// Get server configuration
	serverConfig := config.GetServerConfig()

	// Start server
	log.Printf("Server starting on %s:%s", serverConfig.Host, serverConfig.Port)
	if err := router.Run(serverConfig.Host + ":" + serverConfig.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
} 