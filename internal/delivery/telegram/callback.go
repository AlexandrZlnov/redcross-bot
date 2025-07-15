package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	splitter = "/"

	ApproveErrMessage = "Произошла ошибка при одобрении запроса. Пожалуйста, попробуйте позже."
	DeclineErrMessage = "Произошла ошибка при отклонении запроса. Пожалуйста, попробуйте позже."
)

func (t *TGHandler) handleCallback(ctx context.Context, update tgbotapi.Update) {
	data := update.CallbackQuery.Data

	switch {
	case strings.HasPrefix(data, "approve/"):
		parts := strings.Split(data, splitter)

		ID, err := strconv.Atoi(parts[1])
		if err != nil {
			logger.Error("Error parsing ID from callback data", err, "Data:", data)
			return
		}

		req, err := t.findRequest(ctx, update, ID)
		if err != nil {
			logger.Error("Error finding employee request", err, "ID:", ID)

			return
		}

		err = t.userUseCase.ApproveRequest(ctx, int64(ID), req.TGName)
		if err != nil {
			logger.Error("Error approving employee request", err, "ID:", ID)

			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, ApproveErrMessage)

			_, err = t.bot.Send(msg)
			if err != nil {
				logger.Error("Telegram bot error: %v", err, "Error sending approval error message.")
			}

			return
		}
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Запрос на доступ пользователя @%s одобрен.", req.TGName))

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending approval message for TGName", req.TGName)
		}

		return
	case strings.HasPrefix(data, "decline/"):
		parts := strings.Split(data, splitter)
		ID, err := strconv.Atoi(parts[1])
		if err != nil {
			logger.Error("Error parsing ID from callback data", err, "Data:", data)
			return
		}

		req, err := t.findRequest(ctx, update, ID)
		if err != nil {
			logger.Error("Error finding employee request", err, "ID:", ID)

			return
		}

		err = t.userUseCase.DeclineRequest(ctx, int64(ID), req.TGName)
		if err != nil {
			logger.Error("Error declining employee request", err, "ID:", ID, "TGName:", req.TGName)
			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, DeclineErrMessage)
			_, err = t.bot.Send(msg)
			if err != nil {
				logger.Error("Telegram bot error: %v", err, "Error sending decline error message for TGName", req.TGName)
			}

			return
		}
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Запрос на доступ пользователя @%s отклонен.", req.TGName))
		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending decline message for TGName", req.TGName)

			return
		}
	}

}

func (t *TGHandler) findRequest(ctx context.Context, update tgbotapi.Update, ID int) (*repository.Request, error) {
	req, err := t.userUseCase.FindRequest(ctx, int64(ID))
	if errors.Is(err, repository.EmpRequestErrNotFound) {
		logger.Error("Error finding employee request", err, "ID:", ID)

		return nil, err
	}

	if err != nil {
		logger.Error("Error finding employee request", err, "ID:", ID)

		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "проблемки поиска пользователя")

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Telegram bot error: %v", err, "Error sending approval error message.")
		}

		return nil, err
	}

	return req, nil
}
