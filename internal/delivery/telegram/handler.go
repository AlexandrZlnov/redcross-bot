package telegram

import (
	"context"
	"log"
	"rrc-bot/internal/menu/domain"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	auditDomain "rrc-bot/internal/audit/domain"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/usecase"
)

type TGHandler struct {
	userUseCase   *usecase.Service
	searchUseCase auditDomain.SearchUseCase
	menuUseCase   domain.BlockUseCase
	bot           *tgbotapi.BotAPI

	userState map[int64]UserState
	mu        sync.Mutex
}

func NewTelegramHandler(userUseCase *usecase.Service, searchUseCase auditDomain.SearchUseCase, menuUseCase domain.BlockUseCase, bot *tgbotapi.BotAPI) *TGHandler {
	return &TGHandler{
		userUseCase:   userUseCase,
		searchUseCase: searchUseCase,
		menuUseCase:   menuUseCase,
		bot:           bot,
		userState:     make(map[int64]UserState),
		mu:            sync.Mutex{},
	}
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

	logger.Debug("Received update from Telegram ID %d", fromId)

	// check callback
	if update.CallbackQuery != nil {
		logger.Debug("CallbackQuery received from Telegram ID")
		log.Println("Получен CallbackQuery от Telegram ID", update.CallbackQuery.From.ID, fromId)

		t.handleCallback(ctx, update)

		return
	}

	if update.Message == nil {
		logger.Warn("Received update without a message or callback query for user ID", *fromId)
		return // Игнорируем обновления без сообщений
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
		// todo: добавить тут сбор фидбека
		return
	case menu:
		t.handleMenu(ctx, update)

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
	case "◀ Назад":
		t.handleMenuBack(ctx, update)
		return
	default:
		// отработка нажатий reply-кнопок с названиями разделов меню
		log.Println("Перешли в default по update.Message.Text = ", update.Message.Text)
		if t.isMenuSection(update.Message.Text) {

			t.handleMenuSection(ctx, update)
			return
		}
	}
	log.Println("Прошли все проверки -------------------------------")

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
