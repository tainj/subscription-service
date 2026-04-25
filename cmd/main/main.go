package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/tainj/subscription-service/internal/config"
	"github.com/tainj/subscription-service/internal/db"
	"github.com/tainj/subscription-service/internal/handler"
	"github.com/tainj/subscription-service/internal/repository"
	"github.com/tainj/subscription-service/internal/service"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	database, err := db.New(db.Config{
		UserName: cfg.Database.User,
		Password: cfg.Database.Password,
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		DbName:   cfg.Database.DB,
		Dsn:      cfg.Database.DSN,
	})
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	// Initialize repository
	repo := repository.NewSubscriptionsRepository(database)

	// Initialize service
	svc := service.NewService(repo)

	// Initialize handler and routes
	h := handler.New(svc)

	// Create Gin router
	router := gin.Default()
	h.RegisterRoutes(router)

	// Start server
	address := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("starting %s on %s", cfg.AppName, address)
	if err := router.Run(address); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}