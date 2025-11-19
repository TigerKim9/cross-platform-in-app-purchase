package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iap/go-backend/config"
	"github.com/iap/go-backend/handlers"
	"github.com/iap/go-backend/repository"
	"github.com/iap/go-backend/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := repository.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	receiptRepo := repository.NewReceiptRepository(db)
	subscriptionRepo := repository.NewSubscriptionRepository(db)

	// Initialize verification services
	appleVerification := services.NewAppleVerificationService(&cfg.Apple)
	googleVerification, err := services.NewGoogleVerificationService(&cfg.Google)
	if err != nil {
		log.Printf("Warning: Failed to initialize Google verification service: %v", err)
	}

	// Initialize services
	receiptService := services.NewReceiptService(receiptRepo, subscriptionRepo, appleVerification, googleVerification)
	subscriptionService := services.NewSubscriptionService(subscriptionRepo)

	// Initialize handlers
	receiptHandler := handlers.NewReceiptHandler(receiptService)
	subscriptionHandler := handlers.NewSubscriptionHandler(subscriptionService)

	// Setup Gin router
	router := gin.Default()

	// Configure CORS
	router.Use(corsMiddleware(cfg.CORS.AllowedOrigins))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Receipt routes
		receipts := api.Group("/receipts")
		{
			receipts.POST("/verify", receiptHandler.VerifyReceipt)
			receipts.GET("", receiptHandler.GetAllReceipts)
			receipts.GET("/user/:userId", receiptHandler.GetReceiptsByUserID)
			receipts.GET("/platform/:platform", receiptHandler.GetReceiptsByPlatform)
		}

		// Subscription routes
		subscriptions := api.Group("/subscriptions")
		{
			subscriptions.GET("", subscriptionHandler.GetAllSubscriptions)
			subscriptions.GET("/user/:userId", subscriptionHandler.GetSubscriptionsByUserID)
			subscriptions.GET("/status/:status", subscriptionHandler.GetSubscriptionsByStatus)
		}
	}

	// Start server
	port := cfg.Server.Port
	log.Printf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func corsMiddleware(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if origin is allowed
		allowed := false
		for _, o := range allowedOrigins {
			if o == origin || o == "*" {
				allowed = true
				break
			}
		}

		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
