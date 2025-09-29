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
	"github.com/google/uuid"
)

const (
	splitter        = "/"
	menuBlockPrefix = "menu"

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
				logger.Error("Error sending approval message via Telegram bot", err)
			}

			return
		}
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Запрос на доступ пользователя @%s одобрен.", req.TGName))

		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Error sending approval message", err, "TGName", req.TGName)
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
				logger.Error("Error sending decline error message", err, "TGName", req.TGName)
			}

			return
		}
		msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, fmt.Sprintf("Запрос на доступ пользователя @%s отклонен.", req.TGName))
		_, err = t.bot.Send(msg)
		if err != nil {
			logger.Error("Error sending decline message", err, "TGName", req.TGName)

			return
		}
	case strings.HasPrefix(data, "fb_work:"):
		id := strings.TrimPrefix(data, "fb_work:")
		_ = t.feedbackHandler.SetStatus(ctx, id, "in_progress")

		edit := tgbotapi.NewEditMessageText(
			update.CallbackQuery.Message.Chat.ID,
			update.CallbackQuery.Message.MessageID,
			update.CallbackQuery.Message.Text+"\n\nСтатус: 🔄 В работе",
		)
		t.bot.Send(edit)
		return
	case strings.HasPrefix(data, "fb_close:"):
		id := strings.TrimPrefix(data, "fb_close:")
		_ = t.feedbackHandler.SetStatus(ctx, id, "closed")

		edit := tgbotapi.NewEditMessageText(
			update.CallbackQuery.Message.Chat.ID,
			update.CallbackQuery.Message.MessageID,
			update.CallbackQuery.Message.Text+"\n\nСтатус: ✅ Закрыт",
		)
		t.bot.Send(edit)
		return
	case strings.HasPrefix(data, "fb_reply:"):
		ticketID := strings.TrimPrefix(data, "fb_reply:")
		t.feedbackHandler.StartReply(update.CallbackQuery.From.ID, ticketID)
		edit := tgbotapi.NewEditMessageText(
			update.CallbackQuery.Message.Chat.ID,
			update.CallbackQuery.Message.MessageID,
			update.CallbackQuery.Message.Text+"\n\nОжидание ответа администратора...",
		)
		t.bot.Send(edit)
		return

	}

	if data != "" {
		t.handleCallbackOnboardingFeedback(update)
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
			logger.Error("Error sending approval error message", err)
		}

		return nil, err
	}

	return req, nil
}

func (t *TGHandler) handleCallbackOnboardingFeedback(update tgbotapi.Update) {
	if update.CallbackQuery == nil {
		return
	}

	rating, err := strconv.Atoi(update.CallbackQuery.Data)
	if err != nil {
		logger.Error("Error parsing rating from callback data in Onboarding Feedback", err, "Data:", update.CallbackQuery.Data, "ID:", update.CallbackQuery.From.ID)
		return
	}

	edit := tgbotapi.NewEditMessageTextAndMarkup(
		update.CallbackQuery.Message.Chat.ID,
		update.CallbackQuery.Message.MessageID,
		"Ваша оценка: "+strconv.Itoa(rating)+" ⭐",
		getStarsKeyboard(rating),
	)

	_, _ = t.bot.Send(edit)

	notifyAdmin := fmt.Sprintf(
		"Сотрудник %s оценил адаптацию в %d ⭐", update.CallbackQuery.From.UserName, rating,
	)

	msg := tgbotapi.NewMessage(t.adminChatID, notifyAdmin)
	_, _ = t.bot.Send(msg)

}

func (t *TGHandler) handleMenuButtonCallback(ctx context.Context, update tgbotapi.Update) {
	data := update.CallbackQuery.Data

	// погасим «часики»
	_, _ = t.bot.Request(tgbotapi.NewCallback(update.CallbackQuery.ID, ""))

	idStr := strings.TrimPrefix(data, menuBlockPrefix+splitter)
	uid, err := uuid.Parse(idStr)
	if err != nil {
		logger.Error("Invalid menu block UUID in callback", err, "data", data)
		if _, sendErr := t.bot.Send(tgbotapi.NewMessage(
			update.CallbackQuery.Message.Chat.ID,
			"Некорректный идентификатор раздела",
		)); sendErr != nil {
			logger.Error("Error sending invalid section message", sendErr)
		}
		return
	}

	// Показать раздел (подменю или контент)
	t.showBlockByID(ctx, update.CallbackQuery.Message.Chat.ID, uid)
}

func (t *TGHandler) HandleCallback(ctx context.Context, update tgbotapi.Update) {
	if update.CallbackQuery == nil {
		return
	}
	data := update.CallbackQuery.Data

	// 1) наши inline-кнопки меню идут отдельным путём
	if strings.HasPrefix(data, menuBlockPrefix+splitter) {
		t.handleMenuButtonCallback(ctx, update)
		return
	}

	// 2) всё остальное (approve/decline) обрабатывает твоя СТАРАЯ handleCallback
	t.handleCallback(ctx, update)
}
