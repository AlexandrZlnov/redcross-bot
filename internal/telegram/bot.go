package telegram

import (
	"context"
	"fmt"
	"log"

	"rrc-bot/internal/config"
	"rrc-bot/internal/delivery/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type RRCBot struct {
	cfg     *config.TelegramConfig
	handler *telegram.TGHandler
}

func NewRRCBot(cfg *config.TelegramConfig, handler telegram.TGHandler) *RRCBot {
	return &RRCBot{
		cfg:     cfg,
		handler: &handler,
	}
}

func (b *RRCBot) Start(ctx context.Context) (*tgbotapi.BotAPI, error) {
	bot, err := tgbotapi.NewBotAPI(b.cfg.BotToken)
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
					b.handler.HandleUpdate(bot, update)
				}
			}
		}
	}()

	return bot, nil
}
