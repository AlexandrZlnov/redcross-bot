package telegram

//import (
//	"context"
//	"fmt"
//	"strconv"
//	"strings"
//
//	"rrc-bot/internal/logger"
//	"rrc-bot/internal/user/usecase"
//
//	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
//)
//
//func HandleCallbackQuery(bot *tgbotapi.BotAPI, update tgbotapi.Update, service *usecase.Service) {
//	data := update.CallbackQuery.Data
//
//	ctx := context.Background()
//
//	switch {
//	case strings.HasPrefix(data, "approve_"):
//		parts := strings.Split(data, "_")
//		ID, err := strconv.Atoi(parts[1])
//		if err != nil {
//			logger.Error("Error parsing ID from callback data", err, "Data:", data)
//			return
//		}
//		TGName := parts[2]
//
//		err = service.ApproveRequest(ctx, ID)
//		if err != nil {
//			logger.Error("Error approving employee request", err, "ID:", ID, "TGName:", TGName)
//			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Произошла ошибка при одобрении запроса. Пожалуйста, попробуйте позже.")
//			_, err = bot.Send(msg)
//			if err != nil {
//				logger.Error("Telegram bot error: %v", err, "Error sending approval error message for TGName", TGName)
//			}
//			return
//		}
//		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Запрос на доступ пользователя @%s одобрен.", TGName))
//		_, err = bot.Send(msg)
//		if err != nil {
//			logger.Error("Telegram bot error: %v", err, "Error sending approval message for TGName", TGName)
//		}
//	case strings.HasPrefix(data, "decline_"):
//		parts := strings.Split(data, "_")
//		ID, err := strconv.Atoi(parts[1])
//		if err != nil {
//			logger.Error("Error parsing ID from callback data", err, "Data:", data)
//			return
//		}
//		TGName := parts[2]
//
//		err = service.DeclineRequest(ctx, ID)
//		if err != nil {
//			logger.Error("Error declining employee request", err, "ID:", ID, "TGName:", TGName)
//			msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Произошла ошибка при отклонении запроса. Пожалуйста, попробуйте позже.")
//			_, err = bot.Send(msg)
//			if err != nil {
//				logger.Error("Telegram bot error: %v", err, "Error sending decline error message for TGName", TGName)
//			}
//			return
//		}
//		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Запрос на доступ пользователя @%s отклонен.", TGName))
//		_, err = bot.Send(msg)
//		if err != nil {
//			logger.Error("Telegram bot error: %v", err, "Error sending decline message for TGName", TGName)
//		}
//	}
//
//}
