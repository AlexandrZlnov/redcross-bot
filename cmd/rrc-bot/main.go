package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"rrc-bot/internal/config"
	"rrc-bot/internal/scheduler"
	"rrc-bot/internal/telegram"
	"rrc-bot/internal/user/repository"
	"rrc-bot/internal/user/usecase"
	"syscall"
	"time"

	menurepo "rrc-bot/internal/menu/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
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

	userRepo := repository.NewEmployeeRepositoryPostgres(cfg)
	menuRepo := menurepo.NewMenuRepo(cfg)
	service := usecase.NewService(userRepo, menuRepo)

	done := make(chan struct{})
	var bot *tgbotapi.BotAPI
	var startErr error

	go func() {
		bot, startErr = telegram.Start(ctx, cfg, service)
		close(done)
	}()

	scheduler.StartNotifyRequestsAdmin(cfg, service, bot)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutdown signal received, stopping services...")

	cancel()
	<-done
	if startErr != nil {
		log.Fatalf("Failed to start Telegram bot: %v", startErr)
	}

	time.Sleep(2 * time.Second)
	log.Println("Service stopped gracefully.")
}
