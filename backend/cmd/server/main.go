package main

import (
	"fmt"
	"log"

	"le0lvj/backend/internal/config"
	"le0lvj/backend/internal/router"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	// Register models for auto-migration
	"le0lvj/backend/internal/model"
)

func main() {
	cfg := config.Load()

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Initialize database
	db, err := initDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Database connected successfully")

	// Run auto-migration
	runMigrations(db)

	// Create Gin engine
	r := gin.New()

	// Register routes
	router.Register(r)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDB(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	return db, nil
}

func runMigrations(db *gorm.DB) {
	log.Println("Running auto-migration...")

	err := db.AutoMigrate(
		&model.User{},
		&model.Butler{},
		&model.MemberCard{},
		&model.Trip{},
		&model.TripNode{},
		&model.TripPhoto{},
		&model.Activity{},
		&model.Review{},
		&model.Notification{},
		&model.BorrowTool{},
		&model.ReferralRecord{},
		&model.Settlement{},
	)
	if err != nil {
		log.Fatalf("Auto-migration failed: %v", err)
	}

	log.Println("Auto-migration completed")
}
