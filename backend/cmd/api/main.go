// Command api runs the L2 Academy JSON API.
package main

import (
	"log"

	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/database"
	"github.com/l2-academy/backend/internal/handlers"
	"github.com/l2-academy/backend/internal/router"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	r := router.New(&handlers.Handler{DB: db, Config: cfg})

	log.Printf("API listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
