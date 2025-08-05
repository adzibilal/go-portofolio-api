package main

import (
	"log"

	"github.com/joho/godotenv"
	"portfolio-api/internal/models"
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

	// Get database instance
	db := database.GetDB()

	// Run migrations
	log.Println("Running database migrations...")

	// Auto migrate models
	if err := db.AutoMigrate(
		&models.User{},
		&models.Portfolio{},
		&models.Blog{},
	); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	log.Println("Database migrations completed successfully!")
} 