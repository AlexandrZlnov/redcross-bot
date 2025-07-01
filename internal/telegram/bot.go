package telegram

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"rrc-bot/internal/config"
	"rrc-bot/internal/delivery/telegram"
	"rrc-bot/internal/user/usecase"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update, service *usecase.Service) {
	telegram.HandleUpdate(bot, update, service)
}
func Start(ctx context.Context, cfg *config.Config, service *usecase.Service) (*tgbotapi.BotAPI, error) {
	bot, err := tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create Telegram bot: %w", err)
	}

	log.Printf("Authorized on account %s", bot.Self.UserName)

	webhookURL := cfg.Telegram.WebhookURL
	wh, err := tgbotapi.NewWebhook(webhookURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create webhook config: %w", err)
	}

	_, err = bot.Request(wh)
	if err != nil {
		return nil, fmt.Errorf("failed to register webhook: %w", err)
	}

	log.Printf("Webhook registered: %s", webhookURL)

	updates := bot.ListenForWebhook("/telegram/webhook")

	srv := &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server ListenAndServe error: %v", err)
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("Telegram service stopping...")
				if err := srv.Shutdown(context.Background()); err != nil {
					log.Printf("HTTP server Shutdown error: %v", err)
				}
				return
			case update := <-updates:
				handleUpdate(bot, update, service)
			}
		}
	}()

	return bot, nil
}
