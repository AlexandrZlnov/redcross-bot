package telegram

import (
	"log"
	"net/http"

	"rrc-bot/internal/config"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start(cfg *config.Config) {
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

	go func() {
		err := http.ListenAndServe(cfg.Server.Host+":"+string(rune(cfg.Server.Port)), nil)
		if err != nil {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	for update := range updates {
		if update.Message != nil && update.Message.Text == "/start" {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Добро пожаловать в нашу команду! Выберите раздел...")
			bot.Send(msg)
		}
	}

}
