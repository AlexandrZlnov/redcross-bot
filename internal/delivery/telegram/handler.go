package telegram

import (
	"context"
	"fmt"
	"rrc-bot/internal/feedback/handler"
	"rrc-bot/internal/limiter"
	"rrc-bot/internal/menu/domain"
	"strings"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	auditDomain "rrc-bot/internal/audit/domain"

	fbrepo "rrc-bot/internal/feedback/repository"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/usecase"
)

type TGHandler struct {
	userUseCase     *usecase.Service
	searchUseCase   auditDomain.SearchUseCase
	menuUseCase     domain.BlockUseCase
	bot             *tgbotapi.BotAPI
	feedbackHandler *handler.FeedbackHandler
	limiter         *limiter.RateLimiter

	userState map[int64]UserState
	mu        sync.Mutex

	adminChatID  int64
	feedbackRepo *fbrepo.FeedbackRepo
}

func NewTelegramHandler(
	userUseCase *usecase.Service,
	searchUseCase auditDomain.SearchUseCase,
	menuUseCase domain.BlockUseCase,
	bot *tgbotapi.BotAPI,
	feedbackHandler *handler.FeedbackHandler, // добавляем параметр
	limiter *limiter.RateLimiter) *TGHandler {
	return &TGHandler{
		userUseCase:     userUseCase,
		searchUseCase:   searchUseCase,
		menuUseCase:     menuUseCase,
		bot:             bot,
		limiter:         limiter,
		userState:       make(map[int64]UserState),
		mu:              sync.Mutex{},
		feedbackHandler: feedbackHandler, // сохраняем обработчик
	}
}

func (t *TGHandler) WithAdminChatID(adminChatID int64) *TGHandler {
	t.adminChatID = adminChatID
	return t
}

func (t *TGHandler) WithFeedbackRepo(repo *fbrepo.FeedbackRepo) *TGHandler {
	t.feedbackRepo = repo
	return t
}

const (
	start        = "start"
	registration = "registration"
	search       = "search"
	feedback     = "feedback"
	menu         = "menu"
)

func (t *TGHandler) HandleUpdate(ctx context.Context, update tgbotapi.Update) {
	fromId := extractId(update)

	if fromId == nil {
		logger.Warn("Could not extract user ID from update. Update might be malformed or from an unexpected source.")
		return
	}

	// Проверка лимита запросов
	allowed, err := t.limiter.Allow(*fromId)
	if err != nil {
		logger.Error("Rate limiter error", err)
		return
	}
	if !allowed {
		msg := tgbotapi.NewMessage(*fromId, "Слишком много запросов. Попробуйте через минуту.")
		t.bot.Send(msg)
		return
	}

	// check callback
	if update.CallbackQuery != nil {
		logger.Debug("CallbackQuery received from Telegram ID", "ID", update.CallbackQuery.From.ID)

		t.HandleCallback(ctx, update)

		return
	}

	if update.Message == nil {
		logger.Warn("Received update without a message or callback query for user ID", "ID", *fromId)
		return // Игнорируем обновления без сообщений
	}

	if t.feedbackHandler.HandleCommand(update) {
		return
	}
	if t.feedbackHandler.HandleMessage(ctx, update) {
		return
	}

	switch update.Message.Command() {
	case start:
		t.handleStart(ctx, update)

		return
	case registration:
		t.handleRegistration(ctx, update)

		return
	case search:
		t.handleSearch(ctx, update)

		return
	case feedback:
		t.feedbackHandler.ShowFeedbackMenu(update.Message.Chat.ID)
		return
	case menu:
		t.handleMenu(ctx, update)

		return
	case "feedbacks":
		t.handleListFeedbacks(ctx, update)
		return
	default:
		//none
	}

	userState := t.userState[update.Message.From.ID]
	switch userState.Command {
	case registration: // read a message from registration
		t.handleRegistrationMessage(ctx, update)

		return
	case search:
		t.handleSearchMessage(ctx, update)

		return
	}

	switch update.Message.Text {
	case "Поиск":
		t.handleSearch(ctx, update)
		return
	case "Обратная связь":
		t.feedbackHandler.ShowFeedbackMenu(update.Message.Chat.ID)
		return
	case "◀ Назад", "Назад":
		t.handleMenuBack(ctx, update)
		return
	default:
		// отработка нажатий reply-кнопок с названиями разделов меню
		if t.isMenuSection(update.Message.Text) {

			t.handleMenuSection(ctx, update)
			return
		}
	}

}

func (t *TGHandler) handleListFeedbacks(ctx context.Context, update tgbotapi.Update) {
	if t.adminChatID == 0 || update.Message.Chat.ID != t.adminChatID {
		return
	}

	if t.feedbackRepo == nil {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Feedback repository is not configured")
		t.bot.Send(msg)
		return
	}

	feedbacks, err := t.feedbackRepo.ListFeedbacks(ctx, 20)
	if err != nil {
		logger.Error("Failed to list feedbacks", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не удалось получить список отзывов")
		t.bot.Send(msg)
		return
	}

	if len(feedbacks) == 0 {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Нет отзывов")
		t.bot.Send(msg)
		return
	}

	var b strings.Builder
	b.WriteString("Последние отзывы:\n\n")
	for i, fb := range feedbacks {
		if i >= 20 {
			break
		}
		line := fmt.Sprintf("%d) @%s [%s]\n%s\n\n", i+1, fb.Username, string(fb.Type), fb.Message)
		b.WriteString(line)
	}

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, b.String())
	t.bot.Send(msg)
}

func extractId(update tgbotapi.Update) *int64 {
	if update.CallbackQuery != nil {
		// ID пользователя не может быть 0
		if update.CallbackQuery.From.ID != 0 {
			return &update.CallbackQuery.From.ID
		}
	}

	// Проверяем, что Message не nil и что ID пользователя в Message не 0
	if update.Message != nil && update.Message.From.ID != 0 {
		return &update.Message.From.ID
	}

	return nil
}
