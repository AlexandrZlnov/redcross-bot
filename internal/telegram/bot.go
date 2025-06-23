package telegram

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"rrc-bot/internal/config"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	if update.Message != nil && update.Message.Text == "/start" {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Добро пожаловать в нашу команду! Выберите раздел...")
		if _, err := bot.Send(msg); err != nil {
			log.Printf("Failed to send message: %v", err)
		}
	}
}
func Start(ctx context.Context, cfg *config.Config) {
	bot, err := tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		log.Fatalf("Failed to create Telegram bot: %v", err)
	}

	log.Printf("Authorized on account %s", bot.Self.UserName)

	webhookURL := cfg.Telegram.WebhookURL
	wh, err := tgbotapi.NewWebhook(webhookURL)
	if err != nil {
		log.Fatalf("Failed to create webhook config: %v", err)
	}

	_, err = bot.Request(wh)
	if err != nil {
		log.Fatalf("Failed to register webhook: %v", err)
	}

	log.Printf("Webhook registered: %s", webhookURL)

	updates := bot.ListenForWebhook("/telegram/webhook")

	srv := &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server ListenAndServe error: %v", err)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			log.Println("Telegram service stopping...")
			if err := srv.Shutdown(context.Background()); err != nil {
				log.Printf("HTTP server Shutdown error: %v", err)
			}
			return
		case update := <-updates:
			handleUpdate(bot, update)
		}
	}

}
