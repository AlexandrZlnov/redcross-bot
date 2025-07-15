package telegram

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (t *TGHandler) handleMenu(_ context.Context, update tgbotapi.Update) {
	// todo: вывод меню тут: https://github.com/RedCross-TGchatbot/rrc-bot/issues/31
	// todo: нужно проверить доступ к меню еще! CheckOrRequestAccess в помощь

}
