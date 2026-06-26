package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mockigo/configs"
	"mockigo/frontend"
	handler "mockigo/internal/api"
	"mockigo/internal/repository"
	"mockigo/internal/service"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// app holds the HTTP server and its dependencies, managing the full
// lifecycle: build, start, wait for shutdown, and graceful shutdown.
type app struct {
	srv  *http.Server
	repo repositoryCloser
}

// repositoryCloser abstracts the Close method so app does not depend on the
// concrete repository package for shutdown logic.
type repositoryCloser interface {
	Close() error
}

// buildApp wires all dependencies (repository, services, handlers, routes, HTTP
// server) and returns the app. Ownership of the repository is transferred to
// the app so it can be cleaned up during Shutdown.
func buildApp(cfg *configs.Config) (*app, error) {
	repo, err := initRepository(cfg)
	if err != nil {
		return nil, fmt.Errorf("initializing repository: %w", err)
	}

	mockEndpointService := service.NewMockEndpointService(repo, service.MockEndpointDataMapper{})
	adminHandler := handler.NewAdminHandler(mockEndpointService, handler.MockEndpointHandlerDataMapper{})
	mockRequestHandler := handler.NewMockRequestHandler(mockEndpointService, handler.MockEndpointHandlerDataMapper{})

	serveMux := http.NewServeMux()
	adminHandler.RegisterRoutes(serveMux)
	mockRequestHandler.RegisterRoutes(serveMux)

	err = frontend.RegisterRoutes(serveMux)
	if err != nil {
		return nil, err
	}

	port := cfg.GetInt(configs.ServerPort, 8080)
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      handler.RecoveryMiddleware(serveMux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &app{srv: srv, repo: repo}, nil
}

// Start launches the HTTP server in a background goroutine.
func (a *app) Start() {
	go func() {
		slog.Info("Mockigo server starting", "addr", a.srv.Addr)
		if err := a.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()
}

// WaitForShutdown blocks until SIGINT or SIGTERM is received.
func (a *app) WaitForShutdown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	signal.Stop(quit)
	slog.Info("Shutdown signal received, shutting down")
}

// Shutdown performs a graceful shutdown: first the HTTP server (with a 30s
// deadline), then the repository.
func (a *app) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.srv.Shutdown(ctx); err != nil {
		slog.Error("Server shutdown error", "error", err)
	}

	if err := a.repo.Close(); err != nil {
		slog.Error("Repository cleanup error", "error", err)
	}

	slog.Info("Server shutdown complete")
}

// initRepository selects and initializes the appropriate repository backend
// based on the configured database type.
func initRepository(cfg *configs.Config) (repository.MockEndpointRepository, error) {
	dbType := cfg.Get(configs.DatabaseType, "")

	var repo repository.MockEndpointRepository
	switch dbType {
	case "sqlite":
		r, err := initSqlRepository("sqlite3", cfg.Get(configs.SQLiteFilePath, "mockigo.db"))
		if err != nil {
			return nil, err
		}
		repo = r
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			cfg.Get(configs.SQLDBUsername, "root"),
			cfg.Get(configs.SQLDBPassword, ""),
			cfg.Get(configs.SQLDBHost, "localhost"),
			cfg.Get(configs.SQLDBPort, "3306"),
			cfg.Get(configs.SQLDBName, "mockigo"),
		)
		r, err := initSqlRepository("mysql", dsn)
		if err != nil {
			return nil, err
		}
		repo = r
	case "postgres":
		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			cfg.Get(configs.SQLDBHost, "localhost"),
			cfg.Get(configs.SQLDBPort, "5432"),
			cfg.Get(configs.SQLDBUsername, "postgres"),
			cfg.Get(configs.SQLDBPassword, ""),
			cfg.Get(configs.SQLDBName, "mockigo"),
			cfg.Get(configs.SQLDBSSLMode, "disable"),
		)
		r, err := initSqlRepository("postgres", dsn)
		if err != nil {
			return nil, err
		}
		repo = r
	case "mongodb":
		u := url.URL{
			Scheme: "mongodb",
			Host:   cfg.Get(configs.MongoDBHost, "localhost") + ":" + cfg.Get(configs.MongoDBPort, "27017"),
		}
		if user := cfg.Get(configs.MongoDBUsername, ""); user != "" {
			u.User = url.UserPassword(user, cfg.Get(configs.MongoDBPassword, ""))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(u.String()))
		if err != nil {
			return nil, fmt.Errorf("connecting to mongodb: %w", err)
		}
		db := client.Database(cfg.Get(configs.MongoDBDatabase, "mockigo"))
		repo = repository.NewMockEndpointMongoRepository(db.Collection("mock_endpoints"))
	default:
		slog.Info("No database type configured, using in-memory repository")
		repo = &repository.MockEndpointInMemoryRepository{}
	}

	slog.Info("Repository initialized",
		"database", dbType,
		"repository", fmt.Sprintf("%T", repo),
	)
	return repo, nil
}

// initSqlRepository opens a database connection and wraps it in an
// SQL-backed MockEndpointRepository.
func initSqlRepository(driver, dsn string) (repository.MockEndpointRepository, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", driver, err)
	}
	return repository.NewMockEndpointSQLRepository(db)
}
