package telegram

import (
	"context"
	"time"

	"rrc-bot/internal/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (t *TGHandler) handleSearch(_ context.Context, update tgbotapi.Update) {
	logger.Info("Received search request from Telegram ID %d", update.Message.From.ID)

	tgID := update.Message.From.ID

	t.setState(tgID, UserState{
		Command:   search,
		Timestamp: time.Now(),
	})

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, SearchMessage)

	_, err := t.bot.Send(msg)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		return
	}

	return
}

func (t *TGHandler) handleSearchMessage(ctx context.Context, update tgbotapi.Update) {
	logger.Info("Received search request from Telegram ID %d", update.Message.From.ID)

	tgID := update.Message.From.ID
	t.cleanState(tgID)

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, SearchResultMessage)
	// todo: добавить тут поиск

	_, err := t.bot.Send(msg)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		return
	}

	return
}
