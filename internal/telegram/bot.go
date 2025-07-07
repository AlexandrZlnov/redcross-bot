package telegram

import (
	"context"
	"fmt"
	"log"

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

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	go func() {
		for update := range updates {
			select {
			case <-ctx.Done():
				return
			default:
				if update.Message != nil {
					handleUpdate(bot, update, service)
				}
			}
		}
	}()

	return bot, nil
}
