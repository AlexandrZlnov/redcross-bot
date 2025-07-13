package telegram

import (
	"context"
	"errors"
	"time"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (t *TGHandler) handleRegistrationStart(_ context.Context, update tgbotapi.Update) {
	tgID := update.Message.From.ID

	t.setState(tgID, UserState{
		Command:   start,
		Timestamp: time.Now(),
	})

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, RegistrationMessage)

	_, err := t.bot.Send(msg)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		return
	}
}

func (t *TGHandler) handleRegistration(ctx context.Context, update tgbotapi.Update) {
	logger.Info("Received registration request from Telegram ID %d", update.Message.From.ID)

	tgID := update.Message.From.ID

	exist, err := t.userUseCase.ExistRequest(ctx, tgID)
	if err != nil && !errors.Is(err, repository.EmpRequestErrNotFound) {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка")

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

			return
		}

		return
	}

	if exist {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Уже отправили запрос администратору.")

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

			return
		}

		return
	}

	t.setState(tgID, UserState{
		Command:   registration,
		Timestamp: time.Now(),
	})

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, RegistrationMessageInfo)

	_, err = t.bot.Send(msg)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		return
	}

	return
}

func (t *TGHandler) handleRegistrationMessage(ctx context.Context, update tgbotapi.Update) {
	logger.Info("Received registration message from Telegram ID %d", update.Message.From.ID)

	tgID := update.Message.From.ID
	tgName := update.Message.From.UserName
	message := update.Message.Text

	err := t.userUseCase.CreateRequest(ctx, tgID, tgName, message)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка, повторите еще раз")

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

			return
		}

		return
	}

	t.cleanState(tgID)

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, RequestedMessage)

	_, err = t.bot.Send(msg)
	if err != nil {
		logger.Error("Telegram bot error: %v", err, "Error sending message from telegram ID")

		return
	}

	return
}
