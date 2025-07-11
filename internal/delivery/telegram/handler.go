package telegram

import (
	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/usecase"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TGHandler struct {
	userUseCase *usecase.Service
}

func NewTelegramHandler(userUseCase *usecase.Service) *TGHandler {
	return &TGHandler{
		userUseCase: userUseCase,
	}
}

func (h *TGHandler) HandleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	logger.Debug("Received update from Telegram ID %d", update.Message.From.ID)

	if update.CallbackQuery != nil {
		HandleCallbackQuery(bot, update, service)
		return
	}

	switch update.Message.Text {
	case "/start":
		handleStart(bot, update, service)
	default:
		// TODO: Handle other commands or messages
	}

}
