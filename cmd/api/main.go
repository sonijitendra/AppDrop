package main

import (
	"log"

	"appdrop-backend/internal/config"
	"appdrop-backend/internal/database"
	"appdrop-backend/internal/migrations"
	"appdrop-backend/internal/router"
	"github.com/gin-gonic/gin"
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

	if cfg.AutoMigrate {
		if err := migrations.Run(db); err != nil {
			log.Fatalf("migration error: %v", err)
		}
	}

	gin.SetMode(cfg.GinMode)

	r := router.New(db)
	addr := ":" + cfg.Port

	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
