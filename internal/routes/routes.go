package routes

import (
	"github.com/gin-gonic/gin"
	"portfolio-api/internal/controllers"
	"portfolio-api/internal/middleware"
	"portfolio-api/internal/repositories"
)

func SetupRoutes(router *gin.Engine) {
	// Initialize repositories
	userRepo := repositories.NewUserRepository()
	portfolioRepo := repositories.NewPortfolioRepository()
	blogRepo := repositories.NewBlogRepository()

	// Initialize controllers
	authController := controllers.NewAuthController(userRepo)
	portfolioController := controllers.NewPortfolioController(portfolioRepo)
	blogController := controllers.NewBlogController(blogRepo)

	// Add CORS middleware
	router.Use(middleware.CORSMiddleware())

	// API routes
	api := router.Group("/api")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", authController.Login)
			auth.POST("/register", authController.Register)
			auth.GET("/profile", middleware.AuthMiddleware(), authController.Profile)
		}

		// Portfolio routes
		portfolio := api.Group("/portfolio")
		{
			portfolio.GET("", portfolioController.GetAll)
			portfolio.GET("/:id", portfolioController.GetByID)
			portfolio.POST("", middleware.AuthMiddleware(), portfolioController.Create)
			portfolio.PUT("/:id", middleware.AuthMiddleware(), portfolioController.Update)
			portfolio.DELETE("/:id", middleware.AuthMiddleware(), portfolioController.Delete)
		}

		// Blog routes
		blog := api.Group("/blog")
		{
			blog.GET("", blogController.GetAll)
			blog.GET("/published", blogController.GetPublished)
			blog.GET("/:id", blogController.GetByID)
			blog.GET("/slug/:slug", blogController.GetBySlug)
			blog.POST("", middleware.AuthMiddleware(), blogController.Create)
			blog.PUT("/:id", middleware.AuthMiddleware(), blogController.Update)
			blog.DELETE("/:id", middleware.AuthMiddleware(), blogController.Delete)
		}
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Portfolio API is running",
		})
	})
} 