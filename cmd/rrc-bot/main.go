package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rrc-bot/internal/config"
	menuhandler "rrc-bot/internal/delivery/http/admin"
	menurepo "rrc-bot/internal/menu/repository"
	menucase "rrc-bot/internal/menu/usecase"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.ValidateConfig(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	db, err := menurepo.InitPg(ctx, cfg)
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()

	// Initialize dependencies
	repo := menurepo.NewPostgresMenuBlockRepository(db)
	useCase := menucase.NewMenuBlockUseCase(repo)
	handler := menuhandler.NewMenuBlockHandler(useCase)
	router := menuhandler.SetupRouter(handler)

	// Start HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	go func() {
		log.Printf("HTTP server started on %s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server ListenAndServe error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutdown signal received, stopping services...")

	cancel()

	ctx, shutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdown()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error shutting down server: %v", err)
	}

	log.Println("Service stopped gracefully.")
}
