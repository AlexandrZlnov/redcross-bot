package telegram

import (
	"context"
	"sync"

	"rrc-bot/internal/logger"
	"rrc-bot/internal/user/usecase"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TGHandler struct {
	userUseCase *usecase.Service
	bot         *tgbotapi.BotAPI

	userState map[int64]UserState
	mu        sync.Mutex
}

func NewTelegramHandler(userUseCase *usecase.Service, bot *tgbotapi.BotAPI) *TGHandler {
	return &TGHandler{
		userUseCase: userUseCase,
		bot:         bot,
		userState:   make(map[int64]UserState),
		mu:          sync.Mutex{},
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
	logger.Debug("Received update from Telegram ID %d", update.Message.From.ID)

	// check command first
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

	// check text message

	//if update.CallbackQuery != nil {
	//	HandleCallbackQuery(bot, update, service)
	//	return
	//}
	//
	//switch update.Message.Text {
	//case "/start":
	//	handleStart(bot, update, service)
	//default:
	//	// TODO: Handle other commands or messages
	//}

}
