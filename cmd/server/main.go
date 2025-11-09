package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/foodloose/backend/internal/config"
	"github.com/foodloose/backend/internal/database"
	"github.com/foodloose/backend/internal/firebase"
	"github.com/foodloose/backend/internal/handlers"
	"github.com/foodloose/backend/internal/middleware"
	"github.com/foodloose/backend/internal/redis"
	"github.com/foodloose/backend/internal/storage"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Food Social App API
// @version 1.0
// @description Backend API for Food Social App
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@foodloose.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Firebase
	if err := firebase.Initialize(cfg.FirebaseCredentialsPath); err != nil {
		log.Fatalf("Failed to initialize Firebase: %v", err)
	}

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis
	redisClient, err := redis.Connect(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redis.Close()

	// Initialize Storage (S3 or Local)
	storageConfig := storage.Config{
		Type:          cfg.StorageType,
		S3Bucket:      cfg.S3Bucket,
		S3Region:      cfg.S3Region,
		S3AccessKey:   cfg.S3AccessKey,
		S3SecretKey:   cfg.S3SecretKey,
		LocalBasePath: cfg.LocalStoragePath,
		LocalBaseURL:  cfg.LocalStorageURL,
	}
	if err := storage.InitializeGlobalStorage(storageConfig); err != nil {
		log.Printf("Warning: Failed to initialize storage: %v", err)
		log.Println("Media upload functionality will be disabled")
	}

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())
	router.Use(middleware.RequestID())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Swagger documentation
	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Static file serving for local storage
	if cfg.StorageType == "local" {
		router.Static("/uploads", cfg.LocalStoragePath)
		// Upload endpoint for local storage
		mediaHandler := handlers.NewMediaHandler(db, redisClient)
		router.POST("/uploads/upload", mediaHandler.UploadFile)
	}

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes (no auth required)
		authHandler := handlers.NewAuthHandler(db, redisClient)
		v1.POST("/auth/firebase", authHandler.FirebaseAuth)

		// Config routes (no auth required)
		configHandler := handlers.NewConfigHandler()
		v1.GET("/config", configHandler.GetConfig)

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthRequired(db))
		{
			// User routes
			userHandler := handlers.NewUserHandler(db, redisClient)
			protected.GET("/users/me", userHandler.GetMe)
			protected.PATCH("/users/me", userHandler.UpdateMe)
			protected.GET("/users/:id", userHandler.GetUser)
			protected.POST("/users/:id/follow", userHandler.Follow)
			protected.DELETE("/users/:id/follow", userHandler.Unfollow)
			protected.POST("/users/:id/block", userHandler.Block)
			protected.DELETE("/users/:id/block", userHandler.Unblock)

			// Post routes
			postHandler := handlers.NewPostHandler(db, redisClient)
			protected.POST("/posts", postHandler.CreatePost)
			protected.GET("/posts/:id", postHandler.GetPost)
			protected.DELETE("/posts/:id", postHandler.DeletePost)
			protected.POST("/posts/:id/like", postHandler.LikePost)
			protected.DELETE("/posts/:id/like", postHandler.UnlikePost)
			protected.GET("/posts/:id/comments", postHandler.GetComments)
			protected.POST("/posts/:id/comments", postHandler.CreateComment)
			protected.POST("/posts/:id/save", postHandler.SavePost)
			protected.DELETE("/posts/:id/save", postHandler.UnsavePost)

			// Recipe routes
			recipeHandler := handlers.NewRecipeHandler(db, redisClient)
			protected.POST("/recipes", recipeHandler.CreateRecipe)
			protected.GET("/recipes/:id", recipeHandler.GetRecipe)

			// Cookbook routes
			cookbookHandler := handlers.NewCookbookHandler(db, redisClient)
			protected.GET("/cookbook", cookbookHandler.GetCookbook)
			protected.POST("/cookbook/:recipeId", cookbookHandler.AddToCookbook)
			protected.DELETE("/cookbook/:recipeId", cookbookHandler.RemoveFromCookbook)

			// Feed routes
			feedHandler := handlers.NewFeedHandler(db, redisClient)
			protected.GET("/feed", feedHandler.GetFeed)
			protected.GET("/feed/trending", feedHandler.GetTrending)
			protected.GET("/explore", feedHandler.GetExplore)
			protected.GET("/tags/:tag/posts", feedHandler.GetPostsByTag)
			protected.GET("/suggested/users", feedHandler.GetSuggestedUsers)
			protected.GET("/suggested/recipes", feedHandler.GetSuggestedRecipes)

			// Search routes
			searchHandler := handlers.NewSearchHandler(db, redisClient)
			protected.GET("/search", searchHandler.Search)

			// Notification routes
			notificationHandler := handlers.NewNotificationHandler(db, redisClient)
			protected.GET("/notifications", notificationHandler.GetNotifications)
			protected.POST("/notifications/:id/read", notificationHandler.MarkAsRead)

			// Messaging routes
			messageHandler := handlers.NewMessageHandler(db, redisClient)
			protected.GET("/conversations", messageHandler.GetConversations)
			protected.POST("/conversations", messageHandler.CreateConversation)
			protected.GET("/conversations/:id/messages", messageHandler.GetMessages)
			protected.POST("/conversations/:id/messages", messageHandler.SendMessage)

			// Report routes
			reportHandler := handlers.NewReportHandler(db, redisClient)
			protected.POST("/reports", reportHandler.CreateReport)

			// Media routes
			mediaHandler := handlers.NewMediaHandler(db, redisClient)
			protected.POST("/media/presign", mediaHandler.GetPresignedUploadURL)

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminRequired())
			{
				adminHandler := handlers.NewAdminHandler(db, redisClient)
				admin.GET("/reports", adminHandler.GetReports)
				admin.PATCH("/reports/:id", adminHandler.UpdateReport)
				admin.PATCH("/posts/:id", adminHandler.ModeratePost)
			}
		}
	}

	// Create server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with 5 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
