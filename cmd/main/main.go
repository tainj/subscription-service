// @title Subscription Service API
// @version 1.0
// @description REST API for aggregating online subscriptions.
// @BasePath /api
package main

import (
	"fmt"
	"log"
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/tainj/subscription-service/docs"
	"github.com/tainj/subscription-service/internal/config"
	"github.com/tainj/subscription-service/internal/db"
	"github.com/tainj/subscription-service/internal/http/handler"
	"github.com/tainj/subscription-service/internal/repository"
	"github.com/tainj/subscription-service/internal/service"
)

func main() {
	// Logger setup
	mainLogger := slog.New(slog.NewJSONHandler(log.Writer(), &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Load configuration
	cfg := config.Load()

	// Initialize database
	database, err := db.New(db.Config{
		UserName: cfg.Database.User,
		Password: cfg.Database.Password,
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		DbName:   cfg.Database.DB,
		SSLMode:  cfg.Database.SSLMode,
		Dsn:      cfg.Database.DSN,
	})
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Initialize repository
	repo := repository.NewSubscriptionsRepository(database, mainLogger)

	// Initialize service
	svc := service.NewService(repo, mainLogger)

	// Initialize handler and routes
	h := handler.New(svc, mainLogger)

	// Create Gin router
	router := gin.Default()
	h.RegisterRoutes(router)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	address := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("starting %s on %s", cfg.AppName, address)
	if err := router.Run(address); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
