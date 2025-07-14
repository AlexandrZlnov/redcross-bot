package scheduler

import (
	"rrc-bot/internal/config"
	"rrc-bot/internal/user/usecase"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Notifier struct {
	cfg     *config.TelegramConfig
	service *usecase.Service
	bot     *tgbotapi.BotAPI
}

func NewNotifier(cfg *config.TelegramConfig, service *usecase.Service, bot *tgbotapi.BotAPI) *Notifier {
	return &Notifier{
		cfg:     cfg,
		service: service,
		bot:     bot,
	}
}
