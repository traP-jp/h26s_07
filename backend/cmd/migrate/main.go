package main

import (
	"context"
	"log"

	"github.com/traP-jp/h26_07/backend/internal/config"
	"github.com/traP-jp/h26_07/backend/internal/database"
)

func main() {
	cfg := config.Load()
	_, closeDB, err := database.OpenAndMigrate(context.Background(), cfg.Database.DSN())
	if err != nil {
		log.Fatal(err)
	}
	if err := closeDB(); err != nil {
		log.Fatalf("close database: %v", err)
	}
}
