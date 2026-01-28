package main

import (
	"fmt"
	"log"
	"realestate-api/config"
	"realestate-api/internal/delivery/http/handlers"
	"realestate-api/internal/delivery/http/middleware"
	"realestate-api/pkg/security"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	config.Initialize()

	// Create token maker
	tokenMaker, err := security.NewPasetoMaker(
		config.AppConfig.TokenSymmetricKey,
		config.AppConfig.AccessTokenTTL,
		config.AppConfig.RefreshTokenTTL,
	)
	if err != nil {
		log.Fatalf("Failed to create token maker: %v", err)
	}

	// Create password hasher
	_ = security.NewBcryptHasher(12)

	// Create rate limiter (100 requests per minute)
	rateLimiter := middleware.NewRateLimiter(100, time.Minute)

	// Setup Gin
	if config.AppConfig.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.RateLimitMiddleware(rateLimiter))

	// API routes
	api := router.Group("/api/v1")

	// Public routes (no auth required)
	authGroup := api.Group("/auth")
	{
		// User handler would be initialized with actual use case
		// For now, showing the structure
		_ = handlers.NewUserHandler(nil)
		// userHandler.RegisterPublicRoutes(authGroup)
		authGroup.POST("/register", placeholder)
		authGroup.POST("/login", placeholder)
		authGroup.POST("/check-email", placeholder)
		authGroup.POST("/check-username", placeholder)
	}

	// Public property routes
	propertiesPublic := api.Group("/properties")
	{
		propertiesPublic.GET("", placeholder)
		propertiesPublic.GET("/:id", placeholder)
		propertiesPublic.GET("/ref/:refNo", placeholder)
	}

	// Protected routes (auth required)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(tokenMaker))
	{
		// User routes
		users := protected.Group("/users")
		{
			users.GET("/me", placeholder)
			users.PUT("/profile", placeholder)
			users.PUT("/password", placeholder)
		}

		// Property routes (protected)
		properties := protected.Group("/properties")
		{
			properties.POST("", placeholder)
			properties.PUT("/:id", placeholder)
			properties.DELETE("/:id", placeholder)
			properties.GET("/company/:companyId", placeholder)
			properties.GET("/agent/:agentId", placeholder)
		}

		// Lead routes
		leads := protected.Group("/leads")
		{
			leads.POST("", placeholder)
			leads.GET("", placeholder)
			leads.GET("/:id", placeholder)
			leads.PUT("/:id", placeholder)
			leads.DELETE("/:id", placeholder)
			leads.POST("/:id/activities", placeholder)
			leads.GET("/:id/activities", placeholder)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"version": config.AppConfig.Version,
		})
	})

	// Start server
	addr := fmt.Sprintf("%s:%d", config.AppConfig.Host, config.AppConfig.Port)
	log.Printf("Starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Placeholder handler for demonstration
func placeholder(c *gin.Context) {
	c.JSON(200, gin.H{"message": "endpoint not implemented"})
}
