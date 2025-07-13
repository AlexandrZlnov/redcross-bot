package telegram

import (
	"context"
	"log"

	"rrc-bot/internal/config"
	"rrc-bot/internal/delivery/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type RRCBot struct {
	cfg     *config.TelegramConfig
	handler *telegram.TGHandler
	botApi  *tgbotapi.BotAPI

	TimeOut, Offset int
}

func NewRRCBot(cfg *config.TelegramConfig, handler *telegram.TGHandler, botApi *tgbotapi.BotAPI) *RRCBot {
	return &RRCBot{
		cfg:     cfg,
		handler: handler,
		botApi:  botApi,
		TimeOut: 60,
		Offset:  0,
	}
}

func (b *RRCBot) Start(ctx context.Context) {
	log.Printf("Authorized on account %s", b.botApi.Self.UserName)

	u := tgbotapi.NewUpdate(b.TimeOut)
	u.Timeout = b.Offset

	updates := b.botApi.GetUpdatesChan(u)

	go func() {
		for update := range updates {
			select {
			case <-ctx.Done():
				return
			default:
				if update.Message != nil {
					b.handler.HandleUpdate(ctx, update)
				}
			}
		}
	}()
}
