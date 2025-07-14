package scheduler

import (
	"context"
	"fmt"
	"time"

	"rrc-bot/internal/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	batch = 3
)

func (n *Notifier) StartNotifyRequestsAdmin(ctx context.Context) {
	logger.Debug("Starting admin notification scheduler for pending employee requests")

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("Admin notification scheduler stopped due to context cancellation")

			return
		case <-ticker.C:
			n.notifyRequestsAdmin(ctx)
		}
	}
}

func (n *Notifier) notifyRequestsAdmin(ctx context.Context) {
	logger.Debug("Notifying admin about pending employee requests")

	pendingRequests, err := n.service.GetPendingRequests(ctx, batch)
	if err != nil {
		logger.Error("Error fetching pending requests", err)

		return
	}

	if len(pendingRequests) == 0 {
		logger.Debug("No pending requests")

		return
	}

	var messageText string
	messageText = "Новые запросы на доступ:\n\n"
	keyboard := tgbotapi.NewInlineKeyboardMarkup()

	for i := range pendingRequests {
		messageText += fmt.Sprintf(
			"Пользователь: @%s\nID: %d\nДата: %s\n info:%s",
			pendingRequests[i].TGName, pendingRequests[i].TGID, pendingRequests[i].CreatedAt.Format("2006-01-02 15:04:05"), pendingRequests[i].RequestInfo,
		)
		approveButton := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("Разрешить доступ (%s)", pendingRequests[i].TGName),
			fmt.Sprintf("approve_%d_%s", pendingRequests[i].ID, pendingRequests[i].TGName),
		)
		declineButton := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("Запретить доступ (%s)", pendingRequests[i].TGName),
			fmt.Sprintf("decline_%d_%s", pendingRequests[i].ID, pendingRequests[i].TGName),
		)

		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []tgbotapi.InlineKeyboardButton{approveButton, declineButton})
	}

	msg := tgbotapi.NewMessage(n.cfg.AdminChatID, messageText)
	msg.ReplyMarkup = keyboard

	_, err = n.bot.Send(msg)
	if err != nil {
		logger.Error("Error sending admin notification", err)

		return
	}
}
