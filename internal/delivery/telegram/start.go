package telegram

import (
	"context"
	"errors"
	"rrc-bot/internal/menu/models"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/repository"
	"rrc-bot/internal/user/usecase"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	WelcomeMessage          = "Добро пожаловать!"
	RegistrationMessage     = "Чтобы получить доступ используйте команду /registration"
	RegistrationMessageInfo = "Укажите доп информацию о себе и зачем вам доступ"
	RequestedMessage        = "Запрос на доступ отправлен. Ожидайте ответа администратора."
	SearchMessage           = "Что будет искать?"
	SearchResultMessage     = "Вот что удалось найти:"

	AccessErrMessage  = "Произошла ошибка при проверке доступа. Пожалуйста, попробуйте позже."
	BlockedErrMessage = "Ваш доступ заблокирован. Пожалуйста, свяжитесь с администратором."
)

func (t *TGHandler) handleStart(ctx context.Context, update tgbotapi.Update) {
	logger.Debug("Received /start command from Telegram ID %d", update.Message.From.ID)

	tgName := update.Message.From.UserName
	tgID := update.Message.From.ID

	status, err := t.userUseCase.CheckOrRequestAccess(ctx, tgID, tgName)
	if errors.Is(err, repository.EmpErrNotFound) { // if we don't have a user, we move to registration
		logger.Info("User %s is not allowed to access this telegram user. send to registration part", tgName)
		t.handleRegistrationStart(ctx, update)

		return
	}

	if err != nil {
		logger.Error("Telegram bot error", err, "Error checking or requesting access for telegram ID", tgID)

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, AccessErrMessage)
		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending access requested message from telegram ID", tgID)

			return
		}
	}

	switch status {
	case usecase.Requested:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, RequestedMessage)

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending access requested message from telegram ID", tgID)

			return
		}
	case usecase.Granted:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, WelcomeMessage)

		msg.ReplyMarkup = models.RegistrationMainBoard() // todo: добавить в меню здесь

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending welcome message from telegram ID", tgID)

			return
		}
	case usecase.Blocked:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, BlockedErrMessage)
		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending access blocked message from telegram ID", tgID)

			return
		}
	}

	//// todo: send to reg
	//if err != nil {
	//	logger.Error("Telegram bot error", err, "Error checking or requesting access for telegram ID", tgID)
	//
	//	msg := tgbotapi.NewMessage(update.Message.Chat.ID, AccessErrMessage)
	//
	//	_, err = t.bot.Send(msg)
	//	if err != nil {
	//		logger.Error("Telegram bot error: %v", err, "Error sending access check error message from telegram ID", tgID)
	//
	//		return
	//	}
	//
	//	return
	//}

}
