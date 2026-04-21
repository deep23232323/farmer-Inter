package main

import (
	"log"
	"net/http"
	"os"

	"backend/internal/handler"
	"backend/internal/service"
	"backend/postgresql"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found. Using environment variables.")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	// Initialize Database Connection Client
	dbClient, err := postgresql.NewPool(dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbClient.Close()

	r := SetupServer(dbClient)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// SetupServer isolates routing into a standalone function returning the initialized Gin interface.
// This is critical to enable the `net/http/httptest` testing suites.
func SetupServer(dbClient *postgresql.DB) *gin.Engine {
	// Dependency Injection: Pass the DB client to the Service
	appService := service.NewService(dbClient)

	// Dependency Injection: Pass the Service down to Handler
	appHandler := handler.NewHandler(appService)

	// Initialize Gin Router
	r := gin.Default()


	// Health check
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// ALL API ROUTES DEFINED HERE IN MAIN.GO
	api := r.Group("/api/v1")
	{
		// Auth Routes
		auth := api.Group("/auth")
		{
			auth.POST("/send-otp", appHandler.SendOTP)
			auth.POST("/verify-otp", appHandler.VerifyOTP)
		}

		// Admin Routes
		admin := api.Group("/admin")
		{
			admin.POST("/categories", appHandler.CreateCategory)
			admin.POST("/commodities", appHandler.CreateCommodity)
			admin.GET("/users", appHandler.GetUsers)
			admin.PATCH("/users/:id/verify", appHandler.VerifyFarmer)
			admin.PATCH("/listings/:id/status", appHandler.UpdateListingStatus)
			admin.POST("/announcements", appHandler.CreateAnnouncement)
		}

		// Farmer Routes
		farmer := api.Group("/farmer")
		{
			farmer.GET("/profile", appHandler.GetFarmerProfile)
			farmer.PUT("/profile", appHandler.UpdateFarmerProfile)
			farmer.POST("/listings", appHandler.CreateListing)
			farmer.GET("/listings", appHandler.GetFarmerListings)
			farmer.PUT("/listings/:id", appHandler.UpdateListing)
			farmer.DELETE("/listings/:id", appHandler.DeleteListing)
			farmer.PATCH("/listings/:id/availability", appHandler.UpdateListingAvailability)
			farmer.GET("/orders", appHandler.GetFarmerOrders)
			farmer.POST("/orders/:id/bills", appHandler.GenerateBill)
		}

		// Buyer Routes
		buyer := api.Group("/buyer")
		{
			buyer.GET("/profile", appHandler.GetBuyerProfile)
			buyer.PUT("/profile", appHandler.UpdateBuyerProfile)
			buyer.GET("/listings", appHandler.GetAllListings)
			buyer.POST("/interests", appHandler.CreateInterest)
			buyer.POST("/favorites", appHandler.AddFavorite)
			buyer.GET("/favorites", appHandler.GetFavorites)
			buyer.POST("/orders", appHandler.CreateOrder)
			buyer.GET("/orders", appHandler.GetBuyerOrders)
		}
	}
	return r
}

