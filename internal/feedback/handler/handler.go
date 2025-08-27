package handler

import (
	"context"
	"fmt"
	"rrc-bot/internal/feedback/models"
	"rrc-bot/internal/feedback/repository"
	"rrc-bot/internal/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type FeedbackHandler struct {
	repo     *repository.FeedbackRepo
	bot      *tgbotapi.BotAPI
	awaiting map[int64]models.FeedbackType
}

func NewFeedbackHandler(repo *repository.FeedbackRepo, bot *tgbotapi.BotAPI) *FeedbackHandler {
	return &FeedbackHandler{
		repo:     repo,
		bot:      bot,
		awaiting: make(map[int64]models.FeedbackType),
	}
}

func (h *FeedbackHandler) ShowFeedbackMenu(chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "Выберите тип обратной связи:")
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Оставить отзыв"),
			tgbotapi.NewKeyboardButton("Задать вопрос"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Сообщить о проблеме"),
			tgbotapi.NewKeyboardButton("Назад"),
		),
	)
	h.bot.Send(msg)
}

func (h *FeedbackHandler) HandleCommand(update tgbotapi.Update) bool {
	userID := update.Message.From.ID
	chatID := update.Message.Chat.ID

	switch update.Message.Text {
	case "Оставить отзыв":
		h.startFeedback(userID, chatID, models.Review)
		return true
	case "Задать вопрос":
		h.startFeedback(userID, chatID, models.Question)
		return true
	case "Сообщить о проблеме":
		h.startFeedback(userID, chatID, models.Problem)
		return true
	}
	return false
}

func (h *FeedbackHandler) HandleMessage(ctx context.Context, update tgbotapi.Update) bool {
	userID := update.Message.From.ID
	if fbType, ok := h.awaiting[userID]; ok {
		h.processFeedback(ctx, userID, update.Message.Chat.ID, fbType, update.Message.Text)
		delete(h.awaiting, userID)
		return true
	}
	return false
}

func (h *FeedbackHandler) startFeedback(userID int64, chatID int64, fbType models.FeedbackType) {
	h.awaiting[userID] = fbType

	var prompt string
	switch fbType {
	case models.Review:
		prompt = "Напишите ваш отзыв:"
	case models.Question:
		prompt = "Задайте ваш вопрос:"
	case models.Problem:
		prompt = "Опишите проблему, с которой вы столкнулись:"
	}

	msg := tgbotapi.NewMessage(chatID, prompt)
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	h.bot.Send(msg)
}

func (h *FeedbackHandler) processFeedback(
	ctx context.Context,
	userID int64,
	chatID int64,
	fbType models.FeedbackType,
	message string,
) {
	username := h.getUsername(userID)

	_, err := h.repo.CreateFeedback(ctx, models.FeedbackCreateParams{
		Username: username,
		Message:  message,
		Type:     fbType,
	})

	// TODO: Дописать текст ответа
	var response string
	if err != nil {
		response = "Ошибка при сохранении. Попробуйте позже."
		logger.Warn("Error with send feedback, %s", err)
	} else {
		response = "Спасибо! Ваше сообщение сохранено."
	}

	msg := tgbotapi.NewMessage(chatID, response)
	h.bot.Send(msg)
}

func (h *FeedbackHandler) getUsername(userID int64) string {
	// В реальной реализации нужно получать username из БД или контекста
	return fmt.Sprintf("user_%d", userID)
}
