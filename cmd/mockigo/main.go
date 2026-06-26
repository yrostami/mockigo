package main

import (
	"log/slog"
	"os"

	"mockigo/configs"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		slog.Error("Failed to load configurations", slog.Any("error", err))
		os.Exit(1)
	}

	initLogger(cfg)

	app, err := buildApp(cfg)
	if err != nil {
		slog.Error("Failed to build application", slog.Any("error", err))
		os.Exit(1)
	}

	app.Start()
	app.WaitForShutdown()
	app.Shutdown()
}

func initLogger(cfg *configs.Config) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel(),
	})))
}
