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
	adminID  int64
	replying map[int64]string //хранит ID вопрсоа на который отвечает админ
}

func NewFeedbackHandler(repo *repository.FeedbackRepo, bot *tgbotapi.BotAPI, adminID int64) *FeedbackHandler {
	return &FeedbackHandler{
		repo:     repo,
		bot:      bot,
		awaiting: make(map[int64]models.FeedbackType),
		adminID:  adminID,
		replying: make(map[int64]string),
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

	if ticketID, ok := h.replying[userID]; ok {
		answer := update.Message.Text
		if err := h.repo.UpdateFeedbackAnswer(ctx, ticketID, &answer); err != nil {
			logger.Error("Ошибка при сохранении ответа UpdateFeedbackAnswer", err, "UserID", userID)
			h.bot.Send(tgbotapi.NewMessage(userID, "❌ Ошибка при сохранении ответа"))
			return true
		}

		fb, err := h.repo.GetFeedbackByID(ctx, ticketID)
		if err != nil {
			logger.Error("Ошибка при feedback через GetFeedbackByID", err, "UserID", userID)
			h.bot.Send(tgbotapi.NewMessage(userID, "❌ Ошибка: не найден тикет для ответа"))
			return true
		}

		h.bot.Send(tgbotapi.NewMessage(fb.ChatID, "💬 Ответ администратора:\n\n"+answer))

		if err := h.repo.UpdateFeedbackStatus(ctx, ticketID, models.Closed); err != nil {
			logger.Error("Ошибка при обновлении статуса UpdateFeedbackStatus", err, "UserID", userID)
			h.bot.Send(tgbotapi.NewMessage(userID, "⚠️ Ответ отправлен, но не удалось обновить статус"))
		}

		h.bot.Send(tgbotapi.NewMessage(userID, "✅ Ответ сохранён и отправлен пользователю"))
		delete(h.replying, userID)
		return true
	}

	if fbType, ok := h.awaiting[userID]; ok {
		h.processFeedback(ctx, userID, update.Message.Chat.ID, fbType, update.Message.Text, h.adminID)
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
	adminID int64,
) {
	username := h.getUsername(userID)

	feebackRepo, err := h.repo.CreateFeedback(ctx, models.FeedbackCreateParams{
		Username: username,
		Message:  message,
		Type:     fbType,
		ChatID:   chatID,
	})

	// TODO: Дописать текст ответа
	var response string
	if err != nil {
		logger.Error("Ошибка при сохранении feedback в CreateFeedback", err, "Username", username)
		response = "Ошибка при сохранении. Попробуйте позже."
		logger.Warn("Error with send feedback, %s", err)
	} else {
		response = "Спасибо! Ваше сообщение сохранено."
		h.notifyAdmin(feebackRepo)
	}

	msg := tgbotapi.NewMessage(chatID, response)
	h.bot.Send(msg)
}

func (h *FeedbackHandler) getUsername(userID int64) string {
	// В реальной реализации нужно получать username из БД или контекста
	return fmt.Sprintf("user_%d", userID)
}

func (h *FeedbackHandler) notifyAdmin(feedback *models.Feedback) {
	text := fmt.Sprintf(
		"📩 Новый вопрос администратору!\n\nID: %s\nОт: @%s\nТип: %s\n\n%s",
		feedback.ID, feedback.Username, feedback.Type, feedback.Message,
	)

	inlineBtns := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✍️ Ответить", "fb_reply:"+feedback.ID),
			tgbotapi.NewInlineKeyboardButtonData("🔄 В работе", "fb_work:"+feedback.ID),
			tgbotapi.NewInlineKeyboardButtonData("✅ Закрыть", "fb_close:"+feedback.ID),
		),
	)

	msg := tgbotapi.NewMessage(h.adminID, text)
	msg.ReplyMarkup = inlineBtns
	h.bot.Send(msg)
}

func (h *FeedbackHandler) SetStatus(ctx context.Context, id string, status models.FeedbackStatus) error {
	return h.repo.UpdateFeedbackStatus(ctx, id, status)
}

func (h *FeedbackHandler) StartReply(adminID int64, ticketID string) {
	h.replying[adminID] = ticketID
	msg := tgbotapi.NewMessage(adminID, "Введите ответ:")
	h.bot.Send(msg)
}
