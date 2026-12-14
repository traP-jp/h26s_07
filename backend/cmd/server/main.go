package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/traP-jp/h26_07/backend/internal/config"
	"github.com/traP-jp/h26_07/backend/internal/database"
	"github.com/traP-jp/h26_07/backend/internal/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	db, closeDB, err := database.OpenAndMigrate(ctx, cfg.Database.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer closeDB()

	e, err := server.New(cfg, db)
	if err != nil {
		log.Fatal(err)
	}

	startConfig := echo.StartConfig{
		Address:         cfg.Addr(),
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: 10 * time.Second,
		OnShutdownError: func(err error) {
			slog.Error("failed to shutdown server", slog.Any("error", err))
		},
	}

	if err := startConfig.Start(ctx, e); err != nil {
		slog.Error("failed to start server", slog.Any("error", err))
		os.Exit(1)
	}
}
