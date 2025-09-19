package scheduler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"rrc-bot/internal/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	batch                  = 3
	adminRequestTemplate   = "Новые запросы на доступ:\n\n"
	requestLineFormat      = "Пользователь: @%s\nID: %d\nДата: %s\n info:%s"
	approveRequestTemplate = "Разрешить доступ (%s)"
	approveData            = "approve/%d"
	declineRequestTemplate = "Запретить доступ (%s)"
	declineData            = "decline/%d"
)

func (n *Notifier) StartNotifyRequestsAdmin(ctx context.Context) {
	logger.Debug("Starting admin notification scheduler for pending employee requests")
	fmt.Println("Admin notifier started")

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

	var builder strings.Builder

	builder.WriteString(adminRequestTemplate)
	keyboard := tgbotapi.NewInlineKeyboardMarkup()

	for _, req := range pendingRequests {
		builder.WriteString(fmt.Sprintf(requestLineFormat,
			req.TGName, req.TGID, req.CreatedAt.Format("2006-01-02 15:04:05"), req.RequestInfo,
		))
		approveButton := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf(approveRequestTemplate, req.TGName),
			fmt.Sprintf(approveData, req.TGID),
		)
		declineButton := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf(declineRequestTemplate, req.TGName),
			fmt.Sprintf(declineData, req.TGID),
		)

		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []tgbotapi.InlineKeyboardButton{approveButton, declineButton})
	}

	msg := tgbotapi.NewMessage(n.cfg.AdminChatID, builder.String())
	msg.ReplyMarkup = keyboard

	_, err = n.bot.Send(msg)
	if err != nil {
		logger.Error("Error sending admin notification", err)

		return
	}
}
