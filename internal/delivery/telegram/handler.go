package telegram

import (
	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/usecase"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func HandleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update, service *usecase.Service) {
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

	// Обработка команд с префиксами
	switch {
	case strings.HasPrefix(update.Message.Text, "/create_section"):
		handler.HandleCreateSection(ctx, update)
		return

	case strings.HasPrefix(update.Message.Text, "/update_section"):
		handler.HandleUpdateSection(ctx, update)
		return
	}
}

func handleStart(bot *tgbotapi.BotAPI, update tgbotapi.Update, service *usecase.Service) {
	logger.Debug("Received /start command from Telegram ID %d", update.Message.From.ID)
	tgName := update.Message.From.UserName
	tgID := update.Message.From.ID

	status, err := service.CheckOrRequestAccess(tgID, tgName)
	if err != nil {
		logger.Error("Telegram bot error", err, "Error checking or requesting access for telegram ID", tgID)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка при проверке доступа. Пожалуйста, попробуйте позже.")
		_, err = bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending access check error message from telegram ID", tgID)
			return
		}
		return
	}

	switch status {
	case "Access granted":
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Добро пожаловать!") // TODO: Add Welcome message
		_, err = bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending welcome message from telegram ID", tgID)
			return
		}
	case "Access requested":
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Запрос на доступ отправлен. Ожидайте ответа администратора.")
		_, err = bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending access requested message from telegram ID", tgID)
			return
		}
	case "Access blocked":
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Ваш доступ заблокирован. Пожалуйста, свяжитесь с администратором.")
		_, err = bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending access blocked message from telegram ID", tgID)
			return
		}
	}
}
