package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"rrc-bot/internal/config"
	"rrc-bot/internal/telegram"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := cfg.ValidateConfig(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		telegram.Start(ctx, cfg)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutdown signal received, stopping services...")

	cancel()
	time.Sleep(2 * time.Second)
	log.Println("Service stopped gracefully.")
}
