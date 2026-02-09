package main

import (
	"log"

	"appdrop-backend/internal/config"
	"appdrop-backend/internal/database"
	"appdrop-backend/internal/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}

	if err := migrations.Run(db); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	log.Println("migrations applied successfully")
}

