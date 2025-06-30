package scheduler

import (
	"fmt"
	"rrc-bot/internal/config"
	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/usecase"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func StartNotifyRequestsAdmin(cfg *config.Config, service *usecase.Service, bot *tgbotapi.BotAPI) {
	logger.Debug("Starting admin notification scheduler for pending employee requests")

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		NotifyRequestsAdmin(cfg, service, bot)
	}
}

func NotifyRequestsAdmin(cfg *config.Config, service *usecase.Service, bot *tgbotapi.BotAPI) {
	logger.Debug("Notifying admin about pending employee requests")

	pendingRequests, employees, err := service.GetPendingRequests(10)
	if err != nil {
		logger.Error("Error fetching pending requests", err)
		return
	}

	var messageText string
	messageText = "Новые запросы на доступ:\n\n"
	keyboard := tgbotapi.NewInlineKeyboardMarkup()

	for i := range pendingRequests {
		messageText += fmt.Sprintf(
			"Пользователь: @%s\nID: %d\nДата: %s\n",
			employees[i].TGName, employees[i].TGID, pendingRequests[i].CreatedAt.Format("2006-01-02 15:04:05"),
		)
		approveButton := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("Разрешить доступ (%s)", employees[i].TGName),
			fmt.Sprintf("approve_%d_%s", pendingRequests[i].ID, employees[i].TGName),
		)
		declineButton := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("Запретить доступ (%s)", employees[i].TGName),
			fmt.Sprintf("decline_%d_%s", pendingRequests[i].ID, employees[i].TGName),
		)
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []tgbotapi.InlineKeyboardButton{approveButton, declineButton})
	}

	msg := tgbotapi.NewMessage(cfg.Telegram.AdminChatID, messageText)
	msg.ReplyMarkup = keyboard
	_, err = bot.Send(msg)
	if err != nil {
		logger.Error("Error sending admin notification", err)
		return
	}
}
