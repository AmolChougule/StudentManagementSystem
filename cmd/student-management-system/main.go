package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AmolChougule/StudentManagmentSystem/internal/config"
	"github.com/AmolChougule/StudentManagmentSystem/internal/storage/sqlite"
	"github.com/AmolChougule/StudentManagmentSystem/internal/student"
)

func main() {
	// load configuration
	cfg := config.MustLoad()
	slog.Info("Configuration loaded", "config", cfg)

	// Initialize storage (e.g., SQLite)
	storageSql, err := sqlite.New(cfg)
	if err != nil {
		slog.Error("Failed to initialize storage", "error", err)
		os.Exit(1)
	}
	slog.Info("Storage initialized successfully", slog.String("storage_path", cfg.StoragePath), slog.String("Env", cfg.Env))

	// setup routes
	slog.Info("Setting up routes...")
	router := http.NewServeMux()

	// Endpoint
	router.HandleFunc("POST /api/Student", student.New(storageSql))
	router.HandleFunc("GET /api/Student/{id}", student.GetByID(storageSql))

	// start the server
	slog.Info("Starting server on", slog.String("address", cfg.Address))

	// Use channel to handle server errors
	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	serve := http.Server{
		Addr:    cfg.Address,
		Handler: router,
	}

	go func() {

		err := serve.ListenAndServe()
		//err := http.ListenAndServe(cfg.HTTPServer.Address, router)
		if err != nil {
			slog.Error("Failed to start server", "error", err)
		}
	}()

	<-done
	slog.Info("Shutting down the Server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown the server gracefully
	if errs := serve.Shutdown(ctx); errs != nil {
		slog.Error("Failed to shutdown server", "error", errs)
	}
	slog.Info("Server exited properly")
}
