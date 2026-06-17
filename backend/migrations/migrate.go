package main

import (
	"fmt"
	"log"
	"os"

	"le0lvj/backend/internal/config"
	"le0lvj/backend/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Running database migrations...")

	err = db.AutoMigrate(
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
		log.Fatalf("Migration failed: %v", err)
	}

	fmt.Println("All migrations completed successfully")
	os.Exit(0)
}
